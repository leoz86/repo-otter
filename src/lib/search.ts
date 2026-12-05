import type { Project } from "../mygo";

/**
 * matchesProjectQuery evaluates a search query against a project.
 * Supports free text (name, path, ecosystem, stack, tags, note, dependencies,
 * gitEmail) as well as structured tokens:
 *   - dep:<pkg>      match direct dependencies (case-insensitive substring)
 *   - email:<addr>   match local git user.email
 *   - has:env        projects containing local .env* files
 *   - is:worktree    linked git worktrees
 */
export function matchesProjectQuery(project: Project, rawQuery: string): boolean {
  const trimmed = rawQuery.trim().toLowerCase();
  if (!trimmed) return true;

  const tokens = trimmed.split(/\s+/).filter(Boolean);
  for (const token of tokens) {
    if (token.startsWith("dep:")) {
      const needle = token.slice(4);
      if (!needle) continue;
      const deps = project.dependencies ?? [];
      const stack = project.stack ?? [];
      const hit =
        deps.some((d) => d.toLowerCase().includes(needle)) ||
        stack.some((s) => s.toLowerCase().includes(needle));
      if (!hit) return false;
      continue;
    }

    if (token.startsWith("email:")) {
      const needle = token.slice(6);
      if (!needle) continue;
      if (!(project.gitEmail ?? "").toLowerCase().includes(needle)) {
        return false;
      }
      continue;
    }

    if (token === "has:env") {
      if (!(project.envFiles && project.envFiles.length > 0)) return false;
      continue;
    }

    if (token === "is:worktree") {
      if (!project.isWorktree) return false;
      continue;
    }

    const hit =
      project.name.toLowerCase().includes(token) ||
      project.path.toLowerCase().includes(token) ||
      project.ecosystem.toLowerCase().includes(token) ||
      project.stack.some((s) => s.toLowerCase().includes(token)) ||
      project.tags.some((tag) => tag.toLowerCase().includes(token)) ||
      project.note.toLowerCase().includes(token) ||
      (project.gitEmail ?? "").toLowerCase().includes(token) ||
      (project.dependencies ?? []).some((d) => d.toLowerCase().includes(token));

    if (!hit) return false;
  }

  return true;
}
