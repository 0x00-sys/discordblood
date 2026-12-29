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
- [x] Hand off queued events before reconnecting so a busy worker cannot delay Hello
- [x] An option to handle events of one channel in order

## Gateway and model parity with discordgo

Compared [discordgo at `a23b69d`](https://github.com/0x00-sys/discordgo/tree/a23b69dcb2c584cfbe3f88e5b90c9d18dfb9a040) with discordblood at `1c57b9c`.

### Shards and dispatch

- [x] Multiplex independent bot connections and share handler workers with `run_fleet`
- [x] Run selected shards while keeping the full shard count
- [x] Cancel gateway connection setup when the bot stops
- [x] Set the initial presence in Identify
- [x] Set the large server threshold in Identify
- [x] Pace Identify writes per token and bucket from the end of each write
- [x] Time out silent connections waiting for READY or RESUMED, allowing long replays
- [x] Reject all dispatches before Hello, require READY on a fresh login and allow replay on resume
- [x] Reconnect after one missed heartbeat ACK even when dispatches continue while reads are active
- [x] Count presence updates from completed writes
- [x] Share one send limit across gateway commands and reserve room for heartbeats
- [x] Report shard connections and disconnects to handlers, including terminal close codes
- [x] Expose the sequence number of each dispatch
- [x] Register and remove handlers during dispatch
- [x] Keep one-shot handlers safe under concurrent dispatch
- [x] Decode RATE_LIMITED with the opcode, retry delay and request metadata
- [x] Request channel info and decode CHANNEL_INFO
- [x] Group soundboard requests by configured or discovered shard and decode SOUNDBOARD_SOUNDS

### Events and cache

- [x] Choose which record types use the shared cache
- [x] Give handlers the previous cached message on edit or deletion
- [x] Give handlers the previous cached member, including its user, on update or removal
- [x] Give handlers the previous cached channel or thread on update or deletion, including thread archival
- [x] Give handlers the previous cached server on GUILD_DELETE, including outages, and the previous cached role on update or deletion
- [x] Give handlers the previous cached stage instance, scheduled event or soundboard sound on update or deletion
- [x] Cache voice states by server and user from GUILD_CREATE and VOICE_STATE_UPDATE and remove them on disconnect
- [x] Give handlers the previous cached voice state on VOICE_STATE_UPDATE, including disconnects
- [x] Update last message IDs for messages and new forum or media posts
- [x] Update or clear the last pin time on CHANNEL_PINS_UPDATE
- [x] Sync active threads for the parents named in THREAD_LIST_SYNC or the whole server
- [x] Evict archived threads and children of deleted channels
- [x] Track thread membership changes, including removal of the bot
- [x] Cache presences from server events and member chunks without clearing omitted user fields
- [x] Track normal and burst reactions, including removals by emoji and duplicate bot events
- [x] Apply poll votes to known answers when results are cached
- [x] Refresh cached emoji and sticker lists from server events
- [x] Track soundboard changes and full list replacements
- [x] Track stage instances from server creation through deletion
- [x] Track scheduled events and preserve attendance counts across partial updates
- [x] Decode typing events with the channel and user
- [x] Decode ban and unban events
- [x] Decode invite creation and deletion
- [x] Decode integration changes
- [x] Decode webhook update notifications
- [x] Decode AutoMod rule changes and action executions
- [x] Decode new audit log entries
- [x] Decode application command permission changes
- [x] Decode entitlement changes
- [x] Decode subscription changes

### Typed gateway events from the fork

- [x] Decode voice states on server creation and updates, including nested member server IDs, without requiring the cache
- [x] Decode voice server changes with a redacted token, voice channel effects, status and start time
- [x] Decode reaction additions and removals, including bulk and emoji removals, and poll votes
- [x] Read `newly_created` and the embedded thread membership on `THREAD_CREATE`
- [x] Decode thread list syncs, member updates and membership changes
- [x] Decode stage and scheduled event changes, including attendance
- [x] Decode emoji, sticker and soundboard changes
- [x] Decode channel pin updates
- [x] Decode session resumes and legacy presence replacements
- [x] Use the library's typed decoders for every event counted in the benchmark

### Models and permissions

- [x] Fill in server IDs on nested channels, threads and members in server events
- [x] Link message members to their authors and server
- [x] Recover missing server IDs on message events from cached channels
- [x] Read reply targets and forwarded message snapshots
- [x] Read message interaction metadata and resolved command targets
- [x] Preserve string and integer nonces on incoming messages
- [x] Read embed media details, including audio, video and dimensions
- [x] Read nested components in link previews without sending them back
- [x] Read server incident timestamps for raids, DM spam and restrictions
- [x] Read unusual DM activity expiry without rejecting members on malformed dates
- [x] Read forum tags, layout and default reactions from channels
- [x] Decode rich presence activities with timestamps, assets and application IDs
- [x] Build avatar URLs with server, user and default avatar fallbacks
- [x] Resolve mentions in message text without revealing hidden channels
- [x] Use the highest colored role, preferring the older role on ties
- [x] Calculate member and message author permissions from one consistent cache snapshot
- [x] Distinguish the bot's denied access from unknown permissions for others in hidden channels

### Interactions and examples

- [x] Verify incoming HTTP interaction signatures before decoding the body
- [x] Expose typed entitlements on interactions
- [x] Show how to answer a server message by DM
- [x] Show how to handle concurrent messages in a thread
- [x] Show autocomplete for the focused command option
- [x] Show how to read a context menu's target message

## Commands

- [x] Register slash commands, user commands and message commands
- [x] Read interactions and their options
- [x] Reply, defer, edit and follow up
- [x] Autocomplete
- [x] Buttons and select menus
- [x] Modals
- [x] Components v2
- [x] Read media and file details from Components v2 without sending them back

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
- [x] Stages
- [x] Auto moderation
- [x] Audit log
- [x] Application
- [x] Entitlements
- [x] Subscriptions

## REST parity with discordgo

Compared discordgo `a23b69d` with discordblood `0d243b3` and the auto moderation, stages and audit log branches.

### Servers

- [x] Get and list templates. Keep numeric placeholder IDs and exact permission bits in snapshots
- [x] Create, sync, edit and delete templates
- [x] Read and update onboarding prompts and default channels
- [x] Read and edit welcome screens, including clearing fields
- [x] Read new member home settings and handle an empty response
- [x] List and delete integrations
- [x] Preview and start a member prune for 1 to 30 days
- [x] Set and clear incident restrictions on invites and direct messages
- [x] List, filter, approve and reject join requests
- [x] Read public widgets and build widget image URLs
- [x] Read and edit widget settings
- [x] Get member counts by role
- [x] Fetch computed server permissions for a member or role
- [x] Send URL-encoded audit log reasons in the `X-Audit-Log-Reason` header on raw authenticated requests
- [x] Add audit log reasons for server settings, integration removal, AutoMod rules, stages and scheduled event creation and edits
- [x] Add audit log reasons for member edits, kicks, bans, pruning and role changes
- [x] Add audit log reasons for channels, permission overwrites, voice status, announcement follows and bot-authenticated webhooks
- [x] Add audit log reasons for bulk message deletion, pins, threads, invites and forum posts, including uploads
- [x] Add audit log reasons for server emojis, stickers and soundboard sounds, including sticker uploads

### Channels and messages

- [x] Search server messages with filters and pagination
- [x] Search channel threads by name, tags and archive state
- [x] Return index progress and retry delay for HTTP 202 from either search
- [x] Follow announcement channels
- [x] Crosspost announcement messages
- [x] List voice regions
- [x] Set and clear voice channel status
- [x] Fetch voice states and edit stage suppression and requests to speak
- [x] Read back channel video quality, forum defaults and thread message totals
- [x] Add and remove invite target users individually and in bulk
- [x] Create invites with a CSV target list and reject conflicting inline IDs
- [x] Download or replace an invite's target list and check import status
- [x] Accept raw and percent-encoded reaction emoji without double encoding
- [x] Set bot-wide allowed mentions for channel sends, edits and uploads. Let callers override them or pass `AllowedMentions {}` to suppress all mentions
- [x] Apply bot mention defaults and explicit overrides to forum posts and webhooks, including uploads
- [x] Apply bot mention defaults and explicit overrides to interaction replies, updates and followups, including uploads
- [x] Send explicit `allowed_mentions: null` in type 7 component updates, including uploads
- [x] Keep or remove attachments on edits without uploading a file
- [x] Send and edit webhook messages with files
- [x] Create forum posts with files or components
- [x] Send and read shared client themes

### Commands and interactions

- [x] List command permissions in a server and fetch them for one command
- [x] Edit one command's permissions with an OAuth2 bearer token
- [x] Register Activity entry point handlers and respond with an Activity launch
- [x] Request a locale and read localized command, option and choice text
- [x] Return callback data when an interaction uses `with_response=true`
- [x] Upload files in interaction callbacks
- [x] Upload files in original response edits and followups
- [x] Add a poll when completing a deferred reply

### Users and applications

- [x] Fetch users by ID and read the bot's own profile
- [x] Change the bot's username and set or clear its avatar and banner
- [x] Fetch avatars, server icons and splashes from the CDN without credentials
- [x] Read the current OAuth2 authorization with a bearer token
- [x] Restrict OAuth2 bearer tokens to Discord even when the bot uses a test server
- [x] Fetch OpenID Connect user info and public keys
- [x] List the authorized user's connections
- [x] Fetch the authorized user's membership in a server
- [x] List the current user's application entitlements by SKU and consumption state
- [x] Query SKU subscriptions with OAuth2 without supplying a user ID
- [x] Read and update application role connection metadata
- [x] Read, update and delete the authorized user's role connection
- [x] Look up and unlink application identities, preserving escaped external IDs
- [x] Read and update identity profiles without replacing omitted data

### Social SDK

- [x] Create, fetch, edit and delete lobbies with bot authorization
- [x] Add, update and remove lobby members, including bulk changes
- [x] Create or join a lobby and leave it with user authorization
- [x] Link and unlink lobby channels
- [x] Create linked channel invites for yourself or another member
- [x] Send and list lobby messages
- [x] Update moderation metadata on lobby messages and game direct messages

### Requests and rate limits

- [x] Discover the Gateway URL without a bot token
- [x] Send raw request bodies with an explicit content type
- [x] Expose HTTP status, Discord code and retry delay as typed error fields
- [x] Cancel individual requests during rate limit waits, retries and HTTP calls
- [x] Set response size limits per request and report oversized replies separately
- [x] Set retry limits per request and allow callers to opt out of 429 retries
- [x] Retry transient server errors on PUT, DELETE and JSON PATCH. Never replay POST or multipart edits on 5xx
- [x] Stop retrying 429s without a positive delay. Pause the affected scope for non-JSON replies
- [x] Separate OAuth2 route and global limits by access token while respecting shared resource limits
- [x] Honor absolute rate limit resets using the server date to account for clock skew
- [x] Apply 429 headers, including global scope, before reading a slow or oversized body
- [x] Keep response headers safe to use from workers with the live HTTP client
- [x] Track separate rate limits for webhook execution and message edits by webhook ID
- [x] Share unauthenticated global limits across bots without blocking authenticated requests
- [x] Give interaction followups and edits short-lived limits per token without storing raw tokens

## Gateway

- [x] Status and activity
- [x] Request server members
- [x] Reject zero guild IDs before queuing member requests
- [x] Compression
- [x] Permission calculations

## Cache

- [x] Optional message cache, off by default, with a size limit and partial updates
- [x] Servers, channels, threads and roles within the same cache limit
- [x] Keep permission overwrites when a channel update omits them and visibility stays the same
- [x] Users, members and member chunks within the same cache limit
- [x] Keep the latest user details on surviving memberships after eviction

## Voice

Discord requires XChaCha20-Poly1305 support for voice packets and end-to-end encryption (DAVE) for audio.
The [optional voice package](native/README.md) provides both on Linux x86-64.

- [x] Request a join and wait for both voice state and voice server updates, in either order
- [x] Time out a pending join without cancelling a newer one
- [x] Connect to Voice Gateway v8 and advertise the supported DAVE version
- [x] Send heartbeats with the last sequence number and detect missed replies
- [x] Discover the public IP address and port over UDP
- [x] Select the transport mode once per session and check the session description
- [x] Allow service-backed voice encryption during join, gateway replay and audio delivery
- [x] Reuse secure setup for replacement servers, channel moves and shard restores with a voice driver
- [x] Keep a driver timer across media calls and resumes without holding a borrow on the connection
- [x] Supply an optional libdave backend for MLS and Opus frames
- [x] Protect RTP packets with `aead_xchacha20_poly1305_rtpsize`
- [x] Prefer `aead_aes256_gcm_rtpsize` when the voice server offers it
- [x] Exchange binary Voice Gateway messages to create or join the MLS group for DAVE
- [x] Handle DAVE transitions when people join or leave
- [x] Rejoin the group after an invalid MLS commit or welcome
- [x] Complete the join only when the requested channel has a secure voice connection
- [x] Resume voice and process missed messages while keeping the UDP connection and DAVE session
- [x] Verify a failed participant resume keeps speaker mappings and DAVE membership without replay
- [x] Start a fresh join if the session has expired
- [x] Move channels with a fresh session even if the server address stays the same
- [x] Request a channel leave and cancel pending joins
- [x] Cancel voice reconnects when leaving the channel
- [x] Signal speaking before audio and send five frames of silence before stopping
- [x] Encrypt and send Opus frames when DAVE is ready, paced by frame duration
- [x] Match each audio stream to its speaker and forget it when they leave
- [x] Receive and decrypt Opus frames for each speaker

## Voice parity with discordgo

Compared discordgo `a23b69d` with discordblood `0d243b3` and the join, speaking, gateway and transport branches.
Signaling and routing stay in discordblood. Use the optional native package or supply your own backends.

- [x] Send Media Sink Wants (op 15) only when configured. Check `any` and each SSRC (0 to 100) and resend the latest settings on fresh sessions
- [x] Let callers combine microphone, soundshare and priority speaking flags
- [x] Deliver speaking flags and speaker IDs to handlers without delaying disconnects
- [x] Apply voice server updates in order after joining. Disconnect on a null endpoint and wait for its replacement
- [x] Stop retries on voice close codes 4014, 4017, 4021 and 4022. Allow a server update to complete a move after 4014
- [x] Cancel in-flight handshakes and UDP discovery on close
- [x] Time out stalled speaking and DAVE writes so heartbeats and shutdown can proceed
- [x] Apply the voice message size limit during resume and back off after repeated oversized messages
- [x] Send UDP keepalives and recover from write failures only if the socket is still current
- [x] Start one fresh join on UDP keepalive failure while connected or waiting for Resumed
- [x] Drain buffered voice messages and a queued close before the driver sends a UDP keepalive
- [x] Replace a pending WebSocket resume with one fresh join on UDP failure
- [x] Ignore stale events, retries and teardown from a previous connection or join
- [x] Keep voice joins, moves and cached states on partial updates and stale disconnects
- [x] Restore active voice connections after a shard reconnect with the latest channel, mute and deaf settings
- [x] Create a DAVE backend per fresh session and advertise its supported version in Identify
- [x] Tell DAVE the local SSRC and report each remote participant joining or leaving once
- [x] Reject malformed DAVE messages before calling the backend
- [x] Stop media before closing DAVE and reject callbacks from a closed session
- [x] Hold the current Opus frame during DAVE transitions and expose readiness to callers
- [x] Route marked frames from peers that switch to DAVE before the local transition
- [x] Require a working transport backend before accepting the negotiated mode or consuming queued audio
- [x] Keep bounded Opus queues across reconnects and release them on leave
- [x] Skip the receive queue and reader when deafened
- [x] Advance RTP timestamps across pauses and wraparound
- [x] Parse RTP source lists and header extensions without passing extension data to Opus
- [x] Report persistent unknown speakers and decryption failures per SSRC without flooding logs

## Before 0.1.0

- [x] Exercise typed user, channel, thread, member and role changes through fake dispatches
- [x] Run a bot against a local gateway and HTTP server through ordered updates, permissions, interaction replies, uploads, rate limits and deletion
- [x] Fail the stress run on missing sends, early logins, invalid resumes or broken rate limits
- [x] Clear the workspace lint findings and reject unreadable benchmark messages and unwritten stress results
- [x] Check the README from a fresh clone and run all tests, isolated stress and three benchmark passes per mode and workload
- [x] Build the ping bot in a separate workspace using the README's Git dependency and grants
- [x] Verify the final build against fake Discord, including REST stubs, gateway faults, concurrent handlers and voice peers
- [ ] A run against the real Discord with a test bot
- [x] Examples for commands, components and moderation
- [x] New benchmarks with typed events and the cache
