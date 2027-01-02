# 变更任务目录

| 日期 | 任务 | 状态 | 详情 |
| --- | --- | --- | --- |
| 2027-01-02 | 结晶区图标移至顶部红绿灯与隐藏侧边栏按钮同行 | 已打 macOS 正式包（`--self-test` 通过）；macOS GUI 视觉位置待启动新版包人工复核 | [2027-01-02-crystal-dock-top-bar/README.md](./2027-01-02-crystal-dock-top-bar/README.md) |
| 2027-01-02 | 移动端会话列表页显示桌面端用量/余额悬浮按钮（复用桌面缓存，零额外用量命令） | 已打双端正式包；macOS 后端 `?cached=1` 与 Android 真机悬浮按钮/明细弹窗 E2E 已通过 | [2027-01-02-mobile-pinned-quota/README.md](./2027-01-02-mobile-pinned-quota/README.md) |
| 2027-01-02 | 会话提问可点击选项展示（后端提示词引导 + Android 底部答题卡片 + 双端工具名统一） | 已打双端正式包（macOS `--self-test` 通过、Android 真机安装运行正常）；实际会话触发问答卡片 E2E 待宿主机切换新版包后复核 | [2027-01-02-clickable-question-options/README.md](./2027-01-02-clickable-question-options/README.md) |
| 2027-01-02 | 全场景 `/` 补齐 ACP Agent 命令与 `.gemini` Skills 扫描（含 iOS 未接入记录） | 已打双端正式包；macOS 后端 `.gemini` skills(44个) 与 provider ACP 路由 E2E 通过，Android 真机 `/` 菜单正常，联调 ACP 命令待宿主机切换新版包后复核 | [2027-01-02-slash-commands-and-gemini-skills/README.md](./2027-01-02-slash-commands-and-gemini-skills/README.md) |
| 2027-01-01 | 移除网页端（Browser Web UI / WASM）前后端代码 | 已打正式包（macOS `.app`/`.dmg`），已通过端到端（E2E）测试 | [2027-01-01-remove-web-ui/README.md](./2027-01-01-remove-web-ui/README.md) |
| 2027-01-01 | Android 移动端对话框文本改为原生选中复制并移除自定义长按悬浮菜单 | 已打正式包（签名 Release APK），已通过真机端到端（E2E）测试 | [2027-01-01-android-native-text-selection/README.md](./2027-01-01-android-native-text-selection/README.md) |
| 2027-01-01 | 无声铃鹿多层液态玻璃图标（Icon Composer Gen 27 + Figma 模板 + 深色背景切换） | 已打双端正式包；Android 真机 E2E 已通过，macOS GUI 切换图标待授辅助功能/录屏权限或人工复核 | [2027-01-01-liquid-glass-app-icon/README.md](./2027-01-01-liquid-glass-app-icon/README.md) |
| 2027-01-01 | 左下角剩余额度弹窗自适应宽度与自定义固定指标 | 已打 macOS 正式包（`--self-test` 通过）；受本机未授辅助功能/录屏权限限制，GUI E2E 待人工复核 | [2027-01-01-quota-panel-width-and-metric-pins/README.md](./2027-01-01-quota-panel-width-and-metric-pins/README.md) |
| 2027-01-01 | macOS 菜单栏重构（对齐 Apple HIG、SF Symbols、Dock 菜单与多语言同步） | 已打 macOS 正式包（`--self-test` 通过）；受本机未授辅助功能/录屏权限限制，菜单栏 GUI E2E 待人工复核 | [2027-01-01-macos-menubar/README.md](./2027-01-01-macos-menubar/README.md) |
