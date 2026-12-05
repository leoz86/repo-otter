import { useEffect, useMemo, useState } from "react";
import { ChevronRight, Loader2 } from "lucide-react";
import {
  RepoService,
  type FolderAnalysis,
  type FolderEntry,
  type ReclaimReport,
  type Root,
  type SpaceAnalysis,
  type SpaceSlice,
} from "../../mygo";
import { useI18n } from "../../i18n";
import { categoryLabel } from "../../lib/labels";
import { errorMessage, formatBytes, percent } from "../../lib/format";
import { SpaceTreemap, type SpaceMode } from "./SpaceTreemap";
import { ReclaimView } from "../cleanup/ReclaimView";
import { cx } from "../../components/ui";

interface Props {
  roots: Root[];
  /** scope is the directory that is picked in the navigation, or none for
   *  every directory that was scanned. The space analysis is about that
   *  one, as the list of projects is. */
  scope: string | null;
  onSelectScope: (path: string | null) => void;
  selected: string | null;
  onSelect: (path: string) => void;
  /** onReveal shows a path in the file manager of the desktop. */
  onReveal: (path: string) => void;
  /** report is what the analysis of the reclaimable space found. */
  report: ReclaimReport | null;
  onRunReclaim: () => void;
  onAfterTrash?: () => void;
}

interface Drill {
  path: string;
  name: string;
  analysis: SpaceAnalysis;
  /** entries are the things in the directory, when it is one that was
   *  scanned. The ranking follows the drill when it has them. */
  entries?: FolderEntry[];
}

/** TOP is how many entries are told one by one. */
const TOP = 15;

/** Section is what the space analysis shows. */
type Section = "usage" | "reclaim";

export function SpaceView({
  roots,
  scope,
  onSelectScope,
  selected,
  onSelect,
  onReveal,
  report,
  onRunReclaim,
  onAfterTrash,
}: Props) {
  const { t } = useI18n();
  // What every scanned directory holds, by its path.
  const [folders, setFolders] = useState<Map<string, FolderAnalysis>>(new Map());
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [drill, setDrill] = useState<Drill | null>(null);
  const [mode, setMode] = useState<SpaceMode>("tree");
  // The part of the space analysis that is shown.
  const [section, setSection] = useState<Section>("usage");

  // Every directory is measured when the view opens, for the view may be
  // about any of them.
  useEffect(() => {
    if (roots.length === 0) {
      setFolders(new Map());
      return;
    }
    let alive = true;
    setLoading(true);
    setError(null);
    Promise.all(
      roots.map((root) =>
        RepoService.folderAnalysis(root.path).then((folder) => [root.path, folder] as const),
      ),
    )
      .then((pairs) => {
        if (!alive) return;
        setFolders(new Map(pairs));
      })
      .catch((e: unknown) => {
        if (alive) setError(errorMessage(e));
      })
      .finally(() => {
        if (alive) setLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [roots]);

  // The drill goes back to the top when the scope changes.
  useEffect(() => {
    setDrill(null);
  }, [scope]);

  const drillInto = async (path: string, name: string) => {
    // A directory that was scanned is already measured.
    const known = folders.get(path);
    if (known) {
      setDrill({ path, name, analysis: viewOfFolder(known), entries: known.entries });
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const analysis = await RepoService.analyze(path, {
        maxDepth: 4,
        maxChildren: 40,
        includeDeps: true,
      });
      setDrill({ path, name, analysis });
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setLoading(false);
    }
  };

  // The folder that is shown: the one that is picked, or all of them
  // together when none is.
  const folder = scope ? (folders.get(scope) ?? null) : null;

  // When no directory is picked, the tree is of the directories
  // themselves, so that the whole of the machine may be read at once.
  const allFolders = useMemo<SpaceAnalysis | null>(() => {
    if (scope || roots.length === 0) return null;
    const children = roots.map((root) => ({
      name: root.name,
      path: root.path,
      size: folders.get(root.path)?.total ?? 0,
      kind: "dir",
      category: "source",
      tool: "",
      language: "",
      children: [],
    }));
    const total = children.reduce((sum, child) => sum + child.size, 0);
    return {
      path: "",
      total,
      files: 0,
      dirs: roots.length,
      truncated: false,
      tree: {
        name: t("allFolders"),
        path: "",
        size: total,
        kind: "dir",
        category: "source",
        tool: "",
        language: "",
        children,
      },
      byCategory: mergeSlices(roots, folders, "byCategory"),
      byLanguage: mergeSlices(roots, folders, "byLanguage"),
    };
  }, [scope, roots, folders, t]);

  // The scope of the view: the directory that is picked, or all of them.
  const scopeView = useMemo<SpaceAnalysis | null>(() => {
    if (!folder) return null;
    return viewOfFolder(folder);
  }, [folder]);

  const entries = useMemo(() => {
    if (drill?.entries) {
      return [...drill.entries].sort((a, b) => b.size - a.size).map((entry) => ({
        name: entry.name,
        path: entry.path,
        size: entry.size,
        isProject: entry.isProject,
        files: entry.files,
      }));
    }
    if (folder) {
      return [...folder.entries]
        .sort((a, b) => b.size - a.size)
        .map((entry) => ({
          name: entry.name,
          path: entry.path,
          size: entry.size,
          isProject: entry.isProject,
          files: entry.files,
        }));
    }
    if (!allFolders?.tree) return [];
    return allFolders.tree.children
      .filter((child): child is NonNullable<typeof child> => child !== null)
      .map((child) => ({
        name: child.name,
        path: child.path,
        size: child.size,
        isProject: false,
        files: 0,
      }));
  }, [drill, folder, allFolders]);

  // The ranking follows the way the treemap is drawn.
  const ranking = useMemo(() => {
    if (mode === "category" || mode === "language") {
      const source = mode === "category" ? allFolders?.byCategory : allFolders?.byLanguage;
      if (source) {
        return source.map((slice) => ({
          name: categoryLabel(slice.kind, slice.name, t),
          path: slice.name,
          size: slice.size,
          isProject: false,
          files: 0,
        }));
      }
      const slices = mode === "category" ? folder?.byCategory : folder?.byLanguage;
      return (slices ?? []).map((slice) => ({
        name: categoryLabel(slice.kind, slice.name, t),
        path: slice.name,
        size: slice.size,
        isProject: false,
        files: 0,
      }));
    }
    return entries;
  }, [folder, allFolders, mode, entries, t]);

  const biggest = entries[0]?.size ?? 1;
  // How many projects are in the scope: the entries of a folder are its
  // projects, and when every folder is shown at once they are the
  // projects of all of them.
  const projectCount = drill?.entries || folder
    ? entries.filter((e) => e.isProject).length
    : [...folders.values()].reduce(
        (sum, f) => sum + f.entries.filter((e) => e.isProject).length,
        0,
      );
  // Only the biggest ones are told one by one.
  const shownRanking = ranking.slice(0, TOP);
  const restRanking = ranking.slice(TOP);
  const restSize = restRanking.reduce((sum, entry) => sum + entry.size, 0);
  // How much room the biggest ones take together.
  const topSize = shownRanking.reduce((sum, entry) => sum + entry.size, 0);
  // The whole of the scope.
  const total = folder?.total ?? allFolders?.total ?? 0;

  // The tree that is drawn: the one of the drill, or the scope itself.
  const tree = drill
    ? null
    : (scopeView ?? allFolders);

  return (
    <div className="flex min-w-0 flex-1 flex-col">
      <div className="flex items-center gap-2 border-b border-line px-4 py-2">
        {scope ? (
          <>
            <span className="text-[12px] font-medium text-ink">
              {folders.get(scope)?.name ?? roots.find((r) => r.path === scope)?.name}
            </span>
            <button
              onClick={() => onSelectScope(null)}
              className="rounded-md border border-line px-2 py-0.5 text-[11px] text-muted transition hover:text-ink"
            >
              {t("backToAll")}
            </button>
          </>
        ) : (
          <span className="text-[12px] font-medium text-ink">{t("allFolders")}</span>
        )}

        {drill && (
          <>
            <ChevronRight size={12} className="text-faint" />
            <span className="text-[12px] text-muted">{drill.name}</span>
            <button
              onClick={() => setDrill(null)}
              className="rounded-md border border-line px-2 py-0.5 text-[11px] text-muted transition hover:text-ink"
            >
              {t("backToFolder")}
            </button>
          </>
        )}

        <SectionSwitch value={section} onChange={setSection} />

        <span className="ml-auto text-[11px] text-faint">
          {section === "usage" && entries.length > 0
            ? t("itemsAndProjects", { items: entries.length, projects: projectCount })
            : ""}
        </span>
      </div>

      {section === "reclaim" ? (
        <ReclaimView
          report={report}
          scope={scope}
          onRunReclaim={onRunReclaim}
          onAfterTrash={onAfterTrash}
          onReveal={onReveal}
        />
      ) : (
        <div className="flex min-h-0 flex-1 gap-4 overflow-y-auto px-4 py-3">
          {error && <p className="pb-2 text-[12px] text-danger">{error}</p>}

          {loading && !drill && (
            <div className="flex flex-1 items-center justify-center gap-2 py-16 text-[12px] text-faint">
              <Loader2 size={13} className="animate-spin" />
              {t("measuringFolder")}
            </div>
          )}

          <div className="flex min-w-0 flex-1 flex-col gap-3">
            {tree && !drill && (
              <>
                <SpaceTreemap
                  key={tree.path || "all"}
                  analysis={tree}
                  mode={mode}
                  onMode={setMode}
                  onOpen={(path, name) => {
                    if (!path) return;
                    void drillInto(path, name);
                  }}
                  showLegend={false}
                  height={400}
                />
                {mode === "tree" && (
                  <p className="text-[11px] text-faint">
                    {t("topItems", { n: TOP, size: formatBytes(topSize) })}
                  </p>
                )}
              </>
            )}

            {drill && (
              <SpaceTreemap
                key={drill.path}
                analysis={drill.analysis}
                mode={mode}
                onMode={setMode}
                height={400}
              />
            )}
          </div>

          {entries.length > 0 && (
            <div className="w-[340px] shrink-0">
              <div className="pb-1.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
                {t("folderRank")}
              </div>
              <div className="space-y-0.5">
                {shownRanking.map((entry, index) => (
                  <button
                    key={entry.path}
                    onClick={() => {
                      if (entry.isProject) {
                        onSelect(entry.path);
                        return;
                      }
                      void drillInto(entry.path, entry.name);
                    }}
                    className={cx(
                      "grid w-full grid-cols-[20px_minmax(0,1fr)_76px_48px] items-center gap-2 rounded-md px-1.5 py-0.5 text-left transition hover:bg-elevated",
                      selected === entry.path && "bg-accent-soft",
                    )}
                  >
                    <span className="text-[11px] tabular-nums text-faint">{index + 1}</span>
                    <span className="min-w-0">
                      <span className="flex items-center gap-1.5">
                        <span className="truncate text-[12px] text-ink">{entry.name}</span>
                        {mode === "tree" && !entry.isProject && (
                          <span className="shrink-0 rounded border border-line px-1 text-[9px] text-faint">
                            {t("plainFolder")}
                          </span>
                        )}
                      </span>
                      <span className="mt-0.5 block h-0.5 overflow-hidden rounded-full bg-line">
                        <span
                          className={cx(
                            "block h-full rounded-full",
                            entry.isProject ? "bg-accent" : "bg-slate-400",
                          )}
                          style={{ width: `${percent(entry.size, biggest)}%` }}
                        />
                      </span>
                    </span>
                    <span className="text-right text-[12px] tabular-nums text-muted">
                      {formatBytes(entry.size)}
                    </span>
                    <span className="text-right text-[11px] tabular-nums text-faint">
                      {percent(entry.size, total).toFixed(1)}%
                    </span>
                  </button>
                ))}
              </div>
              {restRanking.length > 0 && (
                <div className="pt-1.5 text-[11px] text-faint">
                  {t("restItems", { n: restRanking.length, size: formatBytes(restSize) })}
                </div>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  );
}

/** viewOfFolder draws a directory that was scanned as a treemap of what is
 *  in it: its projects and its subdirectories, the biggest first. */
function viewOfFolder(folder: FolderAnalysis): SpaceAnalysis {
  const entries = [...folder.entries].sort((a, b) => b.size - a.size);
  const children = entries.slice(0, TOP).map((entry) => ({
    name: entry.name,
    path: entry.path,
    size: entry.size,
    kind: "dir",
    category: "source",
    tool: "",
    language: "",
    children: [],
  }));
  return {
    path: folder.path,
    total: folder.total,
    files: 0,
    dirs: 0,
    truncated: false,
    tree: {
      name: folder.name,
      path: folder.path,
      size: folder.total,
      kind: "dir",
      category: "source",
      tool: "",
      language: "",
      children,
    },
    byCategory: folder.byCategory,
    byLanguage: folder.byLanguage,
  };
}

/** mergeSlices puts the parts of several directories together. */
function mergeSlices(
  roots: Root[],
  folders: Map<string, FolderAnalysis>,
  key: "byCategory" | "byLanguage",
): SpaceSlice[] {
  const totals = new Map<string, SpaceSlice>();
  for (const root of roots) {
    const folder = folders.get(root.path);
    if (!folder) continue;
    for (const slice of folder[key]) {
      const known = totals.get(slice.name);
      if (known) {
        known.size += slice.size;
        continue;
      }
      totals.set(slice.name, { ...slice });
    }
  }
  return [...totals.values()].sort((a, b) => b.size - a.size);
}

/** SectionSwitch tells which part of the space analysis is shown. */
function SectionSwitch({
  value,
  onChange,
}: {
  value: Section;
  onChange: (next: Section) => void;
}) {
  const { t } = useI18n();
  return (
    <div className="flex items-center gap-0.5 rounded-lg bg-elevated p-0.5">
      <button
        onClick={() => onChange("usage")}
        className={cx(
          "rounded-md px-2 py-0.5 text-[11px] transition",
          value === "usage" ? "bg-panel font-medium text-ink" : "text-muted hover:text-ink",
        )}
      >
        {t("spaceUsage")}
      </button>
      <button
        onClick={() => onChange("reclaim")}
        className={cx(
          "rounded-md px-2 py-0.5 text-[11px] transition",
          value === "reclaim" ? "bg-panel font-medium text-ink" : "text-muted hover:text-ink",
        )}
      >
        {t("viewReclaim")}
      </button>
    </div>
  );
}
