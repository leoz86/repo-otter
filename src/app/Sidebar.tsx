import { useState } from "react";
import {
  FolderPlus,
  Layers,
  RefreshCw,
  PanelLeftClose,
  PanelLeftOpen,
  Pencil,
  Plus,
  Tags,
  Trash2,
  Wand2,
  X,
} from "lucide-react";
import type { Project, Root, ScanSummary, Tag } from "../mygo";
import { useI18n } from "../i18n";
import { formatDate } from "../lib/format";
import { tagIcon } from "../lib/icons";
import { cx, Label } from "../components/ui";

/** ProjectView is how the list of projects is narrowed down. */
export type ProjectView = "all" | "attention" | "pinned" | "recent";

interface Props {
  roots: Root[];
  tags: Tag[];
  projects: Project[];
  /** summaries tell what the scans that were kept found. */
  summaries: ScanSummary[];
  /** open tells whether the navigation is shown. */
  open: boolean;
  onToggle: () => void;
  /** activeRoot is the directory whose projects are shown, or none. */
  activeRoot: string | null;
  onSelectRoot: (path: string | null) => void;
  activeTags: string[];
  ecosystem: string | null;
  scanning: boolean;
  onToggleTag: (name: string) => void;
  onEcosystem: (name: string | null) => void;
  onAddRoot: () => void;
  onRemoveRoot: (root: Root) => void;
  /** onScanRoot scans one directory, and not the others. */
  onScanRoot: (root: Root) => void;
  /** onNewTag opens the editor for a new label. */
  onNewTag: () => void;
  /** onEditTag opens the editor for a label that is already there. */
  onEditTag: (tag: Tag) => void;
  onDeleteTag: (name: string) => void;
  /** onOpenRules opens the rules that label the projects on their own. */
  onOpenRules: () => void;
  /** showFilters tells whether the labels and the ecosystems are shown. They
   *  only narrow the list of projects down, so they are of no use on the
   *  other pages. */
  showFilters: boolean;
}

export function Sidebar({
  roots,
  tags,
  projects,
  summaries,
  open,
  onToggle,
  activeRoot,
  onSelectRoot,
  activeTags,
  ecosystem,
  scanning,
  onToggleTag,
  onEcosystem,
  onAddRoot,
  onRemoveRoot,
  onScanRoot,
  onNewTag,
  onEditTag,
  onDeleteTag,
  onOpenRules,
  showFilters,
}: Props) {
  const { t } = useI18n();

  const ecosystems = showFilters
    ? [...new Set(projects.map((p) => p.ecosystem).filter(Boolean))].sort()
    : [];

  return (
    <aside
      className={cx(
        "flex shrink-0 flex-col border-r border-line bg-panel transition-[width] duration-200 ease-out",
        open ? "w-[196px]" : "w-[44px]",
      )}
    >
      {open ? (
        <>
          <div className="flex items-center justify-between px-3 pt-3">
            <span className="text-[10px] font-semibold tracking-wider text-faint uppercase">
              {t("navigation")}
            </span>
            <button
              onClick={onToggle}
              title={t("collapseSidebar")}
              className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
            >
              <PanelLeftClose size={13} />
            </button>
          </div>
          <div className="flex-1 overflow-y-auto px-3 pb-4">
            <div className="flex items-center justify-between pb-1">
              <Label>{t("scanFolders")}</Label>
              {activeRoot && (
                <button
                  onClick={() => onSelectRoot(null)}
                  className="rounded px-1 text-[10px] text-accent transition hover:underline"
                >
                  {t("allFolders")}
                </button>
              )}
            </div>
            <div className="space-y-0.5">
              {roots.length === 0 && (
                <p className="px-1 py-2 text-[11px] leading-5 text-faint">
                  {t("noFolders")}
                </p>
              )}
              {roots.map((root) => {
                const summary = summaries.find(
                  (item) => item.path === root.path,
                );
                return (
                  <div
                    key={root.path}
                    className={cx(
                      "group flex items-center gap-1.5 rounded-md px-1.5 py-1.5 transition",
                      activeRoot === root.path
                        ? "bg-accent-soft"
                        : "hover:bg-elevated",
                    )}
                  >
                    <button
                      onClick={() =>
                        onSelectRoot(
                          activeRoot === root.path ? null : root.path,
                        )
                      }
                      title={root.path}
                      className="min-w-0 flex-1 text-left"
                    >
                      <div
                        className={cx(
                          "truncate text-[12px]",
                          activeRoot === root.path
                            ? "font-medium text-accent"
                            : "text-ink",
                        )}
                      >
                        {root.name}
                      </div>
                      <div className="truncate text-[10px] text-faint">
                        {root.path}
                      </div>
                      {summary && (
                        <div className="truncate text-[10px] text-faint">
                          {t("folderScanned", {
                            count: summary.projects,
                            when: formatDate(summary.scannedAt, t),
                          })}
                        </div>
                      )}
                    </button>
                    <button
                      className="shrink-0 rounded p-1 text-faint opacity-0 transition group-hover:opacity-100 hover:text-ink"
                      title={t("scanFolder")}
                      onClick={() => onScanRoot(root)}
                    >
                      <RefreshCw size={12} />
                    </button>
                    <button
                      className="shrink-0 rounded p-1 text-faint opacity-0 transition group-hover:opacity-100 hover:text-danger"
                      title={t("removeFolder")}
                      onClick={() => onRemoveRoot(root)}
                    >
                      <Trash2 size={12} />
                    </button>
                  </div>
                );
              })}
            </div>
            <button
              onClick={onAddRoot}
              disabled={scanning}
              className="mt-2 flex w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-line-strong py-1.5 text-[12px] text-muted transition hover:border-accent hover:text-accent disabled:opacity-40"
            >
              <FolderPlus size={13} />
              {t("addFolder")}
            </button>

            {showFilters && (
              <div className="mt-6">
                <Label>{t("tags")}</Label>
                <div className="space-y-0.5">
                  {tags.map((tag) => {
                    const active = activeTags.includes(tag.name);
                    const count = projects.filter((p) =>
                      p.tags.includes(tag.name),
                    ).length;
                    const Icon = tagIcon(tag.icon);
                    return (
                      <div
                        key={tag.name}
                        className="group flex items-center gap-1.5"
                      >
                        <button
                          onClick={() => onToggleTag(tag.name)}
                          className={cx(
                            "flex min-w-0 flex-1 items-center gap-2 rounded-md px-1.5 py-1 text-left transition",
                            active ? "bg-elevated" : "hover:bg-elevated",
                          )}
                        >
                          <Icon
                            size={12}
                            className="shrink-0"
                            style={{
                              color: tag.color,
                              opacity: active ? 1 : 0.55,
                            }}
                          />
                          <span className="min-w-0 flex-1 truncate text-[12px] text-ink">
                            {tag.name}
                          </span>
                          <span className="shrink-0 text-[10px] tabular-nums text-faint">
                            {count}
                          </span>
                        </button>
                        <button
                          onClick={() => onEditTag(tag)}
                          className="shrink-0 rounded p-1 text-faint opacity-0 transition group-hover:opacity-100 hover:text-ink"
                          title={t("editTag")}
                        >
                          <Pencil size={12} />
                        </button>
                        <button
                          onClick={() => onDeleteTag(tag.name)}
                          className="shrink-0 rounded p-1 text-faint opacity-0 transition group-hover:opacity-100 hover:text-danger"
                          title={t("deleteTag")}
                        >
                          <X size={12} />
                        </button>
                      </div>
                    );
                  })}
                </div>

                {tags.length === 0 && (
                  <p className="px-1 py-1.5 text-[11px] leading-5 text-faint">
                    {t("noTags")}
                  </p>
                )}

                <button
                  onClick={onNewTag}
                  className="mt-2 flex items-center gap-1 rounded-md px-1.5 py-1 text-[11px] text-muted transition hover:text-ink"
                >
                  <Plus size={12} />
                  {t("newTag")}
                </button>

                <button
                  onClick={onOpenRules}
                  className="mt-3 flex w-full items-center gap-1.5 rounded-md border border-line px-1.5 py-1 text-[11px] text-muted transition hover:border-accent hover:text-accent"
                >
                  <Wand2 size={12} />
                  {t("tagRules")}
                </button>
              </div>
            )}

            {ecosystems.length > 0 && (
              <div className="mt-6">
                <Label>{t("ecosystems")}</Label>
                <div className="flex flex-wrap gap-1 px-0.5">
                  {ecosystems.map((name) => (
                    <button
                      key={name}
                      onClick={() =>
                        onEcosystem(ecosystem === name ? null : name)
                      }
                      className={cx(
                        "rounded-md border px-1.5 py-0.5 text-[11px] transition",
                        ecosystem === name
                          ? "border-accent bg-accent-soft text-accent"
                          : "border-line text-muted hover:text-ink",
                      )}
                    >
                      {name}
                    </button>
                  ))}
                </div>
              </div>
            )}
          </div>
        </>
      ) : (
        <div className="flex flex-col items-center gap-3 px-1 py-3">
          <button
            onClick={onToggle}
            title={t("expandSidebar")}
            className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <PanelLeftOpen size={14} />
          </button>
          <button
            onClick={onToggle}
            title={t("scanFolders")}
            className="relative rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <FolderPlus size={14} />
            {roots.length > 0 && (
              <span className="absolute -top-0.5 -right-1 grid h-3.5 min-w-3.5 place-items-center rounded-full bg-accent px-0.5 text-[9px] leading-none text-white">
                {roots.length}
              </span>
            )}
          </button>
          <div className="flex flex-col items-center gap-1.5" title={t("tags")}>
            <Tags size={14} className="text-faint" />
            {tags.slice(0, 5).map((tag) => {
              const Icon = tagIcon(tag.icon);
              return (
                <span key={tag.name} title={tag.name}>
                  <Icon size={12} style={{ color: tag.color }} />
                </span>
              );
            })}
          </div>
          {ecosystems.length > 0 && <Layers size={14} className="text-faint" />}
        </div>
      )}
    </aside>
  );
}
