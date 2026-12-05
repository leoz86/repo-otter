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
#   WRANGLER       the wrangler command (the one in node_modules by default)
#   GH_RELEASE_ASSETS  what the GitHub release carries: checksums (the
#                      default) or all (the installers too)
#
# The version is the one in mygo.config.ts unless --version says otherwise.
#
# The installers go to R2 only. The GitHub release carries the release
# notes, the record of the versions and the checksums. Putting the
# installers on GitHub as well means sending them up twice — nearly a
# hundred megabytes each time, over a line that is slow on the way up.
set -e

cd "$(dirname "$0")/.."
ROOT=$(pwd)
publish_started=$(date +%s)

VERSION=""
ONLY=""
DRY_RUN=""
NOTES_FILE=""

R2_BUCKET="${R2_BUCKET:-repootter-releases}"
R2_PUBLIC_URL="${R2_PUBLIC_URL:-https://releases.repootter.dev}"
R2_FILES_BUCKET="${R2_FILES_BUCKET:-repootter-files}"
# The files that are replaced under the same name are cached by Cloudflare
# for hours: the record of the versions, the manifests of the update and
# the archives they name. The app would then read an older manifest, and
# download an archive that does not match its signature. A build that
# makes the next release reads those files too, and would make its
# delta from an archive that is not the one the manifest names. They are
# cached for a short time only.
#
# The installers keep the long cache: their names carry the version, so a
# new build never replaces them.
UPDATE_CACHE="${UPDATE_CACHE:-max-age=300}"

# The wrangler command: the one installed in this repository, so that
# every call does not ask the npm registry for the latest version first.
# WRANGLER can still point somewhere else.
WRANGLER_VERSION="4.171.0"
if [ -z "$WRANGLER" ]; then
  if [ -x "$ROOT/node_modules/.bin/wrangler" ]; then
    WRANGLER="$ROOT/node_modules/.bin/wrangler"
  else
    WRANGLER="npx --yes wrangler@$WRANGLER_VERSION"
  fi
fi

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

# megabytes of a file, one decimal.
mb_of() {
  size=$(wc -c <"$1" | tr -d ' ')
  awk -v b="$size" 'BEGIN { printf "%.1f\n", b / 1048576 }'
}

# size_of a file, in the unit that says something.
size_of() {
  size=$(wc -c <"$1" | tr -d ' ')
  awk -v b="$size" 'BEGIN {
    if (b < 1048576) printf "%.0f KB", b / 1024
    else printf "%.1f MB", b / 1048576
  }'
}

# while_uploading keeps a clock running under the line that is being
# uploaded. Without it a slow uplink looks like a command that has hung,
# and there is no telling whether anything is still happening.
while_uploading() {
  pid=$1
  since=$2
  log=$3
  if [ -t 1 ]; then
    while kill -0 "$pid" 2>/dev/null; do
      printf '\r         %ss   ' $(( $(date +%s) - since ))
      sleep 1
    done
    printf '\r\033[K'
  fi
  if wait "$pid"; then
    return 0
  fi
  echo "         没有传上去："
  sed -e 's/^/         | /' "$log"
  return 1
}

# put_remote uploads one file to a bucket, and says how big it is and how
# long it took, so that the progress is visible file by file.
#
# The sixth argument is the Cache-Control header. Cloudflare caches an
# object under its name for hours, so a file that is replaced under the
# same name (a new build of the same version) would still be served from
# the cache for a while. The files of the update are replaced on every
# release, so they are cached for a short time only.
put_remote() {
  bucket=$1
  key=$2
  file=$3
  type=$4
  label=$5
  cache=$6
  printf '   %s %s（%s）\n' "$label" "$key" "$(size_of "$file")"
  cache_arg=""
  [ -n "$cache" ] && cache_arg="--cache-control $cache"
  if [ -n "$DRY_RUN" ]; then
    echo "     (dry-run) $WRANGLER r2 object put $bucket/$key --remote --file $file --content-type $type $cache_arg"
    return 0
  fi
  log=$(mktemp)
  since=$(date +%s)
  # shellcheck disable=SC2086
  $WRANGLER r2 object put "$bucket/$key" --remote --file "$file" --content-type "$type" $cache_arg >"$log" 2>&1 &
  if while_uploading $! "$since" "$log"; then
    took=$(( $(date +%s) - since ))
    [ "$took" -lt 1 ] && took=1
    printf '         完成，%ss（%s MB/s）\n' "$took" "$(awk -v m="$(mb_of "$file")" -v s="$took" 'BEGIN { printf "%.1f", m / s }')"
    rm -f "$log"
    return 0
  fi
  rm -f "$log"
  return 1
}

# The files to publish: the installers of this version, and nothing else.
# The bare executables (RepoOtter.exe, repo-otter) are not for people, and
# the leftovers of an older version in build/ stay where they are.
#
# The .deb and the .rpm write the version with a ~ where the version has
# a -.
tilde_version=$(printf '%s' "$VERSION" | tr '-' '~')
artifacts=""
for file in \
  "$ROOT"/build/*/repo-otter-"$VERSION"-*.dmg \
  "$ROOT"/build/*/repo-otter-setup-"$VERSION"-*.exe \
  "$ROOT"/build/*/repo-otter-"$VERSION"-linux-*.tar.gz \
  "$ROOT"/build/*/repo-otter_"$tilde_version"_*.deb \
  "$ROOT"/build/*/repo-otter-"$tilde_version"-*.rpm
do
  [ -f "$file" ] || continue
  artifacts="$artifacts $file"
done
artifacts="${artifacts# }"

if [ -z "$artifacts" ]; then
  echo "build/ 里没有 $VERSION 的可发布产物，先跑 tools/build-all.sh" >&2
  exit 1
fi

# 自更新的文件：各平台的 update-<platform>.json 清单，清单里指名的签名
# 归档，以及增量更新用的 .delta。装了旧版的 app 从这里取这些文件来更新
# 自己，所以它们传到 static.repootter.dev（repootter-files 桶）。
#
# 那个域名配了 CORS，WebView 里的 fetch 才拿得到清单；GitHub Release 的
# 资产不带 CORS 头，浏览器会拦掉。
#
# 只有构建时带了私钥（MYGO_UPDATER_PRIVATE_KEY）才会有这些文件。
update_files=""
for file in \
  "$ROOT"/build/*/update-*.json \
  "$ROOT"/build/*/repo-otter-"$VERSION"-*.tar.gz \
  "$ROOT"/build/*/*.delta
do
  [ -f "$file" ] || continue
  update_files="$update_files $file"
done
update_files="${update_files# }"

# The checksums of the files: SHA256SUMS, MD5SUMS, and a machine-readable
# release.json manifest so the website can read the latest version, file
# sizes, and MD5/SHA256 checksums dynamically without hardcoding them.
SUMS_DIR=$(mktemp -d)
SUMS="$SUMS_DIR/SHA256SUMS"
MD5_SUMS="$SUMS_DIR/MD5SUMS"
RELEASE_MANIFEST="$SUMS_DIR/release.json"
python3 - "$VERSION" "$SUMS" "$MD5_SUMS" "$RELEASE_MANIFEST" $artifacts <<'PYSUM'
import datetime
import hashlib
import json
import os
import sys

version, sha_out, md5_out, manifest_out = sys.argv[1:5]
paths = sys.argv[5:]

sha_lines = []
md5_lines = []
files = {}

def classify(name):
    if name.endswith("-arm64.dmg"):
        return "mac-arm"
    if name.endswith("-amd64.dmg"):
        return "mac-intel"
    if name.endswith("-amd64.exe"):
        return "win-x64"
    if name.endswith("-arm64.exe"):
        return "win-arm64"
    if name.endswith("-linux-amd64.tar.gz"):
        return "linux-x64"
    if name.endswith("-linux-arm64.tar.gz"):
        return "linux-arm64"
    if name.endswith("_amd64.deb"):
        return "linux-deb-x64"
    if name.endswith("_arm64.deb"):
        return "linux-deb-arm64"
    if name.endswith(".x86_64.rpm"):
        return "linux-rpm-x64"
    if name.endswith(".aarch64.rpm"):
        return "linux-rpm-arm64"
    return None

def human_mb(size):
    return f"{size / 1048576:.1f} MB"

for path in paths:
    sha = hashlib.sha256()
    md5 = hashlib.md5()
    size = 0
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1024 * 1024), b""):
            sha.update(chunk)
            md5.update(chunk)
            size += len(chunk)
    name = os.path.basename(path)
    sha_hex = sha.hexdigest()
    md5_hex = md5.hexdigest()
    sha_lines.append(f"{sha_hex}  {name}")
    md5_lines.append(f"{md5_hex}  {name}")
    key = classify(name)
    if key:
        files[key] = {
            "file": name,
            "bytes": size,
            "size": human_mb(size),
            "md5": md5_hex,
            "sha256": sha_hex,
        }

with open(sha_out, "w", encoding="utf-8") as f:
    f.write("\n".join(sha_lines) + "\n")
with open(md5_out, "w", encoding="utf-8") as f:
    f.write("\n".join(md5_lines) + "\n")
with open(manifest_out, "w", encoding="utf-8") as f:
    json.dump(
        {
            "version": version,
            "date": datetime.date.today().isoformat(),
            "files": files,
        },
        f,
        ensure_ascii=False,
        indent=2,
    )
    f.write("\n")
PYSUM

echo "== 发布版本 $VERSION"
count=$(echo "$artifacts" | wc -w | tr -d ' ')
total_mb=$(for f in $artifacts; do mb_of "$f"; done | awk '{ s += $1 } END { printf "%.1f", s }')
echo "   产物：$count 个，共 $total_mb MB"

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
    # The manifest of the update: the app reads it as JSON.
    update-*.json) echo "application/json" ;;
    *.delta) echo "application/octet-stream" ;;
    *) echo "application/octet-stream" ;;
  esac
}

# ── Cloudflare R2 ──────────────────────────────────────────────
if [ "$DO_R2" = 1 ]; then
  echo
  echo "== 上传到 R2：${R2_BUCKET}（$count 个文件，共 $total_mb MB）"
  r2_started=$(date +%s)
  index=0
  for file in $artifacts; do
    index=$((index + 1))
    name=$(basename "$file")
    type=$(content_type "$name")
    # Sometimes the upload hangs halfway. It is tried again once before
    # giving up.
    uploaded=0
    for try in 1 2; do
      if put_remote "$R2_BUCKET" "$name" "$file" "$type" "[$index/$count]"; then
        uploaded=1
        break
      fi
      echo "         $name 没有传上去，再试一次"
    done
    if [ "$uploaded" = 0 ]; then
      echo "   $name 传不上去，先停在这里" >&2
      exit 1
    fi
  done
  echo "   下载地址：$R2_PUBLIC_URL/<文件名>"

  # The checksums go next to the files, in the releases bucket AND in the
  # CORS-enabled files bucket so the website can read MD5SUMS / release.json.
  put_remote "$R2_BUCKET" "SHA256SUMS" "$SUMS" "text/plain" "[--]" "$UPDATE_CACHE"
  put_remote "$R2_BUCKET" "MD5SUMS" "$MD5_SUMS" "text/plain" "[--]" "$UPDATE_CACHE"
  put_remote "$R2_FILES_BUCKET" "SHA256SUMS" "$SUMS" "text/plain" "[--]" "$UPDATE_CACHE"
  put_remote "$R2_FILES_BUCKET" "MD5SUMS" "$MD5_SUMS" "text/plain" "[--]" "$UPDATE_CACHE"
  put_remote "$R2_FILES_BUCKET" "release.json" "$RELEASE_MANIFEST" "application/json" "[--]" "$UPDATE_CACHE"

  # The record of the versions goes to the bucket of the files, so that the
  # website and the app can read it.
  if [ -f "$RECORD" ]; then
    put_remote "$R2_FILES_BUCKET" "versions.json" "$RECORD" "application/json" "[--]" "$UPDATE_CACHE"
  fi

  # The files of the update go there as well: the app takes the manifest
  # of its platform from that bucket, and the archive the manifest names
  # from the same place.
  if [ -n "$update_files" ]; then
    echo "   自更新文件：$(echo "$update_files" | wc -w | tr -d ' ') 个"
    for file in $update_files; do
      name=$(basename "$file")
      type=$(content_type "$name")
      uploaded=0
      for try in 1 2; do
        if put_remote "$R2_FILES_BUCKET" "$name" "$file" "$type" "[--]" "$UPDATE_CACHE"; then
          uploaded=1
          break
        fi
        echo "         $name 没有传上去，再试一次"
      done
      if [ "$uploaded" = 0 ]; then
        echo "   $name 传不上去，先停在这里" >&2
        exit 1
      fi
    done
  else
    echo "   没有自更新文件：这一版不能自己更新（构建时缺 MYGO_UPDATER_PRIVATE_KEY？）" >&2
  fi

  echo "   R2 传完了，用了 $(( $(date +%s) - r2_started ))s"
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

  # The GitHub release carries the notes, the record of the versions and
  # the checksums. The installers stay on R2, unless they are asked for
  # here as well (GH_RELEASE_ASSETS=all). The files of the update are on
  # R2 too: the app fetches the manifest of its platform from there.
  assets=""
  if [ "${GH_RELEASE_ASSETS:-checksums}" = "all" ]; then
    assets="$artifacts"
  fi
  [ -f "$RECORD" ] && assets="$assets $RECORD"
  [ -n "$SUMS" ] && assets="$assets $SUMS"
  [ -n "$MD5_SUMS" ] && assets="$assets $MD5_SUMS"

  if gh release view "v$VERSION" --repo "$GH_REPO" >/dev/null 2>&1; then
    echo "   已有这个 Release，重新上传产物"
    # shellcheck disable=SC2086
    run gh release upload "v$VERSION" $assets --clobber --repo "$GH_REPO"
    run gh release edit "v$VERSION" --notes-file "$NOTES" --repo "$GH_REPO"
  else
    # shellcheck disable=SC2086
    run gh release create "v$VERSION" $assets --title "獭库 RepoOtter $VERSION" --notes-file "$NOTES" --repo "$GH_REPO"
  fi

  # The installers that an earlier release still carries are taken off.
  # They are on R2 now, and GitHub would keep them forever.
  if [ "${GH_RELEASE_ASSETS:-checksums}" != "all" ]; then
    for asset in $(gh release view "v$VERSION" --repo "$GH_REPO" --json assets --jq '.assets[].name' 2>/dev/null); do
      case "$asset" in
        repo-otter-*.dmg | repo-otter-setup-*.exe | repo-otter-*.tar.gz | repo-otter_*.deb | repo-otter-*.rpm)
          echo "   从 GitHub 上撤下 ${asset}（R2 上有）"
          run gh release delete-asset "v$VERSION" "$asset" --repo "$GH_REPO" --yes
          ;;
      esac
    done
  fi
fi

echo
echo "== 发布完成：v$VERSION（用了 $(( $(date +%s) - publish_started ))s）"
