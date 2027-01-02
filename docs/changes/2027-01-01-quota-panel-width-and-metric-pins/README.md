# 左下角剩余额度弹窗自适应宽度与自定义固定指标

- **日期**：2027-01-01
- **状态**：已打 macOS 正式包（`--self-test` 通过）；受本机未授辅助功能/录屏权限限制，GUI E2E 待人工复核

## 变更背景

1. 原先左下角「剩余额度」弹窗写死了总宽度 `quotaPanelW = 332` 和指标名称列宽 `quotaNameW = 96`，导致较长的指标名称（如 `Gemini Models · 每周`、`Claude and GPT models · 5 小时`）被截断为 `Gemini Models ·...` / `Claude and GPT...`，无法区分同一模型组下的不同周期指标。
2. 原先仅支持按「账号」级别固定到底部工具栏，无法选择某个账号下具体的某一项或多项指标（例如单独固定 `Claude and GPT · 7 天`，或同时固定同一账号下的多个周期/模型组指标）。

## 变更内容

- **[quota_glance.go](../../../apps/desktop/internal/app/quota_glance.go)**
  - **动态测量弹窗与各列宽度（`measureQuotaPanel`）**：根据当前账号列表中最长的指标名称、百分比、重置时间与账号标题实时计算 `nameW`、`leftW`、`resetW` 和 `panelW`（下限 `332px`，上限 `680px`，进度条保留至少 `72px` 宽度），保证常见指标名称完整显示不被截断。
  - **支持按单个指标（窗口）固定到底部工具栏**：
    - 复用持久化键 `alma-quota-pins`，向后兼容既有账号 ID 固定项，新增单指标固定 ID 格式 `accountID::group::name`（`quotaWinPinID`）。
    - 在弹窗的每一条指标行右侧新增图钉按钮（已固定时常显并高亮，未固定时悬停该行显示；未显示时保留占位宽度避免抖动），点击即可固定或取消固定该指标。
    - `toggleWindowPin` 与 `toggleAccountPin` 互斥清理同账号下的父/子级固定项，避免底部工具栏重复显示同一账号的汇总与单项。
    - 同一账号固定了多个指标时，底部工具栏自动附带紧凑区分标签（如 `5h`/`7d`、`Gemini`/`Claude`），悬停 tooltip 展示完整指标名称、剩余百分比与重置时间；单账号上限扩展为最多显示 `6` 项（仍按侧边栏实际可用宽度自动裁剪不溢出）。
- **[quota_glance_test.go](../../../apps/desktop/internal/app/quota_glance_test.go)**
  - 新增 `TestQuotaPicks`、`TestQuotaPanelWidth`、`TestQuotaWindowPinUI` 单元测试，覆盖单指标固定、同账号多指标紧凑标签、父/子级固定互斥、动态宽计算及弹窗悬停固定交互。

## 保留行为

- 未固定任何项时，保持默认展示每个 vendor 剩余额度最高的账号。
- 既有的账号级固定（例如无窗口的余额型账号 DeepSeek）与本地持久化完全兼容。
- 侧边栏较窄时仍按实际可用宽度隐藏放不下的尾部项，不会溢出。

## 验证结果

- `cd apps/desktop && go build ./...`：通过（exit 0）。
- `TestQuotaLeft`、`TestQuotaChosen`、`TestQuotaBrand`、`TestQuotaNoRoom`、`TestQuotaResetTime`、`TestQuotaOldServer`、`TestQuotaPicks`、`TestQuotaPanelWidth`、`TestQuotaWindowPinUI`：全部通过（注：仓库内其他无关 `*_test.go` 文件存在既有编译错误，故通过精准文件集合运行 `quota_glance_test.go`）。
- 已打 macOS 正式包（`Suzuka.app` / `alma-0.4.3085-mac-arm64.dmg`），`--self-test` 与正式包冷启动渲染通过；受本机未授予 `Alma Computer Use` / `osascript` 辅助功能与录屏权限限制，左下角额度弹窗悬停/单指标固定 GUI 交互 E2E 尚未自动化验证，待授权或人工复核。
