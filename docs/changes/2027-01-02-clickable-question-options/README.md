# 2027-01-02 会话提问可点击选项展示（桌面端稳定性 + Android 移动端补齐）

## 背景与根因

1. **模型侧未稳定触发交互选择题**：原生系统提示词（`turn-prompt.ts` / `turnprompt/texts.go`）和 ACP 提示词（`ACP_IDENTITY_PROMPT` / `acpIdentityText`）未引导模型优先调用提问工具，且 `AskUserQuestion` 工具描述偏被动，导致模型常以纯文本编号列表代替交互卡片。
2. **Android 移动端输入框上方缺少固定提问卡片**：桌面端通过 `msgAboveComposer` 中的 `msgQuestionCards` 固定在输入框上方展示 `/ws/handoff/user-questions` 推送的待答问题；Android `ChatView` 输入框上方仅挂载了 `ComposerApprovals`，未挂载待答问题卡片，仅依赖消息流内联匹配。
3. **工具名覆盖不全与回前台同步缺口**：Android `questionToolNames` 仅包含 `AskUserQuestion` 与 `ask_user_question`，遗漏 Antigravity 的 `ask_question`、Codex 的 `requestUserInput` 及别名；桌面端 `w6IsAskQuestion` 也遗漏 `ask_question` 与 `requestuserinput`；Android `bootstrap()` 未主动刷新待答问题列表。

## 主要变更

### 1. 后端提示词与工具引导（Node + Go 逐字节同步）
- [askUserQuestion.ts](../../../apps/server/src/tools/askUserQuestion.ts)：强化 `AskUserQuestion` 工具描述，明确交互式会话中需用户选择方案、确认计划或澄清歧义时优先调用该工具渲染可点击选择卡片，避免用纯文本罗列选项。
- [builtin_tools.json](../../../apps/server-go/internal/turntools/builtin_tools.json)、[builtin_tool_tokens.json](../../../apps/server-go/internal/turntools/builtin_tool_tokens.json)：同步更新 `AskUserQuestion` 定义、catalog digest（`1f9604b87645ab6d`）与 token 计费项（`units: 2593`）。
- [turn-prompt.ts](../../../apps/server/src/chat/turn-prompt.ts)、[texts.go](../../../apps/server-go/internal/turnprompt/texts.go)：
  - 增强 `JUDGMENT_PROMPT` / `judgmentText`：非 headless 交互对话需要用户做选择或确认计划时，调用 `AskUserQuestion` 提供简明选项（推荐项放首位并标 `(Recommended)`）。
  - 增强 `ACP_IDENTITY_PROMPT` / `acpIdentityText`：明确告知 ACP Agent 优先使用其交互提问工具（`AskUserQuestion` / `ask_question` / `requestUserInput`）呈现可点击选项。

### 2. Android 移动端固定选择题卡片与答题交互升级
- 新增 [ComposerQuestions.kt](../../../apps/android/app/src/main/java/me/yetone/alma/chat/ComposerQuestions.kt)，并在 [ChatView.kt](../../../apps/android/app/src/main/java/me/yetone/alma/chat/ChatView.kt) 输入框上方挂载 `ComposerQuestions(model.threadId)`。
- 升级 [QuestionCard.kt](../../../apps/android/app/src/main/java/me/yetone/alma/chat/QuestionCard.kt)：
  - 多题分页（`1/N`、上一题 / 下一题 / 提交），选项区限高内部滚动；
  - 选项序号标（`1`/`2`/`3`…）、高亮选中 + 点击提交确认（防手机误触且与桌面端一致）、`(Recommended)` / `（推荐）` 徽章解析、自定义输入行、「稍后」折叠条与「跳过」操作；
  - 对话流内联 `QuestionCard` 在有底部输入框时避免重复渲染可点卡片，待答时展示「等待中…」并在回答后展示 `AnsweredQuestionCard`；
  - 扩展 `questionToolNames` 与大小写不敏感的 `isQuestionToolName`，覆盖 `ask_question`、`requestUserInput`、`ask-user-question`、`ask_followup_question` 等别名。
- [AppModel.kt](../../../apps/android/app/src/main/java/me/yetone/alma/app/AppModel.kt)：新增 `composerQuestions(threadId)` 并在 `bootstrap()` 中异步触发 `refreshPendingQuestions()`。
- [zh-Hans.strings](../../../apps/android/app/src/main/assets/l10n/zh-Hans.strings)：补充 `Next question`、`Previous question`、`Answer` 中文文案。
- 新增单元测试 [ComposerQuestionsTest.kt](../../../apps/android/app/src/test/java/me/yetone/alma/chat/ComposerQuestionsTest.kt)。

### 3. 桌面端历史问答卡片工具名补齐
- [w6_ask.go](../../../apps/desktop/internal/app/w6_ask.go)：`w6IsAskQuestion` 新增 `ask_question`、`requestuserinput`。
- 新增单元测试 [w6_ask_test.go](../../../apps/desktop/internal/app/w6_ask_test.go)。

## 保留项与范围边界
- 不触碰 `apps/ios/`（按仓库平台优先级约束）。
- 不做纯文本编号列表的客户端启发式解析，避免误判普通编号列表。
- 保持 headless/非交互通道（cron、群聊频道）自动跳过交互提问卡片的原有边界。

## 后续排查与加固（2027-01-02 14:00）
- **Android 端同步与工具名加固**：
  - [AlmaApi.kt](../../../apps/android/app/src/main/java/me/yetone/alma/networking/AlmaApi.kt)：`pendingQuestions()` 与 `pendingApprovals()` 在非 2xx 响应时改为返回 `null` 而非 `emptyList()`，避免网络抖动或重连瞬间把已有待答列表清空；
  - [AppModel.kt](../../../apps/android/app/src/main/java/me/yetone/alma/app/AppModel.kt)、[ChatView.kt](../../../apps/android/app/src/main/java/me/yetone/alma/chat/ChatView.kt)：进入会话时主动触发 `app.refreshPendingQuestions()`，并在 `answerQuestion` 打点记录提交来源；
  - [QuestionCard.kt](../../../apps/android/app/src/main/java/me/yetone/alma/chat/QuestionCard.kt)、[w6_ask.go](../../../apps/desktop/internal/app/w6_ask.go)：工具名匹配兼容 `Run ` 前缀（如 Antigravity ACP 产出的 `Run ask_question`），并补齐单测（[ComposerQuestionsTest.kt](../../../apps/android/app/src/test/java/me/yetone/alma/chat/ComposerQuestionsTest.kt)、[w6_ask_test.go](../../../apps/desktop/internal/app/w6_ask_test.go)）。
- **Go 后端 `userquestion` 诊断日志**：
  - [userquestion.go](../../../apps/server-go/internal/userquestion/userquestion.go)、[http.go](../../../apps/server-go/internal/userquestion/http.go)、[handoff.go](../../../apps/server-go/internal/handoff/handoff.go)：在 `Request`、`finalize`、`CancelThread`、本地 HTTP `POST /api/handoff/user-questions` 与移动中继 `HandleRaw POST` 补充 `[UserQuestion]` 日志，用于定位手机端进入待处理会话后卡片闪退并触发 `User Skipped` 的确切调用方与原因。

## 验证状态

**当前状态**：已重打双端正式包（2027-01-02 14:09 完成 macOS `Suzuka.app`/`alma-0.4.3085-mac-arm64.dmg` 与 Android `app-release.apk` 重建，macOS `--self-test` 通过 `ok: true`, `startupMs: 357`），待宿主机与真机安装新版包复现一次抓取 `[UserQuestion]` 日志以彻底定位闪退自动跳过根因并完成最终 E2E 复核。

### 2027-01-02 14:00 开发验证
- `apps/server-go`：`go test ./internal/userquestion/... ./internal/handoff/...` 通过；
- `apps/desktop`：`go test -v internal/app/w6_ask.go internal/app/w6_ask_test.go` 通过；
- `apps/android`：`./gradlew testDebugUnitTest --tests "me.yetone.alma.chat.ComposerQuestionsTest" --tests "me.yetone.alma.chat.ComposerApprovalsTest"` 通过。

### 正式打包与端到端（E2E）验证（2027-01-02）
- **macOS 正式包**：`almapack -rebuild-server -dmg -self-test` 构建并自检通过（`ok: true`，`startupMs: 355`），包含新版 `bin/server.mjs` 与 Go `alma-server`。
- **Android 正式包（真机 `SM_S9210`）**：`./gradlew :app:assembleRelease` 签名打包并通过无线 ADB 安装（`com.midou.suzuka`），启动与进入新对话无崩溃；实际由新版后端触发 `AskUserQuestion` / `ask_question` 并在移动端底部展示 `ComposerQuestions` 卡片的完整联调待宿主机替换新版 `Suzuka.app` 后复核。

- **Node 后端**：
  - `pnpm build:server` 通过；
  - `npx vitest run apps/server/src/chat/turn-prompt.acp.test.ts apps/server/src/core/user-question.test.ts apps/server/src/acp/acp-ask-user-question.test.ts` 通过（3 files / 18 tests）；
  - Node 与 Go 的 `JUDGMENT_PROMPT` / `ACP_IDENTITY_PROMPT` 逐字节一致性校验通过。
- **Go 后端（`apps/server-go`）**：
  - `go test ./internal/turntools/... ./internal/userquestion/... ./internal/acpsession/...` 通过（含 `TestBuiltinTokensMatchCatalog`）；
  - `go test -run 'TestPieces|TestGather|TestACP' ./internal/turnprompt/...` 通过；
  - `go test -run 'TestAskUser' ./internal/turns/...` 通过；
  - `go build ./...` 通过。
  - 注：`internal/turnprompt` 的 `TestGolden` 及 `internal/turns` 的 `TestUICompactionMatchesNode` / `TestPtcMasksSecrets` 存在与本次无关的既有失败（`.alma`→`.suzuka` 既有漂移等）。
- **桌面端（`apps/desktop`）**：
  - `go build ./...` 通过；
  - `go test -v internal/app/w6_ask.go internal/app/w6_ask_test.go` 通过（`internal/app` 全包单测存在与本次无关的既有测试编译错误 `hdtFakeFullWin` 等）。
- **Android（`apps/android`）**：
  - 清理 2 处既有失效旧测试：删除已移除 `TypingDiff` 的 `TypingDiffTest.kt`，移除 `ListShapeTest.kt` 中针对已废弃 `hidden`/`hubIds` 字段的旧用例；
  - `ANDROID_HOME="$HOME/Library/Android/sdk" JAVA_HOME="/opt/homebrew/opt/openjdk@17" ./gradlew testDebugUnitTest --tests "me.yetone.alma.chat.ComposerQuestionsTest" --tests "me.yetone.alma.chat.ComposerApprovalsTest" --tests "me.yetone.alma.threads.ListShapeTest"` 通过；
  - `./gradlew assembleDebug` 编译打包通过。
