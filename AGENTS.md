# AGENTS.md

Project guidelines for every agent working in this repository:

## Every UI is MyGo (`apps/desktop/`); the React/Electron UI is gone

- The desktop app users run is the native app in
  `apps/desktop/` (Go + MyGo, module `suzuka/apps/desktop`). Every desktop UI change goes there.
- The React renderer (`src/`, `web/`, `connected.html`) and browser WASM Web UI are removed. Don't
  add a web/React UI back: a new UI surface is MyGo. Contracts the backend
  and the clients share live in `packages/shared/`.
- `apps/server/` (formerly `electron/`) is the Node/TS backend (`alma-server`, `@suzuka/server`), and `apps/server-go/` is the Go backend (`suzuka/apps/server-go`). The retired Electron shell (`main.ts`, `preload.ts`, windows, IPC) should not be fixed or extended.

## Platform build priority

- Prioritize building and handling **macOS**, **Windows**, and **Android** targets.
- **Do NOT build iOS** (`apps/ios/`) unless explicitly instructed by the user.

## Change tracking & verification status (`docs/changes/`)

- Every code modification task MUST be recorded under `docs/changes/` (create a dated task folder such as `docs/changes/YYYY-MM-DD-<task-name>/README.md` documenting what changed, what was preserved, and verification results) and registered in the task-status index table at `docs/changes/README.md`.
- **Documentation-only changes do NOT count as tracked tasks**: edits that only modify documentation (such as `README.md`, `AGENTS.md`, or other docs/assets without code changes) MUST NOT be recorded under `docs/changes/` or added to `docs/changes/README.md`.
- **Never claim end-to-end (E2E) verification without actually running it**: if a task has not been verified through real end-to-end testing (e.g., only dev build/unit tests were run, or a release package has not been built and tested), you MUST NOT mark it as having passed E2E testing. Always record the exact actual status (such as `已跑过开发验证，尚未打正式包`).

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
