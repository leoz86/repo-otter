# 跨平台构建

MyGo 不需要 cgo，所以**任何一个平台都能在任意一台机器上编出来**。一台 Mac 就能出 macOS、Windows、Linux 三份产物。

## 平台与产物

| 平台 | 产物 | 备注 |
|---|---|---|
| `darwin/arm64`、`darwin/amd64` | `RepoOtter.app` + `repo-otter-<版本>-<arch>.dmg` | 签名与公证只能在 macOS 上做 |
| `windows/amd64`、`windows/arm64` | `RepoOtter.exe` + `repo-otter-setup-<版本>-<arch>.exe` | 安装包由 NSIS 编译器生成；运行时用系统的 WebView2 |
| `linux/amd64`、`linux/arm64` | 可执行文件、`.desktop`、`install.sh`、`.tar.gz`、`.deb`、`.rpm`、`PKGBUILD` | 运行时用系统的 WebKitGTK |

产物都落在 `build/<平台>-<架构>/` 下。

## 一键构建

```sh
tools/build-all.sh                       # 全部平台
PLATFORMS=darwin/arm64 tools/build-all.sh # 只出 macOS
tools/build-all.sh -skip-dmg             # 额外的参数原样传给 mygo build
```

脚本会做三件事：把 Go 切到本机版本管理器里的那版、准备 NSIS 编译器（容器）、然后调用 `mygo build`。

### 定版本号

版本号写在 `mygo.config.ts` 里，`mygo build` 用它给产物命名，应用里显示的也是它。打包脚本可以改：

```sh
tools/build-all.sh --version 0.2.0        # 改版本号再编
tools/build-all.sh --version 0.1.0-beta   # beta 版
tools/build-all.sh --version 0.2.0 --tag  # 编完打上 v0.2.0 标签
```

`--version` 会先把版本号写进 `mygo.config.ts`（改完记得提交），再开始编译；`--tag` 在编译成功后给当前提交打上 `v<版本号>` 标签。不给 `--version` 时，就用 `mygo.config.ts` 里已经写着的那个。

## 发布

打包完了可以把产物直接发出去：上传到 Cloudflare R2，并在 GitHub 上建一个 Release。

```sh
tools/build-all.sh --version 0.2.0 --publish     # 编完直接发
tools/publish.sh --version 0.2.0                  # 只发，不重编
tools/publish.sh --version 0.2.0 --only r2        # 只发 R2
tools/publish.sh --version 0.2.0 --dry-run        # 只说要做什么
```

`tools/publish.sh` 做三件事：

1. 把 `build/` 里**这一版**的安装包传上去：`repo-otter-releases` 桶（官网的 `releases.repootter.dev` 就是它）。旧版本残留的文件不会被传。
2. 把版本记录 `internal/versions/versions.json` 传上去：`repootter-files` 桶（`static.repootter.dev/versions.json`）。官网的「版本记录」区块和 app 的「检查更新」读的都是这一个文件。安装包的校验和 `SHA256SUMS` 也放在安装包那个桶里。
3. 在 GitHub 上建（或更新）`v<版本号>` 这个 Release，挂上版本记录、校验和，以及自更新的文件（各平台的 `update-<platform>.json` 清单与它们指名的签名归档）。装了旧版的 app 从这里取更新。

安装包**只传 R2 一遍**，不从 GitHub 再传一遍：每一版近百兆，走两遍就是白等一次上传。想让 GitHub 上也有安装包，把 `GH_RELEASE_ASSETS` 设成 `all`：

```sh
GH_RELEASE_ASSETS=all tools/publish.sh --version 0.2.0
```

版本记录里没有这一版时，脚本会补一条（日期是今天，更新说明留空），并提醒补上说明。发布说明正文默认取版本记录里的那几条。

去哪里发，可以改环境变量：

| 变量 | 默认 | 说明 |
|---|---|---|
| `R2_BUCKET` | `repootter-releases` | 安装包去的桶 |
| `R2_PUBLIC_URL` | `https://releases.repootter.dev` | 下载地址 |
| `R2_FILES_BUCKET` | `repootter-files` | 版本记录去的桶 |
| `GH_REPO` | 取自 git remote | GitHub 仓库 |
| `WRANGLER` | `node_modules/.bin/wrangler` | wrangler 命令；没装时用 `npx --yes wrangler@4.171.0` |

## 自更新

应用可以自己更新：它在「关于」页查有没有新版本，下载后装上并重启。装的版本用 Ed25519 签名，只有签名对的才装得上。

两个密钥都不在仓库里，由环境变量传入：

| 变量 | 说明 |
|---|---|
| `MACOS_SIGNING_IDENTITY` | macOS 打包用的签名身份，如 `Developer ID Application: Jane Doe (TEAMID)`。证书上有持有人的姓名，所以不写进配置文件。没给就用默认的 ad hoc 签名。 |
| `MYGO_UPDATER_PRIVATE_KEY` | 自更新清单的签名私钥，由 `mygo keygen` 生成。公钥写在 `mygo.config.ts` 的 `updates` 段里。 |

生成密钥对：

```sh
mygo keygen          # 写到 ~/Library/Application Support/mygo/update-keys
```

私钥丢了，装好的应用就再也更新不了：它只认自己公钥签过的版本。所以私钥要另外备份一份。

构建时带上私钥，`build/` 里才会有各平台的 `update-<platform>.json` 清单与签名归档；`tools/publish.sh` 把它们传到 GitHub Release，那才是应用取更新的地方。

应用能不能自己更新，还看它装在哪儿：装在用户能写的地方（macOS 的 `~/Applications`、Linux 的 `~/.local`、Windows 的用户目录）才能自己更新。装在 `/Applications` 或用包管理器装的（`.deb`、`.rpm`），由系统或包管理器更新，应用里只显示「去下载」。
| `GH_RELEASE_ASSETS` | `checksums` | GitHub Release 带什么：`checksums` 或 `all` |

wrangler 是这个仓库的 devDependency，版本是固定的（`package.json` 里的 `wrangler`）。用 `npx --yes wrangler@latest` 的话，每一次调用都要先去 npm registry 问一遍「最新版是多少」，十几秒就这么没了。

> wrangler 的 `r2 object put` **默认传到本地 MinIO**，上传到云端必须带 `--remote`；脚本已经带上了。

官网的「版本记录」区块是用浏览器去读 `static.repootter.dev/versions.json` 的，跨域，所以那个桶要有 CORS 规则：

```sh
npx wrangler r2 bucket cors set repootter-files --file cors.json
```

`cors.json` 里放允许的来源（`https://repootter.dev`、`https://www.repootter.dev`、`https://pre-otter.repootter.dev`）与 `GET`。

## 手工构建

```sh
bunx mygo build -platform darwin/arm64,windows/amd64,windows/arm64,linux/amd64,linux/arm64
```

`-platform` 收的是 `GOOS/GOARCH`，可以逗号分隔；`web` 表示编成浏览器里的站点（`build/web/`）。

## Windows 安装包：NSIS 的坑

Windows 的 `.exe` 安装包由 NSIS 的 `makensis` 生成。**makensis 本身是跨平台的**（Windows / Linux / macOS 都能编 Windows 安装包），Homebrew 上也有 macOS 的版本：

```sh
brew install makensis   # NSIS 3.13
```

但 **NSIS 3.13 在 macOS 27 + arm64 上编译任何脚本都会崩**，连空脚本也一样：

```
Processed 1 file, writing output (x86-unicode):
libc++abi: terminating due to uncaught exception of type std::bad_alloc: std::bad_alloc
```

崩在 `Generating language tables...` 这一步，用源码重编（`brew reinstall --build-from-source`）也一样。这是 NSIS 3.13 与这个 macOS 的兼容问题，不是「mac 编不了 Windows 安装包」。

绕过去的办法是**用容器里的 NSIS**（`tools/makensis-docker/`）：一个 Debian + NSIS 3.11 的镜像，加一个把 `makensis` 调用转进容器的脚本，目录按同一路径挂载，脚本和产物的位置内外一致。

```sh
docker build -t nsis-local tools/makensis-docker
PATH="$PWD/tools/makensis-docker:$PATH" bunx mygo build -platform windows/amd64
```

`tools/build-all.sh` 已经把这一步包在里面了。

## 运行时的依赖

| 平台 | 需要什么 | 备注 |
|---|---|---|
| macOS | macOS 12 或更新的系统 WebView | |
| Windows | Edge WebView2 运行时 | Windows 10 / 11 自带 |
| Linux | `webkit2gtk-4.1`（GTK） | `.deb` / `.rpm` 已写进依赖；源码装的系统要自己装 |

Linux 上跑起来要 WebKitGTK。装法：

```sh
sudo apt-get install webkit2gtk-4.1
```

## 签名

| 平台 | 工具 | 说明 |
|---|---|---|
| macOS | `codesign` + `notarytool` | 需要 Developer ID；`mygo.config.ts` 里设 `macos.signingIdentity` 与 `macos.notarize` |
| Windows | `osslsigncode` | 可选；不签的话 SmartScreen 会拦一下 |
| Linux | 发行版自己的签名机制 | `.deb` / `.rpm` 靠包管理器那边的密钥 |

## 验证

**编译能过**：

```sh
GOOS=windows GOARCH=amd64 go build -o /dev/null .
GOOS=linux GOARCH=arm64 go build -o /dev/null .
```

**产物是对的东西**：

```sh
file build/windows-amd64/repo-otter-setup-*.exe   # PE32 … Nullsoft Installer
file build/linux-amd64/repo-otter                   # ELF 64-bit
```

**Linux 上真的能画出来**（容器里跑，截图存到本地）：

```sh
docker run --rm --platform linux/amd64 -v /Users:/Users debian:stable bash -c '
  apt-get update -qq && apt-get install -y -qq webkit2gtk-4.1 xvfb dbus-x11 imagemagick fonts-noto-cjk
  cd /Users/'"$USER"'/path/to/repo-otter/build/linux-amd64
  xvfb-run -a -s "-screen 0 1280x820x24" bash -c "./repo-otter >/dev/null 2>&1 &
  sleep 12; import -window root shot-linux.png; kill %1"'
```

**Windows 的编辑器探测**：路径在 `editors.go` 的 `knownEditor` 里，Windows 用 `WinPaths`（可写 `%LOCALAPPDATA%` 这类变量）和 JetBrains 系的 `Product` / `Exe` 字段。判定逻辑在 `windowsEditorPath`，测试在 `editors_windows_test.go`。

Linux 上目前**只查 PATH**（`lookEditor` 里没有 `windows` 那样的分支），编辑器装在 `/opt`、`/usr/share` 之类的地方时会认不出来。要补的话照 Windows 那套加一个 `LinuxPaths` 就行。
