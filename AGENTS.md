# AGENTS.md

Read `CLAUDE.md`: it is the rulebook for every agent in this repository,
not only Claude Code. The rule agents break most:

## Every UI is MyGo (`apps/desktop/`); the React/Electron UI is gone

- The desktop app users run is the native app in
  `apps/desktop/` (Go + MyGo, module `suzuka/apps/desktop`). Every desktop UI change goes there.
- The browser Web UI of `alma-server` is the same native app built for
  browsers (`apps/desktop/main_js.go`, GOOS=js GOARCH=wasm): `pnpm
  build:web` builds it into `apps/desktop/build/web`, and every package
  stages it as `resources/web` (`apps/desktop/cmd/almapack/web.go`).
- The React renderer (`src/`, `web/`, `connected.html`) is removed. Don't
  add a web/React UI back: a new UI surface is MyGo. Contracts the backend
  and the clients share live in `packages/shared/`.
- `apps/server/` (formerly `electron/`) is the Node/TS backend (`alma-server`, `@suzuka/server`), and `apps/server-go/` is the Go backend (`suzuka/apps/server-go`). The retired Electron shell (`main.ts`, `preload.ts`, windows, IPC) should not be fixed or extended.

## Credit who reported it

A fix or feature that came from someone's report names them, so the
contributors wall (alma.now/docs/contributors) credits them on the next
regeneration (`node scripts/contributors/cli.mjs`):

- Put `(Discord: name)`, `(X: @handle)` or `(GitHub: alma-releases#N)` at the
  end of the subject, or a body line `Reported by <name> on <platform>.`
  Several reporters: `(Discord: Kano, tangcuyu)`.
- A patch someone sent: `Co-authored-by: Name <their public GitHub noreply address>`.
- Names only, as they appear publicly. Never an email of a reporter.
- A credit left out of an old commit goes in
  `scripts/contributors/contributors-credits.txt` as `<sha> <name> on <platform>`.
