import { type ReactNode, useMemo, useState } from "react";
import {
  ChevronDown,
  ChevronRight,
  Folder,
  FolderOpen,
  FolderPlus,
  FolderX,
  Layers,
  PanelLeftClose,
  PanelLeftOpen,
  Pencil,
  Plus,
  RefreshCw,
  Tags,
  Trash2,
  Wand2,
  X,
} from "lucide-react";
import type { Project, Root, ScanSummary, Tag } from "../mygo";
import { useI18n } from "../i18n";
import { formatDate } from "../lib/format";
import { tagIcon } from "../lib/icons";
import { cx } from "../components/ui";

/** ProjectView is how the list of projects is narrowed down. */
export type ProjectView = "all" | "attention" | "pinned" | "recent";

type SectionKey = "folders" | "tags" | "ecosystems";
type CollapsedState = Record<SectionKey, boolean>;

const STORAGE_KEY = "repo-otter:sidebar-sections";

function loadCollapsed(): CollapsedState {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return { folders: false, tags: false, ecosystems: false };
    const parsed = JSON.parse(raw) as Partial<CollapsedState>;
    return {
      folders: Boolean(parsed.folders),
      tags: Boolean(parsed.tags),
      ecosystems: Boolean(parsed.ecosystems),
    };
  } catch {
    return { folders: false, tags: false, ecosystems: false };
  }
}

function saveCollapsed(next: CollapsedState) {
  try {
    window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  } catch {
    // Ignore storage errors in restricted environments.
  }
}

interface SectionHeaderProps {
  title: string;
  collapsed: boolean;
  onToggle: () => void;
  count?: number;
  badge?: ReactNode;
  actions?: ReactNode;
}

function SectionHeader({
  title,
  collapsed,
  onToggle,
  count,
  badge,
  actions,
}: SectionHeaderProps) {
  return (
    <div className="mb-1 flex items-center justify-between gap-1">
      <button
        type="button"
        onClick={onToggle}
        aria-expanded={!collapsed}
        className="flex min-w-0 flex-1 items-center gap-1 rounded px-0.5 py-0.5 text-left text-faint transition hover:text-ink"
      >
        {collapsed ? (
          <ChevronRight size={12} className="shrink-0" />
        ) : (
          <ChevronDown size={12} className="shrink-0" />
        )}
        <span className="truncate text-[10px] font-semibold tracking-wider uppercase">
          {title}
        </span>
        {typeof count === "number" && count > 0 && (
          <span className="shrink-0 text-[10px] font-normal tabular-nums text-faint">
            {count}
          </span>
        )}
        {badge}
      </button>
      {actions && (
        <div className="flex shrink-0 items-center gap-0.5">{actions}</div>
      )}
    </div>
  );
}

interface Props {
  roots: Root[];
  tags: Tag[];
  projects: Project[];
  /** summaries tell what the scans that were kept found. */
  summaries: ScanSummary[];
  /** open tells whether the navigation is shown. */
  open: boolean;
  onToggle: () => void;
  /** scope is the directory whose projects are shown, or none for every
   *  directory that was scanned. */
  scope: string | null;
  onSelectScope: (path: string | null) => void;
  activeTags: string[];
  ecosystem: string | null;
  scanning: boolean;
  onToggleTag: (name: string) => void;
  onEcosystem: (name: string | null) => void;
  onAddRoot: () => void;
  onRemoveRoot: (root: Root) => void;
  /** onScanRoot scans one directory, and not the others. */
  onScanRoot: (root: Root) => void;
  /** onConfigureExcludes opens the exclude patterns editor for a root. */
  onConfigureExcludes: (root: Root) => void;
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
  scope,
  onSelectScope,
  activeTags,
  ecosystem,
  scanning,
  onToggleTag,
  onEcosystem,
  onAddRoot,
  onRemoveRoot,
  onScanRoot,
  onConfigureExcludes,
  onNewTag,
  onEditTag,
  onDeleteTag,
  onOpenRules,
  showFilters,
}: Props) {
  const { t } = useI18n();
  const [collapsed, setCollapsed] = useState<CollapsedState>(loadCollapsed);

  const toggleSection = (key: SectionKey) => {
    setCollapsed((prev) => {
      const next = { ...prev, [key]: !prev[key] };
      saveCollapsed(next);
      return next;
    });
  };

  const summaryByPath = useMemo(() => {
    const map = new Map<string, ScanSummary>();
    for (const item of summaries) {
      map.set(item.path, item);
    }
    return map;
  }, [summaries]);

  const tagCounts = useMemo(() => {
    const map = new Map<string, number>();
    for (const project of projects) {
      for (const name of project.tags) {
        map.set(name, (map.get(name) ?? 0) + 1);
      }
    }
    return map;
  }, [projects]);

  const ecosystems = useMemo(
    () =>
      showFilters
        ? [...new Set(projects.map((p) => p.ecosystem).filter(Boolean))].sort()
        : [],
    [projects, showFilters],
  );

  const activeRoot = scope
    ? roots.find((root) => root.path === scope) ?? null
    : null;

  const hasOpenSiblingsAfterFolders =
    showFilters &&
    (!collapsed.tags || (ecosystems.length > 0 && !collapsed.ecosystems));

  const hasOpenEcosystems = ecosystems.length > 0 && !collapsed.ecosystems;

  return (
    <aside
      className={cx(
        "flex shrink-0 flex-col border-r border-line bg-panel transition-[width] duration-200 ease-out",
        open ? "w-[220px]" : "w-[44px]",
      )}
    >
      {open ? (
        <>
          <div className="flex items-center justify-between px-3 pt-2.5 pb-1.5">
            <span className="text-[10px] font-semibold tracking-wider text-faint uppercase">
              {t("navigation")}
            </span>
            <button
              type="button"
              onClick={onToggle}
              title={t("collapseSidebar")}
              className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
            >
              <PanelLeftClose size={13} />
            </button>
          </div>

          <div className="flex-1 overflow-y-auto px-2.5 pb-4">
            {/* Scan Folders */}
            <section>
              <SectionHeader
                title={t("scanFolders")}
                collapsed={collapsed.folders}
                onToggle={() => toggleSection("folders")}
                count={roots.length}
                badge={
                  collapsed.folders && activeRoot ? (
                    <span className="ml-0.5 max-w-[72px] truncate rounded bg-accent-soft px-1 py-px text-[10px] font-medium text-accent">
                      {activeRoot.name}
                    </span>
                  ) : null
                }
                actions={
                  <>
                    {scope && (
                      <button
                        type="button"
                        onClick={() => onSelectScope(null)}
                        className="rounded px-1 py-0.5 text-[10px] text-accent transition hover:underline"
                      >
                        {t("allFolders")}
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={onAddRoot}
                      disabled={scanning}
                      title={t("addFolder")}
                      aria-label={t("addFolder")}
                      className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink disabled:opacity-40"
                    >
                      <Plus size={13} />
                    </button>
                  </>
                }
              />

              {!collapsed.folders && (
                <>
                  {roots.length === 0 ? (
                    <div className="px-0.5">
                      <p className="px-1 py-1.5 text-[11px] leading-5 text-faint">
                        {t("noFolders")}
                      </p>
                      <button
                        type="button"
                        onClick={onAddRoot}
                        disabled={scanning}
                        className="mt-1 flex w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-line-strong py-1.5 text-[12px] text-muted transition hover:border-accent hover:text-accent disabled:opacity-40"
                      >
                        <FolderPlus size={13} />
                        {t("addFolder")}
                      </button>
                    </div>
                  ) : (
                    <div
                      className={cx(
                        "space-y-0.5",
                        hasOpenSiblingsAfterFolders &&
                          "max-h-[36vh] overflow-y-auto pr-0.5",
                      )}
                    >
                      {roots.map((root) => {
                        const summary = summaryByPath.get(root.path);
                        const active = scope === root.path;
                        const excludeNote =
                          root.excludes && root.excludes.length > 0
                            ? `\n${t("rootExcludesCount", { count: root.excludes.length })}`
                            : "";
                        const tooltip = summary
                          ? `${root.path}\n${t("folderScanned", {
                              count: summary.projects,
                              when: formatDate(summary.scannedAt, t),
                            })}${excludeNote}`
                          : `${root.path}${excludeNote}`;

                        return (
                          <div
                            key={root.path}
                            className={cx(
                              "group relative flex items-center rounded-md transition",
                              active ? "bg-accent-soft" : "hover:bg-elevated",
                            )}
                          >
                            <button
                              type="button"
                              onClick={() =>
                                onSelectScope(active ? null : root.path)
                              }
                              title={tooltip}
                              className="flex min-w-0 flex-1 items-center gap-1.5 px-1.5 py-1 text-left"
                            >
                              {active ? (
                                <FolderOpen
                                  size={13}
                                  className="shrink-0 text-accent"
                                />
                              ) : (
                                <Folder
                                  size={13}
                                  className="shrink-0 text-faint transition group-hover:text-muted"
                                />
                              )}
                              <span
                                className={cx(
                                  "min-w-0 flex-1 truncate text-[12px]",
                                  active
                                    ? "font-medium text-accent"
                                    : "text-ink",
                                )}
                              >
                                {root.name}
                              </span>
                              {summary && (
                                <span
                                  className={cx(
                                    "shrink-0 text-[10px] tabular-nums group-hover:invisible group-focus-within:invisible",
                                    active ? "text-accent/80" : "text-faint",
                                  )}
                                >
                                  {summary.projects}
                                </span>
                              )}
                            </button>

                            <div
                              className={cx(
                                "pointer-events-none absolute inset-y-0 right-0 flex items-center gap-0.5 rounded-r-md bg-gradient-to-l pr-1 pl-4 opacity-0 transition-opacity group-hover:pointer-events-auto group-hover:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100",
                                active
                                  ? "from-accent-soft via-accent-soft to-transparent"
                                  : "from-elevated via-elevated to-transparent",
                              )}
                            >
                              <button
                                type="button"
                                disabled={scanning}
                                className="rounded p-1 text-faint transition hover:text-ink disabled:opacity-40"
                                title={t("scanFolder")}
                                aria-label={t("scanFolder")}
                                onClick={() => onScanRoot(root)}
                              >
                                <RefreshCw size={12} />
                              </button>
                              <button
                                type="button"
                                disabled={scanning}
                                className={cx(
                                  "rounded p-1 transition disabled:opacity-40",
                                  root.excludes && root.excludes.length > 0
                                    ? "text-accent hover:text-ink"
                                    : "text-faint hover:text-ink",
                                )}
                                title={t("rootExcludes")}
                                aria-label={t("rootExcludes")}
                                onClick={() => onConfigureExcludes(root)}
                              >
                                <FolderX size={12} />
                              </button>
                              <button
                                type="button"
                                className="rounded p-1 text-faint transition hover:text-danger"
                                title={t("removeFolder")}
                                aria-label={t("removeFolder")}
                                onClick={() => onRemoveRoot(root)}
                              >
                                <Trash2 size={12} />
                              </button>
                            </div>
                          </div>
                        );
                      })}
                    </div>
                  )}
                </>
              )}
            </section>

            {/* Tags */}
            {showFilters && (
              <section className="mt-3 border-t border-line pt-3">
                <SectionHeader
                  title={t("tags")}
                  collapsed={collapsed.tags}
                  onToggle={() => toggleSection("tags")}
                  count={tags.length}
                  badge={
                    activeTags.length > 0 ? (
                      <span className="ml-0.5 rounded-full bg-accent-soft px-1.5 py-px text-[10px] font-medium tabular-nums text-accent">
                        {activeTags.length}
                      </span>
                    ) : null
                  }
                  actions={
                    <>
                      <button
                        type="button"
                        onClick={onOpenRules}
                        title={t("tagRules")}
                        aria-label={t("tagRules")}
                        className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
                      >
                        <Wand2 size={12} />
                      </button>
                      <button
                        type="button"
                        onClick={onNewTag}
                        title={t("newTag")}
                        aria-label={t("newTag")}
                        className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
                      >
                        <Plus size={13} />
                      </button>
                    </>
                  }
                />

                {!collapsed.tags && (
                  <>
                    {tags.length === 0 ? (
                      <div className="px-0.5">
                        <p className="px-1 py-1 text-[11px] leading-5 text-faint">
                          {t("noTags")}
                        </p>
                        <button
                          type="button"
                          onClick={onNewTag}
                          className="mt-1 flex items-center gap-1 rounded-md px-1.5 py-1 text-[11px] text-muted transition hover:text-ink"
                        >
                          <Plus size={12} />
                          {t("newTag")}
                        </button>
                      </div>
                    ) : (
                      <div
                        className={cx(
                          "space-y-0.5",
                          hasOpenEcosystems &&
                            "max-h-[28vh] overflow-y-auto pr-0.5",
                        )}
                      >
                        {tags.map((tag) => {
                          const active = activeTags.includes(tag.name);
                          const count = tagCounts.get(tag.name) ?? 0;
                          const Icon = tagIcon(tag.icon);

                          return (
                            <div
                              key={tag.name}
                              className={cx(
                                "group relative flex items-center rounded-md transition",
                                active ? "bg-accent-soft" : "hover:bg-elevated",
                              )}
                            >
                              <button
                                type="button"
                                onClick={() => onToggleTag(tag.name)}
                                title={tag.name}
                                className="flex min-w-0 flex-1 items-center gap-2 px-1.5 py-1 text-left"
                              >
                                <Icon
                                  size={12}
                                  className="shrink-0"
                                  style={{
                                    color: tag.color,
                                    opacity: active ? 1 : 0.7,
                                  }}
                                />
                                <span
                                  className={cx(
                                    "min-w-0 flex-1 truncate text-[12px]",
                                    active
                                      ? "font-medium text-accent"
                                      : "text-ink",
                                  )}
                                >
                                  {tag.name}
                                </span>
                                <span
                                  className={cx(
                                    "shrink-0 text-[10px] tabular-nums group-hover:invisible group-focus-within:invisible",
                                    active ? "text-accent/80" : "text-faint",
                                  )}
                                >
                                  {count}
                                </span>
                              </button>

                              <div
                                className={cx(
                                  "pointer-events-none absolute inset-y-0 right-0 flex items-center gap-0.5 rounded-r-md bg-gradient-to-l pr-1 pl-4 opacity-0 transition-opacity group-hover:pointer-events-auto group-hover:opacity-100 group-focus-within:pointer-events-auto group-focus-within:opacity-100",
                                  active
                                    ? "from-accent-soft via-accent-soft to-transparent"
                                    : "from-elevated via-elevated to-transparent",
                                )}
                              >
                                <button
                                  type="button"
                                  onClick={() => onEditTag(tag)}
                                  className="rounded p-1 text-faint transition hover:text-ink"
                                  title={t("editTag")}
                                  aria-label={t("editTag")}
                                >
                                  <Pencil size={12} />
                                </button>
                                <button
                                  type="button"
                                  onClick={() => onDeleteTag(tag.name)}
                                  className="rounded p-1 text-faint transition hover:text-danger"
                                  title={t("deleteTag")}
                                  aria-label={t("deleteTag")}
                                >
                                  <X size={12} />
                                </button>
                              </div>
                            </div>
                          );
                        })}
                      </div>
                    )}
                  </>
                )}
              </section>
            )}

            {/* Ecosystems */}
            {ecosystems.length > 0 && (
              <section className="mt-3 border-t border-line pt-3">
                <SectionHeader
                  title={t("ecosystems")}
                  collapsed={collapsed.ecosystems}
                  onToggle={() => toggleSection("ecosystems")}
                  count={ecosystems.length}
                  badge={
                    collapsed.ecosystems && ecosystem ? (
                      <span className="ml-0.5 max-w-[76px] truncate rounded bg-accent-soft px-1 py-px text-[10px] font-medium text-accent">
                        {ecosystem}
                      </span>
                    ) : null
                  }
                  actions={
                    ecosystem ? (
                      <button
                        type="button"
                        onClick={() => onEcosystem(null)}
                        title={ecosystem}
                        aria-label={ecosystem}
                        className="rounded p-1 text-accent transition hover:bg-accent-soft"
                      >
                        <X size={11} />
                      </button>
                    ) : null
                  }
                />

                {!collapsed.ecosystems && (
                  <div className="flex flex-wrap gap-1 px-0.5 pt-0.5">
                    {ecosystems.map((name) => (
                      <button
                        type="button"
                        key={name}
                        onClick={() =>
                          onEcosystem(ecosystem === name ? null : name)
                        }
                        className={cx(
                          "rounded-md border px-1.5 py-0.5 text-[11px] transition",
                          ecosystem === name
                            ? "border-accent bg-accent-soft font-medium text-accent"
                            : "border-line text-muted hover:border-line-strong hover:text-ink",
                        )}
                      >
                        {name}
                      </button>
                    ))}
                  </div>
                )}
              </section>
            )}
          </div>
        </>
      ) : (
        <div className="flex flex-col items-center gap-3 px-1 py-3">
          <button
            type="button"
            onClick={onToggle}
            title={t("expandSidebar")}
            className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <PanelLeftOpen size={14} />
          </button>
          <button
            type="button"
            onClick={onToggle}
            title={
              activeRoot
                ? `${t("scanFolders")}: ${activeRoot.name}`
                : t("scanFolders")
            }
            className={cx(
              "relative rounded p-1 transition hover:bg-elevated",
              scope ? "text-accent" : "text-faint hover:text-ink",
            )}
          >
            <FolderPlus size={14} />
            {roots.length > 0 && (
              <span className="absolute -top-0.5 -right-1 grid h-3.5 min-w-3.5 place-items-center rounded-full bg-accent px-0.5 text-[9px] leading-none text-white">
                {roots.length}
              </span>
            )}
          </button>
          {showFilters && (
            <button
              type="button"
              onClick={onToggle}
              className="flex flex-col items-center gap-1.5 rounded p-1 transition hover:bg-elevated"
              title={t("tags")}
            >
              <Tags
                size={14}
                className={activeTags.length > 0 ? "text-accent" : "text-faint"}
              />
              {tags.slice(0, 5).map((tag) => {
                const Icon = tagIcon(tag.icon);
                const active = activeTags.includes(tag.name);
                return (
                  <span key={tag.name} title={tag.name}>
                    <Icon
                      size={12}
                      style={{
                        color: tag.color,
                        opacity: active || activeTags.length === 0 ? 1 : 0.4,
                      }}
                    />
                  </span>
                );
              })}
            </button>
          )}
          {ecosystems.length > 0 && (
            <button
              type="button"
              onClick={onToggle}
              title={
                ecosystem ? `${t("ecosystems")}: ${ecosystem}` : t("ecosystems")
              }
              className={cx(
                "rounded p-1 transition hover:bg-elevated",
                ecosystem ? "text-accent" : "text-faint hover:text-ink",
              )}
            >
              <Layers size={14} />
            </button>
          )}
        </div>
      )}
    </aside>
  );
}
