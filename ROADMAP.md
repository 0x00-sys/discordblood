# Roadmap

One item is about one pull request. Split an item if it gets large. The order can change if one needs another.

## Base

- [x] Say why a connection failed before retrying.
- [x] IDs as their own type, with the creation time
- [x] Models for users, members, roles, servers, channels and messages
- [x] Typed events, with unknown events and values kept instead of failing
- [x] Intents by name
- [x] Handle events in batches
- [x] Drain events held by busy shards on shutdown
- [x] An option to handle events of one channel in order

## Gateway and model parity with discordgo

Compared [discordgo at `a23b69d`](https://github.com/0x00-sys/discordgo/tree/a23b69dcb2c584cfbe3f88e5b90c9d18dfb9a040) with discordblood at `1c57b9c`.

### Shards and dispatch

- [ ] Run selected shards while keeping the full shard count
- [ ] Cancel gateway connection setup when the bot stops
- [ ] Set the initial presence in Identify
- [ ] Set the large server threshold in Identify
- [ ] Pace Identify writes per token and bucket from the end of each write
- [ ] Time out silent connections waiting for READY or RESUMED, allowing long replays
- [ ] Reject dispatches before READY on a fresh login but allow replay on resume
- [ ] Reconnect when dispatches continue without heartbeat ACKs while reads are active
- [ ] Count presence updates from completed writes
- [ ] Share one send limit across gateway commands and reserve room for heartbeats
- [ ] Report shard connections and disconnects to handlers, including terminal close codes
- [ ] Expose the sequence number of each dispatch
- [ ] Register and remove handlers during dispatch
- [ ] Keep one-shot handlers safe under concurrent dispatch
- [ ] Decode RATE_LIMITED with the opcode, retry delay and request metadata
- [ ] Request channel info and decode CHANNEL_INFO
- [ ] Request soundboard sounds and decode SOUNDBOARD_SOUNDS

### Events and cache

- [ ] Choose which record types use the shared cache
- [ ] Give handlers the previous cached message on edit or deletion
- [ ] Update last message IDs for messages and new forum or media posts
- [ ] Update or clear the last pin time on CHANNEL_PINS_UPDATE
- [ ] Sync active threads for the parents named in THREAD_LIST_SYNC or the whole server
- [ ] Evict archived threads and children of deleted channels
- [ ] Track thread membership changes, including removal of the bot
- [ ] Cache presences from server events and member chunks without clearing omitted user fields
- [ ] Track normal and burst reactions, including removals by emoji and duplicate bot events
- [ ] Apply poll votes to known answers when results are cached
- [ ] Refresh cached emoji and sticker lists from server events
- [ ] Track soundboard changes and full list replacements
- [ ] Track stage instances from server creation through deletion
- [ ] Track scheduled events and preserve attendance counts across partial updates
- [ ] Decode typing events with the channel and user
- [ ] Decode ban and unban events
- [ ] Decode invite creation and deletion
- [ ] Decode integration changes
- [ ] Decode webhook update notifications
- [ ] Decode AutoMod rule changes and action executions
- [ ] Decode new audit log entries
- [ ] Decode application command permission changes
- [ ] Decode entitlement changes
- [ ] Decode subscription changes

### Models and permissions

- [ ] Fill in server IDs on nested channels, threads and members in server events
- [ ] Link message members to their authors and server
- [ ] Recover missing server IDs on message events from cached channels
- [ ] Read reply targets and forwarded message snapshots
- [ ] Read message interaction metadata and resolved command targets
- [ ] Preserve string and integer nonces on incoming messages
- [ ] Read embed media details, including audio, video and dimensions
- [ ] Read server incident timestamps for raids, DM spam and restrictions
- [ ] Read unusual DM activity expiry without rejecting members on malformed dates
- [ ] Read forum tags, layout and default reactions from channels
- [ ] Decode rich presence activities with timestamps, assets and application IDs
- [ ] Build avatar URLs with server, user and default avatar fallbacks
- [ ] Resolve mentions in message text without revealing hidden channels
- [ ] Use the highest colored role, preferring the older role on ties
- [ ] Calculate member and message author permissions from one consistent cache snapshot
- [ ] Distinguish the bot's denied access from unknown permissions for others in hidden channels

### Interactions and examples

- [ ] Verify incoming HTTP interaction signatures before decoding the body
- [ ] Expose typed entitlements on interactions
- [ ] Read localized command, option and choice names returned for one locale
- [ ] Support primary entry point commands and Activity launch replies
- [ ] Show how to answer a server message by DM
- [ ] Show how to handle concurrent messages in a thread
- [ ] Show autocomplete for the focused command option
- [ ] Show how to read a context menu's target message

## Commands

- [x] Register slash commands, user commands and message commands
- [x] Read interactions and their options
- [x] Reply, defer, edit and follow up
- [x] Autocomplete
- [x] Buttons and select menus
- [ ] Modals
- [ ] Components v2

## REST

- [x] Check API addresses and paths before sending tokens. Keep secrets out of errors.
- [x] Decode typed REST replies and read the full gateway session limit
- [x] Send and edit messages with embeds
- [x] Message history, deletion and pins
- [x] Reactions
- [x] Polls
- [x] File uploads
- [x] Channels
- [x] Threads
- [x] Thread members
- [x] Servers
- [x] Members
- [x] Bans
- [x] Roles
- [x] Invites
- [x] Manage webhooks
- [x] Webhook messages
- [x] Emojis
- [x] Stickers
- [x] Soundboard
- [x] Scheduled events
- [ ] Stages
- [ ] Auto moderation
- [ ] Audit log
- [x] Application
- [x] Entitlements
- [x] Subscriptions

## Gateway

- [x] Status and activity
- [x] Request server members
- [x] Compression
- [x] Permission calculations

## Cache

- [x] Optional message cache, off by default, with a size limit and partial updates
- [x] Servers, channels, threads and roles within the same cache limit
- [ ] Users, members and member chunks within the same cache limit

## Voice

Discord requires XChaCha20-Poly1305 support for voice packets and end-to-end encryption (DAVE) for audio.
Audio depends on Blood packages for both. Neither is available in Blood 0.0.25.

- [x] Request a join and wait for both voice state and voice server updates, in either order
- [ ] Time out a pending join without cancelling a newer one
- [x] Connect to Voice Gateway v8 and advertise the supported DAVE version
- [x] Send heartbeats with the last sequence number and detect missed replies
- [x] Discover the public IP address and port over UDP
- [ ] Select the transport mode once per session and check the session description
- [ ] Protect RTP packets with `aead_xchacha20_poly1305_rtpsize`
- [ ] Prefer `aead_aes256_gcm_rtpsize` when the voice server offers it
- [ ] Exchange binary Voice Gateway messages to create or join the MLS group for DAVE
- [ ] Handle DAVE transitions when people join or leave
- [ ] Rejoin the group after an invalid MLS commit or welcome
- [ ] Complete the join only when the requested channel has a secure voice connection
- [ ] Resume voice and process missed messages while keeping the UDP connection and DAVE session
- [ ] Start a fresh join if the session has expired
- [ ] Move channels with a fresh session even if the server address stays the same
- [ ] Leave the channel and cancel pending joins and reconnects
- [ ] Signal speaking before audio and send five frames of silence before stopping
- [ ] Encrypt and send Opus frames when DAVE is ready, paced by frame duration
- [x] Match each audio stream to its speaker and forget it when they leave
- [ ] Receive and decrypt Opus frames for each speaker

## Before 0.1.0

- [ ] A run against the real Discord with a test bot
- [ ] Examples for commands, components and moderation
- [ ] New benchmarks with typed events and the cache
