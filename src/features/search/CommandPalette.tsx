import { useEffect, useMemo, useRef, useState } from "react";
import {
  Check,
  Code2,
  Copy,
  Eye,
  FolderOpen,
  GitBranch,
  Search,
  Terminal,
  X,
} from "lucide-react";
import type { Project } from "../../mygo";
import { useI18n } from "../../i18n";
import { formatBytes, shortPath } from "../../lib/format";
import { matchesProjectQuery } from "../../lib/search";
import { cx } from "../../components/ui";

interface Props {
  open: boolean;
  projects: Project[];
  onClose: () => void;
  onSelectProject: (path: string) => void;
  onOpenEditor: (path: string) => void;
  onOpenTerminal: (path: string) => void;
  onReveal: (path: string) => void;
}

/**
 * CommandPalette provides fast keyboard navigation across local projects.
 * Triggered via Cmd/Ctrl+K or the top bar button; intentionally avoids
 * binding conflicting system shortcuts like Cmd+C or Cmd+F.
 */
export function CommandPalette({
  open,
  projects,
  onClose,
  onSelectProject,
  onOpenEditor,
  onOpenTerminal,
  onReveal,
}: Props) {
  const { t } = useI18n();
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const [copiedPath, setCopiedPath] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const listRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (open) {
      setQuery("");
      setActive(0);
      setTimeout(() => inputRef.current?.focus(), 0);
    }
  }, [open]);

  const matches = useMemo(() => {
    const list = projects.filter((p) => matchesProjectQuery(p, query));
    list.sort((a, b) => {
      if (a.pinned !== b.pinned) return a.pinned ? -1 : 1;
      if (a.lastOpened !== b.lastOpened) return b.lastOpened.localeCompare(a.lastOpened);
      return b.totalSize - a.totalSize;
    });
    return list.slice(0, 50);
  }, [projects, query]);

  useEffect(() => {
    setActive(0);
  }, [query]);

  useEffect(() => {
    if (!open) return;
    const el = listRef.current?.children[active] as HTMLElement | undefined;
    el?.scrollIntoView({ block: "nearest" });
  }, [active, open]);

  if (!open) return null;

  const activeProject = matches[active] ?? null;

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.nativeEvent.isComposing) return;
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      onClose();
      return;
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (matches.length > 0) setActive((i) => (i + 1) % matches.length);
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (matches.length > 0) setActive((i) => (i - 1 + matches.length) % matches.length);
      return;
    }
    if (e.key === "Enter" && activeProject) {
      e.preventDefault();
      if (e.shiftKey) {
        onOpenTerminal(activeProject.path);
      } else {
        onOpenEditor(activeProject.path);
      }
      onClose();
    }
  };

  const copyPath = async (path: string) => {
    await navigator.clipboard.writeText(path);
    setCopiedPath(path);
    setTimeout(() => setCopiedPath((cur) => (cur === path ? null : cur)), 1400);
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-start justify-center bg-black/40 px-4 pt-[12vh]"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div className="flex w-full max-w-[600px] flex-col overflow-hidden rounded-xl border border-line bg-panel shadow-2xl">
        <div className="flex items-center gap-2.5 border-b border-line px-3.5 py-2.5">
          <Search size={15} className="shrink-0 text-faint" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder={t("commandPalettePlaceholder")}
            className="min-w-0 flex-1 bg-transparent text-[13px] text-ink outline-none placeholder:text-faint"
          />
          {query && (
            <button
              type="button"
              onClick={() => setQuery("")}
              className="rounded p-0.5 text-faint hover:text-ink"
            >
              <X size={13} />
            </button>
          )}
        </div>

        <div ref={listRef} className="max-h-[52vh] overflow-y-auto p-1.5">
          {matches.length === 0 ? (
            <div className="py-8 text-center text-[12px] text-faint">
              {t("commandPaletteEmpty")}
            </div>
          ) : (
            matches.map((project, index) => {
              const isActive = index === active;
              return (
                <div
                  key={project.path}
                  onMouseEnter={() => setActive(index)}
                  onClick={() => {
                    onSelectProject(project.path);
                    onClose();
                  }}
                  className={cx(
                    "flex cursor-pointer items-center gap-2 rounded-lg px-2.5 py-2 transition",
                    isActive ? "bg-accent-soft" : "hover:bg-elevated",
                  )}
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-1.5">
                      <span className="truncate text-[13px] font-medium text-ink">
                        {project.name}
                      </span>
                      {project.ecosystem && (
                        <span className="shrink-0 rounded bg-elevated px-1.5 py-px text-[10px] text-muted">
                          {project.ecosystem}
                        </span>
                      )}
                      {project.isWorktree && (
                        <span className="shrink-0 rounded bg-violet-500/10 px-1 py-px text-[9px] text-violet-500">
                          {t("worktreeBadge")}
                        </span>
                      )}
                      {project.hasGit && (
                        <span className="inline-flex shrink-0 items-center gap-0.5 text-[10px] text-faint">
                          <GitBranch size={9} />
                          {project.branch || "—"}
                        </span>
                      )}
                    </div>
                    <div className="mt-0.5 flex items-center gap-2 text-[10px] text-faint">
                      <span className="truncate font-mono" title={project.path}>
                        {shortPath(project.path, 3)}
                      </span>
                      {project.note && (
                        <span className="truncate text-muted">· {project.note}</span>
                      )}
                    </div>
                  </div>

                  <span className="shrink-0 text-[11px] tabular-nums text-muted">
                    {formatBytes(project.totalSize)}
                  </span>

                  <div
                    className="flex shrink-0 items-center gap-0.5"
                    onClick={(e) => e.stopPropagation()}
                  >
                    <button
                      type="button"
                      title={t("openWith")}
                      onClick={() => {
                        onOpenEditor(project.path);
                        onClose();
                      }}
                      className="rounded p-1 text-faint transition hover:bg-panel hover:text-ink"
                    >
                      <Code2 size={12} />
                    </button>
                    <button
                      type="button"
                      title={t("openInTerminal")}
                      onClick={() => {
                        onOpenTerminal(project.path);
                        onClose();
                      }}
                      className="rounded p-1 text-faint transition hover:bg-panel hover:text-ink"
                    >
                      <Terminal size={12} />
                    </button>
                    <button
                      type="button"
                      title={t("copyPath")}
                      onClick={() => void copyPath(project.path)}
                      className="rounded p-1 text-faint transition hover:bg-panel hover:text-ink"
                    >
                      {copiedPath === project.path ? (
                        <Check size={12} className="text-positive" />
                      ) : (
                        <Copy size={12} />
                      )}
                    </button>
                    <button
                      type="button"
                      title={t("openInFinder")}
                      onClick={() => onReveal(project.path)}
                      className="rounded p-1 text-faint transition hover:bg-panel hover:text-ink"
                    >
                      <FolderOpen size={12} />
                    </button>
                    <button
                      type="button"
                      title={t("commandPaletteSelect")}
                      onClick={() => {
                        onSelectProject(project.path);
                        onClose();
                      }}
                      className="rounded p-1 text-faint transition hover:bg-panel hover:text-ink"
                    >
                      <Eye size={12} />
                    </button>
                  </div>
                </div>
              );
            })
          )}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-line bg-elevated px-3.5 py-2 text-[10px] text-faint">
          <span>{t("searchTips")}</span>
          <div className="flex items-center gap-3">
            <span>{t("commandPaletteHintOpen")}</span>
            <span>{t("commandPaletteHintTerm")}</span>
            <span>{t("commandPaletteHintEsc")}</span>
          </div>
        </div>
      </div>
    </div>
  );
}
