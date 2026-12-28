package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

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
