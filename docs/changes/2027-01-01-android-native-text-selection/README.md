# Android 移动端对话框文本改为原生选中复制并移除自定义长按悬浮菜单

- **日期**：2027-01-01
- **状态**：已打正式包（签名 Release APK），已通过真机端到端（E2E）测试

## 变更内容

1. **移除对话框消息的自定义长按悬浮菜单及内部功能**
   - `apps/android/app/src/main/java/me/yetone/alma/chat/MessageRow.kt`：
     - `UserRow`、`AssistantRow`、`LongReplyRow` 移除 `.contextMenuAnchor(anchor).longPressMenu { ... }`、`MessageContextMenu`、`ReactionPalette`（表情胶囊行）、`SelectTextSheet`、`DeleteMessageConfirm` 以及 Reply / Quote / Edit / Retry / Branch / Copy / Select Text / Share / Live translation / Remove Duplicate Replies / Delete 等长按菜单项。
     - `AssistantRow` 和 `LongReplyRow` 移除 `LocalMarkdownSelectable provides false` 与 `LocalOnTextPress`，恢复默认的原生文本可选状态。
     - 清理仅由上述消息长按菜单使用的死代码（`MessageContextMenu`、`MessageMenu`、`MessagePreview`、`PreviewHead`、`ReactionPalette`、`quoteMenuItem`、`deleteMenuItems`、`DeleteMessageConfirm`、`LocalOnTextPress`、`notesTextPress`）。
   - `apps/android/app/src/main/java/me/yetone/alma/agents/AgentChatItems.kt`：
     - `AssistantText` 移除 `LocalMarkdownSelectable provides false`、`.contextMenuAnchor(anchor).longPressMenu { menu = true }`、`MessageContextMenu`、`SelectTextSheet` 及所有长按菜单项。
     - `UserBubble` 移除 `.contextMenuAnchor(anchor).longPressMenu { menu = true }`、`MessageContextMenu`、`SelectTextSheet` 及所有长按菜单项。
   - `apps/android/app/src/main/java/me/yetone/alma/app/DevSurfaces.kt`：
     - 移除引用已删除 `MessagePreview` 的 `msgpreview` 调试入口。

2. **启用对话框内文本的 Android 原生选中与复制**
   - `UserRow`（`MessageRow.kt`）：为 `MentionBody`（含语音消息下方转写文本）及超长文本预览 `Text(head, ...)` 包裹 Compose `SelectionContainer`。
   - `UserBubble`（`AgentChatItems.kt`）：为正文 `LinkedText` 包裹 `SelectionContainer`。
   - `MarkdownBlocks.kt`：
     - 恢复 `LocalMarkdownSelectable = true` 后，段落、标题、列表、引用、表格、实时翻译、Alert / Details 块均走原生 `SelectionContainer`。
     - `TopBlock` 中仅对非正在流式增长的块启用选择（`selectable && !live`），避免流式逐字刷新打断选中状态。
     - `TopBlock` 与 `MarkdownDocument` 为 `CodeBlockView` 透传 `selectable`，并在 `CodeBlockView` 内为 `HighlightedCode` 包裹 `SelectionContainer`（保留右上角快捷 Copy 按钮）。
   - `MarkdownExtras.kt`：为 `FootnotesView` 在 `LocalMarkdownSelectable.current` 为 `true` 时包裹 `SelectionContainer`。

3. **受影响测试适配**
   - `SelectAndMenuScrollTest.kt`：移除依赖 `MessageContextMenu` / `MessagePreview` 的 `aLongMessageMenuScrollsToItsLastItem` 用例，保留 `SelectTextSheet` 滚动测试。
   - 移除已过时的 `PreviewHeadTest.kt`。
   - `AgentChatLongPressTest.kt`：更新为断言长按消息文本后不弹出自定义菜单且会话列表保持可滚动。

## 保留内容

- `AgentChatItems.kt` 中的斜杠命令卡片（`SlashCommandCard`）和后台任务事件卡片（`BackgroundEventCard`）的长按菜单保持现状。
- 非对话框消息文本的 `IosContextMenu`（会话列表、文件夹、归档列表、Agent 列表等）保持现状。
- 终端屏幕选字使用的 `SelectTextSheet`（`AgentPaneView.kt`）保持现状。
- 消息左滑回复手势（`SwipeToReply`）保持现状。
- 未改动 iOS（`apps/ios/`）。

## 验证结果

- 使用 JDK 17 + `ANDROID_HOME=$HOME/Library/Android/sdk`：
  - `./gradlew :app:compileDebugKotlin`：通过（0 错误）。
  - `./gradlew :app:assembleDebug`：通过。
  - `./gradlew :app:compileDebugAndroidTestKotlin` / `:app:testDebugUnitTest`：本次改动涉及的所有文件及测试（含 `SelectAndMenuScrollTest.kt`、`AgentChatLongPressTest.kt`）均编译无报错；仓库既有的 3 个无关旧测试文件（`SlashListTest.kt`、`TypingDiffTest.kt`、`ListShapeTest.kt`）存在既有签名不匹配错误，未在本次任务中越界修改。
- 正式打包与真机 E2E 验证（2027-01-01）：
  - 使用 JDK 17 + `ANDROID_HOME=$HOME/Library/Android/sdk` + `~/.config/suzuka-android/suzuka.jks` 执行 `./gradlew :app:assembleRelease` 通过，产出 `apps/android/app/build/outputs/apk/release/app-release.apk`（73 MB，R8 混淆压缩与资源优化通过）。
  - 通过 ADB 安装至 Samsung SM-S9210 真机并打开真实会话：长按**助手消息正文**与**用户消息气泡**均直接触发 Android 原生文本选择手柄与系统「复制 / 全选」工具栏，无自定义长按悬浮菜单或表情胶囊条；点击复制正常生效。
