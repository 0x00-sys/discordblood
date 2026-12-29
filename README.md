<h1 align="center">
  <img src=".github/assets/discordblood.svg" width="144" height="144" alt="">
  <br>
  discordblood
</h1>

<p align="center">
  A Discord library for <a href="https://blood-lang.org">Blood</a>. Small, fast and built for concurrency.
</p>

> [!WARNING]
> Early and experimental. It has not run against the real Discord yet, so use a test bot.
>
> [Blood 0.0.25's TLS library](https://github.com/anomalyco/blood/blob/v0.0.25/pkg/tls/README.md) is pre-alpha and unaudited. Do not use it in production.

## Example

```rust
let .Some(message) = event.message_create()? else { return }
if message.content == "!ping" {
    let _ = bot.send_message(message.channel_id.value, "pong")?
}
```

To run the ping bot, use a test server you manage.

1. Create an application in the [Discord Developer Portal](https://discord.com/developers/applications). On **Bot**, turn on **Message Content Intent** under **Privileged Gateway Intents** and save.
2. On **Installation**, enable **Guild Install** and select **Discord Provided Link**. Under **Default Install Settings** for **Guild Install**, add the `bot` scope with **View Channels** and **Send Messages**.
3. Save, open the install link and choose **Add to Server**. Select your test server and authorize the bot.

With Git and Docker installed, run these commands in Bash or Zsh. The image includes Blood 0.0.25.

```sh
git clone https://github.com/0x00-sys/discordblood.git
cd discordblood
docker build --platform linux/amd64 -t blood-toolchain:0.0.25 docker
```

Run this from the same directory. When you see `Bot token`, paste the token and press Enter. The prompt hides your input. For a new bot, get the token from **Bot** > **Reset Token** in the portal. Keep it out of commands, logs and Git.

```sh
docker run --rm -it --init --platform linux/amd64 -v "$PWD:/work" \
  -v discordblood-cache:/root/.cache/blood blood-toolchain:0.0.25 bash -ec '
    blood pkg fetch
    blood build ping.main -o /tmp/ping
    read -rsp "Bot token: " DISCORD_TOKEN
    echo
    export DISCORD_TOKEN
    exec /tmp/ping
  '
```

Once the bot is online, send `!ping` in a server text channel it can see and write in. It should reply `pong`. Press Ctrl+C in the terminal to stop it.

The whole bot is in [examples/ping](examples/ping/main.blood).

For a direct message, replace `ping.main` with [dm.main](examples/dm/main.blood) in the same Docker command. Keep Message Content enabled. Send `!dm` on its own in a server text channel. The bot sends you `Hello!` by DM. If delivery fails, it reports the error in the terminal.

For threads, replace `ping.main` with [thread.main](examples/thread/main.blood). Keep Message Content enabled and grant **Send Messages in Threads** and **Read Message History**. Try sending several `!ping` messages at once in a public thread. The bot replies `pong` to each message in arrival order. With `ordered: true`, one worker handles each thread while other workers can answer in other threads.

These bots use interactions and need no Message Content intent. In the Docker command above, add `-e DISCORD_GUILD_ID=123` before the image name, replacing `123` with your test server ID. Replace `ping.main` with one entry below. Each bot registers or updates its own command in that server and leaves it there on exit.

- [commands.main](examples/commands/main.blood) shows an account's creation date with `/created user`.
- [autocomplete.main](examples/autocomplete/main.blood) suggests colors or animals as you type in `/pet color animal`. Try `b` for the color and `c` for the animal.
- [components.main](examples/components/main.blood) opens a private menu with `/drink`. Pick a drink or press Cancel.
- [moderation.main](examples/moderation/main.blood) adds **Apps > Preview deletion** to the message menu. It checks Manage Messages for you and the bot. It never deletes anything.

Use `bot.run_batches` to handle up to 32 events per call. Each worker waits for one event and takes any others already available. A batch can include events from different shards. Use one worker if you need queue order.

```rust
bot.run_batches { events =>
    for event in events { answer(bot, event) }
}?
```

Set `Options.ordered` to handle events for each channel in arrival order in either mode. This divides the queue among workers, so a busy channel can slow its shard. Events without a channel stay together by shard. If there are fewer queue slots than workers, each slot gets one worker.

`Bot.run` and `Bot.run_batches` use `std.sys.Stdio` to print the shard ID and reason to stderr before each Gateway retry. Stopping the bot is quiet. If reconnecting cannot help, both methods return an error.

Combine [gateway intents](discordblood/gateway/intents.blood) with `|` in `Options.intents`. The ping bot uses `discordblood.INTENT_GUILD_MESSAGES | discordblood.INTENT_MESSAGE_CONTENT`. Enable Message Content in the Discord Developer Portal first.

Call `bot.set_presence(discordblood.Presence { status: "idle" })?` before or during a run. To show a game, set `activities: [discordblood.Activity { name: "Chess" }]`. Each connected shard sends the latest update when Discord's rate limit allows. An empty list clears activities.

## Run independent bots together

Use `discordblood.run_fleet` for many bot identities in one process. It keeps a separate TLS connection, session, cache and event queue for each bot. Up to four I/O loops drive the sockets. Up to 16 setup tasks handle gateway discovery and DNS. The second argument sets the number of shared handler workers. Keep one HTTP client scope around the call.

```rust
fn run_bots(tokens: [str]) needs { discordblood.Io, std.sys.Stdio } fails { discordblood.Error } {
    let bots: Vec<discordblood.Bot> = Vec.new_linear()
    defer std.Vec.drain_with(move bots) { move bot => bot.close() }
    for token in tokens {
        bots.push_linear(discordblood.Bot.new(token, discordblood.Options {
            intents: discordblood.INTENT_GUILDS, workers: 1, queue: 16,
        }))
    }
    let all = bots.view_linear()
    discordblood.run_fleet(all, 8) { i, event =>
        if event.name == "READY" { std.sys.Stdio.eprintln("bot $i ready") }
    }?
}
```

The callback gets the zero-based bot index. Events run in order for each bot. Different bots can run concurrently. A full queue pauses reads for that bot. Keep handlers short. Waiting for an event from the same bot inside its handler will block delivery.

Each bot needs one local shard, one event queue and a WSS gateway. For a sharded bot, select one shard with `shard_ids` and set the full shard count. Share an `IdentifyLimiter` across bots using the same token. Use `Bot.run` or `Bot.run_batches` to run multiple shards on a single bot. Each queue reserves capacity up front, so size `queue` for the expected backlog per bot.

Call `all[i].stop()` to stop one bot. A permanent failure also stops only that bot. Inspect `all[i].gateway_error()` for the reason. The fleet returns after every bot stops and its queue drains. It returns an error if any bot failed. Use fresh bots for another run.

## Install in another Blood project

With Blood 0.0.25, add these entries to `deps` in your `package.blood`. The ping bot uses `http.Client.Host` directly. Discordblood needs `.Stdio` for gateway retry messages.

```rust
Dep {
    name: "discordblood"
    source: .Git { url: "https://github.com/0x00-sys/discordblood", branch: "main", path: "discordblood" }
    caps: [.Clock, .Fs, .Net, .Process, .Random, .Scheduler, .Stdio]
}
Dep { name: "http", source: .Blood, caps: [.Clock, .Fs, .Net, .Process, .Random, .Scheduler] }
```

Include these entries in `grants` in your workspace, or in `package.blood` for a standalone package.

```rust
Grant { via: ["http", "schedule"], caps: [.Clock] }
Grant { via: ["http", "tls"], caps: [.Fs] }
Grant { via: ["http", "tls.io"], caps: [.Fs, .Net] }
```

Run `blood pkg lock`, then `blood pkg fetch` and `blood check`. Commit `package.lock` to keep the same revision of `main` on other machines.

## Register commands

Use your application and server IDs to register a slash command in one server. Pass `.None` in place of `.Some(guild)` to register it globally.

```rust
let ping = discordblood.Command { name: "ping", description: "Check latency" }
let saved = bot.register_command(app, .Some(guild), ping)?
```

For a context menu command, set `kind` to `discordblood.COMMAND_USER` or `discordblood.COMMAND_MESSAGE` and omit the description. Use [the command methods](discordblood/commands/register.blood) to list, fetch, edit or delete commands. `overwrite_commands` replaces all command types in the chosen scope.

Use `event.interaction_create()?` to read a command or component interaction. Send one initial response with `bot.respond`. If work will take more than three seconds, call `bot.defer_reply(interaction, true)?` right away for a private reply. Finish it with `bot.edit_original_response`. Use `bot.create_followup` for additional messages. See [responses](discordblood/commands/responses.blood), [components](discordblood/commands/components.blood) and [modals](discordblood/commands/modals.blood).

## Messages and REST

`discordblood.Id.parse("155361364909621248")?` reads a snowflake. `id.created_at_ms()` gives its Unix creation time in milliseconds. The [REST methods](discordblood/rest) take typed IDs for resources such as [channels](discordblood/rest/channels.blood), [members](discordblood/rest/members.blood), [threads](discordblood/rest/threads.blood) and [webhooks](discordblood/rest/webhooks.blood).

`bot.create_message(channel, discordblood.MessageSend { content: "Hello" })?` returns a typed message. Use `bot.edit_message` with `MessageEdit` to change it. Omit a field to leave it alone. Set `embeds: .Some([])` to clear embeds. Both methods suppress mentions by default.

Set `Options.allowed_mentions` to change the default for messages, forum posts, webhooks and interaction responses. It applies to edits and uploads too. For example, `discordblood.AllowedMentions { parse: ["users"] }` allows user mentions. A message's own `allowed_mentions` replaces the default. Pass `discordblood.AllowedMentions {}` to suppress all mentions for that message.

On component updates, pass `true` for the final `clear_mentions` argument to send `allowed_mentions: null` in place of the bot's policy. An explicit `AllowedMentions` on the edit still takes precedence.

Use `reply.decode<T>()?` for a JSON response from `bot.request`. The type must implement `std.Json`. For example, `bot.gateway()?` returns a `Gateway` with the recommended shard count and session limits.

REST requests use `https://discord.com/api` with an optional version such as `/v10`. Start each path with `/`. Use `allow_any_server` only with a fake server and fake tokens.

Keep one `provide { http.Client.Host }` scope around the bots that share a connection pool. Each request still uses its own bot's authorization. Blood 0.0.25 keeps up to eight idle HTTP/1.1 connections per origin by default. For a sustained burst of 32 concurrent requests, try `http.Client.Reactor(http.ClientReactorConfig.default().with_max_idle_per_host(32))` with the host, task and DNS layers. This setting limits idle connections. It does not cap active requests. `http.ClientFetch` opens a new connection for every request.

For a custom request, pass a stable route such as `GET /channels/123/messages/:id`. An empty route skips bot authorization. Keep tokens out of route names. The [request options](discordblood/rest/request.blood) control retries, response size and audit reasons.

When several bots share an IP address or token, create one `discordblood.IdentifyLimiter.new()` and use `limiter.bot(token, options)` for each bot. Close each bot and the limiter. This shares Identify timing per token and unauthenticated REST limits across those bots. Interaction followups separate limits by application and token digest. Message reads, edits and deletes share a separate route.

## Gateway events

The [gateway](discordblood/gateway) handles heartbeats, reconnects and session resume. Set `Options.compress` for zlib payloads. To run a subset of shards, set `shards` to the total count and `shard_ids` to the zero-based IDs for this process.

Each [typed event](discordblood/events/dispatch.blood) checks the name before decoding. For example, `event.message_create()?` returns `None` for every other event. Use `event.decode<T>("EVENT_NAME")?` with your own JSON type. The original name and JSON stay available, even on a decode error.

| Event method | What to expect |
|---|---|
| `event.channel_pins_update()?` | The channel ID and latest pin time. The time can be absent, and DMs have no server ID. |
| `event.thread_create()?` | Check `newly_created` to distinguish creation from joining. Use `thread_member()` to read the bot's membership when present. |
| `resumed()` and `presences_replace()` | Detect the end of replay and read legacy presence lists with optional server IDs. |
| `voice_server_update()`, `voice_channel_effect_send()`, `voice_channel_status_update()` and `voice_channel_start_time_update()` | Read a redacted server token, effects, channel status or the session start time. |
| `guild_emojis_update()`, `guild_stickers_update()` and `guild_soundboard_sounds_update()` | Read the server’s replacement lists, including empty lists. |
| `stage_instance_create()`, `guild_scheduled_event_update()` and `guild_scheduled_event_user_add()` | Read stage changes, scheduled events and subscriber IDs. |
| `thread_list_sync()`, `thread_member_update()` and `thread_members_update()` | Sync active threads, check the bot’s membership and handle additions and removals. |
| `message_reaction_add()` and `message_poll_vote_add()` | Read burst colors, the optional member or the selected poll answer. |
| `guild_create()` and `voice_state_update()` | Read `guild.voice_states` at startup and handle moves and disconnects even with caching off. |

The [models](discordblood/model) include `User`, `Member`, `Role`, `Guild` (server), `Channel` and `Message`. Numeric kinds keep unknown values.

Use `bot.request_members(discordblood.MemberRequest { guild_id: guild, filter: .All, nonce: "list" })?` to request every member. Enable the Guild Members intent first. Use `.Users(ids)` or `.Prefix { query: "sam", limit: 10 }` for smaller requests. Match `event.guild_members_chunk()?` by nonce and collect all chunk indexes. Discord limits full lists to one per server every 30 seconds. The bot queues up to `Options.queue` requests and returns an error when full.

## Cache

Caching is off by default. Set `Options.cache_limit` to a positive record count to share a bounded cache across shards. The oldest entry leaves first. `bot.cached_message(id)` returns a snapshot or `None`. The cache updates before dispatch, so a handler may see a later edit.

Use `event.previous_message()` for the value just before an edit or deletion. For bulk deletions, iterate `event.previous_messages` in event order. Each cache hit has an `id` and a `decode()` method. On member updates and removals, `event.previous_member()` includes the old user details, nickname and roles. These methods return `None` on a cache miss.

For updates and deletions, use `event.previous_stage_instance()`, `event.previous_scheduled_event()` or `event.previous_soundboard_sound()` to read the cached record from just before the change.

The cache includes all [record types](discordblood/cache/types.blood) by default. Set `cache_types: .Some([.Channel, .Thread, .Message])` in `Options` to keep only channels, threads and messages. An empty list keeps nothing. Selecting `.Member` alone keeps each member's user details without a separate user record. Include `.Message` for previous messages on edits and deletes.

Use `event.previous_guild()` for server metadata before `GUILD_DELETE`, including outages, and `event.previous_role()` for the role before an update or deletion. Use `event.previous_channel()` for the channel or thread before an update or deletion, including when a thread is archived.

Use `bot.cached_guild(id)` for server metadata, `bot.cached_channel(id)` for a channel or thread and `bot.cached_role(id)` for a role. Collections inside a server count separately and are omitted from its snapshot. Use complete server data for permission checks.

Use `bot.cached_user(id)` for a user from Ready, a user update or a member record. Use `bot.cached_member(guild, user)` for a server membership. Each takes one slot. Enable the Guild Members intent for membership updates. A cache miss tells you nothing about whether a user belongs to a server.

Use `bot.cached_voice_state(guild, user)` for a user's voice state. Enable the Guild Voice States intent for updates. Each connected user takes one `.VoiceState` slot per server. The lookup returns `None` after a disconnect or eviction. In a voice state handler, `event.previous_voice_state()` returns the cached state before the change, even on disconnect.

An omitted `channel_id` keeps the cached channel. A null `channel_id` disconnects the user unless both session IDs are known and differ.

## Voice

Voice signaling and recovery have been tested with local peers and test backends. Encrypted audio has not been verified on Discord.

Enable the Guild Voice States intent. After `bot.request_voice_join`, call [`bot.complete_voice_join`](discordblood/voice/secure_join.blood) on both voice updates. It returns `None` until the matching state and server are available.

Keep the `issuance` field on credentials from the bot. `VoiceSetup.connect` and DAVE setup use it to reject stale connections even when Discord reuses credentials. A standalone `VoiceGateway.connect` starts with raw credentials and cannot distinguish identical joins.

For a send-only bot, omit the receive queue. Set `self_deaf: true` in the `VoiceJoinRequest` you pass to `bot.request_voice_join`. Use `discordblood.VoiceOpusQueues.new(true)` to create only the send queue. With these queues, `VoiceOpusReceiver.read` returns `.Closed` without reading a UDP packet.

For encrypted Opus, see the [optional voice package](native/README.md). It uses Discord's libdave and libsodium. The core library needs neither. The voice package has been tested on Linux x86-64 with local peers. Live Discord audio remains unverified.

If you provide your own backends, supply DAVE for key exchange and frame encryption and an AEAD backend with XChaCha20-Poly1305 for RTP packets. `VoiceTransportSession` prefers `aead_aes256_gcm_rtpsize` when both the voice server and your backend support it. Otherwise it selects `aead_xchacha20_poly1305_rtpsize` if offered.

Blood 0.0.25 allows native calls in callbacks. Use `bot.join_with_driver`, `next_driven_event` and `resume_with_driver` with the same [DAVE callback](discordblood/voice/driver.blood). If your driver owns the connection, create `connection.driver_timer()` once. Call `timer.tick(mut connection, bot)?` before each gateway read and pass the timer to `resume_driver_stream` on resume. Use `send_with` and `read_with` for media. Both paths require owned backend state (`std.Storable`) so a backend cannot keep a borrowed packet.

Keep `let session = connection.session()` and the connection in an `Option`. On READY, call `session.request_restore(bot, event)?` for each active guild. Retry a full queue with the same event. For a channel move, use `session.request_move(bot, request)?`. Call `session.replace_with_driver` on both voice updates. Set `moves_only` for a restore or move. Keep the session across a null endpoint and take a new session from the replacement connection. For a standalone gateway, use `bot.restore_voice_connection` and `bot.apply_voice_move`.

Capture [`bot.voice_reconnect(guild)`](discordblood/voice/reconnect.blood) when the connection opens. Use that handle for retries so leaving or replacing the join cancels them. Check `recovery()` after a close. For `WaitForRetry`, check again at the monotonic deadline. Resume keeps the UDP transport. A fresh join needs new credentials and backends. Close the connection after leaving.

Use `VoiceReconnect.resume_with_keepalive` to keep UDP active during replay. If `VoiceKeepalive.tick` returns `Rejoin`, call `connection.request_udp_rejoin` with the registered socket. Retry a full queue before closing the connection.

See the [roadmap](ROADMAP.md) for what is still missing.

## Test against fake Discord

The [local scenario](stress/scenario.blood) uses a fake token. It registers a command and checks ordered gateway events, cached permissions, edits, deletion and an interaction reply. The [server](stress/fake/scenario.go) checks authorization, verifies that all six REST requests use one connection and compares both copies of a binary upload across a rate limit.

With the Docker image above and Go installed, run these commands from the repository root.

```sh
(cd stress/fake && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o fake .)
docker run --rm --platform linux/amd64 -v "$PWD:/work" \
  -v discordblood-cache:/root/.cache/blood -e SCENARIO=1 \
  blood-toolchain:0.0.25 sh stress/run.sh
```

For the fault test, replace `-e SCENARIO=1` with `-e SHARDS=2 -e EVENTS=8000 -e WORKERS=4 -e WORK_US=2000`. Expect 16,000 events and 20 successful sends. The fake counts retries separately. The test fails on lost, duplicate or unreadable events, missed sends, early logins, invalid resumes and broken rate limits. It also fails if it cannot write the summary.

Run `bash stress/fleet.sh` with Docker, Go and OpenSSL to exercise 48 independent bots. The script creates a temporary local CA and runs the peer and client together with external networking disabled. Each bot discovers the gateway, handles four numbered events with a one-slot queue, responds to a WebSocket ping and sends heartbeats. The peer drops five connections and checks the session and sequence on resume. It sends a terminal close to the last of the 48 bots.

Use `FLEET=15000 bash stress/fleet.sh` for the larger test. It stops every bot normally after at least five heartbeats per identity in the 12 seconds following recovery. This checks short runs against a local peer. It does not measure live Discord capacity.

## Benchmarks

Compare the `typed` rows. Both bots decode the same seven event types with caching off. On eight shards, discordblood processed 2.37 times as many events per second as discordgo. On one shard, it processed 3.73 times as many. Discordgo had lower median and p99 reply latency in both workloads.

**10,000 servers on 8 shards**

| Bot and mode | Events/s | CPU µs/event | Idle MB | After MB | CPU at 350/s | Reply p50 ms | Reply p99 ms |
|---|---:|---:|---:|---:|---:|---:|---:|
| discordblood `none` | 388,699 | 7.7 | 21 | 28 | 7.0% | 1.672 | 2.814 |
| discordblood `typed` | 269,017 | 11.1 | 21 | 31 | 9.4% | 1.936 | 2.915 |
| discordblood `cache` | 107,108 | 20.2 | 37 | 58 | 10.1% | 1.930 | 3.796 |
| discordgo `raw` | 80,559 | 35.4 | 53 | 61 | 14.5% | 1.521 | 2.818 |
| discordgo `typed` | 113,328 | 25.6 | 50 | 59 | 11.2% | 1.488 | 2.353 |
| discordgo `full` | 103,568 | 28.1 | 425 | 1,000 | 12.0% | 1.563 | 2.408 |

**1,000 servers on 1 shard**

| Bot and mode | Events/s | CPU µs/event | Idle MB | After MB | CPU at 350/s | Reply p50 ms | Reply p99 ms |
|---|---:|---:|---:|---:|---:|---:|---:|
| discordblood `none` | 141,175 | 11.4 | 12 | 17 | 6.5% | 1.941 | 7.730 |
| discordblood `typed` | 135,876 | 15.9 | 12 | 19 | 9.0% | 2.181 | 8.091 |
| discordblood `cache` | 90,197 | 20.0 | 23 | 43 | 10.0% | 2.219 | 8.148 |
| discordgo `raw` | 33,028 | 35.5 | 51 | 53 | 14.6% | 1.814 | 3.757 |
| discordgo `typed` | 36,444 | 23.2 | 51 | 52 | 11.1% | 1.784 | 4.995 |
| discordgo `full` | 43,542 | 25.9 | 86 | 249 | 12.6% | 1.799 | 4.292 |

- In `none`, discordblood reads just the fields the bot uses. The [pinned discordgo fork](https://github.com/0x00-sys/discordgo/blob/b91dc83c07eb/wsapi.go#L1809-L1849) decodes registered events for a raw handler. The `raw` bot then parses message creates and edits again.
- Both cache modes use typed handlers. Blood's `cache` shares a 10,000-record limit across shards. Go's `full` uses the fork's default state and retains no messages.
- Each value is the median of three runs on 28 December 2026 with [discordblood `442d779`](https://github.com/0x00-sys/discordblood/tree/442d779a9930af9e415f98f2152d967f9d27e352), Blood 0.0.25 and [discordgo `b91dc83`](bench/go/go.mod). Docker ran Linux amd64 images on an Apple M4 Pro. The bot and the simulated Discord server used separate sets of three virtual CPUs. These results include x86 emulation.
- The [runner](bench/run.sh) measures CPU use and reply latency at 350 events/s over TLS for eight seconds, then measures throughput and CPU time per event over 400,000 events after a 60,000-event warmup. Memory is the container working set before traffic and after the flood. All 36 trials passed the event count and reply checks.

To repeat a trial, give Docker at least six cores and run the benchmark on its own. Use `1000 1` for the smaller workload. Run each mode three times.

```sh
bash bench/run.sh build
bash bench/run.sh ours typed 10000 8
bash bench/run.sh go typed 10000 8
bash bench/run.sh --help
```

## Contributing

Bug reports and ideas are welcome as [issues](https://github.com/0x00-sys/discordblood/issues/new/choose). We don't take pull requests from outside. [CONTRIBUTING.md](CONTRIBUTING.md) explains why and how it works.

## License

[BSD 3-Clause](LICENSE). The gateway and rate limit rules come from [discordgo](https://github.com/bwmarrin/discordgo) and our fork of it. Not affiliated with Discord or the Blood team.
