package main

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestRawCountsOnlyReadableMessages(t *testing.T) {
	for i, name := range []string{"MESSAGE_CREATE", "MESSAGE_UPDATE"} {
		before := counts[i].Load()
		chars := characters.Load()
		for _, data := range []string{`{`, `{"content":123}`, `{"author":{"bot":"yes"}}`} {
			raw(nil, &discordgo.Event{Type: name, RawData: []byte(data)})
		}
		if counts[i].Load() != before || characters.Load() != chars {
			t.Fatalf("%s counted an unreadable message", name)
		}
		for _, data := range []string{`{"id":"7"}`, `{"content":"hi"}`, `{"content":"bot","author":{"bot":true}}`} {
			raw(nil, &discordgo.Event{Type: name, RawData: []byte(data)})
		}
		if counts[i].Load() != before+3 || characters.Load() != chars+2 {
			t.Fatalf("%s lost a message or counted bot text", name)
		}
	}
}
