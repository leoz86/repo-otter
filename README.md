<table>
  <tr>
    <td width="88" valign="top">
      <img src="resources/icon.png" width="88" alt="獭库 RepoOtter">
    </td>
    <td valign="top">
      <h1>獭库 RepoOtter</h1>
      <p>扫描本机指定目录里的项目，弄清每个项目<strong>叫什么、占多大空间、用什么技术与依赖、Git 与环境是否健康</strong>，并通过<strong>命令面板直达编码现场、安全可逆地释放磁盘空间</strong>。</p>
      <p>核心能力 100% 本地完成：<strong>不收集数据、不上传源码或路径、不静默删除任何文件</strong>。技术栈由本地解析清单文件识别，语言分布由离线库 <a href="https://github.com/go-enry/go-enry">go-enry</a> 计算，Git 状态通过 <a href="https://github.com/go-git/go-git">go-git</a> 纯只读解析。</p>
    </td>
  </tr>
</table>

## 功能一览

### 扫描与精细控制

- 添加一个或多个扫描目录，并发找出所有项目（包含 `.git` 或 `package.json`、`go.mod`、`Cargo.toml`、`pyproject.toml`、`pom.xml`、`pubspec.yaml` 等清单文件）。
- **异步流式扫描**：底部状态栏实时汇报进度，随时可取消，扫到即展示，不阻塞浏览。
- **单目录扫描与单项目即时刷新**：左侧目录行可单独重扫一个目录；项目详情顶栏提供「刷新该项目」，刚 commit/push 或清理完即可单独刷新，无需重扫整个大目录。
- **按目录排除规则**：每个扫描根目录支持独立配置要跳过的子目录名（如 `archives`、`tmp`）或相对路径（如 `old/backups`），减少噪音。
- **变更对比**：重扫后顶栏给出较上次扫描的新增、移除及体积变大/变小变化。

### 每个项目的工程画像

| 维度 | 说明 |
|---|---|
| **名称与来源** | 优先取自 Git `origin` 仓库名，无 Git 时取文件夹名并标注来源 |
| **空间构成** | 拆分为源代码、依赖包、构建产物、`.git`、IDE、缓存；Go 项目另算共享模块缓存占用 |
| **技术栈与语言** | 生态（Node.js / Go / Python / Rust…）+ 框架 + 离线语言占比 |
| **直接依赖索引** | 自动索引清单中的直接依赖包，支持点击任意包名用 `dep:<包名>` 反查本机所有使用该依赖的项目 |
| **AI 模型权重** | 识别 `.safetensors`、`.gguf`、`.pt`、`.onnx` 等本地模型大文件并汇总占用 |
| **Git Worktree 识别** | 自动识别关联 Worktree 及其主仓库路径，打上 Worktree 徽标，且**不会误报为重复克隆** |
| **工程体检（只读）** | 读取项目级 `git user.email`（方便排查公司/个人邮箱写串）、未跟踪文件数与本地 `.env*` 文件提醒 |
| **README 与目录树** | 本地渲染 Markdown（`marked` + `DOMPurify`）；目录树离线内置 Material Icon Theme 图标并标注目录归属 |
| **提交记录（只读）** | 左侧分支、右侧提交列表，区分仅本地未推送与已推送提交，只读不写 `.git/index` |

### 极速检索与命令面板

- **结构化搜索语法**：顶部搜索框与命令面板均支持自由关键词（项目名、路径、标签、备注、技术栈、依赖）及精准筛选：
  - `dep:包名` —— 反查依赖包
  - `email:邮箱` —— 筛选项目级 Git 邮箱
  - `has:env` —— 筛选含本地 `.env` 文件的项目
  - `is:worktree` —— 筛选 Git Worktree
- **`Cmd/Ctrl + K` 全局命令面板**：随时呼出快速定位项目——`Enter` 用默认编辑器打开、`Shift + Enter` 用默认终端打开、`Esc` 关闭，刻意避开 `Cmd+C`/`Cmd+F`/`Cmd+W` 等系统热键冲突。

### 打开方式：编辑器、终端与自定义命令

- **自动探测本机 IDE**：VS Code、Cursor、Windsurf、Trae、Zed、IntelliJ IDEA、WebStorm、PyCharm、GoLand、RubyMine、Android Studio、Xcode、Sublime Text。
- **自动探测本机终端**：macOS Terminal、iTerm2、Ghostty、Warp、Kitty、Alacritty、WezTerm、Windows Terminal、PowerShell、GNOME Terminal、Konsole。
- **自定义打开方式与默认项**：支持添加自定义命令模板（如 `nvim {path}`），可为编辑器与终端分别星标设定「默认打开方式」，支持详情页一键进终端、项目列表双击卡片直达默认编辑器。

### 空间分析、安全清理与系统清理

- **空间分析**：跟随左侧选中的扫描目录，通过交互式 Treemap 与占用排行（前 15 项 + 汇总）下钻到目录与单项目内部（按目录 / 分类 / 语言三口径切换）。
- **可回收空间（绿灯区 · 可逆移入废纸篓）**：
  - **可清理的依赖与构建产物**：使用与展示表彻底隔离的安全白名单（仅涵盖 `node_modules`、`target`、`.next`、`.nuxt`、`.venv`、`__pycache__`、`Pods`、`.gradle` 等明确可重建目录，绝不触碰 `packages`/`build`/`bin`/`out`/`env` 等多义目录），经**清单佐证 + Git 跟踪文件只读拦截 + 非符号链接校验**后，支持勾选并经二次确认移入系统废纸篓（随时可恢复）。
  - **重复项目（排除 Worktree）**、**久未动过项目（>180 天，标注「仅本机」）** 与 **Top 30 大文件**：提供精准定位，绝不静默删源码。
- **系统清理（黄灯区 · 整机维度）**：
  - 跨目录汇总重复项目与本机包管理器缓存（`~/.npm`、`~/go/pkg/mod`、`~/.pnpm-store`、`~/.gradle/caches`、`~/.cache/pip`、`DerivedData` 等）；
  - 为每项缓存提供**在文件管理器打开**与**一键复制官方清理命令**（如 `go clean -modcache`、`pnpm store prune`、`brew cleanup -s`）；对 `Xcode DerivedData` 等纯临时构建缓存支持确认后移入废纸篓。

### 标签、自动规则、备注与批量操作

- 用户自定义标签（名称、图标、颜色），支持自动标签规则（按仓库所属用户、远程地址、本机路径匹配，多关键词「或」逻辑，手动移除会被记住不再回贴）。
- 项目详情内支持本地备注、置顶、「需要关注」（脏工作区 / 未推送 / 落后远端）与「最近打开」分组，支持多选批量打标签与置顶。

### 备份与换机迁移

- 在「关于」页支持：
  - **配置备份 / 合并导入（JSON）**：导出/恢复你的标签、自动标签规则、备注、置顶、扫描排除规则、自定义打开方式与默认打开器；
  - **资产清单导出**：一键导出 Markdown 表格或 CSV；
  - **换机迁移脚本（`.sh`）**：按原目录结构生成可执行的 `git clone` 恢复脚本（自动跳过 Worktree），并在顶部显著列出所有「仅本机、无远端」的项目提醒提前手动备份。

### 隐私与联网说明

- **核心功能 100% 离线**：目录扫描、空间分析、语言与依赖识别、Git 状态与历史解析、清理操作全部在本地执行，零遥测、零账号、零源码与路径上传。
- **仅在必要场景发起只读网络请求**：
  1. **检查更新与自动更新**：仅当你在「关于」页主动点击检查/安装更新时，向 `static.repootter.dev` 拉取 `versions.json`、Ed25519 签名清单与更新包（不携带任何设备或项目信息）。
  2. **外部链接**：仅当你主动点击 README 或远程仓库链接时由系统浏览器打开。

## 技术选型

| | |
|---|---|
| 桌面框架 | [mygo](https://github.com/egoist/mygo) —— 纯 Go、无 cgo、轻量原生窗口与 Go ↔ TypeScript 类型化 IPC |
| 后端 | Go 1.27.4，按职责分包：`app` / `project` / `gitx` / `space` / `store` / `model` / `versions` |
| 前端 | React 19 + Vite 8 + TypeScript 7 + Tailwind CSS 4（跟随系统明暗双主题，四语言：简中 / 繁中 / 日语 / English） |
| 技术栈与依赖 | 本地清单解析 + go-enry v2（纯 Go 离线） |
| Git 解析 | go-git/v5（严格只读模式） |
| 可视化与渲染 | d3-hierarchy（Treemap）、marked + DOMPurify（Markdown）、Material Icon Theme（离线图标） |

## 开发与构建

```bash
source ~/.g/env && g use 1.27.4

bun install          # 安装前端依赖
bun run dev          # 开发模式：改 Go 自动重启，改前端热更新
bun run generate     # 重新生成 src/mygo.ts（Go 服务接口变动后）
bun run typecheck    # TypeScript 类型检查
go test ./...        # Go 全量单元测试
bun test             # 前端单元测试
bun run build        # 打包当前平台
tools/build-all.sh --version 0.2.0-beta   # 全平台跨架构打包（详见 BUILD.md）
```

## 许可

[GNU GPL v3](LICENSE)
