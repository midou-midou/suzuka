# 结晶区图标移至顶部红绿灯与隐藏侧边栏按钮同行

- **日期**：2027-01-02
- **验证状态**：已打 macOS 正式包（`--self-test` 通过）；macOS GUI 视觉位置待启动新版包人工复核

## 变更内容

1. **移除侧边栏底部的结晶区按钮**
   - [apps/desktop/internal/app/sidebar.go](../../../apps/desktop/internal/app/sidebar.go)：从 `sbFooterPad` 中移除 `a.pjCrystalDock(c, p)` 及其分隔间距。
2. **移入顶部按钮栏（`sbChrome`）并适配宽度与对齐**
   - [apps/desktop/internal/app/sidebar_layer.go](../../../apps/desktop/internal/app/sidebar_layer.go)：
     - 在 `sbChrome` 按钮行末尾挂载 `a.pjCrystalDock(c, p)`，与 macOS 红绿灯按钮、隐藏侧边栏按钮、前进/后退、搜索及新建对话按钮处于同一行。
     - 将 `sbClusterW` 更新为包含 6 个按钮的宽度（`6*iconBtn + 5*sbClusterGap`），并新增 `sbClusterWidth()` 根据 `a.featOn(featCrystal)` 动态返回宽度，供 `sbClusterRest`、`sbTopBarStart` 与 `sbClusterSplit` 使用，保证 macOS 侧边栏右对齐、最小宽度计算及 Windows/Linux 分段间距准确。
3. **统一顶部按钮样式与弹窗方向**
   - [apps/desktop/internal/app/pj_crystal.go](../../../apps/desktop/internal/app/pj_crystal.go)：
     - `pjCrystalDock` 触发按钮由底部小图标 `ghostIcon` 改为 `a.sbIconButton`，与顶部栏其余按钮保持一致的尺寸、圆角与悬停/按压反馈，保留未读/更新提示圆点。
     - 结晶区 Popover 由向上弹出改为向下弹出（`AnchorBottomStart` 对齐 `AnchorTopStart`，`Margin(4, 0, 0, 0)`）。

## 保留内容

- 保留 `featCrystal` 功能开关控制、结晶区 Popover 内部交互逻辑、槽位/休眠/正式结晶展示及 `st.hasNews` 提示点。
- 保留侧边栏底部其余控件（更多菜单、设置窗口标识、用量/额度图标、插件更新徽标等）。

## 验证记录

- `cd apps/desktop && go build ./...`：通过。
- `go test ./internal/app -run 'TestSbCluster|TestSbMinW|TestBtn'`：因同包下既有的无关测试文件（`cv_video_test.go`、`hds_*_test.go`、`mem_cache_test.go`）存在编译错误而未能运行包级测试，未做修改。
- **正式打包与自检（2027-01-02）**：
  - `almapack -rebuild-server -dmg -self-test` 构建通过，生成 `apps/desktop/build/package/app/darwin-arm64/Suzuka.app` 与 `alma-0.4.3085-mac-arm64.dmg`。
  - `Suzuka.app/Contents/MacOS/Suzuka --self-test` 通过（`ok: true`，`startupMs: 355`，`/api/health` 返回 `200 OK`）。
  - macOS GUI 顶部栏结晶区图标位置与下拉 Popover 交互待替换并启动新版 `Suzuka.app` 后人工复核。
