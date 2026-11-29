#!/bin/sh
# Publishes the artifacts of a build: uploads them to the Cloudflare R2
# bucket, and creates the GitHub release for the version.
#
#   tools/publish.sh --version 0.1.0-beta
#   tools/publish.sh --version 0.1.0-beta --only r2
#   tools/publish.sh --version 0.1.0-beta --only github
#   tools/publish.sh --version 0.1.0-beta --dry-run
#   tools/publish.sh --version 0.1.0-beta --notes-file notes.md
#
# The environment says where things go:
#
#   R2_BUCKET      the bucket the installers go to (repootter-releases)
#   R2_PUBLIC_URL  the address they are served at (https://releases.repootter.dev)
#   GH_REPO        the GitHub repository (taken from the remote when unset)
#   WRANGLER       the wrangler command (npx --yes wrangler@latest by default)
#
# The version is the one in mygo.config.ts unless --version says otherwise.
set -e

cd "$(dirname "$0")/.."
ROOT=$(pwd)

VERSION=""
ONLY=""
DRY_RUN=""
NOTES_FILE=""

R2_BUCKET="${R2_BUCKET:-repootter-releases}"
R2_PUBLIC_URL="${R2_PUBLIC_URL:-https://releases.repootter.dev}"
R2_FILES_BUCKET="${R2_FILES_BUCKET:-repootter-files}"
WRANGLER="${WRANGLER:-npx --yes wrangler@latest}"

# The record of the versions: one file, and the notes of every release.
RECORD="internal/versions/versions.json"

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
    --only)
      ONLY="$2"
      shift 2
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
      echo "不认识的参数：$1" >&2
      exit 1
      ;;
  esac
done

# The version to publish: the one asked for, or the one in the config.
if [ -z "$VERSION" ]; then
  VERSION=$(sed -n 's/.*version: "\([^"]*\)".*/\1/p' mygo.config.ts | head -1)
fi
if [ -z "$VERSION" ]; then
  echo "mygo.config.ts 里没有版本号，用 --version 指定一个" >&2
  exit 1
fi

case "$ONLY" in
  "" | all) DO_R2=1; DO_GITHUB=1 ;;
  r2) DO_R2=1; DO_GITHUB=0 ;;
  github) DO_R2=0; DO_GITHUB=1 ;;
  *)
    echo "--only 只收 r2、github 或 all" >&2
    exit 1
    ;;
esac

# run does a thing, or only says what it would do.
run() {
  if [ -n "$DRY_RUN" ]; then
    echo "  (dry-run) $*"
  else
    "$@"
  fi
}

# The files to publish: the installers of every platform, and nothing else.
# The bare executables (RepoOtter.exe, repo-otter) are not for people.
artifacts=""
for dir in "$ROOT"/build/*/; do
  [ -d "$dir" ] || continue
  for file in "$dir"*; do
    [ -f "$file" ] || continue
    name=$(basename "$file")
    case "$name" in
      repo-otter-*.dmg | repo-otter-setup-*.exe | repo-otter-*.tar.gz | repo-otter_*.deb | repo-otter-*.rpm)
        artifacts="$artifacts $file"
        ;;
    esac
  done
done

if [ -z "$artifacts" ]; then
  echo "build/ 里没有可发布的产物，先跑 tools/build-all.sh" >&2
  exit 1
fi

echo "== 发布版本 $VERSION"
echo "   产物：$(echo "$artifacts" | wc -w | tr -d ' ') 个"

# The GitHub repository: told, or read from the remote.
if [ -z "$GH_REPO" ]; then
  remote=$(git remote get-url origin 2>/dev/null || true)
  GH_REPO=$(echo "$remote" | sed -e 's#^git@github\.com:##' -e 's#^https://github\.com/##' -e 's#\.git$##')
fi
if [ -z "$GH_REPO" ]; then
  echo "不知道是哪个 GitHub 仓库，用 GH_REPO=owner/name 指定" >&2
  exit 1
fi

# The record of the versions has to know about the version that is
# published, or the app and the website would not show it.
if [ -f "$RECORD" ]; then
  if [ -n "$DRY_RUN" ]; then
    echo "   (dry-run) 把 $VERSION 记进 $RECORD"
  else
    python3 - "$VERSION" "$RECORD" <<'PYREC'
import datetime
import json
import sys

version, path = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8") as f:
    record = json.load(f)

releases = record.get("releases", [])
known = [r for r in releases if r.get("version") == version]
if not known:
    releases.insert(0, {
        "version": version,
        "date": datetime.date.today().isoformat(),
        "notes": {},
    })
    record["releases"] = releases
    with open(path, "w", encoding="utf-8") as f:
        json.dump(record, f, ensure_ascii=False, indent=2)
        f.write("\n")
    print("   版本记录里补上了 " + version + "（更新说明还空着）")
else:
    print("   版本记录里已经有 " + version)


def parts(v):
    v = v.split("-")[0].split("+")[0]
    return [int(p) if p.isdigit() else 0 for p in v.split(".")]


def newer(a, b):
    pa, pb = parts(a), parts(b)
    size = max(len(pa), len(pb))
    pa += [0] * (size - len(pa))
    pb += [0] * (size - len(pb))
    if pa != pb:
        return pa > pb
    return "-" not in a and "-" in b


if record.get("latest") != version and newer(version, record.get("latest", "0.0.0")):
    record["latest"] = version
    with open(path, "w", encoding="utf-8") as f:
        json.dump(record, f, ensure_ascii=False, indent=2)
        f.write("\n")
    print("   最新版本改成 " + version)
PYREC
  fi
fi

# The release notes: the file that was given, or the ones of the record.
NOTES=""
if [ -n "$NOTES_FILE" ]; then
  NOTES="$NOTES_FILE"
elif [ -f "$RECORD" ] && python3 - "$VERSION" "$RECORD" <<'PYNOTES'
import json
import sys

version, path = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8") as f:
    record = json.load(f)
notes = {}
for release in record.get("releases", []):
    if release.get("version") == version:
        notes = release.get("notes") or {}
sys.exit(0 if any(notes.values()) else 1)
PYNOTES
then
  NOTES=$(mktemp)
  python3 - "$VERSION" "$RECORD" "$NOTES" <<'PYBODY'
import json
import sys

version, path, out = sys.argv[1], sys.argv[2], sys.argv[3]
with open(path, encoding="utf-8") as f:
    record = json.load(f)
notes = {}
date = ""
for release in record.get("releases", []):
    if release.get("version") == version:
        notes = release.get("notes") or {}
        date = release.get("date") or ""
# 中文优先，没有中文就用英文。
text = notes.get("zh-CN") or notes.get("en-US") or []
if not text:
    for value in notes.values():
        if value:
            text = value
            break
lines = [f"獭库 RepoOtter {version}", ""]
for note in text:
    lines.append(f"- {note}")
if date:
    lines += ["", f"发布于 {date}。"]
with open(out, "w", encoding="utf-8") as f:
    f.write("\n".join(lines) + "\n")
PYBODY
else
  NOTES=$(mktemp)
  cat >"$NOTES" <<EOF
獭库 RepoOtter $VERSION

扫描本机目录里的项目：名称、占用空间、技术栈、README、目录结构、提交记录。全部在本地完成——不联网、不上传、不调用任何线上服务。

本版包含 macOS（Apple Silicon / Intel）、Windows（x64 / arm64）、Linux（x64 / arm64）六个平台的安装包，另有 .deb 与 .rpm。

安装包同时放在 $R2_PUBLIC_URL ，官网下载区指向该地址。

许可：GNU GPL v3（见仓库 LICENSE）。
EOF
fi

# The content type of each file, so browsers and package managers do not
# have to guess.
content_type() {
  case "$1" in
    *.dmg) echo "application/x-apple-dmg" ;;
    *.exe) echo "application/vnd.microsoft.portable-executable" ;;
    *.tar.gz) echo "application/gzip" ;;
    *.deb) echo "application/vnd.debian.binary-package" ;;
    *.rpm) echo "application/x-rpm" ;;
    *) echo "application/octet-stream" ;;
  esac
}

# ── Cloudflare R2 ──────────────────────────────────────────────
if [ "$DO_R2" = 1 ]; then
  echo
  echo "== 上传到 R2：$R2_BUCKET"
  for file in $artifacts; do
    name=$(basename "$file")
    type=$(content_type "$name")
    # Sometimes the upload hangs halfway. It is tried again once before
    # giving up.
    uploaded=0
    for try in 1 2; do
      if run $WRANGLER r2 object put "$R2_BUCKET/$name" --remote --file "$file" --content-type "$type"; then
        uploaded=1
        break
      fi
      echo "   $name 没有传上去，再试一次"
    done
    if [ "$uploaded" = 0 ]; then
      echo "   $name 传不上去，先停在这里" >&2
      exit 1
    fi
  done
  echo "   下载地址：$R2_PUBLIC_URL/<文件名>"

  # The record of the versions goes to the bucket of the files, so that the
  # website and the app can read it.
  if [ -f "$RECORD" ]; then
    run $WRANGLER r2 object put "$R2_FILES_BUCKET/versions.json" --remote --file "$RECORD" --content-type application/json
  fi
fi

# ── GitHub ────────────────────────────────────────────────────
if [ "$DO_GITHUB" = 1 ]; then
  echo
  echo "== GitHub Release：$GH_REPO v$VERSION"

  # The tag has to be on the remote, or the release would point at nothing.
  if ! git rev-parse -q --verify "refs/tags/v$VERSION" >/dev/null 2>&1; then
    run git tag -a "v$VERSION" -m "$VERSION"
  fi
  if ! git ls-remote --exit-code --tags origin "refs/tags/v$VERSION" >/dev/null 2>&1; then
    run git push origin "v$VERSION"
  fi

  # gh keeps its token in its own config; the shell may point elsewhere.
  GH_CONFIG_DIR="${GH_CONFIG_DIR:-$HOME/.config/gh}"
  export GH_CONFIG_DIR

  assets="$artifacts"
  [ -f "$RECORD" ] && assets="$assets $RECORD"

  if gh release view "v$VERSION" --repo "$GH_REPO" >/dev/null 2>&1; then
    echo "   已有这个 Release，重新上传产物"
    # shellcheck disable=SC2086
    run gh release upload "v$VERSION" $assets --clobber --repo "$GH_REPO"
    run gh release edit "v$VERSION" --notes-file "$NOTES" --repo "$GH_REPO"
  else
    # shellcheck disable=SC2086
    run gh release create "v$VERSION" $assets --title "獭库 RepoOtter $VERSION" --notes-file "$NOTES" --repo "$GH_REPO"
  fi
fi

echo
echo "== 发布完成：v$VERSION"
