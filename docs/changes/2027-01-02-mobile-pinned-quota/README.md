# 2027-01-02 移动端会话列表页显示桌面端用量/余额悬浮按钮

## 背景与目标

- 桌面端左下角已支持展示并 Pin 住各账号或单指标窗口的用量/余额，移动端（Android）会话列表页原先未展示。
- 需求要求：
  1. 在移动端会话列表页底部，采用与「设置」按钮一致的玻璃悬浮胶囊样式显示当前电脑端 Pin 住的用量/余额；
  2. 当电脑端未 Pin 任何项时，与桌面端保持一致，回退显示各厂商默认最佳账号的额度；
  3. 移动端仅复用桌面端已缓存的用量数据，不额外调用模型或 CLI 的用量命令。

## 主要变更

### 1. Go 后端（`apps/server-go`）
- [quotas.go](../../../apps/server-go/internal/quotas/quotas.go)：
  - 新增 `Service.CachedAccounts()`，仅读取内存 `s.kept` 已缓存的账号数据（仍保留过期重置、同账号去重与 `tells()` 过滤），不调用 `s.start(src, ...)`，不会触发 `agy usage`、Claude 在线查询、Codex 扫描或 Magpie 刷新；
  - `GET /api/quotas` 支持 `?cached=1` / `?cached=true` 只读缓存模式。
- [quotas_test.go](../../../apps/server-go/internal/quotas/quotas_test.go)：新增 `TestServeCachedDoesNotTriggerRead`，验证冷缓存与过期后调用 `?cached=1` 均不触发 `Read`。
- [server.go](../../../apps/server-go/internal/server/server.go) & [project_sort_sync_test.go](../../../apps/server-go/internal/server/project_sort_sync_test.go)：将 `ui.quotaPins` 加入 `projectSortUIChanged`，桌面端修改 Pin 时通过 `/ws/threads` 推送 `settings_changed` 实时同步移动端。

### 2. 桌面端（`apps/desktop`）
- [quota_glance.go](../../../apps/desktop/internal/app/quota_glance.go) & [sidebar_state.go](../../../apps/desktop/internal/app/sidebar_state.go)：
  - 新增 `quotaSyncPins`：在桌面端 Pin/取消 Pin 账号或单指标窗口时，除写本地 `alma-quota-pins` 外，同步写入服务端设置 `ui.quotaPins`；
  - 新增 `quotaApplySettings`（挂载于 `sbApplySettings`）：启动加载设置时自动与 `ui.quotaPins` 同步，若服务端尚无 `ui.quotaPins` 且本地已有 Pin 则自动迁移一次。

### 3. Android 移动端（`apps/android`）
- [AlmaApi.kt](../../../apps/android/app/src/main/java/me/yetone/alma/networking/AlmaApi.kt)：
  - `AppSettings` 新增 `quotaPins: List<String>` 解析 `settings.ui.quotaPins`；
  - 新增 `QuotaWindow`、`QuotaAccount` 模型与 `cachedQuotas()`（仅请求 `GET /api/quotas?cached=1`，404/403 静默兼容旧服务端）。
- [AppModel.kt](../../../apps/android/app/src/main/java/me/yetone/alma/app/AppModel.kt)：
  - 新增 `quotaAccounts` 状态与 `refreshCachedQuotas()`，在 `bootstrap()`、`refreshThreadsNow()` 中自动刷新缓存，并在切电脑 `resetMacState()` 时清空。
- 新增 [QuotaGlance.kt](../../../apps/android/app/src/main/java/me/yetone/alma/threads/QuotaGlance.kt)：
  - 完整对齐桌面端 `quotaOrder` / `quotaLeft` / `quotaFigure` / `quotaChosen` / `quotaPicks`（支持账号 Pin、单窗口 Pin、同账号多窗口短标签如 `Gemini 5h` / `Claude 7d`、≤10% 标红、陈旧数据 `asOf` 降不透明度，未 Pin 时回退桌面端默认各厂商最佳账号）；
  - 新增 `QuotaFloatingButton`（复用 `height(44.dp).floatingChrome(CircleShape)` 与 `LocalToolbarGlass`，超出宽度时支持横向滚动）；
  - 新增 `QuotaDetailSheet`（点击悬浮按钮弹出 `IosSheet` 查看缓存的各账号及窗口明细与进度条，不触发额外用量命令）。
- [ThreadsView.kt](../../../apps/android/app/src/main/java/me/yetone/alma/threads/ThreadsView.kt)：
  - 在手机端会话列表底部悬浮栏（左侧「设置 | 布局」与右侧「新建对话」之间）放置 `QuotaFloatingButton`；
  - 列表可见且在线时每 60 秒轻量拉取一次 `GET /api/quotas?cached=1`。
- [zh-Hans.android.strings](../../../apps/android/app/src/main/assets/l10n/zh-Hans.android.strings)：补充中文文案。
- 新增单元测试 [QuotaGlanceTest.kt](../../../apps/android/app/src/test/java/me/yetone/alma/threads/QuotaGlanceTest.kt)。

## 保留项与范围边界
- 不触碰 `apps/ios/`（按仓库平台优先级约束）。
- 移动端全程只读桌面端缓存（`GET /api/quotas?cached=1`），绝不主动触发任何模型或 CLI 的用量查询命令。

## 验证状态

**当前状态**：已打双端正式包；macOS 后端 `?cached=1` 与 Android 真机悬浮按钮/明细弹窗 E2E 已通过。

### 正式打包与端到端（E2E）验证（2027-01-02）
- **macOS 正式包**：`almapack -rebuild-server -dmg -self-test` 构建并自检通过（`ok: true`，`startupMs: 355`）；独立启动正式包内置 `alma-server`，实测 `GET /api/quotas?cached=1` 返回 `200 OK`（耗时 `0ms`，`{"accounts":[]}`，确认未触发任何外部用量命令）。
- **Android 正式包（真机 `SM_S9210`）**：`./gradlew :app:assembleRelease` 签名打包并通过无线 ADB 安装（`com.midou.suzuka`）；启动后在会话列表页底部实测可见玻璃样式用量悬浮胶囊（展示 `74%` / `66%`），点击弹出「剩余额度」底部 Sheet 明细（展示 Codex 5 小时/7 天进度条与 Antigravity）且无崩溃。

- **Go 后端（`apps/server-go`）**：
  - `go test ./internal/quotas/... -v` 通过（含新增 `TestServeCachedDoesNotTriggerRead`）；
  - `go test ./internal/server -run TestProjectSortUIChanged -v` 通过；
  - `go build ./...` 通过。
- **桌面端（`apps/desktop`）**：
  - `go build ./...` 通过（注：`internal/app` 全包 `go test` 存在与本次无关的既有测试文件编译错误 `hdtFakeFullWin` 等）。
- **Android（`apps/android`）**：
  - `ANDROID_HOME="$HOME/Library/Android/sdk" JAVA_HOME="/opt/homebrew/opt/openjdk@17" ./gradlew :app:testDebugUnitTest --tests "me.yetone.alma.threads.QuotaGlanceTest" :app:assembleDebug` 通过。
