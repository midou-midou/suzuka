# 桌面端多任务看板（参考 Better Paseo）与顶部栏入口改造

- **日期**：2027-01-02
- **验证状态**：已打 macOS 正式包（`--self-test` 通过）；macOS GUI 多任务看板与抽屉交互待启动新版包人工复核

## 变更内容

1. **顶部栏改造：新增任务看板入口（与结晶区同行）并移除前进/后退按钮**
   - [apps/desktop/internal/app/sidebar_layer.go](../../../apps/desktop/internal/app/sidebar_layer.go)：
     - 从 `sbChrome` 顶部按钮行移除前进/后退按钮（`cvNavButton`），保留快捷键与菜单栏历史导航；
     - 在与红绿灯、隐藏侧边栏、搜索、新建对话、结晶区同一行挂载 `a.tkBoardTopButton(c, p)`，支持待处理/运行中状态圆点提示；
     - 更新 `sbClusterW`（5 键 / 无结晶区 4 键）、`sbClusterWidth()`、`sbClusterSplit()` 布局计算。
   - [apps/desktop/internal/app/mainpane.go](../../../apps/desktop/internal/app/mainpane.go)：移除 `topBar` 的前进/后退按钮渲染。
   - [apps/desktop/internal/app/sb_cluster_left_test.go](../../../apps/desktop/internal/app/sb_cluster_left_test.go)：更新顶部按钮组注释与断言说明。
2. **多任务看板状态模型与旁聊（Side Chat）规则**
   - [apps/desktop/internal/app/tk_board_state.go](../../../apps/desktop/internal/app/tk_board_state.go)：
     - 注册 `/tasks` 路由与命令面板入口 `action:task-board`；
     - 参考 Better Paseo 实现实时状态 4+1 泳道：`待处理（Needs Input）`、`运行中（Running）`、`待查看（Review）`、`已完成（Done）` 及可开关的 `已归档（Archived）`；
     - 独立会话卡片自动排除旁聊（`ux34Of(t.ID) != nil`）与隐藏系统线程，并按主会话聚合旁聊数量、状态与标题预览；
     - 提供 `tkOpenFullThread(threadID)`：跳转到完整聊天页时，若主会话存在旁聊则自动展开右侧 Dock 的 `Side chat` 标签页。
3. **多任务看板页面、筛选栏与卡片**
   - [apps/desktop/internal/app/tk_board_page.go](../../../apps/desktop/internal/app/tk_board_page.go)：
     - 顶部筛选栏支持按 Suzuka 现有工作区（`ux72`）、项目文件夹（`ux39` / `a.sb.workspaces`，支持多选与搜索）、时间窗口（`24h / 7d / 30d / 全部`）及关键词搜索筛选，并提供折叠空列、显示已归档、刷新与清除筛选按钮；
     - 卡片展示状态图标、标题、相对时间、审批/提问/错误提示条、项目文件夹/分支、模型简称以及「旁聊 · N」徽标与悬停预览；支持右键菜单快捷操作。
4. **右侧可调宽对话抽屉（精简顶栏 + 完整聊天框能力）**
   - [apps/desktop/internal/app/tk_board_drawer.go](../../../apps/desktop/internal/app/tk_board_drawer.go)：
     - 点击卡片在看板右侧展开可拖拽调宽的对话抽屉，显式不显示普通聊天页顶部的「用 VS Code 打开」「变更」等工具栏；
     - 顶栏仅保留会话标题、项目名、旁聊提示芯片（如有）、**「打开完整对话」按钮**和关闭按钮；
     - 主体通过 `cvSplitSwap` 复用完整的 `a.chat()` 与 `a.composer()`，保留全部聊天框与输入框功能，并在 [apps/desktop/internal/app/chatview_split.go](../../../apps/desktop/internal/app/chatview_split.go)、[apps/desktop/internal/app/ux34_side_chat.go](../../../apps/desktop/internal/app/ux34_side_chat.go)、[apps/desktop/internal/app/view.go](../../../apps/desktop/internal/app/view.go) 完成抽屉隔离与全局 `toolRail` 隐藏。
5. **国际化与单元测试**
   - [apps/desktop/internal/i18n/locales/zh.json](../../../apps/desktop/internal/i18n/locales/zh.json)、[apps/desktop/internal/i18n/locales/en.json](../../../apps/desktop/internal/i18n/locales/en.json)：补齐 `taskBoard.*` 中英文文案。
   - [apps/desktop/internal/app/tk_board_test.go](../../../apps/desktop/internal/app/tk_board_test.go)：覆盖 4+1 泳道分类、旁聊排除与计数、项目筛选与时间窗口过滤。

## 保留内容

- 保留原有侧边栏列表/项目/GTD 视图、结晶区 Popover、历史导航快捷键（`⌘[`/`⌘]`、双指滑动、菜单栏）以及完整聊天页的全部顶部工具与 Dock 功能。

## 验证记录

- `cd apps/desktop && go build ./...`：通过。
- 修复 `apps/desktop/internal/app` 下既有测试文件编译错误后，运行 `go test -v ./internal/app -run 'TestTkBoard|TestSbCluster|TestSbMinW|TestCvVidFull|TestHdsThumbSpanTwoTabs|TestCleanupAppCaches'`：7 项测试全部 PASS。
- **正式打包与自检（2027-01-02）**：
  - `almapack -dmg -self-test` 构建通过，生成 `apps/desktop/build/package/app/darwin-arm64/Suzuka.app` 与 `apps/desktop/build/package/release/alma-0.4.3085-mac-arm64.dmg`。
  - `Suzuka.app/Contents/MacOS/Suzuka --self-test` 通过（`ok: true`，`startupMs: 188`，`/api/health` 返回 `200 OK`）。
  - macOS GUI 多任务看板界面、筛选、右侧对话抽屉及旁聊联动待启动新版 `Suzuka.app` 人工复核。
