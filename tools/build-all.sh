#!/bin/sh
# Builds the app for every platform, from this machine.
#
# MyGo needs no cgo, so every platform is compiled from every machine:
# macOS, Windows and Linux, on one Mac.
#
#   tools/build-all.sh                       # every platform
#   tools/build-all.sh --version 0.2.0       # a version of your own
#   tools/build-all.sh --version 0.1.0-beta --tag
#   tools/build-all.sh --version 0.1.0-beta --publish
#   PLATFORMS=darwin/arm64 tools/build-all.sh
#   tools/build-all.sh -skip-dmg             # the flags go to `mygo build`
#
# With --publish the artifacts go out right after the build: to the R2
# bucket, and to GitHub as a release. The publishing itself lives in
# tools/publish.sh, which can also be run on its own.
#
# The version lives in mygo.config.ts. It is written there before the
# build, so the numbers in the file names of the artifacts and the number
# the app tells about itself are the same.
#
# Two secrets stay out of the repository, and both come from the
# environment:
#
#   MACOS_SIGNING_IDENTITY  the identity that signs the macOS app, e.g.
#                           "Developer ID Application: Jane Doe (TEAMID)".
#                           The certificate names its holder, so it is not
#                           written in mygo.config.ts. Without it the app is
#                           signed ad hoc.
#   MYGO_UPDATER_PRIVATE_KEY  the Ed25519 key that signs the updates, from
#                           `mygo keygen`. The public key is in
#                           mygo.config.ts; the private one never leaves the
#                           machine that builds the releases.
#
# The Windows installer needs the NSIS compiler. The one of Homebrew does
# not work on macOS 27 with arm64, so the compiler of a container is used
# when Docker is there.
set -e

cd "$(dirname "$0")/.."
ROOT=$(pwd)

VERSION=""
TAG=""
PUBLISH=""
NOTES_FILE=""
DRY_RUN=""

while [ $# -gt 0 ]; do
  case "$1" in
    --version)
      VERSION="$2"
      shift 2
      ;;
    --version=*)
      VERSION="${1#*=}"
      shift
      ;;
    --tag)
      TAG=1
      shift
      ;;
    --publish)
      PUBLISH=1
      shift
      ;;
    --notes-file)
      NOTES_FILE="$2"
      shift 2
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    *)
      break
      ;;
  esac
done

# Go comes from the version manager of this machine.
if [ -f "$HOME/.g/env" ]; then
  # shellcheck disable=SC1091
  . "$HOME/.g/env"
  g use >/dev/null 2>&1 || true
  PATH="$HOME/.g/env/current/go/bin:$PATH"
  export PATH
fi

if ! command -v go >/dev/null 2>&1; then
  echo "没有找到 go，先把 Go 装好" >&2
  exit 1
fi
if ! command -v bun >/dev/null 2>&1; then
  echo "没有找到 bun，先把 bun 装好" >&2
  exit 1
fi

# The version of the build is written into mygo.config.ts.
if [ -n "$VERSION" ]; then
  python3 - "$VERSION" <<'PY'
import re
import sys

version = sys.argv[1]
path = "mygo.config.ts"
text = open(path).read()
new, count = re.subn(r'(version:\s*")[^"]*(")', lambda m: m.group(1) + version + m.group(2), text, count=1)
if count != 1:
    raise SystemExit("mygo.config.ts 里没有找到 version 字段")
open(path, "w").write(new)
print("版本号写成 " + version)
PY
fi

CURRENT=$(sed -n 's/.*version: "\([^"]*\)".*/\1/p' mygo.config.ts | head -1)
echo "== 版本：$CURRENT"

PLATFORMS="${PLATFORMS:-darwin/arm64,darwin/amd64,windows/amd64,windows/arm64,linux/amd64,linux/arm64}"

# The Windows installer is made with the NSIS compiler of a container.
if command -v docker >/dev/null 2>&1; then
  echo "== 准备 NSIS 编译器（容器）"
  # The image is only built when it is not there yet: building it again
  # asks the registry for the base image, which fails when the network to
  # it is slow or down.
  if ! docker image inspect "${NSIS_IMAGE:-nsis-local}" >/dev/null 2>&1; then
    docker build -t "${NSIS_IMAGE:-nsis-local}" "$ROOT/tools/makensis-docker"
  fi
  PATH="$ROOT/tools/makensis-docker:$PATH"
  export PATH
fi

echo "== 编译：$PLATFORMS"

# The signing identity and the update key come from the environment, so
# that neither the name on the certificate nor the key itself is in the
# repository.
if [ -n "$MACOS_SIGNING_IDENTITY" ]; then
  set -- -sign "$MACOS_SIGNING_IDENTITY" "$@"
else
  echo "== 没有 MACOS_SIGNING_IDENTITY，macOS 版用 ad hoc 签名"
fi
if [ -n "$MYGO_UPDATER_PRIVATE_KEY" ]; then
  echo "== 自更新私钥已就绪，这一版带 update-<platform>.json 清单"
else
  echo "== 没有 MYGO_UPDATER_PRIVATE_KEY，这一版不带自更新清单"
fi

bunx mygo build -platform "$PLATFORMS" "$@"

# The tag of the version, when the build is one that is worth keeping.
if [ -n "$TAG" ]; then
  git tag -a "v$CURRENT" -m "$CURRENT"
  echo "== 打了标签 v$CURRENT"
fi

echo
echo "== 产物"
for dir in "$ROOT"/build/*/; do
  [ -d "$dir" ] || continue
  echo "$(basename "$dir"):"
  ls -1 "$dir" | sed 's/^/  /'
done

# The artifacts go out to the R2 bucket and to GitHub.
if [ -n "$PUBLISH" ]; then
  echo
  if [ -n "$NOTES_FILE" ]; then
    sh "$ROOT/tools/publish.sh" --version "$CURRENT" --notes-file "$NOTES_FILE" ${DRY_RUN:+--dry-run}
  else
    sh "$ROOT/tools/publish.sh" --version "$CURRENT" ${DRY_RUN:+--dry-run}
  fi
fi
