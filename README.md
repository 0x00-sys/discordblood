# discordblood

A Discord library for [Blood](https://blood-lang.org). Small, fast and built for concurrency.

> [!WARNING]
> Early and experimental. It has not run against the real Discord yet, so use a test bot.
>
> Encryption comes from Blood's own TLS library, not from us. It works, but it is new and no independent company has audited it.

## Example

```rust
bot.run { event =>
    if event.name == "MESSAGE_CREATE" { answer(bot, event.json) }
}?
```

The whole bot is in [examples/ping](examples/ping/main.blood).

Use `bot.run_batches` to handle up to 32 events per call. Each worker waits for one event and takes any others already available. A batch can include events from different shards. Use one worker if you need queue order.

```rust
bot.run_batches { events =>
    for event in events {
        if event.name == "MESSAGE_CREATE" { answer(bot, event.json) }
    }
}?
```

Combine [gateway intents](discordblood/gateway/intents.blood) with `|` in `Options.intents`. The ping bot uses `discordblood.INTENT_GUILD_MESSAGES | discordblood.INTENT_MESSAGE_CONTENT`. Enable Message Content in the Discord Developer Portal first.

To use the library, add it to the `deps` in your `package.blood`. The example's [package.blood](examples/ping/package.blood) and [workspace.blood](workspace.blood) show the permissions it needs.

```rust
Dep {
    name: "discordblood"
    source: .Git { url: "https://github.com/0x00-sys/discordblood", branch: "main", path: "discordblood" }
    caps: [.Clock, .Fs, .Net, .Process, .Random, .Scheduler]
}
```

## What works

- IDs: `discordblood.Id.parse("155361364909621248")?` reads a snowflake. `id.created_at_ms()` gives its Unix creation time in milliseconds.
- Gateway: login, heartbeats, resume, reconnect, sharding
- Events: a bounded queue and a fixed number of workers
- REST: sending messages, interaction replies, any other request by path, rate limits

Events are raw JSON for now. There is no cache, no voice and no typed API yet. See the [roadmap](ROADMAP.md).

## Benchmarks

We ran the same small bot with discordblood and with our Go library, a [discordgo fork](https://github.com/0x00-sys/discordgo). Both got the same simulated traffic over TLS, on the same 3 CPU cores.

10,000 servers, 8 shards:

| | Events per second | CPU per event | Memory, idle | Memory, after the test | Reply time |
|---|---:|---:|---:|---:|---:|
| discordblood | 454,000 | 6.5 µs | 12 MB | 26 MB | 0.59 ms |
| discordgo fork, cache off | 142,000 | 20.8 µs | 25 MB | 41 MB | 0.40 ms |
| discordgo fork, default cache | 120,000 | 24.5 µs | 393 MB | 987 MB | 0.41 ms |

1,000 servers, 1 shard:

| | Events per second | CPU per event | Memory, idle |
|---|---:|---:|---:|
| discordblood | 89,000 | 15.5 µs | 13 MB |
| discordgo fork, cache off | 57,000 | 20.9 µs | 21 MB |
| discordgo fork, default cache | 52,000 | 24.9 µs | 47 MB |

In plain words:

- With 8 shards, discordblood handled about 3 times as many events and used about a third of the CPU for each.
- With 1 shard the lead was smaller, about 1.6 times.
- Without a cache, it used about half the memory when idle.
- The Go library answered commands slightly faster.
- Neither lost an event.

Keep in mind:

- This was a bare version of discordblood with only the basics. It has no cache and doesn't decode events into types. The Go library does both, so "cache off" is the fairer comparison.
- These numbers will change as features are added.
- A real bot in 90,000 servers gets a few hundred events per second. Both libraries handle that with a few percent of one core.
- Each number is the median of 3 runs on one Windows PC with Docker, on 28 December 2026. Run it yourself with [bench/run.sh](bench/run.sh).

## Contributing

Bug reports and ideas are welcome as [issues](https://github.com/0x00-sys/discordblood/issues/new/choose). We don't take pull requests from outside. [CONTRIBUTING.md](CONTRIBUTING.md) explains why and how it works.

## License

[BSD 3-Clause](LICENSE). The gateway and rate limit rules come from [discordgo](https://github.com/bwmarrin/discordgo) and our fork of it. Not affiliated with Discord or the Blood team.
