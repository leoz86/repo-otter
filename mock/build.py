#!/usr/bin/env python3
"""Write the 0.2.0-beta demo dataset of RepoOtter: a synthetic developer machine
showcasing every feature (dependency index, Git Worktree, read-only health check,
safe Trash cleanable directories, system caches with CLI commands, terminals &
custom openers, root excludes, notes, pins, and AI model detection)."""

import json
import os

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
OUT = os.path.join(ROOT, "mock", "state.json")

NOW = "2026-12-05T09:30:00Z"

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
    dependencies=None,
    modified="2026-12-03T10:00:00Z",
    last_file="2026-12-04T18:00:00Z",
    tags=None,
    manual_tags=None,
    ai_models=None,
    files=120,
    name_source="git",
    is_worktree=False,
    worktree_main="",
    git_email="",
    env_files=None,
    note="",
    pinned=False,
    last_opened="",
    state=None,
    dep_groups=None,
    go_cache_size=0,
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
        "hasGit": bool(remote or branch),
        "sourceSize": source,
        "depSize": dep,
        "buildSize": build,
        "vcsSize": vcs,
        "ideSize": ide,
        "cacheSize": cache,
        "totalSize": total,
        "goCacheSize": go_cache_size,
        "fileCount": files,
        "primaryLang": lang,
        "languages": langs
        or [{"name": lang, "files": files, "size": source, "color": "#3178C6"}],
        "ecosystem": ecosystem,
        "stack": stack or [],
        "manifests": manifests or [],
        "dependencies": dependencies or [],
        "isWorktree": is_worktree,
        "worktreeMain": worktree_main,
        "gitEmail": git_email,
        "envFiles": env_files or [],
        "readme": "",
        "readmeName": "README.md",
        "readmeTitle": name,
        "depGroups": dep_groups or [],
        "tags": tags or [],
        "manualTags": manual_tags or [],
        "autoTags": [t for t in (tags or []) if t not in (manual_tags or [])],
        "offTags": [],
        "modified": modified,
        "lastFile": last_file,
        "aiModels": ai_models or [],
        "aiModelSize": sum(m["size"] for m in (ai_models or [])),
        "note": note,
        "pinned": pinned,
        "lastOpened": last_opened,
        "state": state,
    }


WORKSPACE = "/Users/ada/Workspace"
ARCHIVE = "/Users/ada/Archive"

PROJECTS = [
    # -- Workspace (daily work) ------------------------------------------------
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
            {"name": "HTML", "files": 120, "size": 2 * MB, "color": "#e34c26"},
        ],
        ecosystem="Node.js",
        stack=["React", "Next.js", "Tailwind CSS", "Playwright"],
        manifests=["package.json"],
        dependencies=[
            "next",
            "react",
            "react-dom",
            "tailwindcss",
            "typescript",
            "zod",
            "lucide-react",
            "@playwright/test",
            "vitest",
        ],
        files=9800,
        modified="2026-12-05T08:40:00Z",
        last_file="2026-12-05T08:40:00Z",
        tags=["个人项目"],
        git_email="ada@personal.dev",
        env_files=[".env.local", ".env.production"],
        note="主站与控制台前端，发布走 release/v2 分支",
        pinned=True,
        last_opened="2026-12-05T08:50:00Z",
        state={
            "path": f"{WORKSPACE}/aurora-web",
            "hasGit": True,
            "branch": "main",
            "dirty": True,
            "changed": 4,
            "untracked": 2,
            "unpushed": 1,
            "behind": 0,
            "noRemote": False,
            "lastCommit": "2026-12-05T08:20:00Z",
            "lastCommitMessage": "feat: add command palette & dependency filter",
            "checkedAt": NOW,
        },
        dep_groups=[
            {"class": "deps", "tool": "node", "size": 420 * MB, "count": 2, "path": f"{WORKSPACE}/aurora-web/node_modules"},
            {"class": "build", "tool": "nextjs", "size": 260 * MB, "count": 1, "path": f"{WORKSPACE}/aurora-web/.next"},
            {"class": "vcs", "tool": "git", "size": 92 * MB, "count": 1, "path": f"{WORKSPACE}/aurora-web/.git"},
        ],
    ),
    project(
        f"{WORKSPACE}/aurora-web-wt-auth",
        "aurora-web",
        WORKSPACE,
        (18 * MB, 210 * MB, 48 * MB, 0, 1 * MB, 1 * MB),
        remote="git@github.com:ada/aurora-web.git",
        host="github.com",
        owner="ada",
        branch="feat/passkey-auth",
        lang="TypeScript",
        langs=[
            {"name": "TypeScript", "files": 4210, "size": 14 * MB, "color": "#3178C6"},
            {"name": "CSS", "files": 900, "size": 3 * MB, "color": "#663399"},
        ],
        ecosystem="Node.js",
        stack=["React", "Next.js", "Tailwind CSS"],
        manifests=["package.json"],
        dependencies=["next", "react", "react-dom", "tailwindcss", "zod"],
        files=6400,
        modified="2026-12-04T22:15:00Z",
        last_file="2026-12-04T22:15:00Z",
        tags=["个人项目"],
        is_worktree=True,
        worktree_main=f"{WORKSPACE}/aurora-web",
        git_email="ada@personal.dev",
        env_files=[".env.local"],
        note="Passkey 登录特性分支的并行 Worktree（不计入重复克隆）",
        last_opened="2026-12-04T22:20:00Z",
        state={
            "path": f"{WORKSPACE}/aurora-web-wt-auth",
            "hasGit": True,
            "branch": "feat/passkey-auth",
            "dirty": True,
            "changed": 2,
            "untracked": 1,
            "unpushed": 3,
            "behind": 0,
            "noRemote": False,
            "lastCommit": "2026-12-04T22:10:00Z",
            "lastCommitMessage": "wip: webauthn challenge verification",
            "checkedAt": NOW,
        },
        dep_groups=[
            {"class": "deps", "tool": "node", "size": 210 * MB, "count": 1, "path": f"{WORKSPACE}/aurora-web-wt-auth/node_modules"},
            {"class": "build", "tool": "nextjs", "size": 48 * MB, "count": 1, "path": f"{WORKSPACE}/aurora-web-wt-auth/.next"},
        ],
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
        stack=["Gin", "PostgreSQL", "Redis", "Docker"],
        manifests=["go.mod", "Dockerfile"],
        dependencies=[
            "github.com/gin-gonic/gin",
            "github.com/redis/go-redis/v9",
            "github.com/lib/pq",
            "go.uber.org/zap",
        ],
        files=1420,
        modified="2026-12-04T19:12:00Z",
        last_file="2026-12-04T19:12:00Z",
        tags=["公司项目"],
        git_email="ada@acme.io",
        env_files=[".env"],
        note="核心网关服务，生产环境部署于 Kubernetes",
        pinned=True,
        last_opened="2026-12-05T07:45:00Z",
        go_cache_size=312 * MB,
        state={
            "path": f"{WORKSPACE}/aurora-api",
            "hasGit": True,
            "branch": "main",
            "dirty": False,
            "changed": 0,
            "untracked": 0,
            "unpushed": 0,
            "behind": 2,
            "noRemote": False,
            "lastCommit": "2026-12-04T18:03:00Z",
            "lastCommitMessage": "perf: reduce redis pipeline allocations",
            "checkedAt": NOW,
        },
        dep_groups=[
            {"class": "vcs", "tool": "git", "size": 31 * MB, "count": 1, "path": f"{WORKSPACE}/aurora-api/.git"},
        ],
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
        dependencies=["flutter_riverpod", "dio", "go_router", "freezed"],
        files=5200,
        modified="2026-11-28T14:20:00Z",
        last_file="2026-12-01T11:02:00Z",
        tags=["公司项目"],
        git_email="ada@acme.io",
        state={
            "path": f"{WORKSPACE}/cosmos-mobile",
            "hasGit": True,
            "branch": "develop",
            "dirty": False,
            "changed": 0,
            "untracked": 0,
            "unpushed": 0,
            "behind": 0,
            "noRemote": False,
            "lastCommit": "2026-12-01T10:30:00Z",
            "lastCommitMessage": "chore: upgrade flutter sdk to 3.27",
            "checkedAt": NOW,
        },
        dep_groups=[
            {"class": "deps", "tool": "cocoapods", "size": 340 * MB, "count": 1, "path": f"{WORKSPACE}/cosmos-mobile/ios/Pods"},
            {"class": "build", "tool": "dart", "size": 180 * MB, "count": 1, "path": f"{WORKSPACE}/cosmos-mobile/.dart_tool"},
        ],
    ),
    project(
        f"{WORKSPACE}/atlas-dashboard",
        "atlas-dashboard",
        WORKSPACE,
        (6 * MB, 112 * MB, 34 * MB, 22 * MB, 1 * MB, 500 * 1024),
        remote="https://gitee.com/ada/atlas-dashboard.git",
        host="gitee.com",
        owner="ada",
        branch="main",
        lang="TypeScript",
        langs=[{"name": "TypeScript", "files": 1800, "size": 5 * MB, "color": "#3178C6"}],
        ecosystem="Node.js",
        stack=["Vue", "Vite", "ECharts", "Tailwind CSS"],
        manifests=["package.json"],
        dependencies=["vue", "vite", "echarts", "tailwindcss", "pinia", "zod"],
        files=3100,
        modified="2026-11-29T16:05:00Z",
        last_file="2026-11-29T16:05:00Z",
        tags=["个人项目"],
        git_email="ada@personal.dev",
        dep_groups=[
            {"class": "deps", "tool": "node", "size": 112 * MB, "count": 1, "path": f"{WORKSPACE}/atlas-dashboard/node_modules"},
        ],
    ),
    project(
        f"{WORKSPACE}/data-pipeline",
        "data-pipeline",
        WORKSPACE,
        (2 * MB, 240 * MB, 8 * MB, 14 * MB, 600 * 1024, 18 * MB),
        remote="git@github.com:acme/data-pipeline.git",
        host="github.com",
        owner="acme",
        branch="main",
        lang="Python",
        langs=[{"name": "Python", "files": 760, "size": 1 * MB, "color": "#3572A5"}],
        ecosystem="Python",
        stack=["FastAPI", "Pandas", "Pydantic", "Docker"],
        manifests=["pyproject.toml", "Dockerfile"],
        dependencies=["fastapi", "pandas", "duckdb", "pydantic", "httpx", "pytest"],
        files=980,
        modified="2026-11-25T10:30:00Z",
        last_file="2026-11-27T08:44:00Z",
        tags=["公司项目"],
        git_email="ada@personal.dev",  # Intentionally mismatched for health check demo
        env_files=[".env"],
        note="数仓 ETL 调度脚本",
        dep_groups=[
            {"class": "deps", "tool": "python", "size": 240 * MB, "count": 1, "path": f"{WORKSPACE}/data-pipeline/.venv"},
            {"class": "cache", "tool": "pytest", "size": 18 * MB, "count": 1, "path": f"{WORKSPACE}/data-pipeline/.pytest_cache"},
        ],
    ),
    project(
        f"{WORKSPACE}/lumen-cli",
        "lumen-cli",
        WORKSPACE,
        (3 * MB, 64 * MB, 520 * MB, 18 * MB, 400 * 1024, 200 * 1024),
        remote="git@github.com:ada/lumen-cli.git",
        host="github.com",
        owner="ada",
        branch="main",
        lang="Rust",
        langs=[{"name": "Rust", "files": 1200, "size": 2 * MB, "color": "#DEA584"}],
        ecosystem="Rust",
        stack=["clap", "Tokio", "Serde"],
        manifests=["Cargo.toml"],
        dependencies=["clap", "tokio", "serde", "serde_json", "anyhow"],
        files=1600,
        modified="2026-11-21T09:00:00Z",
        last_file="2026-11-21T17:26:00Z",
        tags=["个人项目"],
        git_email="ada@personal.dev",
        dep_groups=[
            {"class": "build", "tool": "rust", "size": 520 * MB, "count": 1, "path": f"{WORKSPACE}/lumen-cli/target"},
        ],
    ),
    project(
        f"{WORKSPACE}/aurora-lab",
        "aurora-lab",
        WORKSPACE,
        (3 * GB, 0, 0, 0, 0, 0),
        lang="Python",
        langs=[{"name": "Python", "files": 40, "size": 900 * 1024, "color": "#3572A5"}],
        ecosystem="Python",
        stack=["PyTorch", "AI 模型", "GGUF"],
        manifests=["requirements.txt"],
        dependencies=["torch", "transformers", "httpx"],
        files=46,
        name_source="folder",
        modified="2025-05-11T10:00:00Z",
        last_file="2025-05-11T10:00:00Z",
        tags=["实验"],
        manual_tags=["实验"],
        note="本地 LLM 量化评测实验（无远端仓库）",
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
        modified="2026-05-02T08:00:00Z",
        last_file="2026-05-02T08:00:00Z",
    ),
    # -- Archive (stale & duplicates) ------------------------------------------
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
        stack=["React", "Next.js"],
        manifests=["package.json"],
        dependencies=["next", "react", "react-dom", "tailwindcss"],
        files=9100,
        modified="2026-03-02T11:00:00Z",
        last_file="2026-03-02T11:00:00Z",
        tags=["个人项目"],
        git_email="ada@personal.dev",
        dep_groups=[
            {"class": "deps", "tool": "node", "size": 390 * MB, "count": 1, "path": f"{ARCHIVE}/aurora-web/node_modules"},
            {"class": "build", "tool": "nextjs", "size": 210 * MB, "count": 1, "path": f"{ARCHIVE}/aurora-web/.next"},
        ],
    ),
    project(
        f"{ARCHIVE}/old-etl",
        "old-etl",
        ARCHIVE,
        (4 * MB, 185 * MB, 0, 26 * MB, 400 * 1024, 12 * MB),
        remote="git@github.com:acme/old-etl.git",
        host="github.com",
        owner="acme",
        branch="master",
        lang="Python",
        langs=[{"name": "Python", "files": 640, "size": 2 * MB, "color": "#3572A5"}],
        ecosystem="Python",
        stack=["Pandas", "SQLAlchemy"],
        manifests=["requirements.txt"],
        dependencies=["pandas", "sqlalchemy", "psycopg2"],
        files=860,
        modified="2024-01-08T09:00:00Z",
        last_file="2024-01-08T09:00:00Z",
        tags=["公司项目"],
        git_email="ada@acme.io",
        dep_groups=[
            {"class": "deps", "tool": "python", "size": 185 * MB, "count": 1, "path": f"{ARCHIVE}/old-etl/.venv"},
        ],
    ),
    project(
        f"{ARCHIVE}/rustlings",
        "rustlings",
        ARCHIVE,
        (6 * MB, 20 * MB, 380 * MB, 40 * MB, 0, 0),
        remote="git@github.com:rust-lang/rustlings.git",
        host="github.com",
        owner="rust-lang",
        branch="main",
        lang="Rust",
        langs=[{"name": "Rust", "files": 2400, "size": 4 * MB, "color": "#DEA584"}],
        ecosystem="Rust",
        stack=["Rust", "Cargo"],
        manifests=["Cargo.toml"],
        dependencies=["clap", "notify"],
        files=2600,
        modified="2025-04-18T09:00:00Z",
        last_file="2025-04-18T09:00:00Z",
        tags=["开源项目"],
        dep_groups=[
            {"class": "build", "tool": "rust", "size": 380 * MB, "count": 1, "path": f"{ARCHIVE}/rustlings/target"},
        ],
    ),
    project(
        f"{ARCHIVE}/vue-starter",
        "vue-starter",
        ARCHIVE,
        (1 * MB, 68 * MB, 14 * MB, 8 * MB, 200 * 1024, 0),
        remote="git@github.com:vuejs/vue-starter.git",
        host="github.com",
        owner="vuejs",
        branch="main",
        lang="TypeScript",
        langs=[{"name": "TypeScript", "files": 320, "size": 700 * 1024, "color": "#3178C6"}],
        ecosystem="Node.js",
        stack=["Vue", "Vite"],
        manifests=["package.json"],
        dependencies=["vue", "vite"],
        files=420,
        modified="2026-02-11T09:00:00Z",
        last_file="2026-02-11T09:00:00Z",
        tags=["开源项目"],
        dep_groups=[
            {"class": "deps", "tool": "node", "size": 68 * MB, "count": 1, "path": f"{ARCHIVE}/vue-starter/node_modules"},
        ],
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
        "matches": 4,
    },
    {
        "id": "rule-personal",
        "tag": "个人项目",
        "field": "owner",
        "patterns": ["ada"],
        "enabled": True,
        "matches": 5,
    },
    {
        "id": "rule-open",
        "tag": "开源项目",
        "field": "remote",
        "patterns": ["github.com/vuejs", "github.com/rust-lang"],
        "enabled": True,
        "matches": 2,
    },
]

CACHES = [
    {"key": "npm", "path": "/Users/ada/.npm", "size": 1_240_000_000, "files": 41_200, "exists": True, "cleanCommand": "npm cache clean --force", "canTrash": False},
    {"key": "go", "path": "/Users/ada/go/pkg/mod", "size": 860_000_000, "files": 22_400, "exists": True, "cleanCommand": "go clean -modcache", "canTrash": False},
    {"key": "pnpm", "path": "/Users/ada/.pnpm-store", "size": 680_000_000, "files": 18_600, "exists": True, "cleanCommand": "pnpm store prune", "canTrash": False},
    {"key": "gradle", "path": "/Users/ada/.gradle/caches", "size": 512_000_000, "files": 9_800, "exists": True, "cleanCommand": "", "canTrash": False},
    {"key": "xcode", "path": "/Users/ada/Library/Developer/Xcode/DerivedData", "size": 420_000_000, "files": 6_900, "exists": True, "cleanCommand": "", "canTrash": True},
    {"key": "homebrew", "path": "/Users/ada/Library/Caches/Homebrew", "size": 215_000_000, "files": 480, "exists": True, "cleanCommand": "brew cleanup -s", "canTrash": False},
    {"key": "pip", "path": "/Users/ada/Library/Caches/pip", "size": 96_000_000, "files": 3_100, "exists": True, "cleanCommand": "pip cache purge", "canTrash": False},
]

CLEANABLE = [
    {
        "path": f"{WORKSPACE}/lumen-cli/target",
        "projectPath": f"{WORKSPACE}/lumen-cli",
        "projectName": "lumen-cli",
        "root": WORKSPACE,
        "name": "target",
        "class": "build",
        "tool": "rust",
        "size": 520 * MB,
        "days": 14,
        "stale": False,
    },
    {
        "path": f"{WORKSPACE}/aurora-web/node_modules",
        "projectPath": f"{WORKSPACE}/aurora-web",
        "projectName": "aurora-web",
        "root": WORKSPACE,
        "name": "node_modules",
        "class": "deps",
        "tool": "node",
        "size": 420 * MB,
        "days": 0,
        "stale": False,
    },
    {
        "path": f"{ARCHIVE}/aurora-web/node_modules",
        "projectPath": f"{ARCHIVE}/aurora-web",
        "projectName": "aurora-web",
        "root": ARCHIVE,
        "name": "node_modules",
        "class": "deps",
        "tool": "node",
        "size": 390 * MB,
        "days": 278,
        "stale": True,
    },
    {
        "path": f"{ARCHIVE}/rustlings/target",
        "projectPath": f"{ARCHIVE}/rustlings",
        "projectName": "rustlings",
        "root": ARCHIVE,
        "name": "target",
        "class": "build",
        "tool": "rust",
        "size": 380 * MB,
        "days": 596,
        "stale": True,
    },
    {
        "path": f"{WORKSPACE}/aurora-web/.next",
        "projectPath": f"{WORKSPACE}/aurora-web",
        "projectName": "aurora-web",
        "root": WORKSPACE,
        "name": ".next",
        "class": "build",
        "tool": "nextjs",
        "size": 260 * MB,
        "days": 0,
        "stale": False,
    },
    {
        "path": f"{ARCHIVE}/aurora-web/.next",
        "projectPath": f"{ARCHIVE}/aurora-web",
        "projectName": "aurora-web",
        "root": ARCHIVE,
        "name": ".next",
        "class": "build",
        "tool": "nextjs",
        "size": 210 * MB,
        "days": 278,
        "stale": True,
    },
    {
        "path": f"{ARCHIVE}/old-etl/.venv",
        "projectPath": f"{ARCHIVE}/old-etl",
        "projectName": "old-etl",
        "root": ARCHIVE,
        "name": ".venv",
        "class": "deps",
        "tool": "python",
        "size": 185 * MB,
        "days": 697,
        "stale": True,
    },
    {
        "path": f"{ARCHIVE}/vue-starter/node_modules",
        "projectPath": f"{ARCHIVE}/vue-starter",
        "projectName": "vue-starter",
        "root": ARCHIVE,
        "name": "node_modules",
        "class": "deps",
        "tool": "node",
        "size": 68 * MB,
        "days": 297,
        "stale": True,
    },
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
]

DUPLICATES = [
    {
        "name": "aurora-web",
        "remote": "https://github.com/ada/aurora-web",
        "keep": f"{WORKSPACE}/aurora-web",
        "reclaim": 709 * MB,
        "copies": [
            {
                "path": f"{WORKSPACE}/aurora-web",
                "size": 795 * MB,
                "root": WORKSPACE,
                "modified": "2026-12-05T08:40:00Z",
            },
            {
                "path": f"{ARCHIVE}/aurora-web",
                "size": 709 * MB,
                "root": ARCHIVE,
                "modified": "2026-03-02T11:00:00Z",
            },
        ],
    }
]

STALE = [
    {
        "path": f"{WORKSPACE}/aurora-lab",
        "name": "aurora-lab",
        "size": 3 * GB,
        "root": WORKSPACE,
        "remote": "",
        "lastCommit": "2025-05-11T10:00:00Z",
        "days": 573,
        "local": True,
    },
    {
        "path": f"{ARCHIVE}/aurora-web",
        "name": "aurora-web",
        "size": 709 * MB,
        "root": ARCHIVE,
        "remote": "git@github.com:ada/aurora-web.git",
        "lastCommit": "2026-03-02T11:00:00Z",
        "days": 278,
        "local": False,
    },
    {
        "path": f"{ARCHIVE}/rustlings",
        "name": "rustlings",
        "size": 446 * MB,
        "root": ARCHIVE,
        "remote": "git@github.com:rust-lang/rustlings.git",
        "lastCommit": "2025-04-18T09:00:00Z",
        "days": 596,
        "local": False,
    },
    {
        "path": f"{ARCHIVE}/old-etl",
        "name": "old-etl",
        "size": 227 * MB,
        "root": ARCHIVE,
        "remote": "git@github.com:acme/old-etl.git",
        "lastCommit": "2024-01-08T09:00:00Z",
        "days": 697,
        "local": False,
    },
]

EDITORS = [
    {"id": "cursor", "name": "Cursor", "kind": "editor", "custom": False, "command": "cursor", "installed": True, "path": "/Applications/Cursor.app/Contents/Resources/app/bin/cursor"},
    {"id": "vscode", "name": "Visual Studio Code", "kind": "editor", "custom": False, "command": "code", "installed": True, "path": "/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code"},
    {"id": "zed", "name": "Zed", "kind": "editor", "custom": False, "command": "zed", "installed": True, "path": "/Applications/Zed.app/Contents/MacOS/zed"},
    {"id": "goland", "name": "GoLand", "kind": "editor", "custom": False, "command": "goland", "installed": True, "path": "/Applications/GoLand.app/Contents/bin/goland"},
    {"id": "windsurf", "name": "Windsurf", "kind": "editor", "custom": False, "command": "windsurf", "installed": False, "path": ""},
    {"id": "idea", "name": "IntelliJ IDEA", "kind": "editor", "custom": False, "command": "idea", "installed": False, "path": ""},
    {"id": "ghostty", "name": "Ghostty", "kind": "terminal", "custom": False, "command": "ghostty", "installed": True, "path": "/Applications/Ghostty.app"},
    {"id": "iterm2", "name": "iTerm2", "kind": "terminal", "custom": False, "command": "iTerm.app", "installed": True, "path": "/Applications/iTerm.app"},
    {"id": "terminal-macos", "name": "Terminal", "kind": "terminal", "custom": False, "command": "Terminal.app", "installed": True, "path": "/System/Applications/Utilities/Terminal.app"},
    {"id": "warp", "name": "Warp", "kind": "terminal", "custom": False, "command": "warp", "installed": False, "path": ""},
    {"id": "custom-nvim", "name": "Neovim", "kind": "editor", "custom": True, "command": "nvim {path}", "installed": True, "path": "nvim {path}"},
]

CUSTOM_OPENERS = [
    {"id": "custom-nvim", "name": "Neovim", "kind": "editor", "command": "nvim {path}"},
]


def folder_analysis(root):
    entries = []
    by_cat = {"source": 0, "deps": 0, "build": 0, "vcs": 0, "ide": 0, "cache": 0}
    for p in PROJECTS:
        if p["path"].startswith(root + "/"):
            entries.append(
                {
                    "name": p["name"] + (" (WT)" if p["isWorktree"] else ""),
                    "path": p["path"],
                    "size": p["totalSize"],
                    "isProject": True,
                    "files": p["fileCount"],
                }
            )
            by_cat["source"] += p["sourceSize"]
            by_cat["deps"] += p["depSize"]
            by_cat["build"] += p["buildSize"]
            by_cat["vcs"] += p["vcsSize"]
            by_cat["ide"] += p["ideSize"]
            by_cat["cache"] += p["cacheSize"]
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
    colors = {
        "source": "#4f46e5",
        "deps": "#f59e0b",
        "build": "#94a3b8",
        "vcs": "#a78bfa",
        "ide": "#06b6d4",
        "cache": "#a1a1aa",
    }
    slices = [
        {"name": k, "size": v, "color": colors[k], "kind": k}
        for k, v in by_cat.items()
        if v > 0
    ]
    slices.sort(key=lambda s: -s["size"])
    return {
        "path": root,
        "name": os.path.basename(root),
        "total": total,
        "entries": entries,
        "byCategory": slices,
        "byLanguage": [],
    }


def main():
    scans = {}
    for root in (WORKSPACE, ARCHIVE):
        projects = [p for p in PROJECTS if p["path"].startswith(root + "/")]
        scans[root] = {
            "path": root,
            "scannedAt": NOW,
            "duration": 38,
            "projects": projects,
            "folder": folder_analysis(root),
        }

    notes = {p["path"]: p["note"] for p in PROJECTS if p["note"]}
    pinned = {p["path"]: True for p in PROJECTS if p["pinned"]}
    opened = {p["path"]: p["lastOpened"] for p in PROJECTS if p["lastOpened"]}

    state = {
        "roots": [WORKSPACE, ARCHIVE],
        "excludes": {WORKSPACE: ["archives", "tmp"]},
        "tags": TAGS,
        "projectTags": {f"{WORKSPACE}/aurora-lab": ["实验"]},
        "tagOff": {},
        "rules": RULES,
        "maxDepth": 4,
        "notes": notes,
        "pinned": pinned,
        "opened": opened,
        "customOpeners": CUSTOM_OPENERS,
        "defaultEditor": "cursor",
        "defaultTerminal": "ghostty",
        "scans": scans,
        "lang": "zh-CN",
        "theme": "light",
        "sidebar": True,
    }

    reclaim_report = {
        "duplicates": DUPLICATES,
        "caches": CACHES,
        "stale": STALE,
        "bigFiles": BIG_FILES,
        "cleanable": CLEANABLE,
        "cleanableSize": sum(c["size"] for c in CLEANABLE),
        "duplicated": sum(d["reclaim"] for d in DUPLICATES),
        "cached": sum(c["size"] for c in CACHES),
        "reclaim": sum(d["reclaim"] for d in DUPLICATES) + sum(c["size"] for c in CACHES),
        "scannedAt": NOW,
        "canceled": False,
    }

    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(
            {
                "state": state,
                "reclaim": reclaim_report,
                "caches": CACHES,
                "bigFiles": BIG_FILES,
                "editors": EDITORS,
            },
            f,
            ensure_ascii=False,
            indent=2,
        )
    print(f"wrote {OUT} ({len(PROJECTS)} projects, {len(CLEANABLE)} cleanable dirs, {len(CACHES)} caches)")


if __name__ == "__main__":
    main()
