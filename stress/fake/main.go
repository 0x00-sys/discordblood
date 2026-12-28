// A hostile Discord on 127.0.0.1:18090. Each shard gets EVENTS numbered events, and on the way there its connection is
// dropped, its heartbeats go unanswered, and it is told to reconnect. It has to resume without losing any.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type shard struct {
	sync.Mutex
	sent, fault int // events sent so far, and faults so far
	epoch       int // the connection that may send
}

var (
	shards                                                 sync.Map
	events                                                 = env("EVENTS", 50000)
	faults                                                 = env("FAULTS", 4)
	refuse                                                 = env("REFUSE", 0) // close with this code instead of READY
	connects, resumes, identifies, early, beats            atomic.Int64
	drops, zombies, op7, badResume, posts, limited, broken atomic.Int64
	limitMu                                                sync.Mutex
	windowEnds, globalEnds                                 time.Time
	used                                                   int
	lastLogin                                              time.Time
)

func env(name string, or int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return n
	}
	return or
}

type frame struct {
	Op int             `json:"op"`
	D  json.RawMessage `json:"d"`
}

func gateway(w http.ResponseWriter, r *http.Request) {
	up := websocket.Upgrader{}
	c, err := up.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer c.Close()
	connects.Add(1)
	var wmu sync.Mutex
	write := func(s string) error { wmu.Lock(); defer wmu.Unlock(); return c.WriteMessage(1, []byte(s)) }
	write(`{"op":10,"d":{"heartbeat_interval":400}}`)
	var deaf atomic.Bool
	for {
		_, raw, err := c.ReadMessage()
		if err != nil {
			return
		}
		var f frame
		json.Unmarshal(raw, &f)
		switch f.Op {
		case 1:
			beats.Add(1)
			if !deaf.Load() {
				write(`{"op":11}`)
			}
		case 2:
			var d struct{ Shard [2]int }
			json.Unmarshal(f.D, &d)
			identifies.Add(1)
			if refuse > 0 {
				c.WriteControl(8, websocket.FormatCloseMessage(refuse, ""), time.Now().Add(time.Second))
				return
			}
			limitMu.Lock()
			if time.Since(lastLogin) < 5*time.Second {
				early.Add(1)
			}
			lastLogin = time.Now()
			limitMu.Unlock()
			s := &shard{}
			if _, again := shards.LoadOrStore(d.Shard[0], s); again {
				log.Printf("shard %d logged in twice", d.Shard[0])
				badResume.Add(1)
				return
			}
			write(fmt.Sprintf(`{"op":0,"s":1,"t":"READY","d":{"session_id":"%d","resume_gateway_url":""}}`, d.Shard[0]))
			go feed(c, write, s, 0, &deaf)
		case 6:
			var d struct {
				ID  string `json:"session_id"`
				Seq int    `json:"seq"`
			}
			json.Unmarshal(f.D, &d)
			id, _ := strconv.Atoi(d.ID)
			v, ok := shards.Load(id)
			if !ok || d.Seq < 1 {
				badResume.Add(1)
				write(`{"op":9,"d":false}`)
				return
			}
			resumes.Add(1)
			go feed(c, write, v.(*shard), d.Seq-1, &deaf)
		}
	}
}

// Sends events after `from`. Event n has the sequence n+2, because READY has 1.
func feed(c *websocket.Conn, write func(string) error, s *shard, from int, deaf *atomic.Bool) {
	s.Lock()
	s.epoch++
	mine := s.epoch
	s.Unlock()
	for n := from; n < events; n++ {
		s.Lock()
		if s.epoch != mine {
			s.Unlock()
			return
		}
		fault := s.fault
		hit := fault < faults && n >= (fault+1)*events/5
		if hit {
			s.fault++
		}
		s.Unlock()
		if hit {
			switch fault {
			case 0: // the line goes dead without a word
				drops.Add(1)
				c.UnderlyingConn().Close()
				return
			case 1: // heartbeats go unanswered, and nothing else comes
				zombies.Add(1)
				deaf.Store(true)
				return
			case 2:
				op7.Add(1)
				write(`{"op":7,"d":null}`)
				return
			case 3: // a close code that allows resuming
				drops.Add(1)
				c.WriteControl(8, websocket.FormatCloseMessage(4000, "oops"), time.Now().Add(time.Second))
				return
			}
		}
		if write(fmt.Sprintf(`{"op":0,"s":%d,"t":"MESSAGE_CREATE","d":{"n":%d,"content":"hello there","author":{"id":"1"}}}`, n+2, n)) != nil {
			return
		}
	}
}

// Three messages a second, and every tenth request hits a limit for the whole bot.
func messages(w http.ResponseWriter, r *http.Request) {
	limitMu.Lock()
	defer limitMu.Unlock()
	now := time.Now()
	if now.Before(globalEnds) {
		broken.Add(1) // the bot was told to wait, and didn't
	}
	if !now.Before(windowEnds) {
		windowEnds, used = now.Add(300*time.Millisecond), 0
	}
	n := posts.Add(1)
	h := w.Header()
	if n%10 == 5 {
		limited.Add(1)
		h.Set("Retry-After", "1")
		h.Set("X-RateLimit-Global", "true")
		globalEnds = now.Add(900 * time.Millisecond)
		w.WriteHeader(429)
		fmt.Fprint(w, `{"message":"slow down","retry_after":0.9,"global":true}`)
		return
	}
	used++
	if used > 3 {
		broken.Add(1)
	}
	h.Set("X-RateLimit-Remaining", strconv.Itoa(max(0, 3-used)))
	h.Set("X-RateLimit-Reset-After", fmt.Sprintf("%.3f", time.Until(windowEnds).Seconds()+0.001))
	fmt.Fprint(w, `{"id":"1"}`)
}

func main() {
	if os.Getenv("SCENARIO") == "1" {
		log.Fatal(http.ListenAndServe("127.0.0.1:18090", &scenario{}))
	}
	http.HandleFunc("/ws/", gateway)
	http.HandleFunc("/api/gateway/bot", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"url":"ws://127.0.0.1:18090/ws","shards":1,"session_start_limit":{"remaining":1000,"max_concurrency":1}}`)
	})
	http.HandleFunc("/api/channels/1/messages", messages)
	http.HandleFunc("/stats", stats)
	log.Fatal(http.ListenAndServe("127.0.0.1:18090", nil))
}

func stats(w http.ResponseWriter, _ *http.Request) {
	if early.Load() != 0 || badResume.Load() != 0 || broken.Load() != 0 {
		w.WriteHeader(http.StatusInternalServerError)
	}
	fmt.Fprintf(w, "fake: connects=%d identifies=%d too_early=%d resumes=%d bad_resumes=%d drops=%d zombies=%d op7=%d beats=%d posts=%d limited=%d limits_broken=%d\n",
		connects.Load(), identifies.Load(), early.Load(), resumes.Load(), badResume.Load(), drops.Load(), zombies.Load(), op7.Load(), beats.Load(), posts.Load(), limited.Load(), broken.Load())
}
