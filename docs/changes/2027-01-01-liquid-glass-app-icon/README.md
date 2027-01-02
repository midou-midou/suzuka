# 2027-01-01 无声铃鹿多层液态玻璃图标（Icon Composer Gen 27 + Figma 模板 + 深色背景切换）

## 变更内容

1. **多层液态玻璃素材与 Icon Composer `.icon` 文档**
   - 保留现有无声铃鹿柔和日系原画风格（`tools/icons/suzuka.png`），按 Apple 27 App Icon Template 规范（1024×1024 主画布、840×840 超级椭圆安全区）拆分为 3 层独立透明图层：
     - `tools/icons/layers/glass-halo.png`：底层磨砂液态玻璃托盘
     - `tools/icons/layers/suzuka-portrait.png`：无声铃鹿主体立绘层
     - `tools/icons/layers/sparkle-accent.png`：前景发间星芒高光层
   - 新建多图层 Icon Composer 文档：
     - `tools/icons/Suzuka.icon`（Default 浅薄荷绿渐变 + Dark 偏纯黑曜石渐变 `#1B1D21` → `#090A0C`，底色 `#0E1012`，启用 `glass`、`specular`、`translucency`、`shadow`）
     - `tools/icons/SuzukaAlt1.icon`（Alt1 暖金渐变）
   - 同步 `.icon` 源包到 `apps/ios/Alma/Resources/AppIcon.icon`（遵循项目规范，未构建 iOS）。

2. **Figma 模板文件与本地项目目录归档**
   - 在 Figma 中参照 Apple `App Icon Template - iOS, iPadOS and watchOS 27` 规范建立可编辑多层模板文件：
     - URL：`https://www.figma.com/design/rnGSrAVnDQLvSvCowcdEsa`（`fileKey: rnGSrAVnDQLvSvCowcdEsa`）
   - 将模板元数据、画板预览图、分层素材与 Gen 27 导出图统一保存在本地项目目录 `tools/icons/figma/` 下（`figma-file.json`、`figma-board-preview.png`、`README.md`、`layers/`、`exports/`）。

3. **升级跨平台图标构建管线 (`tools/icons/build.mjs`)**
   - 接入本机 Icon Composer 官方 CLI `ictool --design-generation 27` 渲染 `default` / `alt1` / `dark` 三套液态玻璃图标：
     - **macOS**：输出 `.icns`、`AppIcon.iconset` 及桌面端内嵌 PNG（`alma.png`、`alma-alt1.png`、`alma-dark.png`、`appicon-dark.png` 等）
     - **Windows**：输出全尺寸 `.ico`（`alma.ico`、`alma-alt1.ico`、`alma-dark.ico`）
     - **Android**：更新 `app_icon_display*.png` 及 `ic_launcher*_foreground.png`（深色图标由单色剪影升级为全彩液态玻璃无声铃鹿，安全区边缘柔和融合背景色）；保留 `ic_launcher_monochrome.png` 和通知栏 `ic_stat_alma.png`
     - **菜单栏托盘图标**：保持原有矢量剪影/彩色托盘图标逻辑不变。

4. **桌面端支持深色背景图标切换 & macOS 原生 `Assets.car` 打包**
   - 桌面端设置页（`apps/desktop/internal/app/settings_general.go`）及多语言（`zh`/`en`/`ja`/`ru`）新增 `dark`（深色）应用图标选项。
   - 扩展 `apps/desktop/internal/theme/assets.go`、`apps/desktop/internal/app/menus_tray.go`、`menus_sys.go`、`app_icon_sync.go`、`app_icon_sync_darwin.go`，支持 `dark` 图标实时切换应用内图标、Dock / 窗口图标及 macOS Bundle / Linux `.desktop` 图标。
   - 在 `apps/desktop/cmd/almapack/stage.go` 接入 `xcrun actool`：macOS 打包时将 `tools/icons/Suzuka.icon` 编译为 `Contents/Resources/Assets.car` 并写入 `CFBundleIconName: "Suzuka"`（同时保留 `.icns` 兜底）。

## 保留项
- 保留无声铃鹿原画人物与柔和画风（`tools/icons/suzuka.png` 未改风格）。
- 保留桌面菜单栏单色/彩色托盘图标与 Android Material You 单色主题图标 / 状态栏图标。
- 未构建 iOS（遵守 `AGENTS.md` 规范）。

## 验证状态
- **当前状态**：已打双端正式包（macOS `.app`/`.dmg` + Android 签名 Release APK）；Android 真机 E2E 已通过，macOS 桌面端因本机未授辅助功能/录屏权限，设置页切换 `dark` 图标 GUI E2E 待人工复核。
- **已通过的验证**：
  - `bun tools/icons/build.mjs`：通过，生成 macOS / Windows / Android 全部三套（Default / Dark / Alt1）液态玻璃图标并人工回读预览图确认无裁切与锯齿瑕疵。
  - `xcrun actool tools/icons/Suzuka.icon --compile ... --platform macosx --minimum-deployment-target 26.0 --app-icon Suzuka`：通过，成功编译出 `Assets.car` 与 `Suzuka.icns`。
  - `cd apps/desktop && go build . ./cmd/almapack`：通过。
  - `cd apps/desktop && go test -v ./internal/theme -run TestAlmaIcon`：通过（含新增 `dark` 切换断言）。
  - Android 图标资源校验：所有 `app_icon_display*.png`（512×512 RGBA）与 `ic_launcher*_foreground.png` / `ic_launcher_monochrome.png`（432×432 RGBA）均已通过 `sharp` 元数据校验与人工视觉回读。
  - Figma 文件 `rnGSrAVnDQLvSvCowcdEsa` 已创建、上传 12 张分层/预览图并通过画板截图核验。
- **正式打包与真机 E2E 验证（2027-01-01）**：
  - **macOS 正式包**：`almapack -rebuild-server -dmg -self-test` 通过，打包时 `xcrun actool` 从 `tools/icons/Suzuka.icon` 编译产出 `Contents/Resources/Assets.car`（3.2 MB）并写入 `CFBundleIconName=Suzuka`（保留 `AppIcon.icns`/`Suzuka.icns`），`codesign --verify` 与 `--self-test` 均通过，正式包冷启动 Metal 渲染正常。
  - **macOS Dock 图标与聚焦搜索修复（2027-01-01 补充）**：
    - 修复 [menus_sys.go](../../../apps/desktop/internal/app/menus_sys.go) 中 `menusSetAppIcon` 在 macOS 打包版默认图标下仍调用 `mygo.App.Dock.SetIcon(menusIconAlma)` 覆盖原生 `Assets.car` 液态玻璃图标的问题：默认图标改为传入 `nil`（清除 `NSApplication.applicationIconImage` 覆盖），让系统按浅色/深色/着色外观自动渲染 `Assets.car`；并在 [main.go](../../../apps/desktop/cmd/almapack/main.go) 中为 macOS 构建目录写入 `.metadata_never_index`。
    - 已重跑 `almapack -dmg -self-test` 通过（`ok: true`，`startupMs: 197`），并清理了 `apps/desktop/build/` 下 4 个历史临时 `.app` 构建副本与 LaunchServices 残留注册（聚焦搜索 `Suzuka` 从 9 个降至 4 个）；替换运行中的 `/Applications/Suzuka.app` 后重启即可在 Dock 生效。
  - **Android 正式包与真机 E2E**：使用 JDK 17 执行 `./gradlew :app:assembleRelease` 通过（73 MB 签名 APK），安装到 Samsung SM-S9210 真机后进入「设置 → 应用图标」实测默认 / 彩色 / 深色三套液态玻璃图标均清晰无裁切（注：深色选项副标题仍显示旧文案「深色底上的白色剪影」，可后续微调）。
- **未运行 / 已知局限**：
  - 因本机未授予 `Alma Computer Use` / `osascript` 辅助功能与录屏权限，尚未自动化点击 macOS 桌面端设置页切换 `dark` 图标并截图，需人工复核。
  - `apps/desktop/internal/app` 存在既有 herdr 移除遗留测试编译错误（与图标改动无关）。
