<table>
  <tr>
    <td width="88" valign="top">
      <img src="resources/icon.png" width="88" alt="獭库 RepoOtter">
    </td>
    <td valign="top">
      <h1>獭库 RepoOtter</h1>
      <p>扫描本机指定目录里的项目，弄清每个项目<strong>叫什么、占多大空间、用什么技术写的、README 说了什么</strong>，并把它们<strong>分类标记</strong>起来。</p>
      <p>全部在本地完成：<strong>不联网、不上传、不调用任何线上服务</strong>。项目里的技术栈由本地解析清单文件（<code>package.json</code>、<code>go.mod</code>、<code>requirements.txt</code>…）识别，语言由本地库 <a href="https://github.com/go-enry/go-enry">go-enry</a> 识别。</p>
    </td>
  </tr>
</table>

## 功能

### 扫描

- 添加一个或多个目录，扫描器在其中找出项目（有 `package.json`、`go.mod`、`Cargo.toml`、`pyproject.toml`、`pom.xml`… 清单文件，或带 `.git` 的目录）。
- 扫描是**异步**的，全程有进度可看，可以随时取消；找出的项目**逐个**进入列表，不用等全部扫完。
- **可以只扫一个目录**：左侧导航的目录行上有一个「只扫描这个目录」；顶栏的扫描按钮扫的是所有目录。
- 扫描顺带读出每个仓库的**状态**（有没提交的改动、有没推送的提交），所以不用另做一次检查。
- 进度在**窗口底部的状态栏**里，不挡界面：扫的时候照样能看列表、翻详情，随时可停。

### 每个项目的信息

| | |
|---|---|
| **名称** | 取自 git `origin` 的仓库名；没有 git 配置就用文件夹名，界面标注来源 |
| **占用空间** | 分成四段：源代码、依赖包、构建产物、`.git`；Go 项目另算共享模块缓存里的占用 |
| **技术栈** | 生态（Node.js / Go / Python…）＋ 具体框架（React、Gin、FastAPI、Docker…）＋ 语言分布 |
| **AI 模型** | 命中 `.safetensors` `.gguf` `.pt` `.onnx` 等权重文件时，在技术栈里标出「AI 模型」及格式 |
| **README** | 渲染后的 Markdown（`marked` + `DOMPurify` 清洗） |
| **Git 地址** | 归一化成网页地址（GitHub / Gitee / GitLab…），点开就在浏览器里打开 |

### 界面

顶栏四个页签：**项目列表 / 空间分析 / 系统清理 / 关于**。空间分析（占用分布与可回收空间）跟着导航里选中的目录走，和项目列表一个口径；系统清理讲的是这台机器本身。导航里只有**扫描目录**是各页共用的范围，标签与技术生态只在项目列表里有用，别的地方不显示。

- 项目列表默认用**卡片**展示，右上角可切换成紧凑列表（两种都做了虚拟滚动，几千个项目也不卡）。
- **多语言**：简体中文 / 繁體中文 / 日本語 / English，顶栏下拉切换，界面文字、日期、数量单位都跟着变。后端只下发稳定的 key，文字一律在前端本地化。
- **主题**：跟随系统 / 明亮 / 黑暗，顶栏一键切换；配色用 CSS `light-dark()` 写成，一套变量两套皮肤。

### 分类标记

标签由用户自己定：新建标签时写名字、挑图标、选颜色。标签跟着项目走，删掉扫描目录时一并清除。标签也可以交给规则来打，见下面的「标签与自动标签规则」。

### 目录结构与提交记录

- **目录结构**：项目详情里按目录树展开，标出每一项占多大；**只列名字与体积，不看文件内容**。图标用 VS Code 的 Material Icon Theme（离线内置，见 `src/assets/material/NOTICE.md`）。已知的目录按类别上色（依赖 / 构建 / 版本库 / IDE / 缓存），并在名字后面注明是谁的目录，例如 `node_modules  node · 依赖包`、`.idea  jetbrains · IDE 配置`。
- **提交记录**：读本地 git 仓库的历史，**左栏是本地分支，右栏是该分支的提交**；点左栏的分支即切换右栏。提交分出**仅本地**（还没推送）和**已推送**（远程跟踪分支上已有），并给出领先 / 落后多少个提交。只读不改，暂不做拉取推送等操作。

### 需要关注

项目列表上方有一排分组，把项目按状态分堆（它们只管这一个列表，所以在列表旁边）：

- **全部**：当前范围内的所有项目。
- **需要关注**：有活儿没干完的项目——**工作区有没提交的改动**、**提交没推到远端**、或者**落后远端**。列表里和详情里都会标出来。
- **置顶**：用户自己钉在上面的项目，常用的留在这里。
- **最近打开**：用「打开方式」在编辑器里打开过的项目，按打开时间排。

每组后面的数字是**当前范围内**的数目：左侧导航选了目录或标签，数字就跟着变。

这些状态是**扫描时一并读出来的**，所以不用单独去检查；想看最新的，扫一遍就好。

### 备注

项目详情顶部有一个备注框，写一句话记下这个项目是什么、为什么留着（例：「这是客户 A 的定制版，发布走这条分支」）。备注存在本地，列表卡片上也会显示一行。搜索时也能搜到备注里的字。

### 批量操作

列表右上角的方框按钮进入**多选**模式：点卡片选中若干项目，底部出现操作栏，可以

- 批量打标签 / 批量取消标签（规则自动打的标签，批量取消时同样会被记住，规则不会贴回来），
- 批量置顶 / 批量取消置顶。

### 打开方式

项目详情右上角有「打开方式」下拉按钮，可以直接用别的编辑器打开这个项目：

- 编辑器清单：Visual Studio Code、Cursor、Zed、IntelliJ IDEA、WebStorm、PyCharm、GoLand、RubyMine、Android Studio、Xcode、Sublime Text。
- **先看本机装了什么**：打开菜单时去 `PATH` 和应用目录里找每个编辑器的命令行，**装了的排在前面并可以点，没装的灰着**。
- 点了就用编辑器的命令行把项目文件夹递过去（`code <目录>`、`zed <目录>`、`idea <目录>`……），编辑器自己起来打开。
- 图标离线内置：JetBrains 系、Cursor、Zed 等取自 simple-icons，VS Code 用官方图标，见 `src/assets/editors/NOTICE.md`。

### 空间分析

**跟着导航里选中的目录走**，和项目列表一个口径：没选目录时，统计所有扫描目录；选了某个目录，就只统计那一个。**范围只有一处能选：左侧导航**（页面顶上的「回到全部目录」是退出）。

- **全部目录**：treemap 的最上层是各个扫描目录，点一个就**进入**那个目录看它里面有什么——和点别的子目录一样，不会顺手改掉全局范围。
- **文件夹级**：把目录画成 treemap，一眼看出哪个项目最占地方；**treemap 和占用排行并排一行**，省页面高度。排行只逐条列出**前 15 名**，其余合成一句「其余 N 项 · 合计 X」。treemap 也只画前 15 个，**不做合并桶**——把后面几十项凑成一个「其他」格，它很可能比第一名还大，图上就成了假的第一名；图下有一行小字说明「图里只画了前 15 项 · 合计 X」。
- **单项目级**：拆到目录和文件，画成 treemap，可按目录 / 分类 / 语言三种口径看。图例同样只列前 15 项。

### 可回收空间

空间分析页的第二个页签，跟着选中的目录走，回答「**这个范围里能腾出空间**」：

- **重复项目**：同一个远程仓库在多个地方各存了一份（按 host/owner/repo 归并，ssh 与 https 写法都认）。留下最近动过的那份，其余算作可回收空间；选了某个扫描目录时，只算这个目录里的那几份。
- **久未动过的项目**：超过 180 天没有提交的项目；没有远程仓库的额外标一个「仅本机」，提醒代码只存在这一台机器上。
- **最大的文件**：前 30 个大文件，往往是模型权重、录屏或者打包产物。

### 系统清理

顶栏的第三个页签，讲的是**这台机器**本身，不跟着目录走：

- **重复项目**：跨目录看同一个仓库被存了几份，每一份在哪里、留哪一份一目了然。
- **系统缓存**：那些只进不出的缓存目录——`~/.npm`、`~/go/pkg/mod`、`~/.gradle/caches`、`~/.m2/repository`、`~/.cache/pip`、`~/Library/Developer/Xcode/DerivedData` 等。缓存随时可以删，需要时会重新下载。

分析是异步的，有进度、可取消（Esc 也行），跑完给出「可回收 X」的总账。

### 标签与自动标签规则

标签是用户自己的：应用**不预置任何标签**，在侧栏「新建标签」里写名字、挑一个图标、选一个颜色，之后可以随时改。图标都随应用打包（lucide），不联网取。

规则的写法和标签的选择器是同一套下拉框，看起来一致：

- **匹配位置**：
  - **仓库所属用户**——取远程仓库归属的用户名或组织名（`github.com/zhangsan/...` 的 `zhangsan`），**整名对上才算**。github、gitee、gitlab 的结构一样，写法也一样；ssh（`git@github.com:zhangsan/x.git`）与 https 两种地址都认。
  - **远程仓库地址**——地址里含有这个关键词就算。
  - **本机路径**——本机路径里含有这个关键词就算。
  - **以上都要**——三个地方有一个对得上就算。
- **关键词之间是「或」**：写 `acme, qiawen` 就是命中任意一个即可，所以个人参与外部开源项目时，个人规则和公司规则可以并存，一个项目该有两个标签就有两个。
- 规则打上的标签在项目详情里带一个小标记；手动把它去掉，规则也不会再贴回来（这个「去掉」会被记住）。
- 规则随时改，改完立刻重新贴标签，不用重新扫描。

## 关于

应用内「关于」页（顶部切换）列出了产品功能，以及它所用的开源项目与库、各自的许可与用途。

「关于」页还有**版本记录**：这一版的更新说明，以及一个「检查更新」按钮——按下去才会联网一次，问官网有没有更新的版本。这是 app 唯一一次主动联网。

## 技术选型

| | |
|---|---|
| 桌面框架 | [mygo](https://github.com/egoist/mygo) v0.10.0 —— 纯 Go、无 cgo、单二进制，Go ↔ TypeScript 类型化 IPC 自动生成 |
| 后端 | Go 1.27.4（由 [`g`](https://github.com/voidint/g) 管理版本，`go.mod` 里 `go 1.27.4` 钉住），按职责分包：`app` / `project` / `gitx` / `space` / `store` / `model` |
| 前端 | React 19 + Vite 8 + TypeScript 7 + Tailwind CSS 4（明暗双主题，跟随系统），按 `app` / `features` / `components` / `lib` 分层 |
| 技术栈识别 | 清单文件解析 + go-enry v2（纯 Go，离线） |
| 特殊目录分类 | 预定义 key 表，取自 github/gitignore、VS Code 默认忽略项、ripgrep 默认忽略；分版本库 / IDE / 依赖 / 构建 / 缓存 / 源码六类 |
| git 历史 | go-git/v5（只读） |
| Markdown | marked + DOMPurify |
| Treemap | d3-hierarchy 的 squarify 布局 |
| 目录图标 | VS Code 的 Material Icon Theme（MIT，离线内置 267 个文件夹图标 + 63 个文件图标） |

## 开发

```bash
# 切到项目要求的 Go 版本
source ~/.g/env && g use 1.27.4

bun install          # 装前端依赖
bun run dev          # 开发：改 Go 代码自动重启，改前端热更新
bun run generate     # 只重新生成 src/mygo.ts（Go 接口变了才需要）
bun run typecheck    # 类型检查
bun run build        # 打包 → build/<平台>/（.app / .dmg / .exe / .deb）
```

`mygo doctor` 可以体检本机环境。

### 跨平台构建

MyGo 不需要 cgo，**macOS、Windows、Linux 都能在 mac 上编出来**：

```bash
tools/build-all.sh   # 全部平台 → build/<平台>-<架构>/
tools/build-all.sh --version 0.1.0-beta   # 先定版本号再打包
```

Windows 的 `.exe` 安装包要 NSIS 编译器；本机 Homebrew 的 NSIS 3.13 在 macOS 27 + arm64 上会崩，脚本改用容器里的 NSIS。细节、各平台运行时依赖与验证办法见 **[BUILD.md](BUILD.md)**。

### 目录结构

后端按职责分包，依赖从外往里：`app` → `project` / `gitx` / `space` → `store` / `model`。

```
main.go                    应用入口：绑定服务、打开窗口
internal/
  model/                   前后端共用的数据结构
    model.go
  store/                   设置与扫描结果的落盘（用户数据目录里的 state.json）
    store.go
  project/                 项目的识别、测量与技术栈
    find.go                  在目录里找出项目
    measure.go               量出占用、语言与 README
    detect.go                清单文件解析 → 生态与技术栈
    aimodel.go               AI 模型文件识别
    dirclass.go              特殊目录的分类表
  gitx/                    git 仓库的读取（只读）
    meta.go                  远程地址、分支、仓库名
    log.go                   本地历史与分支
    state.go                 仓库状态：脏工作区、未推送与落后的提交
  space/                   空间分析
    analysis.go              目录树、分类与语言占比
  app/                     前端调用的服务
    service.go               服务本身、目录与设置
    scan.go                  异步扫描、进度上报、取消
    labels.go                标签与自动标签规则
    meta.go                  备注、置顶、最近打开与批量操作
    analysis.go              空间分析的服务层
    cleanup.go               可回收空间与系统清理
    editors.go               编辑器探测与打开
    git.go                   git 历史与仓库状态的服务层
src/                       React 前端
  app/                     应用外壳
    App.tsx                  布局、状态与视图
    TopBar.tsx               顶栏
    Sidebar.tsx              侧栏导航
  features/                按功能域分开的界面
    projects/                项目列表、详情面板、批量操作栏、仓库状态
    space/                   空间分析
    cleanup/                 可回收空间与系统清理
    about/                   关于
    tags/                    标签编辑与规则
    scan/                    扫描流程与确认框
  components/              跨功能复用的控件
    ui.tsx                   Chip、Label、Field、SizeBar 等
    Select.tsx               下拉选择
  lib/                     纯函数：格式化、文案、图标、Markdown
  assets/                  离线图标素材
  mygo.ts                  由 mygo generate 生成，勿手改
```

## 二期计划

- git 历史展示、合并记录、分支对比
- push / pull
- 建议用 [go-git/v5](https://github.com/go-git/go-git/v5)

## 版本记录

每次发布的说明写在 `internal/versions/versions.json` 里——一个文件，官网的「版本记录」区块、app 的「关于」页和「检查更新」读的都是它。

```json
{
  "latest": "0.1.0-beta",
  "releases": [
    { "version": "0.1.0-beta", "date": "2026-11-29", "notes": ["这一版带来了什么"] }
  ]
}
```

发布时 `tools/publish.sh` 会把它传到 `static.repootter.dev/versions.json`，官网和 app 就都能看到最新的一版。详见 [BUILD.md](BUILD.md#发布)。

## 许可

[GNU GPL v3](LICENSE)

本项目以 GPL-3.0 发布。修改本项目源码并对外分发时，需同样以 GPL-3.0 发布，并保留原有的版权与许可声明。

应用内「关于」页列出了项目自身与所用各个开源库的许可。
