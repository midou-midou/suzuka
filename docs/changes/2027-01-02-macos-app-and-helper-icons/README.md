# 修复 macOS Finder 与系统设置中 Suzuka.app 及 Alma Computer Use.app 图标异常

## 变更背景

用户反馈在 Finder 与 macOS 系统设置中看到空图标。排查发现存在两处问题：

1. **Suzuka.app 图标与 `Info.plist` 不一致**：`apps/desktop/cmd/almapack/stage.go` 之前手写调用 `xcrun actool` 编译 `tools/icons/Suzuka.icon`（`--app-icon Suzuka`、`--minimum-deployment-target 26.0`），并将 `CFBundleIconName` 设为 `Suzuka`，同时 `mygo` 又从 `resources/icon.png` 生成 `AppIcon.icns` 并写入 `CFBundleIconFile=AppIcon.icns`，导致 `Contents/Resources/` 中同时残留 `AppIcon.icns`、`Suzuka.icns`、`Assets.car` 且 `Info.plist` 名称不一致。
2. **Alma Computer Use.app 缺少图标**：`native/computer-use/Info.plist` 未声明 `CFBundleIconFile`，`build.sh` 与 `almapack` 也未向该助手 bundle 打包图标资源，导致在 macOS 系统设置（如隐私与安全性 -> 辅助功能/录屏）中显示默认空图标。

## 变更内容

- `apps/desktop/cmd/almapack/stage.go`：移除手写 `actool` 调用与 `CFBundleIconName=Suzuka` 覆盖，改为通过 `mygo.json` 的 `macos.icon` 传入 `tools/icons/Suzuka.icon`，由 `mygo` 统一编译产出配套的 `Assets.car` 与 `AppIcon.icns`，并统一写入 `CFBundleIconFile=AppIcon.icns` 与 `CFBundleIconName=AppIcon`。
- `native/computer-use/Info.plist`：补充 `<key>CFBundleIconFile</key><string>AppIcon.icns</string>`。
- `native/computer-use/build.sh`：创建 `Contents/Resources/`，优先拷贝同级 `AppIcon.icns`（兜底拷贝 `assets/app-icons/alma.icns`）至 `Contents/Resources/AppIcon.icns`，并在 `codesign` 之前完成拷贝以纳入签名。
- `apps/desktop/cmd/almapack/x4_machelpers.go`：`x4BuildMacHelper` 在构建助手前将 `assets/app-icons/alma.icns` 复制到临时构建目录的 `AppIcon.icns`。

## 保留项

- 保留 `tools/icons/Suzuka.icon` 液态玻璃多层图标源资产与 `assets/app-icons/alma.icns` 兜底图标。
- 保留 Windows 图标处理逻辑（`w11TightIcon`）及其他 macOS 助手（CalTool/SimTool/HapticTool）构建流程。

## 验证结果

- `go test ./cmd/almapack/...`：通过。
- `go run ./cmd/almapack -dmg`：构建通过，产出 `apps/desktop/build/package/release/alma-0.4.3085-mac-arm64.dmg` 与 `apps/desktop/build/package/app/darwin-arm64/Suzuka.app`。
- 产物校验：
  - `Suzuka.app/Contents/Resources/` 仅包含规范的 `AppIcon.icns` 与 `Assets.car`（已无冗余 `Suzuka.icns`），`Info.plist` 中 `CFBundleIconFile=AppIcon.icns`、`CFBundleIconName=AppIcon`。
  - `Alma Computer Use.app/Contents/Resources/AppIcon.icns`（1.48 MB）存在，且 `Info.plist` 包含 `CFBundleIconFile=AppIcon.icns`。
  - `codesign --verify --deep --strict` 对 `Suzuka.app` 与 `Alma Computer Use.app` 均通过。
- **待人工复核**：需将 `/Applications/Suzuka.app` 替换为新版包并在 Finder / macOS 系统设置中目视确认图标刷新效果（如仍显示旧缓存可刷新 IconServices 缓存）。
