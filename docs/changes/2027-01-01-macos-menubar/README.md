# 2027-01-01 macOS 菜单栏重构（对齐 Apple HIG）

## 变更背景

对照 Apple 官方《人机界面指南：菜单栏》（`the-menu-bar`）与《菜单》（`menus`），对 Suzuka macOS 桌面端菜单栏、Dock 菜单、状态栏附加项（Menu Bar Extra）及多语言/快捷键同步进行了系统性重构。

## 主要改动

1. **MyGo 原生 SF Symbols 菜单图标支持**
   - [`apps/desktop/third_party/mygo/internal/platform/platform.go`](../../../apps/desktop/third_party/mygo/internal/platform/platform.go)、[`apps/desktop/third_party/mygo/menu.go`](../../../apps/desktop/third_party/mygo/menu.go)、[`apps/desktop/third_party/mygo/internal/darwin/menu.go`](../../../apps/desktop/third_party/mygo/internal/darwin/menu.go)：为 `MenuItem` 新增 `Symbol` 字段与 `SetSymbol` 方法，macOS 端通过 `NSImage imageWithSystemSymbolName:accessibilityDescription:` 渲染并缓存模板化 SF Symbol 图标，且不覆盖系统标准 Role 项自带图标。
2. **完整 8 栏 Apple HIG 顶层菜单架构**（[`apps/desktop/internal/app/menus_bar.go`](../../../apps/desktop/internal/app/menus_bar.go)）
   - 顶层顺序：`Suzuka`｜`File（文件）`｜`Edit（编辑）`｜`View（显示）`｜`Chat（对话）`｜`Workspace（工作区）`｜`Window（窗口）`｜`Help（帮助）`。
   - **Suzuka（App 菜单）**：补齐 `Settings…`（`⌘,`）、`Check for Updates…`、`Usage & Costs…`（`⌘U`），保留标准 `About`/`Services`/`Hide`/`Quit`。
   - **File（文件）**：新增 `New Chat`、`New Chat Without Project`、`New Local Chat`、`New Window`、`Open Folder or File…`、`Open in Editor`、`Export Conversation`（Markdown / 含思考与工具调用的 Markdown / JSON）及 `Close Window`。
   - **Edit（编辑）**：在标准剪贴板/撤销/语音基础上新增 `Find` 子菜单（对话内查找、搜索对话/命令面板、项目内搜索）。
   - **View（显示）**：新增侧边栏显隐与切换、工作区右侧面板显隐/铺满/Tab 勾选、前进后退、Appearance 子菜单（Radio 勾选当前主题 + 选择配色主题 + 轮换外观）、缩放、重新加载预览、开发者工具与全屏；维持不注册 `Force Reload (⇧⌘R)`，避免与 `Run Last Action` 冲突。
   - **Chat（对话）与 Workspace（工作区）**：将高频对话与项目操作显性化到 App 特定菜单，便于发现、全键盘访问与快捷键查阅。
   - **Window（窗口）**：修复绑定 `RoleWindow`（触发 AppKit `setWindowsMenu:` 自动列出已打开窗口），并将窗口平铺与跨显示器移动收拢至 `Move & Resize` 子菜单。
   - **Help（帮助）**：绑定 `RoleHelp`（触发 AppKit `setHelpMenu:` 注入系统原生菜单搜索框），提供命令面板、快捷键设置、打开日志文件夹、更新日志、反馈与社区入口。
3. **动态状态增量更新、多窗口路由与多语言同步**
   - [`apps/desktop/internal/app/menus_sys.go`](../../../apps/desktop/internal/app/menus_sys.go)、[`apps/desktop/internal/app/menus_app.go`](../../../apps/desktop/internal/app/menus_app.go)、[`apps/desktop/internal/app/gd1_launch.go`](../../../apps/desktop/internal/app/gd1_launch.go)：基于 `appMenuSnap` 快照每帧轻量比对，状态变化时原地 `SetEnabled`/`SetLabel`/`SetChecked`/`SetSymbol`，语言或自定义快捷键变更时同步 `mygo.App.SetLocale` 并重建菜单栏、Dock 菜单与托盘菜单；支持多窗口目标路由（`menusTargetApp`）与 Client-Only 模式菜单补齐。
   - [`apps/desktop/internal/app/ux51_copy_pr.go`](../../../apps/desktop/internal/app/ux51_copy_pr.go)：支持无 `ui.Context` 场景下从菜单栏触发复制 PR 编号。
4. **Dock 菜单、托盘菜单与多语言词条**
   - 新增 macOS Dock 右键菜单（`New Chat`、`New Window`、`Quick Chat`、`Settings…`）。
   - [`apps/desktop/internal/app/menus_tray.go`](../../../apps/desktop/internal/app/menus_tray.go)：在状态栏菜单中补充 `New Chat` 与 SF Symbols。
   - 同步更新 `packages/shared/src/locales/{en,zh,ja,ru}.json` 与 `apps/desktop/internal/i18n/locales/{en,zh,ja,ru}.json` 的 `menuBar.*` 与 `tray.newChat` 词条。

## 保留项

- 保留原有窗口平铺、跨显示器移动、`⌘W` 逐层关闭（[`menusCloseKey`](../../../apps/desktop/internal/app/menus_app.go)）、缩放持久化（[`fa6Zoom`](../../../apps/desktop/internal/app/fa6_zoom.go)）与长按 `⌘Q` 退出逻辑。
- 保留 `Stash or Restore Draft` 不抢占全局 `⌘S`，确保设置窗口保存与快捷键录制不受干扰。
- 不修改 Windows / Linux 菜单栏策略与非 macOS 目标。

## 验证结果

- 状态：**已打 macOS 正式包（`--self-test` 通过）；受本机未授辅助功能/录屏权限限制，菜单栏 GUI E2E 待人工复核**。
- 已执行验证：
  - `cd apps/desktop && go build ./...` — 通过。
  - `cd apps/desktop && go test -v ./internal/i18n/...`（含 `TestLocalesInSync`）— 全部通过。
  - `apps/desktop/internal/app` 菜单相关单测（[`menus_bar_test.go`](../../../apps/desktop/internal/app/menus_bar_test.go)、[`menus_tray_test.go`](../../../apps/desktop/internal/app/menus_tray_test.go)、[`fa6_viewmenu_test.go`](../../../apps/desktop/internal/app/fa6_viewmenu_test.go)）— 全部通过（注：`internal/app` 中存在与本任务无关的既有测试文件编译错误，未改动）。
- 正式打包与未完成验证（2027-01-01）：
  - 已通过 `almapack -rebuild-server -dmg -self-test` 打出 macOS 正式包（`Suzuka.app` / `alma-0.4.3085-mac-arm64.dmg`），`--self-test` 与正式包冷启动渲染通过。
  - 受本机未授予 `Alma Computer Use` / `osascript` 辅助功能与录屏权限限制，系统顶部 8 栏菜单与 Dock 菜单的 GUI 交互 E2E 尚未自动化验证，待授权或人工复核。
