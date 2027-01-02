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

- Prioritize building and handling **macOS (Apple Silicon / `darwin/arm64`)**, **Windows (`windows/amd64`)**, and **Android (`arm64-v8a`)** targets.
- **Explicitly out of scope for now (暂不考虑)**:
  - **Intel Mac (`darwin/amd64`)** — do NOT add or maintain Intel Mac build/release targets unless explicitly instructed by the user.
  - **iOS (`apps/ios/`)** — do NOT build iOS unless explicitly instructed by the user.
- **Unified versioning & artifact naming**:
  - Release versions start from **`0.1.0`** (`v0.1.0`, `v0.1.1`, ...) across macOS, Windows, and Android, published to `midou-midou/suzuka` GitHub Releases.
  - Desktop & mobile release artifacts use the **`suzuka-`** prefix (e.g., `suzuka-<version>-mac-arm64.dmg`, `suzuka-<version>-win-x64.exe`, `suzuka-<version>-android-arm64.apk`).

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
