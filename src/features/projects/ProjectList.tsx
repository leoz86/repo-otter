import { useEffect, useMemo, useRef, useState } from "react";
import {
  CheckSquare,
  GitBranch,
  LayoutGrid,
  List as ListIcon,
  FolderTree,
  Pin,
  Square,
} from "lucide-react";
import type { Project, Tag } from "../../mygo";
import { useI18n } from "../../i18n";
import { formatBytes, formatDate, shortPath } from "../../lib/format";
import { dedupeProjects } from "../../lib/scan";
import { tagIcon } from "../../lib/icons";
import type { Translate } from "../../lib/i18n";
import { Chip, cx, SizeBar, StackChips } from "../../components/ui";
import { ViewFilters, type ProjectView, type ViewCounts } from "./ViewFilters";

export type SortKey = "size" | "name" | "modified" | "source";
export type ListMode = "cards" | "list";

// The height of one row of the list, and of one row of cards, which the
// list needs to know to show what is in sight and no more.
const ROW_HEIGHT = 92;
const CARD_HEIGHT = 164;
// How wide a card is, and so how many of them fit in a row.
const CARD_WIDTH = 268;
// The room left between the navigation above and the first row of cards.
const CARD_GAP = 12;
// How many rows above and below the sight are kept.
const OVERSCAN = 4;

interface Props {
  projects: Project[];
  /** total is how many projects there are before the filters. */
  total: number;
  tags: Tag[];
  selected: string | null;
  sort: SortKey;
  onSort: (key: SortKey) => void;
  onSelect: (path: string) => void;
  /** onOpenDefault opens the project in the user's preferred editor on double-click. */
  onOpenDefault?: (path: string) => void;
  onToggleTag: (project: Project, tag: string) => void;
  mode: ListMode;
  onMode: (mode: ListMode) => void;
  /** picking tells whether the projects are picked for work on many of them
   *  at once. */
  picking: boolean;
  /** picked are the projects that are picked. */
  picked: string[];
  onPicking: (picking: boolean) => void;
  onTogglePick: (path: string) => void;
  /** empty says why the list is empty when nothing is in it. */
  empty?: { title: string; hint: string };
  /** view is how the projects are grouped. */
  view: ProjectView;
  onView: (view: ProjectView) => void;
  /** counts is how many projects are in each group. */
  counts: ViewCounts;
}

export function ProjectList({
  projects,
  total,
  tags,
  selected,
  sort,
  onSort,
  onSelect,
  onOpenDefault,
  onToggleTag,
  mode,
  onMode,
  picking,
  picked,
  onPicking,
  onTogglePick,
  empty,
  view,
  onView,
  counts,
}: Props) {
  const { t } = useI18n();
  const viewport = useRef<HTMLDivElement | null>(null);
  const [scrollTop, setScrollTop] = useState(0);
  const [height, setHeight] = useState(640);
  const [width, setWidth] = useState(900);

  // The list only draws what is in sight, so that a folder with thousands
  // of projects does not freeze the page.
  useEffect(() => {
    const element = viewport.current;
    if (!element) return;
    const observer = new ResizeObserver(() => {
      setHeight(element.clientHeight);
      setWidth(element.clientWidth);
    });
    observer.observe(element);
    setHeight(element.clientHeight);
    setWidth(element.clientWidth);
    return () => observer.disconnect();
  }, []);


  // Guarantee unique project keys so React's virtualized list reconciliation
  // can never orphan DOM nodes on duplicate keys.
  const items = useMemo(() => dedupeProjects(projects), [projects]);

  const columns = Math.max(1, Math.floor((width - 32) / CARD_WIDTH));
  const rows = Math.ceil(items.length / columns);
  const firstRow = Math.min(rows, Math.max(0, Math.floor(scrollTop / CARD_HEIGHT) - OVERSCAN));
  const lastRow = Math.min(rows, Math.ceil((scrollTop + height) / CARD_HEIGHT) + OVERSCAN);
  const start =
    mode === "cards"
      ? firstRow * columns
      : Math.min(items.length, Math.max(0, Math.floor(scrollTop / ROW_HEIGHT) - OVERSCAN));
  const visibleCount =
    mode === "cards"
      ? (lastRow - firstRow) * columns
      : Math.min(items.length - start, Math.ceil(height / ROW_HEIGHT) + OVERSCAN * 2);
  const visible = items.slice(start, start + Math.max(0, visibleCount));

  const TagIcons = ({ project }: { project: Project }) => {
    const tagOf = (name: string) => tags.find((tag) => tag.name === name);
    return (
      <>
        {project.tags.map((tag) => {
          const Icon = tagIcon(tagOf(tag)?.icon);
          return (
            <button
              key={tag}
              onClick={(e) => {
                e.stopPropagation();
                onToggleTag(project, tag);
              }}
              title={tag}
              className="shrink-0 transition hover:scale-125"
              style={{ color: tagOf(tag)?.color ?? "#94a3b8" }}
            >
              <Icon size={12} />
            </button>
          );
        })}
        {tags
          .filter((tag) => !project.tags.includes(tag.name))
          .slice(0, 3)
          .map((tag) => {
            const Icon = tagIcon(tag.icon);
            return (
              <button
                key={tag.name}
                onClick={(e) => {
                  e.stopPropagation();
                  onToggleTag(project, tag.name);
                }}
                title={tag.name}
                className="shrink-0 opacity-0 transition hover:opacity-100"
                style={{ color: tag.color }}
              >
                <Icon size={12} />
              </button>
            );
          })}
      </>
    );
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {/* The groups of the projects, and the controls of the list, are in
        *  one row: they all belong to the list. */}
      <div className="flex items-center gap-1 border-b border-line px-3 py-1.5">
        <ViewFilters view={view} onView={onView} counts={counts} />

        <div className="flex shrink-0 items-center gap-0.5">
          <button
            onClick={() => onPicking(!picking)}
            title={picking ? t("batchExit") : t("selectMode")}
            className={cx(
              "grid h-6 w-6 place-items-center rounded-md transition",
              picking ? "bg-accent-soft text-accent" : "text-faint hover:text-ink",
            )}
          >
            {picking ? <CheckSquare size={12} /> : <Square size={12} />}
          </button>
          <div className="flex items-center gap-0.5 rounded-lg border border-line p-0.5">
            <button
              onClick={() => onMode("cards")}
              title={t("viewCards")}
              className={cx(
                "grid h-6 w-6 place-items-center rounded-md transition",
                mode === "cards" ? "bg-accent-soft text-accent" : "text-faint hover:text-ink",
              )}
            >
              <LayoutGrid size={12} />
            </button>
            <button
              onClick={() => onMode("list")}
              title={t("viewList")}
              className={cx(
                "grid h-6 w-6 place-items-center rounded-md transition",
                mode === "list" ? "bg-accent-soft text-accent" : "text-faint hover:text-ink",
              )}
            >
              <ListIcon size={12} />
            </button>
          </div>
        </div>
      </div>

      {mode === "list" && (
        <div className="flex items-center gap-3 border-b border-line px-4 py-1.5 text-[11px] text-faint">
          <span className="w-6">{t("columnIndex")}</span>
          <span className="flex-1">{t("columnProject")}</span>
          <button
            onClick={() => onSort("size")}
            className={cx(
              "w-36 shrink-0 text-right transition hover:text-ink",
              sort === "size" && "text-ink",
            )}
          >
            {t("columnSize")}
          </button>
        </div>
      )}

      <div
        ref={viewport}
        onScroll={(e) => setScrollTop(e.currentTarget.scrollTop)}
        className="min-h-0 flex-1 overflow-y-auto"
      >
        {items.length === 0 ? (
          <div className="flex h-full flex-col items-center justify-center gap-3 px-6 text-center">
            {empty ? (
              <>
                <FolderTree size={22} className="text-faint" />
                <p className="text-[12px] text-muted">{empty.title}</p>
                <p className="max-w-64 text-[11px] leading-5 text-faint">{empty.hint}</p>
              </>
            ) : total === 0 ? (
              <>
                <img src="/icon.png" alt="" className="h-14 w-14 rounded-xl opacity-90" />
                <p className="text-[12px] text-muted">{t("emptyNothing")}</p>
                <p className="max-w-64 text-[11px] leading-5 text-faint">
                  {t("emptyNothingHint")}
                </p>
              </>
            ) : (
              <>
                <FolderTree size={22} className="text-faint" />
                <p className="text-[12px] text-muted">{t("emptyNoMatch")}</p>
                <p className="max-w-64 text-[11px] leading-5 text-faint">{t("emptyNoMatchHint")}</p>
              </>
            )}
          </div>
        ) : mode === "cards" ? (
          <div style={{ height: rows * CARD_HEIGHT + CARD_GAP, position: "relative" }}>
            <div
              className="absolute inset-x-4 top-3 grid gap-3"
              style={{
                gridTemplateColumns: `repeat(${columns}, minmax(0, 1fr))`,
                transform: `translateY(${firstRow * CARD_HEIGHT}px)`,
              }}
            >
              {visible.map((project, index) => (
                <Card
                  key={project.path}
                  project={project}
                  index={start + index}
                  selected={selected === project.path}
                  onSelect={() => onSelect(project.path)}
                  onOpenDefault={onOpenDefault ? () => onOpenDefault(project.path) : undefined}
                  tags={project.tags}
                  tagDots={<TagIcons project={project} />}
                  picking={picking}
                  picked={picked.includes(project.path)}
                  onTogglePick={() => onTogglePick(project.path)}
                />
              ))}
            </div>
          </div>
        ) : (
          <div style={{ height: items.length * ROW_HEIGHT, position: "relative" }}>
            <div style={{ transform: `translateY(${start * ROW_HEIGHT}px)` }}>
              {visible.map((project, index) => (
                <div
                  key={project.path}
                  onClick={() =>
                    picking ? onTogglePick(project.path) : onSelect(project.path)
                  }
                  onDoubleClick={() => {
                    if (!picking) onOpenDefault?.(project.path);
                  }}
                  title={picking ? undefined : t("doubleClickHint")}
                  style={{ height: ROW_HEIGHT }}
                  className={cx(
                    "grid cursor-pointer grid-cols-[minmax(0,1fr)_64px] items-center gap-2 overflow-hidden border-b border-line/60 px-4 transition",
                    picking && picked.includes(project.path)
                      ? "bg-accent-soft"
                      : selected === project.path
                        ? "bg-accent-soft"
                        : "hover:bg-elevated",
                  )}
                >
                  <div className="min-w-0">
                    {/* The name comes first and takes the room it needs. */}
                    <div className="flex items-center gap-1.5">
                      {picking ? (
                        <span className="shrink-0">
                          {picked.includes(project.path) ? (
                            <CheckSquare size={13} className="text-accent" />
                          ) : (
                            <Square size={13} className="text-faint" />
                          )}
                        </span>
                      ) : (
                        <span
                          className={cx(
                            "grid h-[18px] w-5 shrink-0 place-items-center rounded-md text-[10px] font-medium tabular-nums",
                            selected === project.path
                              ? "bg-accent text-white"
                              : "bg-line-strong text-muted",
                          )}
                        >
                          {start + index + 1}
                        </span>
                      )}
                      <span
                        className="min-w-0 flex-1 truncate text-[13px] font-medium text-ink"
                        title={project.name}
                      >
                        {project.name}
                      </span>
                      {project.pinned && (
                        <Pin
                          size={11}
                          className="shrink-0 text-amber-500"
                          fill="currentColor"
                        />
                      )}
                      {project.isWorktree && (
                        <span
                          className="shrink-0 rounded border border-violet-500/30 bg-violet-500/10 px-1 py-px text-[9px] font-medium text-violet-600 dark:text-violet-400"
                          title={project.worktreeMain || t("worktreeBadge")}
                        >
                          {t("worktreeBadge")}
                        </span>
                      )}
                      <Badges project={project} />
                      {project.primaryLang && (
                        <span
                          className="shrink-0 rounded px-1 py-px text-[10px] leading-4"
                          style={{
                            background: `${project.languages[0]?.color ?? "#94a3b8"}1f`,
                            color: project.languages[0]?.color ?? "#94a3b8",
                          }}
                        >
                          {project.primaryLang}
                        </span>
                      )}
                    </div>

                    <div className="mt-1 flex items-center gap-1.5 pl-[26px] text-[10px] text-faint">
                      <span className="min-w-0 flex-1 truncate" title={project.path}>
                        {shortPath(project.path, 2)}
                      </span>
                      {project.hasGit && (
                        <span
                          className="inline-flex max-w-[104px] shrink-0 items-center gap-0.5"
                          title={project.branch}
                        >
                          <GitBranch size={9} className="shrink-0" />
                          <span className="truncate">{project.branch || "—"}</span>
                        </span>
                      )}
                      {project.host && (
                        <span className="shrink-0">{project.host}</span>
                      )}
                    </div>

                    <div className="mt-1 flex items-center gap-1.5 pl-[26px] text-[10px] text-faint">
                      <span className="shrink-0 tabular-nums">
                        {t("source")} {formatBytes(project.sourceSize)} · {t("deps")}{" "}
                        {formatBytes(project.depSize)}
                      </span>
                    </div>

                    <div className="mt-1.5 flex items-center gap-1 pl-[26px]">
                      <StackChips
                        items={
                          project.ecosystem
                            ? [project.ecosystem, ...project.stack]
                            : project.stack
                        }
                        max={3}
                      />
                      <TagIcons project={project} />
                    </div>
                  </div>

                  <div className="w-16 shrink-0 text-right">
                    <div className="text-[12px] tabular-nums text-ink">
                      {formatBytes(project.totalSize)}
                    </div>
                    <div className="mt-1">
                      <SizeBar parts={sizeParts(project, t)} />
                    </div>
                    <div className="mt-1 text-[9px] text-faint">
                      {formatDate(project.modified, t)}
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

/** Card is one project, shown as a card. */
function Card({
  project,
  index,
  selected,
  onSelect,
  onOpenDefault,
  tagDots,
  picking,
  picked,
  onTogglePick,
}: {
  project: Project;
  index: number;
  selected: boolean;
  onSelect: () => void;
  onOpenDefault?: () => void;
  tags: string[];
  tagDots: React.ReactNode;
  picking: boolean;
  picked: boolean;
  onTogglePick: () => void;
}) {
  const { t } = useI18n();
  const marked = picking ? picked : selected;
  return (
    <div
      onClick={picking ? onTogglePick : onSelect}
      onDoubleClick={() => {
        if (!picking) onOpenDefault?.();
      }}
      title={picking ? undefined : t("doubleClickHint")}
      style={{ height: CARD_HEIGHT - 12 }}
      className={cx(
        "flex cursor-pointer flex-col overflow-hidden rounded-xl border p-3 transition",
        marked
          ? "border-accent bg-accent-soft"
          : "border-line bg-panel hover:border-line-strong hover:bg-elevated",
      )}
    >
      <div className="flex items-center gap-2">
        {picking ? (
          <span className="shrink-0">
            {picked ? (
              <CheckSquare size={13} className="text-accent" />
            ) : (
              <Square size={13} className="text-faint" />
            )}
          </span>
        ) : (
          <span
            className={cx(
              "grid h-[18px] w-5 shrink-0 place-items-center rounded-md text-[10px] font-medium tabular-nums",
              selected ? "bg-accent text-white" : "bg-line-strong text-muted",
            )}
          >
            {index + 1}
          </span>
        )}
        <span
          className="min-w-0 flex-1 truncate text-[13px] font-semibold text-ink"
          title={project.name}
        >
          {project.name}
        </span>
        {project.pinned && (
          <Pin size={11} className="shrink-0 text-amber-500" fill="currentColor" />
        )}
        {project.isWorktree && (
          <span
            className="shrink-0 rounded border border-violet-500/30 bg-violet-500/10 px-1 py-px text-[9px] font-medium text-violet-600 dark:text-violet-400"
            title={project.worktreeMain || t("worktreeBadge")}
          >
            WT
          </span>
        )}
        <Badges project={project} compact />
        {project.primaryLang && (
          <span
            className="shrink-0 rounded px-1 py-px text-[10px] leading-4"
            style={{
              background: `${project.languages[0]?.color ?? "#94a3b8"}1f`,
              color: project.languages[0]?.color ?? "#94a3b8",
            }}
          >
            {project.primaryLang}
          </span>
        )}
        {project.hasGit && (
          <span className="ml-auto inline-flex shrink-0 items-center gap-1 text-[10px] text-faint">
            <GitBranch size={10} />
            {project.branch || "—"}
          </span>
        )}
      </div>

      <div className="mt-1 truncate font-mono text-[10px] text-faint" title={project.path}>
        {shortPath(project.path, 2)}
      </div>

      {project.note && (
        <div className="mt-1 truncate text-[10px] text-muted" title={project.note}>
          {project.note}
        </div>
      )}

      <div className="mt-2 flex items-center gap-1 overflow-hidden">
        <StackChips
          items={project.ecosystem ? [project.ecosystem, ...project.stack] : project.stack}
          max={3}
        />
        <span className="ml-auto flex shrink-0 items-center gap-1">{tagDots}</span>
      </div>

      <div className="mt-auto">
        <div className="flex items-baseline justify-between text-[11px]">
          <span className="text-[13px] tabular-nums text-ink">
            {formatBytes(project.totalSize)}
          </span>
          <span className="text-[10px] text-faint">{formatDate(project.modified, t)}</span>
        </div>
        <div className="mt-1.5">
          <SizeBar
            parts={[
              { label: t("sourceSize"), value: project.sourceSize, className: "bg-accent" },
              { label: t("depSize"), value: project.depSize, className: "bg-amber-500" },
              { label: t("buildSize"), value: project.buildSize, className: "bg-slate-400" },
              { label: t("vcsSize"), value: project.vcsSize, className: "bg-violet-400" },
            ]}
          />
        </div>
      </div>
    </div>
  );
}

/** Badges tell what is waiting in the project: changes that are not
 *  committed, commits that are not pushed, or commits that came in from the
 *  remote. In the cards there is little room, so only a dot is shown there;
 *  hovering over it says what it is. */
function Badges({ project, compact }: { project: Project; compact?: boolean }) {
  const { t } = useI18n();
  const state = project.state;
  if (!state?.hasGit) return null;
  const items: { text: string; tone: string; dot: string }[] = [];
  if (state.dirty) {
    items.push({
      text: t("attentionDirty"),
      tone: "bg-amber-500/15 text-amber-600 dark:text-amber-400",
      dot: "bg-amber-500",
    });
  }
  if (state.unpushed > 0) {
    items.push({
      text: t("attentionUnpushed", { count: state.unpushed }),
      tone: "bg-amber-500/15 text-amber-600 dark:text-amber-400",
      dot: "bg-amber-500",
    });
  }
  if (state.behind > 0) {
    items.push({
      text: t("attentionBehind", { count: state.behind }),
      tone: "bg-sky-500/15 text-sky-600 dark:text-sky-400",
      dot: "bg-sky-500",
    });
  }
  if (!items.length) return null;

  if (compact) {
    return (
      <span
        className="shrink-0"
        title={items.map((item) => item.text).join(" \u00b7 ")}
      >
        <span className={cx("block h-1.5 w-1.5 rounded-full", items[0]!.dot)} />
      </span>
    );
  }

  return (
    <>
      {items.map((item) => (
        <span
          key={item.text}
          className={cx("shrink-0 rounded px-1 py-px text-[10px] leading-4", item.tone)}
        >
          {item.text}
        </span>
      ))}
    </>
  );
}

/** sizeParts are the parts the space of a project is divided into. */
function sizeParts(project: Project, t: Translate) {
  return [
    { label: t("sourceSize"), value: project.sourceSize, className: "bg-accent" },
    { label: t("depSize"), value: project.depSize, className: "bg-amber-500" },
    { label: t("buildSize"), value: project.buildSize, className: "bg-slate-400" },
    { label: t("vcsSize"), value: project.vcsSize, className: "bg-violet-400" },
    { label: t("categoryIde"), value: project.ideSize, className: "bg-cyan-500" },
    { label: t("categoryCache"), value: project.cacheSize, className: "bg-zinc-400" },
  ];
}
