// Counts events, and answers /ping with the counts.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync/atomic"

	"github.com/bwmarrin/discordgo"
)

var names = [7]string{"MESSAGE_CREATE", "MESSAGE_UPDATE", "MESSAGE_DELETE", "GUILD_MEMBER_UPDATE",
	"VOICE_STATE_UPDATE", "MESSAGE_REACTION_ADD", "GUILD_AUDIT_LOG_ENTRY_CREATE"}
var counts [7]atomic.Uint64
var characters atomic.Uint64

func read(m *discordgo.Message) {
	if m.Author != nil && !m.Author.Bot {
		characters.Add(uint64(len(m.Content)))
	}
}

func main() {
	token := "Bot " + os.Getenv("DISCORD_TOKEN")
	first, err := discordgo.New(token)
	if err != nil {
		log.Fatal(err)
	}
	gw, err := first.GatewayBot()
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < gw.Shards; i++ {
		s, err := discordgo.New(token)
		if err != nil {
			log.Fatal(err)
		}
		s.ShardID, s.ShardCount = i, gw.Shards
		s.Identify.Compress = false
		s.StateEnabled = os.Getenv("CACHE") == "full"
		s.Identify.Intents = discordgo.IntentsGuilds | discordgo.IntentsGuildMembers | discordgo.IntentGuildModeration |
			discordgo.IntentsGuildVoiceStates | discordgo.IntentsGuildMessages | discordgo.IntentsGuildMessageReactions | discordgo.IntentsMessageContent
		if os.Getenv("CACHE") == "raw" {
			s.AddHandler(raw)
		} else {
			typed(s)
		}
		s.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
			out := make([]string, len(names))
			for n := range names {
				out[n] = fmt.Sprintf("%s=%d", names[n], counts[n].Load())
			}
			if err := s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{Content: strings.Join(out, " ")},
			}); err != nil {
				log.Print(err)
			}
		})
		if err := s.Open(); err != nil {
			log.Fatal(err)
		}
	}
	select {}
}

func typed(s *discordgo.Session) {
	s.AddHandler(func(_ *discordgo.Session, m *discordgo.MessageCreate) { read(m.Message); counts[0].Add(1) })
	s.AddHandler(func(_ *discordgo.Session, m *discordgo.MessageUpdate) { read(m.Message); counts[1].Add(1) })
	s.AddHandler(func(_ *discordgo.Session, _ *discordgo.MessageDelete) { counts[2].Add(1) })
	s.AddHandler(func(_ *discordgo.Session, _ *discordgo.GuildMemberUpdate) { counts[3].Add(1) })
	s.AddHandler(func(_ *discordgo.Session, _ *discordgo.VoiceStateUpdate) { counts[4].Add(1) })
	s.AddHandler(func(_ *discordgo.Session, _ *discordgo.MessageReactionAdd) { counts[5].Add(1) })
	s.AddHandler(func(_ *discordgo.Session, _ *discordgo.GuildAuditLogEntryCreate) { counts[6].Add(1) })
}

// The fork populates Event.Struct before this handler reads RawData.
func raw(_ *discordgo.Session, e *discordgo.Event) {
	for i, name := range names {
		if e.Type != name {
			continue
		}
		if i < 2 {
			var m struct {
				Content string
				Author  struct{ Bot bool }
			}
			if json.Unmarshal(e.RawData, &m) != nil {
				return
			}
			if !m.Author.Bot {
				characters.Add(uint64(len(m.Content)))
			}
		}
		counts[i].Add(1)
		return
	}
}
