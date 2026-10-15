# bottled-instagram

An Instagram direct messages client as an OpenHost app. It logs in to your Instagram account with
[mautrix-meta](https://github.com/mautrix/meta)'s Instagram connector, keeps every conversation in a sqlite database
on your server, and puts a web chat UI on top.

## using it

1. **Log in.** The recommended way is to hand over the session of a browser where you're logged in: open
   instagram.com, open the developer tools' Network tab, reload, right-click the first request and *Copy as cURL*,
   and paste that into the app. (It needs the `sessionid`, `csrftoken` and `ds_user_id` cookies; pasting them
   individually, as a cookie header or as JSON also works.) Don't log out of that browser session afterwards, as that
   signs this server out too. Logging in with your username and password the way the Instagram app does is also
   offered, and may ask for a 2FA code.

   Instagram is quicker than Facebook to challenge or lock accounts it thinks are automated. This app keeps its
   requests to about what the Instagram website makes (see below), but there's some risk all the same.
2. **History.** Each chat brings its last ~10 messages when it first appears here, and up to 100 missed messages are
   caught up after downtime. Only the first page of your inbox is synced when connecting; older chats appear when
   there's new activity in them, or when you open them with *New chat*. Older messages are fetched only when you ask,
   20 at a time, with *Load earlier messages from Instagram* at the top of a chat, as scrolling up in the app would.
   Nothing is fetched in the background.
3. **Start a chat.** *New chat* lists people from your chats here, and can search Instagram for anyone else.
4. **Chat.** Text, photos/videos/files, replies, reactions, edits and unsending work in both directions; read
   receipts and typing indicators show up live. Search covers all stored messages.

If Instagram ends the session, the app says so and offers to log in again; the stored chats are kept and carry on
once you're back in.

## how it works

mautrix-meta is a Matrix bridge built on [mautrix-go's bridgev2](https://pkg.go.dev/maunium.net/go/mautrix/bridgev2),
whose Instagram network connector (`igconnector`) this app uses unmodified as a library.
[bottled-bridge-core](https://github.com/cloud-in-a-bottle/bottled-bridge-core), shared with the Messenger and
WhatsApp apps, replaces the bridge's Matrix side with a local message store, and has the bridge service and the web
UI; see its README. This repo has what's specific to Instagram:

- `internal/instagram/`: the connector and its settings (`connector.go`: the quietest history and inbox settings, and
  on-demand older history) and the UI's branding and help texts (`branding.go`).
- `core/` is a copy of bottled-bridge-core at the commit in `core/COMMIT`, which `go.mod` uses in place of the
  module: the core's repo is private, and the container build can't download it. `just sync-core <ref>` updates it.

Everything bridgev2 and the connector keep for themselves (the Instagram session, ID mappings, history cursors) is in
the separate `bridge` sqlite database. Losing it means logging in again, and messages already stored would be fetched
again and deduplicated. The `main` database and `$OPENHOST_APP_DATA_DIR/attachments` are the message history itself.

## limitations

- No calls. Reels, posts and stories shared in old messages show as links rather than media (fetching them for
  history is off, to keep requests down).
- Login steps that need a full browser (captchas, checkpoints) can't be completed here; use cookies.
- Logging in to a different Instagram account keeps the first account's chats in the list.

## development

The app is Go. Python is used only for the container tests.

```bash
just setup   # go deps, the test harness, pre-commit hooks, and the playwright chromium browser
just seed    # fill ./dev-data with sample chats, to look at the UI without an Instagram account
just run     # run locally on http://localhost:8080 with its data in ./dev-data
just test    # Go tests, then the container tests
just check   # gofmt, go vet, ruff
```

Go builds need `-tags sqlite_fts5` (FTS5 for search); the justfile sets `GOFLAGS` for that.

## license

AGPL-3.0, as it links mautrix-meta (AGPL-3.0).
