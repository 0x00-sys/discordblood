# Roadmap

One item is about one pull request. Split an item if it gets large. The order can change if one needs another.

## Base

- [ ] Say why a connection failed. Today `Bot.run` retries in silence.
- [x] IDs as their own type, with the creation time
- [ ] Models for users, members, roles, servers, channels and messages
- [ ] Typed events, with unknown events and values kept instead of failing
- [x] Intents by name
- [ ] Handle events in batches, so one shard uses less CPU
- [ ] An option to handle events of one channel in order

## Commands

- [ ] Register slash commands, user commands and message commands
- [ ] Read interactions and their options
- [ ] Reply, defer, edit and follow up
- [ ] Autocomplete
- [ ] Buttons and select menus
- [ ] Modals
- [ ] Components v2

## REST

- [x] Check API addresses and paths before sending tokens. Keep secrets out of errors.
- [ ] Send and edit messages with embeds
- [ ] Message history, deletion and pins
- [ ] Reactions
- [ ] Polls
- [ ] File uploads
- [ ] Channels
- [ ] Threads
- [ ] Thread members
- [ ] Servers
- [ ] Members
- [ ] Bans
- [ ] Roles
- [ ] Invites
- [ ] Manage webhooks
- [ ] Webhook messages
- [ ] Emojis
- [ ] Stickers
- [ ] Soundboard
- [ ] Scheduled events
- [ ] Stages
- [ ] Auto moderation
- [ ] Audit log
- [ ] Application
- [ ] Entitlements
- [ ] Subscriptions

## Gateway

- [ ] Status and activity
- [ ] Request server members
- [ ] Compression
- [ ] Permission calculations
- [ ] Optional cache, off by default, with a size limit

## Voice

- [ ] Join, move and leave
- [ ] Send Opus audio with Discord's end-to-end encryption (DAVE)
- [ ] Receive audio

## Before 0.1.0

- [ ] A run against the real Discord with a test bot
- [ ] Examples for commands, components and moderation
- [ ] New benchmarks with typed events and the cache
