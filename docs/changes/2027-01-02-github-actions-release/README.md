# GitHub Actions 自动打包、仅最新提交发版与 Release Changelist

## 修改背景与目标

1. 原 [.github/workflows/release.yml](../../../.github/workflows/release.yml) 仅通过 `repository-dispatch` 触发上游 `yetone/alma-releases`，未在当前仓库 `midou-midou/suzuka` 构建与发布。
2. 需要建立面向 `midou-midou/suzuka` 的自动打包与发版流水线，严格保证**仅构建并发布最新提交**、在 GitHub Releases 页面自动生成结构化中文 Changelist、统一从 `0.1.0` 开始记录版本号，并将桌面端产物前缀统一为 `suzuka-`。
3. 清理 monorepo 重构遗留的打包路径隐患及过时上游 workflows，并将 Intel Mac (`darwin/amd64`) 与 iOS 明确写入暂不考虑范围。

## 修改内容

### 1. 发版与旧 Workflow 治理

- [.github/workflows/release.yml](../../../.github/workflows/release.yml)：重写为 `prepare → build-macos / build-windows / build-android → publish` 全自动流水线：
  - **仅最新提交策略**：配置 workflow 级 `concurrency`（`group: suzuka-release-latest`, `cancel-in-progress: true`），并在 `prepare` 阶段校验触发提交必须等于 `origin/main` 最新 `HEAD`（非最新提交直接跳过）；支持 `workflow_dispatch`（含 `version`、`prerelease`、`extra_notes`、`dry_run` 输入）与 `push.tags: ['v*']`。
  - **目标平台**：macOS Apple Silicon (`darwin/arm64`)、Windows (`windows/amd64`)、Android (`arm64-v8a`)；明确不包含 Intel Mac (`darwin/amd64`) 与 iOS。
  - **原子发布与校验**：`publish` 阶段运行 `almapack -verify` 校验更新清单/体积/SHA-512/blockmap，生成 `SHA256SUMS.txt`、最终中文 `RELEASE_NOTES.md` 与 `release-notes.json`，以 Draft 方式上传全部资产校验完整后再发布（`dry_run=true` 时仅产出 Workflow Artifact）。
  - **可选签名降级**：预留 macOS 签名/公证、Windows Authenticode、Android Release Keystore Secrets，未配置时自动降级（Ad-hoc / 未签名 / Debug 签名）并在 Release 页面明确标注。
- [.github/workflows/tests.yml](../../../.github/workflows/tests.yml)：修复两处 monorepo 遗留错误——`pnpm exec vitest run` 改为 `pnpm test`（加载 `configs/vitest.config.ts`），Android 任务工作目录从 `android-native` 修正为 `apps/android`、JDK 对齐为 17，并加入 `ReleaseTagsTest`。
- 移除 3 个上游遗留且在当前仓库失效的 workflow：
  - 删除 `.github/workflows/deploy-website.yml`（原 `website/` 目录已不存在且指向 `alma.now`）
  - 删除 `.github/workflows/postmortem-check.yml`（上游 DeepSeek 检视流程）
  - 删除 `.github/workflows/postmortem-generate.yml`（原在 `v*` 标签推送时触发并依赖 `DEEPSEEK_API_KEY`）

### 2. Changelist 生成器（零外部依赖）

- [tools/scripts/generate-release-notes.mjs](../../../tools/scripts/generate-release-notes.mjs)：自动锁定 `<上一个 v* Tag>..HEAD`（首个 `v0.1.0` 锚定于 monorepo 重构前基线 `d5497fdb5`，避免倾倒上游万余条历史提交），输出：
  - 版本号、发布时间（UTC+8）、构建提交链接、变更基线；
  - 自动关联区间内变更的 `docs/changes/` 亮点清单；
  - 按 Conventional Commits 分组的中文 Changelist（保留 `Reported by ...` 致谢）；
  - 含文件大小与签名状态的安装包下载表、暂不支持平台说明（Intel Mac / iOS）、GitHub Compare 链接；
  - 兼容桌面端 `nupdate/notes.go` 的 `release-notes.json`（保留最多 30 个历史版本）。
- [tools/scripts/generate-release-notes.test.mjs](../../../tools/scripts/generate-release-notes.test.mjs)：补充 5 组 Node 原生单元测试。

### 3. 统一版本号（`0.1.0` 起）、上游仓库切换、产物前缀 `suzuka-` 与隐患修复

- [package.json](../../../package.json)：包名改为 `suzuka`，版本重置为 `0.1.0`，`repository.url` 指向 `https://github.com/midou-midou/suzuka.git`。
- [AGENTS.md](../../../AGENTS.md)：明确写入平台范围——主目标为 macOS (arm64)、Windows (x64)、Android (arm64-v8a)；**Intel Mac (`darwin/amd64`) 与 iOS 暂不考虑**；统一从 `0.1.0` 记录版本号与 `suzuka-` 产物前缀规范。
- [apps/desktop/internal/nupdate/z1_latest.go](../../../apps/desktop/internal/nupdate/z1_latest.go)：将 `z1ArtifactPrefix` 从 `"alma"` 改为 `"suzuka"`（生成 `suzuka-<version>-mac-arm64.dmg/.zip`、`suzuka-<version>-win-x64.exe/.zip` 等）。
- [apps/desktop/internal/nupdate/feed.go](../../../apps/desktop/internal/nupdate/feed.go)、[apps/desktop/internal/nupdate/notes.go](../../../apps/desktop/internal/nupdate/notes.go)、[apps/desktop/cmd/almapack/main.go](../../../apps/desktop/cmd/almapack/main.go)、[tools/scripts/verify-release-feed.ts](../../../tools/scripts/verify-release-feed.ts)：默认更新源切换至 `https://github.com/midou-midou/suzuka/releases/latest/download/`，Release Notes API/Atom 切换至 `midou-midou/suzuka`。
- [apps/desktop/cmd/almapack/stage.go](../../../apps/desktop/cmd/almapack/stage.go)：修复 `bundled-skills`、`tts`、`chrome-extension` 资源路径优先从 `apps/server/src/...` 读取（兼容回退 `electron/...`），避免打包静默跳过。
- [apps/desktop/cmd/almapack/k2_vendor.go](../../../apps/desktop/cmd/almapack/k2_vendor.go)：修复 `checkRepo` 优先校验 `tools/scripts/download-*.ts`（兼容回退 `scripts/`），消除 monorepo 后版本校验失效隐患。
- [apps/android/app/build.gradle.kts](../../../apps/android/app/build.gradle.kts)：默认 `versionName` 统一为 `"0.1.0"`，支持可选 `-PsuzukaVersionName` / `-PsuzukaVersionCode` 注入；默认 `versionCode` 采用 `100000 + major*10000 + minor*100 + patch`（`0.1.0` 对应 `100100`，高于历史 `709`，保证已有真机可平滑覆盖升级）。
- [apps/android/app/src/main/java/me/yetone/alma/support/AppUpdate.kt](../../../apps/android/app/src/main/java/me/yetone/alma/support/AppUpdate.kt)：Android 应用内更新源切换至 `midou-midou/suzuka` 与统一 `v*` 标签规则。
- 同步更新桌面端与 Android 相关单元测试：[nupdate_test.go](../../../apps/desktop/internal/nupdate/nupdate_test.go)、[k2_test.go](../../../apps/desktop/cmd/almapack/k2_test.go)、[x4_test.go](../../../apps/desktop/cmd/almapack/x4_test.go)、[z1_electron_test.go](../../../apps/desktop/cmd/almapack/z1_electron_test.go)、[ReleaseTagsTest.kt](../../../apps/android/app/src/test/java/me/yetone/alma/support/ReleaseTagsTest.kt)。

## 保留项

- 保留 `almapack` 原有的 macOS DMG 布局、Windows NSIS 主题、blockmap 差分更新、代码签名/公证与 `--self-test` 校验机制。
- 保留 `nupdate` 差分下载与回退逻辑（`PickFile` / `k2PickFile` 基于平台后缀匹配，完全兼容 `suzuka-` 产物名）。
- 保留 `apps/android` 本地 `~/.config/suzuka-android/keystore.properties` 签名方式，未配置 CI Secrets 时可本地无缝出包。

## 验证状态

- **已跑过本地开发与单元测试验证，尚未在 GitHub Actions 远端执行发版 E2E**：
  - `node --test tools/scripts/generate-release-notes.test.mjs`：5/5 通过。
  - `node tools/scripts/generate-release-notes.mjs --version 0.1.0 --tag v0.1.0`：本地实测输出结构化中文 Changelist（正确锚定 `d5497fdb5` 基线，包含 13 条 `docs/changes/` 亮点与分组提交明细）。
  - `.github/workflows/release.yml` 与 `.github/workflows/tests.yml` YAML 解析校验通过。
  - `cd apps/desktop && go test -count=1 ./internal/nupdate/... ./cmd/almapack/...`：全部通过（`nupdate` + `almapack` 含 DMG、NSIS、签名计划、发布校验与 `suzuka-` 产物名测试）。
  - `pnpm exec tsx tools/scripts/verify-release-feed.ts --help`：默认地址与 Feed 列表校验通过。
  - Android 单元测试（`JAVA_HOME=OpenJDK17 ./gradlew --no-daemon :app:testDebugUnitTest --tests 'me.yetone.alma.support.ReleaseTagsTest' -PsuzukaVersionName=0.1.0`）：通过（验证 `build.gradle.kts` 版本注入与 `midou-midou/suzuka` + `v*` 标签规则）。
  - 远端 CI 首轮 `dry_run`（Run `53267265959`）已定位并修复两处阻塞：
    1. `pnpm-workspace.yaml` 与 `package.json` 此前包含独立子项目 `apps/relay` / `apps/status`，导致 `pnpm install --frozen-lockfile` 报 `ERR_PNPM_OUTDATED_LOCKFILE`（影响 `Build macOS` 与 `Tests` 的 `Unit`/`Native`）；已移出 root workspace 并本地实测 `pnpm install --frozen-lockfile --lockfile-only --ignore-scripts` 通过，同时移除 `build-macos` 中多余的 `npm rebuild better-sqlite3 node-pty`。
    2. `Build Windows` 的 `Ensure NSIS (makensis) is available` 步骤写入 `$env:GITHUB_PATH` 后未刷新当前 step 的 `$env:PATH`，导致同一步骤 `makensis -VERSION` 找不到命令；已同时更新当前 `$env:PATH` 并兼容 `Program Files (x86)` 与 `Program Files`。
  - 远端三端全绿 `dry_run` 待推送本修复后复跑确认，确认无误后再正式发布 `v0.1.0`。
