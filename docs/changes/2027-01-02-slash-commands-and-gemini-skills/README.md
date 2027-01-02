# 全场景 `/` 补齐 ACP Agent 命令与 `.gemini` Skills 扫描变更记录

- **日期**：2027-01-02
- **模块范围**：`apps/server-go`、`apps/server`、`apps/desktop`、`apps/android`、`packages/shared`
- **当前任务状态**：**已打双端正式包；macOS 后端 `.gemini` skills(44个) 与 provider ACP 路由 E2E 通过，Android 真机 `/` 菜单正常，联调 ACP 命令待宿主机切换新版包后复核**

---

## 一、问题背景与改造目标

1. **安卓端（新对话与老对话）**：Chat 输入框的 `/` 菜单此前未接入任何 ACP Agent 命令接口，仅拉取 `skills`、`prompts`、`pluginCommands` 并硬编码 `/compact`，导致无法调出 ACP Agent 自带命令（如 Gemini Neon / `agy` 的 `/plan` 等）。
2. **桌面端（新对话与未初始化对话）**：
   - `tkACPProvider(key)` 硬拦截了 `key == ""`（新对话），导致新对话下完全不查询也不展示 ACP Agent 命令；
   - 后端仅提供强绑定 `:threadId` 的 `/api/threads/:threadId/providers/:providerId/acp-commands` 且无 Provider 级缓存/持久化，导致冷启动或未聊过的对话容易等待超时返回空列表，且桌面端会把空结果/失败永久锁死在缓存里。
3. **`.gemini` Skills 缺失**：后端 `GET /api/skills` 原先只扫描 `~/.config/suzuka/skills`、`~/.claude/skills`、`~/.codex/skills`、`~/.agents/skills`、`~/.claude/plugins` 及项目级目录，未扫描 `~/.gemini/` 下的 skills 与插件 skills。

---

## 二、修改清单

### 1. 后端：`.gemini` Skills 扫描（Go + Node 双端一致）

- **Go 后端**：
  - `apps/server-go/internal/skills/scan.go`：新增 `scanGemini(home)`，按优先级（低 → 高）扫描 `~/.gemini/antigravity-cli/builtin/skills`、`~/.gemini/config/plugins/*/skills`、`~/.gemini/config/skills`、`~/.gemini/skills`，来源标记为 `gemini`。
  - `apps/server-go/internal/skills/skills.go`：在 `load()` 中接入 `gemini` 扫描，在项目级扫描中加入 `<workspace>/.gemini/skills`，并在 `disabledFolders()` 中支持 `skillFolders.gemini = false` 开关。
  - `apps/server-go/internal/skills/gemini_test.go`：新增单元测试覆盖 `~/.gemini` 多目录扫描、同名覆盖优先级与无关目录过滤。
- **Node 后端与共享类型**：
  - `apps/server/src/skills/skillsManager.ts`：扩展 `SkillSource` 与 `ExternalSkillFolder` 支持 `gemini`，新增 `scanGeminiSkills()`、项目级 `.gemini/skills`（本地与远程）及合并逻辑。
  - `apps/server/src/server.ts`：`setDisabledFoldersSource` 加入 `'gemini'`。
  - `apps/server/src/skills/skillsManager.folders.test.ts`：补充 `~/.gemini` 扫描与禁用开关测试。
  - `packages/shared/src/types/index.ts`、`packages/shared/src/locales/{en,zh}.json`：同步 `skillFolders.gemini` 类型与文案。

### 2. 后端：Provider 级 ACP 命令缓存、持久化与无 `threadId` 查询接口（Go + Node 双端一致）

- **Go 后端**：
  - `apps/server-go/internal/acpsession/manager.go`：新增 `ManagerDeps.OnAvailableCommands` 回调与 `ProviderAvailableCommands(providerID, command)`，会话收到非空 `available_commands_update` 时实时同步给 Host。
  - `apps/server-go/internal/acphost/commands_cache.go`（新增）：实现按 `providerId` 索引的内存 + 磁盘持久化缓存（`<DataDir>/acp-commands-cache.json`，原子落盘）及单飞（single-flight）轻量探测 `Host.ProviderCommands(...)`（在 `InitSession` 前绑定 `SetSessionUpdateObserver`，探测完即销毁临时进程不泄漏）。
  - `apps/server-go/internal/acphost/acphost.go`、`apps/server-go/internal/acphost/node.go`、`apps/server-go/internal/acphost/g398_probe.go`、`apps/server-go/internal/acphost/g442_discover.go`：
    - `Host.Commands` 在当前 thread session 未就绪或为空时优先复用 Provider 级缓存/活跃会话命令；
    - `ServeNode` 新增 `provider-commands` 操作；
    - `DiscoverSession`（拉取模型阶段）顺带捕获并预热 Provider 命令缓存。
  - `apps/server-go/internal/threadshttp/b97.go`、`apps/server-go/internal/threadshttp/threadshttp.go`、`apps/server-go/internal/server/g397_acpcommands.go`、`apps/server-go/internal/server/g398_acptest.go`、`apps/server-go/internal/server/server.go`、`apps/server-go/internal/server/noderoutes.json`：新增并注册 `GET /api/providers/:providerId/acp-commands?workspacePath=...`。
  - 测试：`apps/server-go/internal/acphost/commands_cache_test.go`、`apps/server-go/internal/threadshttp/g397_acpcommands_test.go`。
- **Node 后端**：
  - `apps/server/src/acp/acp-session-manager.ts`：新增同等语义的 `acp-commands-cache.json` 内存/磁盘缓存、`getCachedProviderCommands`、`probeProviderCommands`。
  - `apps/server/src/server.ts`：新增 `GET /api/providers/:providerId/acp-commands`，并增强 `getACPCommands` 优先命中缓存；已重新打包 `bin/server.mjs`。

### 3. 桌面端（`apps/desktop`）

- `apps/desktop/internal/api/tk.go`：新增 `TkProviderACPCommands(ctx, providerID, workspacePath)`。
- `apps/desktop/internal/app/tk_state.go`、`apps/desktop/internal/app/tk_slash.go`：
  - 移除 `tkACPProvider` 对 `key == ""`（新对话）的拦截，改用 `a.pickModelFor(key)`（同步修复分屏/旁支对话选型）；
  - 新对话（`key == ""`）和旁支草稿走 `/api/providers/:providerId/acp-commands`，已有对话走 `/api/threads/:threadId/providers/:providerId/acp-commands`；
  - 新增 `acpByProvider` 共享回退缓存，并引入 `tkACPRetryCooldown`（3 秒）避免空结果或临时失败永久锁死缓存。
- `apps/desktop/internal/app/composer_slash.go`：`cmpSlashState` 记录 `acpPID`，切换模型时立即刷新 `/` 菜单。
- `apps/desktop/internal/app/n1_skills.go`、`apps/desktop/internal/i18n/locales/{en,zh}.json`：在 Settings → Skills 与 Composer 的 Tools & Skills 分组中加入 `Gemini / Antigravity Skills`（`~/.gemini`）及开关。
- 测试：`apps/desktop/internal/app/tk_slash_test.go`。

### 4. 安卓端（`apps/android`）

- `apps/android/app/src/main/java/me/yetone/alma/chat/ComposerModels.kt`：新增 `AcpCommandInfo`（解析 `name`、`description`、`input.hint`）。
- `apps/android/app/src/main/java/me/yetone/alma/networking/AlmaApi.kt`：新增 `acpCommands(threadId, providerId)` 与 `providerAcpCommands(providerId, workspacePath)`。
- `apps/android/app/src/main/java/me/yetone/alma/chat/ComposerPickers.kt`：`SlashMenu` 新增 **Agent Commands** 分组，支持匹配排序、显示 `/name` 与 `<hint>` 及加载态。
- `apps/android/app/src/main/java/me/yetone/alma/chat/ComposerView.kt`：
  - 在新对话与老对话中针对 ACP 模型（`currentModel?.agent == true`）加载 ACP 命令，新增进程内 `AcpCommandCache` 与失败/空列表冷却重试机制；
  - 选中带 `hint` 的命令填入 `/name ` 等待补充参数，无 `hint` 直接发送（与桌面端一致）；
  - 同步修复切换项目（`model.workspaceId`）后 `skills` 不重新拉取的问题。
- 测试：`apps/android/app/src/test/java/me/yetone/alma/chat/AcpCommandInfoTest.kt`。

---

## 三、明确保留的内容与平台差异记录（含 iOS 未同步项）

- 保留原有 `GET /api/threads/:threadId/providers/:providerId/acp-commands` 路由与返回结构，向下兼容；
- 保留 `gemini`（Gemini CLI）与 `agy-acp` 的无 slash 命令短路行为（原生 `agy` 正常探测并缓存）；
- **iOS 端（`apps/ios/`）未改动**：本次按项目平台优先级与需求未修改 iOS 端，`apps/ios/` 目前**尚未接入** ACP Agent `/` 命令（仅桌面端与安卓端已补齐）；后续若恢复 iOS 维护，需在 `apps/ios/Alma/Networking/AlmaAPI.swift`、`apps/ios/Alma/Chat/ComposerModels.swift`、`ComposerPickers.swift`、`ComposerView.swift` 按安卓端同等方案补齐 `acpCommands` / `providerAcpCommands` 与 `SlashMenu` 的 Agent Commands 分组。

---

## 四、验证状态

### 已完成的开发验证
- [x] `apps/server-go`：`TestScanGeminiSkillLocationsAndPriority`、`internal/acpsession`、`internal/acphost`（含 `TestProviderCommandsCacheAndPersistence`、`TestDiscoverSessionPrimesProviderCommandsCache`）、`internal/threadshttp`（含 `TestProviderACPCommandsRoute`）、`internal/server`（`TestG397`、`TestG23NodeRoutes`）全部通过，`go build ./cmd/alma-server` 通过。
- [x] `apps/server`：`vitest` 运行 `skillsManager.folders.test.ts`（8/8 通过，含 `~/.gemini` 扫描与禁用开关），`pnpm build:server` 打包通过。
- [x] `apps/desktop`：`go build .`、`go test ./internal/api/...` 以及隔离运行 `tk_slash_test.go`（`TestTkSlashNewChatLoadsProviderACPCommandsAndRetriesEmpty`）全部通过。（注：`internal/app` 整包测试仍受既有的旧截图/屏幕测试文件编译错误阻塞，与本次改动无关。）
- [x] `apps/android`（JDK 17 + Android SDK）：`:app:compileDebugKotlin` 及类打包全部通过。（注：`:app:compileDebugUnitTestKotlin` 被既有无关测试 `TypingDiffTest.kt`、`ListShapeTest.kt` 的旧编译错误阻塞，本次新增的 `AcpCommandInfoTest.kt` 本身无编译错误。）

### 正式打包与端到端（E2E）验证（2027-01-02）
- [x] **Android 正式包已重新构建并安装**：使用 JDK 17 + `ANDROID_HOME=$HOME/Library/Android/sdk` 执行 `./gradlew :app:assembleRelease` 通过，已通过无线 ADB 安装至 `SM_S9210`（`com.midou.suzuka`），真机新对话输入 `/` 正常弹出菜单且无崩溃。
- [x] **macOS 正式包已构建并自检通过**：`almapack -rebuild-server -dmg -self-test` 构建通过（`Suzuka.app`、`alma-0.4.3085-mac-arm64.dmg`），`--self-test` 通过（`ok: true`，`startupMs: 355`）。
- [x] **macOS 正式包后端 E2E 接口实测通过**：独立端口启动正式包内置 `alma-server`，实测 `GET /api/skills` 返回 `200 OK`（20ms，共 109 个 skills，其中 `source == "gemini"` 共 **44 个**）；`GET /api/providers/test-nonexistent/acp-commands` 返回 `404 {"error":"Provider not found"}`（确认新路由已注册并命中处理器）。
- [ ] **宿主机切换新版包后的双端联调待复核**：因当前宿主机仍在运行旧版 `/Applications/Suzuka.app`，待替换并重启新版 `Suzuka.app` 后，在桌面端与 Android 端新对话输入 `/` 复核 ACP Agent Commands（如 `/plan`）与 `.gemini` skills 展示。
