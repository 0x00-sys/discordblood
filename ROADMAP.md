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
- [x] Guild templates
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

- [ ] Request a join and wait for both voice state and voice server updates, in either order
- [ ] Time out a pending join without cancelling a newer one
- [ ] Connect to Voice Gateway v8 and advertise the supported DAVE version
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
