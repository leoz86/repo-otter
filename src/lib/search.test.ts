import { describe, expect, test } from "bun:test";
import type { Project } from "../mygo";
import { matchesProjectQuery } from "./search";

function sampleProject(overrides: Partial<Project> = {}): Project {
  return {
    path: "/work/acme/web-app",
    name: "web-app",
    nameSource: "git",
    remote: "git@github.com:acme/web-app.git",
    remoteWeb: "https://github.com/acme/web-app",
    host: "github.com",
    owner: "acme",
    branch: "main",
    hasGit: true,
    sourceSize: 1024,
    depSize: 2048,
    buildSize: 0,
    vcsSize: 512,
    ideSize: 0,
    cacheSize: 0,
    totalSize: 3584,
    goCacheSize: 0,
    fileCount: 20,
    primaryLang: "TypeScript",
    languages: [],
    ecosystem: "Node.js",
    stack: ["React", "Tailwind CSS"],
    manifests: ["package.json"],
    dependencies: ["react", "tailwindcss", "zod"],
    isWorktree: false,
    worktreeMain: "",
    gitEmail: "dev@acme.com",
    envFiles: [".env.local"],
    readme: "",
    readmeName: "",
    readmeTitle: "",
    depGroups: [],
    tags: ["company"],
    manualTags: ["company"],
    autoTags: [],
    offTags: [],
    modified: "2026-12-01T00:00:00Z",
    lastFile: "2026-12-01T00:00:00Z",
    aiModels: [],
    aiModelSize: 0,
    note: "customer portal",
    pinned: false,
    lastOpened: "",
    ...overrides,
  };
}

describe("matchesProjectQuery", () => {
  test("matches free text across name, note, stack, and dependencies", () => {
    const p = sampleProject();
    expect(matchesProjectQuery(p, "web-app")).toBe(true);
    expect(matchesProjectQuery(p, "portal")).toBe(true);
    expect(matchesProjectQuery(p, "zod")).toBe(true);
    expect(matchesProjectQuery(p, "nonexistent")).toBe(false);
  });

  test("supports dep:, email:, has:env, and is:worktree filters", () => {
    const p = sampleProject();
    expect(matchesProjectQuery(p, "dep:zod")).toBe(true);
    expect(matchesProjectQuery(p, "dep:lodash")).toBe(false);
    expect(matchesProjectQuery(p, "email:acme.com")).toBe(true);
    expect(matchesProjectQuery(p, "email:gmail.com")).toBe(false);
    expect(matchesProjectQuery(p, "has:env")).toBe(true);
    expect(matchesProjectQuery(p, "is:worktree")).toBe(false);

    const wt = sampleProject({ isWorktree: true, envFiles: [] });
    expect(matchesProjectQuery(wt, "is:worktree")).toBe(true);
    expect(matchesProjectQuery(wt, "has:env")).toBe(false);
  });
});
