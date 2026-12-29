package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type scenario struct {
	mu       sync.Mutex
	step     int
	restPeer string
	retry    time.Time
	payload  []byte
}

func (s *scenario) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Path == "/stats" {
		if s.step != 7 {
			http.Error(w, "incomplete scenario", 500)
			return
		}
		fmt.Fprintln(w, "fake: verified command, identify, callback, rate-limited upload and deletion on one REST connection")
		return
	}
	s.step++
	if !s.accept(w, r) {
		fmt.Printf("fake: unexpected request at step %d\n", s.step)
		s.step = -100
		http.Error(w, "unexpected request", 400)
	}
}

func (s *scenario) accept(w http.ResponseWriter, r *http.Request) bool {
	auth := "Bot local-bot"
	if s.step == 3 || s.step == 4 {
		auth = ""
	}
	if r.Header.Get("Authorization") != auth {
		return false
	}
	if s.step == 1 {
		s.restPeer = r.RemoteAddr
	} else if s.step != 3 && r.RemoteAddr != s.restPeer {
		return false
	}
	route := r.Method + " " + r.URL.Path
	w.Header().Set("Content-Type", "application/json")
	switch s.step {
	case 1:
		var command struct {
			Name, Description string
			Type              int
		}
		if route != "POST /api/applications/2/guilds/3/commands" || json.NewDecoder(r.Body).Decode(&command) != nil ||
			command.Name != "check" || command.Description != "Test a reply" || command.Type != 1 {
			return false
		}
		fmt.Fprint(w, `{"id":"4","application_id":"2","guild_id":"3","version":"5","name":"check","type":1}`)
	case 2:
		if route != "GET /api/gateway/bot" {
			return false
		}
		fmt.Fprint(w, `{"url":"ws://127.0.0.1:18090/ws","shards":1,"session_start_limit":{"remaining":10,"max_concurrency":1}}`)
	case 3:
		if route != "GET /ws/" {
			return false
		}
		up := websocket.Upgrader{}
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return false
		}
		go serveChanges(c)
	case 4:
		var callback struct {
			Type int
			Data struct {
				Content  string
				Flags    int
				Mentions *struct{ Parse []string } `json:"allowed_mentions"`
			}
		}
		if route != "POST /api/interactions/6/local-interaction/callback" || json.NewDecoder(r.Body).Decode(&callback) != nil ||
			callback.Type != 4 || callback.Data.Content != "checked" || callback.Data.Flags != 64 || callback.Data.Mentions == nil ||
			callback.Data.Mentions.Parse == nil || len(callback.Data.Mentions.Parse) != 0 {
			return false
		}
		w.WriteHeader(204)
	case 5, 6:
		if route != "POST /api/channels/10/messages" || !s.upload(r) {
			return false
		}
		if s.step == 5 {
			s.retry = time.Now().Add(50 * time.Millisecond)
			w.WriteHeader(429)
			fmt.Fprint(w, `{"retry_after":0.05,"global":true}`)
		} else {
			if time.Now().Before(s.retry) {
				return false
			}
			fmt.Fprint(w, `{"id":"11","channel_id":"10"}`)
		}
	case 7:
		if route != "DELETE /api/channels/10/messages/11" {
			return false
		}
		w.WriteHeader(204)
	default:
		return false
	}
	return true
}

func (s *scenario) upload(r *http.Request) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, 65536))
	if err != nil || len(body) >= 65536 || (s.step == 6 && !bytes.Equal(s.payload, body)) {
		return false
	}
	s.payload = body
	r.Body = io.NopCloser(bytes.NewReader(body))
	if r.ParseMultipartForm(65536) != nil {
		return false
	}
	var data struct {
		Content     string
		Mentions    struct{ Parse []string } `json:"allowed_mentions"`
		Attachments []struct{ Filename string }
	}
	if json.Unmarshal([]byte(r.FormValue("payload_json")), &data) != nil || data.Content != "@everyone" ||
		data.Mentions.Parse == nil || len(data.Mentions.Parse) != 0 || len(data.Attachments) != 1 || data.Attachments[0].Filename != "data.bin" {
		return false
	}
	f, h, err := r.FormFile("files[0]")
	if err != nil {
		return false
	}
	defer f.Close()
	got, err := io.ReadAll(f)
	return err == nil && h.Filename == "data.bin" && bytes.Equal(got, []byte{0, 255, 13, 10})
}

func serveChanges(c *websocket.Conn) {
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(15 * time.Second))
	if c.WriteMessage(1, []byte(`{"op":10,"d":{"heartbeat_interval":1000}}`)) != nil {
		return
	}
	identified := false
	for {
		var f frame
		if c.ReadJSON(&f) != nil {
			return
		}
		if f.Op == 1 {
			if c.WriteMessage(1, []byte(`{"op":11}`)) != nil {
				return
			}
			continue
		}
		var id struct {
			Token   string
			Intents int
			Shard   [2]int
		}
		if identified || f.Op != 2 || json.Unmarshal(f.D, &id) != nil || id.Token != "local-bot" || id.Intents != 33283 || id.Shard != [2]int{0, 1} {
			return
		}
		identified = true
		for n, event := range [][2]string{
			{"READY", `{"session_id":"local","user":{"id":"1","bot":true},"application":{"id":"2"}}`},
			{"GUILD_CREATE", `{"id":"3","owner_id":"99","roles":[{"id":"3","permissions":"3072"}],"members":[{"user":{"id":"1"},"roles":[]}],"channels":[{"id":"8","type":0,"permission_overwrites":[{"id":"1","type":1,"allow":"0","deny":"2048"}]}]}`},
			{"MESSAGE_CREATE", `{"id":"9","guild_id":"3","channel_id":"8","type":900,"content":"before"}`},
			{"MESSAGE_UPDATE", `{"id":"9","channel_id":"8","content":"after"}`},
			{"MESSAGE_DELETE", `{"id":"9","channel_id":"8"}`},
			{"FUTURE_EVENT", `{"channel_id":"8","extra":true}`},
			{"INTERACTION_CREATE", `{"id":"6","application_id":"2","token":"local-interaction","type":2,"guild_id":"3","channel_id":"8","data":{"id":"4","type":1,"name":"check"}}`},
		} {
			if c.WriteMessage(1, []byte(fmt.Sprintf(`{"op":0,"s":%d,"t":"%s","d":%s}`, n+1, event[0], event[1]))) != nil {
				return
			}
		}
	}
}
