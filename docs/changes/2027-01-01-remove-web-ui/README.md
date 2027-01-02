# 移除网页端（Browser Web UI / WASM）变更记录

- **日期**：2027-01-01
- **模块范围**：`apps/desktop`、`apps/server`、`apps/server-go`、`tools/`、根目录构建与文档
- **当前任务状态**：**已打正式包（macOS `.app`/`.dmg`），已通过端到端（E2E）测试**

---

## 一、移除功能说明

彻底移除 Suzuka 的浏览器网页端（将桌面端 Go + MyGo 代码通过 `GOOS=js GOARCH=wasm` 编译为 WebAssembly 并由后端静态托管的 Browser Web UI），包括前端 WASM 入口与适配层、后端静态托管与路由判断、打包器与构建脚本以及 PWA 资源。

---

## 二、移除与修改清单

### 1. 前端（`apps/desktop`）

**已删除文件 / 目录：**
- `apps/desktop/main_js.go`（浏览器 WASM 入口）
- `apps/desktop/internal/app/web.go`、`apps/desktop/internal/app/web_js.go`
- `apps/desktop/internal/app/web_files.go`、`apps/desktop/internal/app/web_files_test.go`
- `apps/desktop/internal/herdr/rtc_peer_js.go`、`ws_dial_js.go`、`z4_rtcsend_js.go`
- `apps/desktop/internal/nupdate/ad1_access_js.go`、`detach_js.go`
- `apps/desktop/internal/sidecar/fa6_noterm_js.go`、`z1_runasnode_js.go`
- `apps/desktop/internal/sidecar/wb1_webprune.go`、`wb1_webprune_test.go`
- `apps/desktop/resources/web/`（`manifest.webmanifest`、`apple-touch-icon.png`、`icon-192.png`、`icon-512.png`、`icon-maskable-512.png`）

**已修改文件：**
- `apps/desktop/main.go`：移除 `//go:build !js` 与 `sidecar.Wb1PruneWeb(exe)` 调用。
- 14 个文件移除多余的 `js` / `!js` 构建标签（`launch_trace_*.go`、`perf_rusage_unix_test.go`、`nupdate/*_unix.go`、`sidecar/*_unix.go`、`herdr/*.go`）。
- 24 个 `apps/desktop/internal/app/*.go` 文件移除 `webBuild`、`webFileUI`、`webDownload*`、`webPrefRead`、`webPrefWrite` 分支（`app.go`、`artifacts_files.go`、`artifacts_files_explorer.go`、`artifacts_files_preview.go`、`artifacts_state.go`、`composer_attach.go`、`gwmine_controls.go`、`hdc_filecards.go`、`hdc_linkmenu.go`、`hdc_widget.go`、`lg_page.go`、`local_store.go`、`menus_sys.go`、`messages_media.go`、`messages_row.go`、`msg_huge.go`、`mx_links.go`、`out_panel.go`、`out_view.go`、`rc_browse.go`、`rc_files.go`、`rc_host.go`、`settings.go`、`settings_daemon.go`、`src_resources.go`、`ts_fileref_menu.go`、`w3_settings.go`、`w5_resources.go`）。

### 2. 后端（`apps/server` & `apps/server-go`）

**Node 后端（`apps/server`）：**
- 删除 `apps/server/src/browser/web-wasm.ts`、`apps/server/src/browser/web-wasm.test.ts`。
- 修改 `apps/server/src/server.ts`：移除 `webWasmHandler` 导入、`.wasm` 路由及 `ALMA_WEB_DIR` 静态托管。
- 修改 `apps/server/src/headless/server-entry.ts`：移除 `resources/web/index.html` 探测、`ALMA_WEB_DIR` 设置及 `Web UI` 启动日志。
- 重新构建 `bin/server.mjs`。

**Go 后端（`apps/server-go`）：**
- 修改 `apps/server-go/internal/server/noderoutes.go`：移除 `nodeServesWeb()` 判断及实现，清理未使用的 `os`、`path/filepath` 导入。
- 修改 `apps/server-go/internal/server/g22_terminal.go`、`g293_winbash.go`：移除 `ALMA_WEB_DIR` 自动推导。
- 更新对应测试：`g22_terminal_test.go`、`g463_cannotpage_test.go`、`g223_idleremote_test.go`、`g439_wintermspec_windows_test.go`、`g464_rowmethod_test.go`。

### 3. 打包器、脚本与文档

- 删除 `apps/desktop/cmd/almapack/web.go`、`apps/desktop/scripts/reference.sh`、`apps/desktop/scripts/reference.mjs`。
- 修改 `apps/desktop/cmd/almapack/main.go`（移除 `-web-only`）、`stage.go`（移除 `buildWeb` 调用）、`zip_method_test.go`（替换示例路径）。
- 修改 `package.json`、`Makefile`（移除 `build:web` / `build-web`）。
- 修改 `tools/icons/build.mjs`（移除 `resources/web/` PWA 图标输出）。
- 修改 `tools/scripts/build-server-package.ts`（移除 `build/web` 拷贝与 `.wasm` smoke test，保留 `/api/health` 检查）。
- 更新 `AGENTS.md`、`.github/CONTRIBUTING.md`。

---

## 三、明确保留的内容

- 桌面端、Android 端、TUI 端及其依赖的所有 `/api/*` 与 `/ws` 后端接口；
- `apps/server/src/browser/` 下的内置浏览器（IAB）、浏览器自动化与 Chrome 扩展能力；
- 桌面端远程主机（`rcRemote()`）相关逻辑；
- `apps/desktop/third_party/mygo` 第三方源码未改动。

---

## 四、验证状态与后续待办

### 已完成的开发验证
- [x] `pnpm build:server` 编译通过，已生成新版 `bin/server.mjs`
- [x] `apps/desktop` 执行 `go build ./...` 全部编译通过
- [x] `apps/desktop` 单元测试通过：`cmd/almapack`、`internal/sidecar`、`internal/nupdate`
- [x] `apps/server-go` 本次改动相关测试全部通过：`TestG22NodeProcessEnv`、`TestG463CannotPage`、`TestG223IdleRemoteBlock`、`TestG464RowMethod`
- [x] 全局 `grep` 复核无 `ALMA_WEB_DIR`、`build:web`、`buildWeb`、`webWasmHandler`、`webBuild`、`webFileUI`、`main_js.go` 残留

### 正式打包与端到端（E2E）验证（2027-01-01）
- [x] 已通过 `almapack -rebuild-server -dmg -self-test` 构建 macOS 正式包：`apps/desktop/build/package/app/darwin-arm64/Suzuka.app`、`alma-0.4.3085-mac-arm64.dmg`、`alma-0.4.3085-mac-arm64.zip`、`latest-mac.yml`。
- [x] 正式包 `Suzuka.app/Contents/MacOS/Suzuka --self-test` 通过（`ok: true`，`startupMs: 197`，`/api/health` 返回 `200 OK`）。
- [x] 独立隔离环境启动正式包内置 `alma-server`，实测：`GET /api/health` → `200 OK`，`GET /` → `404 Not Found`，`GET /alma.wasm` → `404 Not Found`，`GET /manifest.webmanifest` → `404 Not Found`；确认正式包内无 `resources/web/`、`manifest.webmanifest` 与 `alma.wasm`。
