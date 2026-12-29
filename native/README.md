# Encrypted voice

This optional package uses Discord's libdave for MLS and Opus frames and libsodium for RTP. It links trusted native code into your bot. The first session silences libdave's process-wide log sink because it prints MLS payloads by default. Keep the bot on a test server. Live Discord interoperability is unverified.

## Install

The tested target is Linux x86-64. From the repository root, build the toolchain and the [voice image](Dockerfile).

```sh
docker build --platform linux/amd64 -t blood-toolchain:0.0.25 docker
docker build --platform linux/amd64 -t discordblood-voice:0.0.25 native
```

Follow the [core installation instructions](../README.md#install-in-another-blood-project). Keep the core and HTTP dependencies and grants. Add this entry to `deps` in your bot's `package.blood`.

```rust
Dep {
    name: "discordvoice"
    source: .Git { url: "https://github.com/0x00-sys/discordblood", branch: "main", path: "native" }
    caps: [.Clock, .Fs, .Net, .Process, .Random, .Scheduler, .Stdio]
    allow_ffi: true
}
```

Run `blood pkg lock`, `blood pkg fetch` and `blood check` inside the voice image. Build and run there too. The runtime needs both shared libraries. Provide `discordvoice.NativeVoice` alongside `http.Client.Host` in `main`.

## Connect

Enable `INTENT_GUILD_VOICE_STATES` and grant Connect and Speak. Call `bot.request_voice_join(request)?` once. On both voice updates, call the following helper until it returns a connection. Pass an absolute monotonic deadline in nanoseconds. Run the media loop outside the event handler so new gateway events can reach it.

```rust
fn connect(bot: discordblood.Bot, request: discordblood.VoiceJoinRequest, deadline: u64)
    -> Option<discordvoice.Voice> needs { discordblood.Io, discordvoice.NativeVoice } fails { discordblood.Error } {
    discordvoice.join(bot, request, deadline, { _ => () })?
}
```

The callback receives speaking updates during setup. Optional arguments after it select media sinks and speaking flags. A successful join requires a working RTP key and an active DAVE sender. The backend prefers AES-256-GCM when available and otherwise uses XChaCha20-Poly1305. It never sends plaintext Opus.

Use one owner for each connection. Keep a pair of `discordblood.VoiceOpusQueues.new(request.self_deaf)` queues across reconnects. Supply encoded Opus, not PCM. Use a separate producer or consumer for blocking queue calls.

- Keep polling `voice.next(bot, deadline)?` even during silence. It handles heartbeats, UDP keepalives, participants and DAVE transitions. A message includes an optional speaking update.
- Use `voice.send(queues)?` for one step. Repeat after `Speaking` or `Sent`. Use the earlier of the next media deadline and your gateway poll deadline for `WaitUntil`. Keep polling the gateway on `NotReady` and `Idle`.
- Unless deafened, call `voice.read(queues)?` on the same loop. Drain delivered audio with `queues.receive()?`. Handle `Dropped` reports and stop reading on `Closed`. A `WouldBlock` means no datagram is ready.
- Capture `bot.voice_reconnect(request.guild_id)` at join. On gateway failure consult `voice.recovery()`. Wait through `WaitForRetry` using the reconnect handle. On `Resume` call `voice.resume(reconnect, replay)?` with a callback taking the raw message and optional speaking update. Keep the same socket, counters and keys. On `Rejoin`, queue `voice.request_rejoin(bot)?` and close the old connection. On `Stop`, close it.
- Keep `let session = voice.session()` and the connection in an `Option` for server changes. On READY, call `session.request_restore(bot, event)?` for each active guild. Retry a full queue with the same event. Use `session.request_move(bot, request)?` for a channel move. On both voice updates call `discordvoice.replace(mut session, bot, mut live, moves_only, deadline, on_speaking)?`. Set `moves_only` during a restore or move. A null endpoint clears the connection. Keep the session until a replacement arrives. On `true`, capture a fresh reconnect handle.
- On leave, request `bot.request_voice_leave(request.guild_id)?`, close the queues to wake callers, stop media, call `voice.close()` and release the queues after all callers stop.

## Test

Run these from the repository root. The standalone package fetches the core from Git. The peer test builds Discord's test sender using the matching MLS headers. Those sources are used only inside the disposable test container.

```sh
docker run --rm --platform linux/amd64 -v "$PWD/native:/work:ro" \
  -v discordblood-cache:/root/.cache/blood discordblood-voice:0.0.25 sh -ec '
    cp -R /work /tmp/voice
    cd /tmp/voice
    blood pkg lock
    blood pkg fetch
    blood check
    blood test
    sh tests/peer.sh
  '
```
