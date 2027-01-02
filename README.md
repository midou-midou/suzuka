<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/readme/logo-dark.png">
    <img src="assets/readme/logo-light.png" width="108" height="108" alt="Suzuka Logo">
  </picture>
</p>

<h1 align="center">Suzuka · 铃鹿</h1>

<p align="center">
  在电脑上和 AI 一起做事，出门后用手机接着聊。
</p>

<p align="center">
  macOS (Apple Silicon) &nbsp;·&nbsp; Windows (x64) &nbsp;·&nbsp; Android (arm64)
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/readme/suzuka-dark.png">
    <img src="assets/readme/suzuka-light.png" width="100%" alt="Suzuka 桌面端界面，展示原生 macOS 窗口、顶部多任务看板与结晶区入口">
  </picture>
</p>

Suzuka 是一款跨平台个人 AI 助手与多智能体工作台。你可以在同一个原生窗口里与不同模型对话、查阅资料，也可以把任务交给 Claude Code、Codex、Gemini 等智能体并行推进，随时查看进度并在手机上继续接力。

## 桌面端亮点

- **原生桌面体验**　基于 Go + MyGo 原生渲染，配备无声铃鹿多层液态玻璃图标（支持浅色 / 深色切换）、macOS 原生菜单栏、顶部栏结晶入口与自定义固定额度指标。
- **多任务看板**　顶部栏一键切入多任务看板，按状态跟进所有进行中与等待确认的智能体任务，点击卡片即可在右侧对话抽屉直接查看与回复。
- **按工作区整理对话**　把不同项目和个人计划放进独立工作区，在侧栏直接浏览文件、查看改动 Diff 或实时预览，支持从任意消息分出新分支。
- **全场景 `/` 命令与交互卡片**　无论新老对话均可直接输入 `/` 唤起本地 Skills（含 `.gemini` 技能目录）与 ACP Agent 命令；遇到多选项确认时支持直接点选提交。

## 离开电脑，手机接着聊

手机与桌面端配对后，只要电脑保持在线，就能在 Android 端实时查看会话列表、继续对话、回复等待确认的智能体，并复用桌面端缓存查看模型额度与余额，同时支持原生文本选词复制与 `/` 命令菜单。

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/readme/suzuka-mobile-dark.png">
    <img src="assets/readme/suzuka-mobile-light.png" width="76%" alt="Suzuka Android 移动端界面，展示会话列表与对话视图">
  </picture>
</p>

## 仓库结构

| 目录 | 说明 |
| --- | --- |
| `apps/desktop` | 原生桌面客户端（Go + MyGo）与 macOS / Windows 打包工具 |
| `apps/android` | Android 移动端客户端（Kotlin + Jetpack Compose） |
| `apps/server` | Node / TypeScript 后端服务（`@suzuka/server`） |
| `apps/server-go` | Go 后端服务（`suzuka/apps/server-go`） |
| `packages/shared` | 前后端共享契约与本地化资源（`@suzuka/shared`） |
| `assets/` | 应用图标、安装器素材与 README 展示图 |

---

<p align="center">
  Fork from <a href="https://alma.now">Alma</a> &nbsp;·&nbsp; Copyright (c) 2025-2026 yetone &nbsp;·&nbsp; <a href="LICENSE">MIT License</a>
</p>
