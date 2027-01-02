# 变更任务目录

| 日期 | 任务 | 状态 | 详情 |
| --- | --- | --- | --- |
| 2027-01-02 | GitHub Actions 自动打包、仅最新提交发版与 Release Changelist（统一 0.1.0 起、suzuka- 产物前缀、清理旧 workflow） | 已通过本地单元测试与 Changelist/YAML 校验，尚未在 GitHub Actions 远端跑发版 E2E | [2027-01-02-github-actions-release/README.md](./2027-01-02-github-actions-release/README.md) |
| 2027-01-02 | 修复 macOS 菜单栏及子菜单在中文环境下中英文混合（引入 MyGo 语言包 + 补齐 Speech 词条） | 已打 macOS 正式包（`--self-test` 通过）；GUI 菜单栏及子菜单待启动新版包人工复核 | [2027-01-02-macos-menubar-zh-localization/README.md](./2027-01-02-macos-menubar-zh-localization/README.md) |
| 2027-01-02 | 重新设计 macOS（特雷森赛马场 DMG）与 Windows（NSIS 主题重塑）安装界面 | 已打 macOS 正式包与 DMG（`--self-test` 与挂载校验通过，待双击 Finder 窗口目视复核）；Windows 已通过 BMP 与 NSIS 脚本单元测试，待 Windows 机器编译 `.exe` 与 GUI/静默更新实测 | [2027-01-02-installer-ui-redesign/README.md](./2027-01-02-installer-ui-redesign/README.md) |
| 2027-01-02 | 修复 macOS Finder 与系统设置中 Suzuka.app 及 Alma Computer Use.app 图标异常 | 已打 macOS 正式包（`codesign --verify --deep --strict` 与资源校验通过）；需替换 `/Applications/Suzuka.app` 后在 Finder/系统设置中人工复核 | [2027-01-02-macos-app-and-helper-icons/README.md](./2027-01-02-macos-app-and-helper-icons/README.md) |
| 2027-01-02 | 桌面端多任务看板（参考 Better Paseo）与顶部栏入口改造 | 已打 macOS 正式包（`--self-test` 通过）；macOS GUI 交互待启动新版包人工复核 | [2027-01-02-multitask-board/README.md](./2027-01-02-multitask-board/README.md) |
| 2027-01-02 | 结晶区图标移至顶部红绿灯与隐藏侧边栏按钮同行 | 已打 macOS 正式包（`--self-test` 通过）；macOS GUI 视觉位置待启动新版包人工复核 | [2027-01-02-crystal-dock-top-bar/README.md](./2027-01-02-crystal-dock-top-bar/README.md) |
| 2027-01-02 | 移动端会话列表页显示桌面端用量/余额悬浮按钮（复用桌面缓存，零额外用量命令） | 已打双端正式包；macOS 后端 `?cached=1` 与 Android 真机悬浮按钮/明细弹窗 E2E 已通过 | [2027-01-02-mobile-pinned-quota/README.md](./2027-01-02-mobile-pinned-quota/README.md) |
| 2027-01-02 | 会话提问可点击选项展示（后端提示词引导 + Android 底部答题卡片 + 双端工具名统一） | 已重打双端正式包（macOS `--self-test` 通过、Android Release APK 已构建）；待宿主机与真机安装新版包复现以抓取 `[UserQuestion]` 诊断日志并完成最终 E2E 复核 | [2027-01-02-clickable-question-options/README.md](./2027-01-02-clickable-question-options/README.md) |
| 2027-01-02 | 全场景 `/` 补齐 ACP Agent 命令与 `.gemini` Skills 扫描（含 iOS 未接入记录） | 已打双端正式包；macOS 后端 `.gemini` skills(44个) 与 provider ACP 路由 E2E 通过，Android 真机 `/` 菜单正常，联调 ACP 命令待宿主机切换新版包后复核 | [2027-01-02-slash-commands-and-gemini-skills/README.md](./2027-01-02-slash-commands-and-gemini-skills/README.md) |
| 2027-01-01 | 移除网页端（Browser Web UI / WASM）前后端代码 | 已打正式包（macOS `.app`/`.dmg`），已通过端到端（E2E）测试 | [2027-01-01-remove-web-ui/README.md](./2027-01-01-remove-web-ui/README.md) |
| 2027-01-01 | Android 移动端对话框文本改为原生选中复制并移除自定义长按悬浮菜单 | 已打正式包（签名 Release APK），已通过真机端到端（E2E）测试 | [2027-01-01-android-native-text-selection/README.md](./2027-01-01-android-native-text-selection/README.md) |
| 2027-01-01 | 无声铃鹿多层液态玻璃图标（Icon Composer Gen 27 + Figma 模板 + 深色背景切换） | 已打双端正式包；Android 真机 E2E 已通过，macOS GUI 切换图标待授辅助功能/录屏权限或人工复核 | [2027-01-01-liquid-glass-app-icon/README.md](./2027-01-01-liquid-glass-app-icon/README.md) |
| 2027-01-01 | 左下角剩余额度弹窗自适应宽度与自定义固定指标 | 已打 macOS 正式包（`--self-test` 通过）；受本机未授辅助功能/录屏权限限制，GUI E2E 待人工复核 | [2027-01-01-quota-panel-width-and-metric-pins/README.md](./2027-01-01-quota-panel-width-and-metric-pins/README.md) |
| 2027-01-01 | macOS 菜单栏重构（对齐 Apple HIG、SF Symbols、Dock 菜单与多语言同步） | 已打 macOS 正式包（`--self-test` 通过）；受本机未授辅助功能/录屏权限限制，菜单栏 GUI E2E 待人工复核 | [2027-01-01-macos-menubar/README.md](./2027-01-01-macos-menubar/README.md) |
