package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type fleetPeer struct {
	conn                                   atomic.Pointer[websocket.Conn]
	discovered, dropped, resumed, finished atomic.Bool
	beats                                  atomic.Int64
}

func TestFleet(t *testing.T) {
	n := env("FLEET", 0)
	if n == 0 {
		t.Skip("run stress/fleet.sh")
	}
	if n < 5 || n > 15000 {
		t.Fatal("expected 5 through 15000 bots")
	}
	peers := make([]fleetPeer, n)
	var active, invalid, resumed, done, closed atomic.Int64
	var measure, stop atomic.Bool
	var first atomic.Value
	reject := func(reason string) {
		first.CompareAndSwap(nil, reason)
		invalid.Add(1)
	}
	lookup := func(token string) *fleetPeer {
		raw := strings.TrimPrefix(token, "local-bot-")
		id, err := strconv.Atoi(raw)
		if err != nil || id < 1 || id > n || token != "local-bot-"+strconv.Itoa(id) {
			return nil
		}
		return &peers[id-1]
	}
	server := http.NewServeMux()
	server.HandleFunc("/api/gateway/bot", func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bot ")
		p := lookup(token)
		if !ok || p == nil || p.discovered.Swap(true) {
			reject("gateway discovery")
			http.Error(w, "invalid discovery", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"url":"wss://127.0.0.1:18443/ws/","shards":1,"session_start_limit":{"max_concurrency":1}}`)
	})
	up := websocket.Upgrader{}
	server.HandleFunc("/ws/", func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		if c.WriteMessage(1, []byte(`{"op":10,"d":{"heartbeat_interval":2000}}`)) != nil {
			return
		}
		var login struct {
			Op int
			D  struct {
				Token   string
				Session string `json:"session_id"`
				Seq     int
			}
		}
		if c.ReadJSON(&login) != nil {
			reject("missing login")
			return
		}
		p := lookup(login.D.Token)
		if p == nil || !p.discovered.Load() || !p.conn.CompareAndSwap(nil, c) {
			reject("unexpected or duplicate identity")
			return
		}
		defer p.conn.CompareAndSwap(c, nil)
		id := strings.TrimPrefix(login.D.Token, "local-bot-")
		seq := 5
		if login.Op == 2 && !p.dropped.Load() {
			if c.WriteMessage(1, []byte(fmt.Sprintf(`{"op":0,"s":1,"t":"READY","d":{"session_id":"%s"}}`, id))) != nil {
				return
			}
			for j := 2; j <= 5; j++ {
				if c.WriteMessage(1, []byte(fmt.Sprintf(`{"op":0,"s":%d,"t":"PROBE","d":"%s"}`, j, id))) != nil {
					return
				}
			}
		} else if login.Op == 6 && p.dropped.Load() && login.D.Session == id && login.D.Seq == 5 && !p.resumed.Swap(true) {
			seq = 6
			if c.WriteMessage(1, []byte(`{"op":0,"s":6,"t":"RESUMED","d":{}}`)) != nil {
				return
			}
			resumed.Add(1)
		} else {
			reject("invalid login or resume")
			return
		}
		pong := false
		c.SetPongHandler(func(data string) error { pong = data == id; return nil })
		if c.WriteMessage(websocket.PingMessage, []byte(id)) != nil {
			return
		}
		active.Add(1)
		defer active.Add(-1)
		for {
			var hb struct {
				Op int
				D  json.RawMessage
			}
			if err := c.ReadJSON(&hb); err != nil {
				if p.finished.Load() {
					if websocket.IsCloseError(err, websocket.CloseNormalClosure) || n == 48 && id == "48" && websocket.IsCloseError(err, 4014) {
						closed.Add(1)
					} else {
						reject("missing WebSocket close")
					}
				} else if seq == 6 || !p.dropped.Load() {
					reason := "unexpected disconnect"
					if ce, ok := err.(*websocket.CloseError); ok {
						reason = fmt.Sprintf("unexpected close %d", ce.Code)
					}
					reject(reason)
				}
				return
			}
			if hb.Op != 1 {
				reject("unexpected opcode")
				return
			}
			if c.WriteMessage(1, []byte(`{"op":11}`)) != nil {
				if !p.dropped.Load() || seq == 6 {
					reject("heartbeat ACK write")
				}
				return
			}
			if measure.Load() {
				if !pong {
					reject("missing pong")
					return
				}
				if string(hb.D) != strconv.Itoa(seq) && !(p.finished.Load() && string(hb.D) == strconv.Itoa(seq+1)) {
					reject(fmt.Sprintf("heartbeat expected sequence %d, received %s, stopping=%v", seq, hb.D, p.finished.Load()))
					return
				}
				p.beats.Add(1)
			}
			if stop.Load() && !p.finished.Swap(true) {
				if n == 48 && id == "48" {
					if c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(4014, "refused")) != nil {
						return
					}
				} else if c.WriteMessage(1, []byte(fmt.Sprintf(`{"op":0,"s":%d,"t":"STOP","d":{}}`, seq+1))) != nil {
					return
				}
				done.Add(1)
			}
		}
	})
	l, err := net.Listen("tcp", "127.0.0.1:18443")
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: server}
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	exited := make(chan error, 2)
	go func() { exited <- srv.ServeTLS(l, "server.pem", "server.key") }()
	cmd := exec.CommandContext(ctx, "./fleet")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	start := time.Now()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { exited <- cmd.Wait() }()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	var full, restored time.Time
	for {
		select {
		case err := <-exited:
			if err != nil || invalid.Load() != 0 || done.Load() != int64(n) || resumed.Load() != 5 || closed.Load() != int64(n) {
				t.Fatalf("exit=%v active=%d invalid=%d resumed=%d done=%d closed=%d first=%v", err, active.Load(), invalid.Load(), resumed.Load(), done.Load(), closed.Load(), first.Load())
			}
			t.Logf("clean shutdown of %d bots", done.Load())
			return
		case <-ticker.C:
			if invalid.Load() != 0 {
				t.Fatalf("invalid=%d active=%d done=%d first=%v", invalid.Load(), active.Load(), done.Load(), first.Load())
			}
			if full.IsZero() && active.Load() == int64(n) {
				full = time.Now()
				t.Logf("all %d connected after %s", n, time.Since(start))
				status, _ := os.ReadFile(fmt.Sprintf("/proc/%d/status", cmd.Process.Pid))
				for _, line := range strings.Split(string(status), "\n") {
					if strings.HasPrefix(line, "Threads:") || strings.HasPrefix(line, "VmRSS:") {
						t.Log(line)
					}
				}
			}
			if !full.IsZero() && time.Since(full) > 4*time.Second && !peers[0].dropped.Load() {
				for j := 0; j < 5; j++ {
					p := &peers[j*n/5]
					p.dropped.Store(true)
					c := p.conn.Load()
					if c == nil {
						t.Fatal("missing connection")
					}
					c.UnderlyingConn().Close()
				}
			}
			if restored.IsZero() && resumed.Load() == 5 && active.Load() == int64(n) {
				restored = time.Now()
				measure.Store(true)
			}
			if !restored.IsZero() && time.Since(restored) > 12*time.Second && !stop.Load() {
				for i := range peers {
					if peers[i].beats.Load() < 5 {
						t.Fatalf("bot %d got only %d heartbeats", i+1, peers[i].beats.Load())
					}
				}
				t.Logf("five sessions resumed, all %d sent at least five heartbeats after %s", n, time.Since(start))
				stop.Store(true)
			}
		}
	}
}
