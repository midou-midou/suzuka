# macOS 菜单栏中文环境下中英文混合修复

## 问题原因

1. **MyGo 内置语言包未引入**：`apps/desktop/internal/app/menus_bar.go` 未 blank-import `github.com/egoist/mygo/locales/zh-Hans`、`zh-Hant`、`ja`，导致 MyGo 内置的 `l10n.Catalog` 仅有默认英文词条。因此所有使用标准 `Role*` 的菜单项（顶层 `Edit`/`View`/`Window`/`Help` 以及 `Suzuka` 菜单下的 `About Suzuka`、`Services`、`Hide Suzuka`、`Hide Others`、`Show All`、`Quit Suzuka` 和编辑/显示/窗口子菜单中的系统角色项）在中文模式下全部回退为英文。
2. **自定义菜单项漏翻译**：`menus_bar.go` 中的 `Edit > Speech` 子菜单引用了 `menuBar.edit.speech`，但 4 份 locale JSON 均缺失该键，导致回退为英文 `"Speech"`。

## 修改内容

- [apps/desktop/internal/app/menus_bar.go](../../../apps/desktop/internal/app/menus_bar.go)：新增 blank import：
  - `_ "github.com/egoist/mygo/locales/ja"`
  - `_ "github.com/egoist/mygo/locales/zh-Hans"`
  - `_ "github.com/egoist/mygo/locales/zh-Hant"`
- [apps/desktop/internal/i18n/locales/zh.json](../../../apps/desktop/internal/i18n/locales/zh.json)、[en.json](../../../apps/desktop/internal/i18n/locales/en.json)、[ja.json](../../../apps/desktop/internal/i18n/locales/ja.json)、[ru.json](../../../apps/desktop/internal/i18n/locales/ru.json)：补齐 `menuBar.edit.speech` 词条（中文为 `"语音"`）。
- [apps/desktop/internal/app/menus_bar_test.go](../../../apps/desktop/internal/app/menus_bar_test.go)：补充断言验证中文环境下 `Edit > Speech` 子菜单标签为 `"语音"`。

## 保留项

- 保留 8 栏 Apple HIG 菜单结构、原生 `Role*` 注册（Services、听写、表情符号与符号、打开窗口列表、原生帮助搜索栏）及全部 SF Symbols 与快捷键同步逻辑。

## 验证状态

- 已通过桌面端单元测试（`go test ./internal/app -run "TestMenusBar|TestMenusMyGo" -v`）与全部 `menuBar.*` 词条完整性校验。
- 已完成 macOS 正式包与 DMG 构建（`scripts/package.sh -dmg`），产物：`apps/desktop/build/package/app/darwin-arm64/Suzuka.app`、`apps/desktop/build/package/release/alma-0.4.3085-mac-arm64.dmg`、`apps/desktop/build/package/release/alma-0.4.3085-mac-arm64.zip`。
- 已通过 `Suzuka.app/Contents/MacOS/Suzuka --self-test`（`ok: true`，`startupMs: 182`）与 `codesign --verify`。
- macOS GUI 顶部菜单栏及子菜单中文化效果待启动新版正式包人工目视复核。
