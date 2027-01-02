# 重新设计 macOS（特雷森赛马场 DMG）与 Windows（NSIS 主题重塑）安装界面

## 变更背景

1. **macOS DMG**：旧版背景图是纯白底加虚线箭头，且仍残留旧品牌文案（`Drag Alma to Applications` / `将 Alma 拖到 Applications`），缺少 Suzuka 的视觉辨识度。
2. **Windows NSIS 安装包**：旧版使用默认 NSIS MUI2 灰白界面，无欢迎页、无品牌主视觉与页头横幅、默认仅英文界面，且 `fa6_win.go` 的 Explorer 右键菜单仍残留 `"Open with Alma"`。

## 变更内容

### 1. macOS 特雷森赛马场 DMG 安装界面
- **新增特雷森赛马场底图与双层合成管线**：
  - `apps/desktop/cmd/almapack/dmg/track-base@2x.png`：日系清透画风特雷森学园看台与青翠草地赛道原画底图（无文字/人物）。
  - `apps/desktop/cmd/almapack/dmg/background.swift`：读取 `track-base@2x.png`（保留纯 CoreGraphics 兜底绘制），按精确坐标叠加顶部液态磨砂双语标题胶囊（「将 Suzuka 拖向终点线即可安装 / Drag Suzuka to Applications (Finish Line) to install」）、左侧 `GATE 1 · START` 起跑位与起跑线、中间翡翠/流金疾风冲刺轨迹与星芒箭头、右侧特雷森 `GOAL` 终点柱与绿白格纹终点线（严格限定在上下白色护栏之间）及标签可读性底托，输出 `background.png`（`760×440`）与 `background@2x.png`（`1520×880`）。
- **更新 `.DS_Store` 窗口与图标坐标**：
  - `apps/desktop/cmd/almapack/dmg_dsstore.go`：将 DMG Finder 窗口升级为 `760×440`，`Suzuka.app` 置于左侧起跑位 `(190, 272)`，`Applications` 别名置于右侧终点线 `(570, 272)`，图标保持 `128pt`，图标文字字号调为 `14pt`。
- **新增尺寸一致性测试**：
  - `apps/desktop/cmd/almapack/dmg_test.go`：新增 `TestDMGBackgroundDimensions`，校验嵌入的 `1x` / `2x` 背景图尺寸与 `dmg_dsstore.go` 常量一致。

### 2. Windows NSIS 一期主题重塑（兼容静默自动更新）
- **新增特雷森赛马场 Windows 安装器 BMP 资产**：
  - `apps/desktop/cmd/almapack/win/sidebar-base.png`：竖构图特雷森草地弯道与看台原画底图。
  - `apps/desktop/cmd/almapack/win/generate.swift`：合成严格合规的 24-bit 无压缩 Windows BMP：`welcome.bmp`（`328×628`，2x `164×314`，含 Suzuka 液态玻璃图标、翡翠金边铭牌与底部终点格纹）与 `header.bmp`（`300×114`，2x `150×57`，左侧渐隐融入标题栏、右侧特雷森赛道与图标）。
- **扩展 `mygo` NSIS 主题配置能力（向后兼容）**：
  - `apps/desktop/third_party/mygo/cmd/mygo/winsign.go`：为 `Windows` 配置新增可选字段 `installerWelcomePage`、`installerWelcomeBitmap`、`installerUnWelcomeBitmap`、`installerHeaderBitmap`、`installerUnHeaderBitmap`、`installerHeaderRight`、`installerBackgroundColor`、`installerHeaderInclude`、`installerLanguages`。
  - `apps/desktop/third_party/mygo/cmd/mygo/nsis.go`：新增 `nsisThemeDefines`，在 `MUI2.nsh` 之前输出 `MUI_HEADERIMAGE*`、`MUI_WELCOMEFINISHPAGE_BITMAP*`（配合 `AspectFitHeight` 适配高 DPI）、`MUI_BGCOLOR` 及自定义 header include；支持插入 `MUI_PAGE_WELCOME` 与多语言包（`English` + `SimpChinese`）；未配置新字段时生成脚本保持原样不变。
  - `apps/desktop/third_party/mygo/cmd/mygo/nsis_theme_test.go`：新增主题脚本生成与宏顺序单元测试。
- **在 `almapack` 中接入 Windows 主题并清理旧品牌文案**：
  - `apps/desktop/cmd/almapack/win_theme.go`：内嵌 `win/welcome.bmp` 与 `win/header.bmp`，打包时释放并注入 `almapack-header.nsh` 及中/英文特雷森赛道主题文案（`LangString`）。
  - `apps/desktop/cmd/almapack/fa6_win.go`、`fa6_win_test.go`：在 `fa6Include` 中调用 `stageWinTheme`，在 `fa6NSIS` 中拼接 `winLangNSIS`，并将 Explorer 右键菜单文案从 `"Open with Alma"` 修正为 `"Open with Suzuka"`；新增 BMP 24-bit 文件头与精确尺寸断言。

## 保留项

- 保留 macOS `Applications` 原生系统文件夹图标（Finder Alias + 自定义资源叉图标）以确保系统辨识度最高。
- 完整保留 Windows NSIS `/S /D=<target>` 静默自动更新、`CloseApp` 进程与文件锁检测、失败 3 次重试、`Uninstall.exe` 签名及 Electron takeover 逻辑。
- 未改动 iOS（遵守 `AGENTS.md` 规范）。

## 验证结果

- **单元测试（全部通过）**：
  - `cd apps/desktop && go test ./cmd/almapack`：通过（含 `TestDMGBackgroundDimensions`、`TestMakeDMGLayout`、`TestFa6NSISHooks`、`TestFa6Include`）。
  - `cd apps/desktop/third_party/mygo && go test ./cmd/mygo`：通过（含 `TestInstallerScriptSilentUpdateHardening`、`TestCloseAppPS1Hardening`、`TestInstallerScriptThemeConfig`）。
- **macOS 正式包与 DMG 实测（通过）**：
  - `cd apps/desktop && go run ./cmd/almapack -node /Users/midou/.volta/tools/image/node/22.22.3/bin/node -dmg -self-test`：构建成功，产出 `apps/desktop/build/package/release/alma-0.4.3085-mac-arm64.dmg`（175.5 MB），`codesign --verify --deep --strict` 与 `--self-test`（`ok: true`，`startupMs: 192`）均通过。
  - 真实挂载 DMG 校验：卷内含 `Suzuka.app`、`Applications`（Foundation bookmark 解析到 `/Applications`）、`.VolumeIcon.icns`（93078 字节）、`.DS_Store`（16388 字节）及 `.background/background.tiff`（双分辨率 `760×440 @ 72dpi` + `1520×880 @ 144dpi`）。
  - 视觉预览图（叠加真实 `Suzuka.app` 与系统 `Applications` 图标预览）已人工回读核验无穿帮与遮挡。
- **未运行 / 待补充真机验收项**：
  - **macOS Finder 桌面目视复核**：双击打开 `alma-0.4.3085-mac-arm64.dmg` 在本机 Finder（浅色/深色外观）中目视确认图标标签文字落位与拖动安装体验。
  - **Windows 真机打包与 GUI E2E**：本机为 macOS 且未安装 `makensis`，已完成 BMP 24-bit 规范校验与 NSIS 脚本生成单元测试，尚未在 Windows 机器上编译 `.exe` 并运行真实安装向导 GUI（100%/150%/200% DPI）及 `/S` 静默更新 E2E 测试。
