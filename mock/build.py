#!/usr/bin/env python3
"""Write the demo dataset of RepoOtter: a whole machine that is not the
user's one. Everything in it is made up, so that the app and the website
may show it without telling anything about the real machine."""

import json
import os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, "mock", "state.json")

NOW = "2026-11-28T09:30:00Z"

MB = 1024 * 1024
GB = 1024 * MB


def project(
    path,
    name,
    root,
    size,
    remote="",
    host="",
    owner="",
    branch="",
    lang="TypeScript",
    langs=None,
    ecosystem="",
    stack=None,
    manifests=None,
    modified="2026-11-20T10:00:00Z",
    last_file="2026-11-24T18:00:00Z",
    tags=None,
    manual_tags=None,
    ai_models=None,
    files=120,
    name_source="git",
):
    source, dep, build, vcs, ide, cache = size
    total = source + dep + build + vcs + ide + cache
    return {
        "path": path,
        "name": name,
        "nameSource": name_source,
        "remote": remote,
        "remoteWeb": f"https://{host}/{owner}/{name}" if host and owner else "",
        "host": host,
        "owner": owner,
        "branch": branch,
        "hasGit": bool(remote),
        "sourceSize": source,
        "depSize": dep,
        "buildSize": build,
        "vcsSize": vcs,
        "ideSize": ide,
        "cacheSize": cache,
        "totalSize": total,
        "goCacheSize": 0,
        "fileCount": files,
        "primaryLang": lang,
        "languages": langs
        or [{"name": lang, "files": files, "size": source, "color": "#3178C6"}],
        "ecosystem": ecosystem,
        "stack": stack or [],
        "manifests": manifests or [],
        "readme": "",
        "readmeName": "",
        "readmeTitle": "",
        "depGroups": [],
        "tags": tags or [],
        "manualTags": manual_tags or [],
        "autoTags": [t for t in (tags or []) if t not in (manual_tags or [])],
        "offTags": [],
        "modified": modified,
        "lastFile": last_file,
        "aiModels": ai_models or [],
        "aiModelSize": sum(m["size"] for m in (ai_models or [])),
    }


WORKSPACE = "/Users/ada/Workspace"
ARCHIVE = "/Users/ada/Archive"

PROJECTS = [
    # -- the folder that is worked in every day --------------------------------
    project(
        f"{WORKSPACE}/aurora-web",
        "aurora-web",
        WORKSPACE,
        (18 * MB, 420 * MB, 260 * MB, 92 * MB, 2 * MB, 3 * MB),
        remote="git@github.com:ada/aurora-web.git",
        host="github.com",
        owner="ada",
        branch="main",
        lang="TypeScript",
        langs=[
            {"name": "TypeScript", "files": 4200, "size": 13 * MB, "color": "#3178C6"},
            {"name": "CSS", "files": 900, "size": 3 * MB, "color": "#663399"},
        ],
        ecosystem="Node.js",
        stack=["React", "Vite", "Tailwind", "Playwright"],
        manifests=["package.json"],
        files=9800,
        modified="2026-11-27T21:40:00Z",
        last_file="2026-11-27T21:40:00Z",
        tags=["个人项目"],
    ),
    project(
        f"{WORKSPACE}/aurora-api",
        "aurora-api",
        WORKSPACE,
        (4 * MB, 186 * MB, 12 * MB, 31 * MB, 1 * MB, 400 * 1024),
        remote="git@github.com:acme/aurora-api.git",
        host="github.com",
        owner="acme",
        branch="main",
        lang="Go",
        langs=[{"name": "Go", "files": 980, "size": 3 * MB, "color": "#00ADD8"}],
        ecosystem="Go",
        stack=["Go", "Gin", "PostgreSQL", "Redis"],
        manifests=["go.mod"],
        files=1420,
        modified="2026-11-26T09:12:00Z",
        last_file="2026-11-26T18:03:00Z",
        tags=["公司项目"],
    ),
    project(
        f"{WORKSPACE}/cosmos-mobile",
        "cosmos-mobile",
        WORKSPACE,
        (24 * MB, 340 * MB, 180 * MB, 120 * MB, 2 * MB, 1 * MB),
        remote="git@gitlab.com:acme/cosmos-mobile.git",
        host="gitlab.com",
        owner="acme",
        branch="develop",
        lang="Dart",
        langs=[{"name": "Dart", "files": 2100, "size": 18 * MB, "color": "#00B4AB"}],
        ecosystem="Flutter",
        stack=["Flutter", "Dart", "Riverpod"],
        manifests=["pubspec.yaml"],
        files=5200,
        modified="2026-11-18T14:20:00Z",
        last_file="2026-11-25T11:02:00Z",
        tags=["公司项目"],
    ),
    project(
        f"{WORKSPACE}/atlas-dashboard",
        "atlas-dashboard",
        WORKSPACE,
        (6 * MB, 88 * MB, 34 * MB, 22 * MB, 1 * MB, 500 * 1024),
        remote="https://gitee.com/ada/atlas-dashboard.git",
        host="gitee.com",
        owner="ada",
        branch="main",
        lang="TypeScript",
        langs=[{"name": "TypeScript", "files": 1800, "size": 5 * MB, "color": "#3178C6"}],
        ecosystem="Node.js",
        stack=["Vue", "Vite", "ECharts"],
        manifests=["package.json"],
        files=3100,
        modified="2026-11-22T16:05:00Z",
        last_file="2026-11-22T16:05:00Z",
        tags=["个人项目"],
    ),
    project(
        f"{WORKSPACE}/data-pipeline",
        "data-pipeline",
        WORKSPACE,
        (2 * MB, 96 * MB, 8 * MB, 14 * MB, 600 * 1024, 200 * 1024),
        remote="git@github.com:acme/data-pipeline.git",
        host="github.com",
        owner="acme",
        branch="main",
        lang="Python",
        langs=[{"name": "Python", "files": 760, "size": 1 * MB, "color": "#3572A5"}],
        ecosystem="Python",
        stack=["Python", "Airflow", "DuckDB"],
        manifests=["requirements.txt"],
        files=980,
        modified="2026-11-19T10:30:00Z",
        last_file="2026-11-23T08:44:00Z",
        tags=["公司项目"],
    ),
    project(
        f"{WORKSPACE}/lumen-cli",
        "lumen-cli",
        WORKSPACE,
        (3 * MB, 64 * MB, 12 * MB, 18 * MB, 400 * 1024, 200 * 1024),
        remote="git@github.com:ada/lumen-cli.git",
        host="github.com",
        owner="ada",
        branch="main",
        lang="Rust",
        langs=[{"name": "Rust", "files": 1200, "size": 2 * MB, "color": "#DEA584"}],
        ecosystem="Rust",
        stack=["Rust", "Clap", "Tokio"],
        manifests=["Cargo.toml"],
        files=1600,
        modified="2026-11-15T09:00:00Z",
        last_file="2026-11-21T17:26:00Z",
        tags=["个人项目"],
    ),
    project(
        f"{WORKSPACE}/vega-design",
        "vega-design",
        WORKSPACE,
        (2 * MB, 12 * MB, 2 * MB, 4 * MB, 300 * 1024, 100 * 1024),
        remote="https://gitee.com/ada/vega-design.git",
        host="gitee.com",
        owner="ada",
        branch="main",
        lang="TypeScript",
        langs=[{"name": "TypeScript", "files": 420, "size": 1 * MB, "color": "#3178C6"}],
        ecosystem="Node.js",
        stack=["TypeScript", "Storybook"],
        manifests=["package.json"],
        files=640,
        modified="2026-11-12T13:40:00Z",
        last_file="2026-11-16T12:00:00Z",
        tags=["个人项目"],
    ),
    project(
        f"{WORKSPACE}/aurora-lab",
        "aurora-lab",
        WORKSPACE,
        (3 * GB, 0, 0, 0, 0, 0),
        lang="Python",
        langs=[{"name": "Python", "files": 40, "size": 900 * 1024, "color": "#3572A5"}],
        ecosystem="Python",
        stack=["Python", "PyTorch"],
        manifests=["requirements.txt"],
        files=46,
        name_source="folder",
        modified="2025-06-11T10:00:00Z",
        last_file="2025-06-11T10:00:00Z",
        ai_models=[
            {
                "name": "qwen3-8b.gguf",
                "path": f"{WORKSPACE}/aurora-lab/qwen3-8b.gguf",
                "size": 3 * GB,
                "format": "GGUF",
            }
        ],
    ),
    project(
        f"{WORKSPACE}/notes-cli",
        "notes-cli",
        WORKSPACE,
        (400 * 1024, 0, 0, 0, 0, 0),
        lang="Shell",
        langs=[{"name": "Shell", "files": 18, "size": 200 * 1024, "color": "#89e051"}],
        ecosystem="Shell",
        stack=["Shell"],
        manifests=[],
        files=18,
        name_source="folder",
        modified="2026-06-02T08:00:00Z",
        last_file="2026-06-02T08:00:00Z",
    ),
    # -- the folder that is put away -------------------------------------------
    project(
        f"{ARCHIVE}/aurora-web",
        "aurora-web",
        ARCHIVE,
        (17 * MB, 390 * MB, 210 * MB, 88 * MB, 2 * MB, 2 * MB),
        remote="git@github.com:ada/aurora-web.git",
        host="github.com",
        owner="ada",
        branch="release",
        lang="TypeScript",
        langs=[{"name": "TypeScript", "files": 3900, "size": 12 * MB, "color": "#3178C6"}],
        ecosystem="Node.js",
        stack=["React", "Vite"],
        manifests=["package.json"],
        files=9100,
        modified="2026-03-02T11:00:00Z",
        last_file="2026-03-02T11:00:00Z",
        tags=["个人项目"],
    ),
    project(
        f"{ARCHIVE}/prism-docs",
        "prism-docs",
        ARCHIVE,
        (1200 * 1024, 4 * MB, 1 * MB, 3 * MB, 200 * 1024, 0),
        remote="git@github.com:acme/prism-docs.git",
        host="github.com",
        owner="acme",
        branch="main",
        lang="Markdown",
        langs=[{"name": "Markdown", "files": 320, "size": 900 * 1024, "color": "#083fa1"}],
        ecosystem="",
        stack=["Markdown", "VitePress"],
        manifests=["package.json"],
        files=520,
        modified="2026-01-08T09:00:00Z",
        last_file="2026-05-02T09:00:00Z",
        tags=["公司项目"],
    ),
    project(
        f"{ARCHIVE}/old-etl",
        "old-etl",
        ARCHIVE,
        (4 * MB, 120 * MB, 0, 26 * MB, 400 * 1024, 200 * 1024),
        remote="git@github.com:acme/old-etl.git",
        host="github.com",
        owner="acme",
        branch="master",
        lang="Python",
        langs=[{"name": "Python", "files": 640, "size": 2 * MB, "color": "#3572A5"}],
        ecosystem="Python",
        stack=["Python", "Pandas"],
        manifests=["requirements.txt"],
        files=860,
        modified="2024-01-08T09:00:00Z",
        last_file="2024-01-08T09:00:00Z",
        tags=["公司项目"],
    ),
    project(
        f"{ARCHIVE}/vue-starter",
        "vue-starter",
        ARCHIVE,
        (1 * MB, 30 * MB, 2 * MB, 8 * MB, 200 * 1024, 0),
        remote="git@github.com:vuejs/vue-starter.git",
        host="github.com",
        owner="vuejs",
        branch="main",
        lang="TypeScript",
        langs=[{"name": "TypeScript", "files": 320, "size": 700 * 1024, "color": "#3178C6"}],
        ecosystem="Node.js",
        stack=["Vue", "Vite"],
        manifests=["package.json"],
        files=420,
        modified="2026-02-11T09:00:00Z",
        last_file="2026-02-11T09:00:00Z",
        tags=["开源项目"],
    ),
    project(
        f"{ARCHIVE}/rustlings",
        "rustlings",
        ARCHIVE,
        (6 * MB, 20 * MB, 0, 40 * MB, 0, 0),
        remote="git@github.com:rust-lang/rustlings.git",
        host="github.com",
        owner="rust-lang",
        branch="main",
        lang="Rust",
        langs=[{"name": "Rust", "files": 2400, "size": 4 * MB, "color": "#DEA584"}],
        ecosystem="Rust",
        stack=["Rust", "Cargo"],
        manifests=["Cargo.toml"],
        files=2600,
        modified="2025-12-20T09:00:00Z",
        last_file="2026-04-18T09:00:00Z",
        tags=["开源项目"],
    ),
]

TAGS = [
    {"name": "个人项目", "color": "#6366f1", "icon": "user"},
    {"name": "公司项目", "color": "#f59e0b", "icon": "briefcase"},
    {"name": "开源项目", "color": "#10b981", "icon": "globe"},
    {"name": "实验", "color": "#ec4899", "icon": "flask-conical"},
]

RULES = [
    {
        "id": "rule-company",
        "tag": "公司项目",
        "field": "owner",
        "patterns": ["acme"],
        "enabled": True,
        "matches": 0,
    },
    {
        "id": "rule-personal",
        "tag": "个人项目",
        "field": "owner",
        "patterns": ["ada"],
        "enabled": True,
        "matches": 0,
    },
    {
        "id": "rule-open",
        "tag": "开源项目",
        "field": "remote",
        "patterns": ["github.com/vuejs", "github.com/rust-lang"],
        "enabled": True,
        "matches": 0,
    },
]

CACHES = [
    {"key": "npm", "path": "/Users/ada/.npm", "size": 1_240_000_000, "files": 41_200, "exists": True},
    {"key": "go", "path": "/Users/ada/go/pkg/mod", "size": 860_000_000, "files": 22_400, "exists": True},
    {"key": "gradle", "path": "/Users/ada/.gradle/caches", "size": 512_000_000, "files": 9_800, "exists": True},
    {"key": "pip", "path": "/Users/ada/Library/Caches/pip", "size": 96_000_000, "files": 3_100, "exists": True},
    {"key": "xcode", "path": "/Users/ada/Library/Developer/Xcode/DerivedData", "size": 38_000_000, "files": 1_900, "exists": True},
    {"key": "bun", "path": "/Users/ada/.bun/install/cache", "size": 21_000_000, "files": 1_200, "exists": True},
]

BIG_FILES = [
    {
        "path": f"{WORKSPACE}/aurora-lab/qwen3-8b.gguf",
        "name": "qwen3-8b.gguf",
        "size": 3 * GB,
        "project": "aurora-lab",
        "root": WORKSPACE,
    },
    {
        "path": f"{WORKSPACE}/aurora-web/node_modules/next/dist/compiled/webpack/bundle.js",
        "name": "bundle.js",
        "size": 42 * MB,
        "project": "aurora-web",
        "root": WORKSPACE,
    },
    {
        "path": f"{WORKSPACE}/aurora-web/.next/cache/webpack/9f2a.pack",
        "name": "9f2a.pack",
        "size": 28 * MB,
        "project": "aurora-web",
        "root": WORKSPACE,
    },
    {
        "path": f"{ARCHIVE}/aurora-web/.git/objects/pack/pack-8f2.pack",
        "name": "pack-8f2.pack",
        "size": 22 * MB,
        "project": "aurora-web",
        "root": ARCHIVE,
    },
    {
        "path": f"{WORKSPACE}/cosmos-mobile/.pub-cache/hosted/pub.dev/isar-3.1.0+1.tar.gz",
        "name": "isar-3.1.0+1.tar.gz",
        "size": 9 * MB,
        "project": "cosmos-mobile",
        "root": WORKSPACE,
    },
]


def folder_analysis(root):
    """What the folder holds, the way the scan works it out."""
    entries = []
    for p in PROJECTS:
        if p["path"].startswith(root + "/"):
            entries.append(
                {
                    "name": p["name"],
                    "path": p["path"],
                    "size": p["totalSize"],
                    "isProject": True,
                    "files": p["fileCount"],
                }
            )
    # A plain folder that holds no project.
    entries.append(
        {
            "name": "scratch",
            "path": f"{root}/scratch",
            "size": 18 * MB,
            "isProject": False,
            "files": 240,
        }
    )
    entries.sort(key=lambda e: -e["size"])
    total = sum(e["size"] for e in entries)
    return {
        "path": root,
        "name": os.path.basename(root),
        "total": total,
        "entries": entries,
        "byCategory": [],
        "byLanguage": [],
    }


def main():
    scans = {}
    for root in (WORKSPACE, ARCHIVE):
        projects = [p for p in PROJECTS if p["path"].startswith(root + "/")]
        scans[root] = {
            "path": root,
            "scannedAt": NOW,
            "duration": 4200,
            "projects": projects,
            "folder": folder_analysis(root),
        }

    state = {
        "roots": [WORKSPACE, ARCHIVE],
        "tags": TAGS,
        "projectTags": {},
        "tagOff": {},
        "rules": RULES,
        "maxDepth": 4,
        "scans": scans,
        "lang": "zh-CN",
        "theme": "light",
        "sidebar": True,
    }

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w") as f:
        json.dump(
            {"state": state, "caches": CACHES, "bigFiles": BIG_FILES},
            f,
            ensure_ascii=False,
            indent=2,
        )
    print(f"wrote {OUT}")


if __name__ == "__main__":
    main()
