package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestResumeShard(t *testing.T) {
	s := &shard{}
	shards.Store("0", s)
	defer shards.Delete("0")
	for _, seq := range []int{1, events + 1} {
		data := fmt.Sprintf(`{"session_id":"0","seq":%d}`, seq)
		if got, from := resumeShard([]byte(data)); got != s || from != seq-1 {
			t.Fatalf("resume at %d returned shard %p and offset %d", seq, got, from)
		}
	}
	for _, data := range []string{
		`{"seq":1}`, `{"session_id":0,"seq":1}`, `{"session_id":"bad","seq":1}`,
		`{"session_id":"00","seq":1}`, `{"session_id":"1","seq":1}`, `{"session_id":"0","seq":0}`,
		fmt.Sprintf(`{"session_id":"0","seq":%d}`, events+2),
	} {
		if got, _ := resumeShard([]byte(data)); got != nil {
			t.Errorf("accepted invalid resume %s", data)
		}
	}
}

func TestStressVerdict(t *testing.T) {
	for name, counter := range map[string]*atomic.Int64{
		"too_early": &early, "bad_resumes": &badResume, "limits_broken": &broken,
		"drops": &drops, "zombies": &zombies, "op7": &op7, "limited": &limited,
	} {
		t.Run(name, func(t *testing.T) {
			counter.Store(1)
			defer counter.Store(0)
			w := httptest.NewRecorder()
			stats(w, nil)
			want := http.StatusOK
			if counter == &early || counter == &badResume || counter == &broken {
				want = http.StatusInternalServerError
			}
			if w.Code != want || !strings.Contains(w.Body.String(), name+"=1") {
				t.Fatalf("got %d %q, want %d with %s=1", w.Code, w.Body.String(), want, name)
			}
		})
	}
}
