import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Channel } from "mygo-runtime";
import { X } from "lucide-react";
import {
  RepoService,
  type Project,
  type ProjectState,
  type ReclaimProgress,
  type ReclaimReport,
  type Root,
  type ScanDiff,
  type ScanOptions,
  type ScanProgress,
  type ScanSummary,
  type Settings,
  type Tag,
  type TagRule,
} from "../mygo";
import { events } from "../mygo";
import { Sidebar } from "./Sidebar";
import {
  ProjectList,
  type ListMode,
  type SortKey,
} from "../features/projects/ProjectList";
import { DiffStrip, TopBar, type View } from "./TopBar";
import { DetailPanel } from "../features/projects/DetailPanel";
import { SpaceView } from "../features/space/SpaceView";
import { SystemCleanupView } from "../features/cleanup/SystemCleanupView";
import { ReclaimModal } from "../features/cleanup/ReclaimModal";
import { ViewFilters, type ProjectView, type ViewCounts } from "../features/projects/ViewFilters";
import { BatchBar } from "../features/projects/BatchBar";
import { AboutView } from "../features/about/AboutView";
import { ScanModal } from "../features/scan/ScanModal";
import { ScanStatus } from "../features/scan/ScanStatus";
import { TagRulesModal } from "../features/tags/TagRulesModal";
import { TagEditorModal } from "../features/tags/TagEditorModal";
import { RemoveFolderModal } from "../features/scan/ConfirmModal";
import { ExcludesModal } from "../features/scan/ExcludesModal";
import { CommandPalette } from "../features/search/CommandPalette";
import { normalizePathKey, underDir } from "../lib/paths";
import { dedupeProjects, mergeScan } from "../lib/scan";
import { matchesProjectQuery } from "../lib/search";
import { I18nProvider, type Theme } from "../i18n";
import { translate, type Lang, type MessageKey } from "../lib/i18n";
import { errorMessage } from "../lib/format";

const message = errorMessage;

// The languages the interface speaks.
const LANGS: Lang[] = ["zh-CN", "zh-TW", "ja-JP", "en-US"];

export default function App() {
  const [roots, setRoots] = useState<Root[]>([]);
  const [tags, setTags] = useState<Tag[]>([]);
  const [rules, setRules] = useState<TagRule[]>([]);
  // Whether the rules that label the projects on their own are shown.
  const [rulesOpen, setRulesOpen] = useState(false);
  // The label that is being written, and whether the editor is open.
  const [tagEditor, setTagEditor] = useState<{ tag: Tag | null } | null>(null);
  const [projects, setProjects] = useState<Project[]>([]);
  const [selected, setSelected] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [activeTags, setActiveTags] = useState<string[]>([]);
  const [ecosystem, setEcosystem] = useState<string | null>(null);
  const [sort, setSort] = useState<SortKey>("size");
  const [scanning, setScanning] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [loaded, setLoaded] = useState(false);
  const [view, setView] = useState<View>("list");
  const [progress, setProgress] = useState<ScanProgress | null>(null);
  // The directory that was just added and waits for the user to say whether
  // it should be scanned now.
  const [pendingRoot, setPendingRoot] = useState<Root | null>(null);
  // The directory that is about to be removed and waits to be confirmed.
  const [removingRoot, setRemovingRoot] = useState<Root | null>(null);
  // The directory whose exclude patterns are being edited.
  const [excludingRoot, setExcludingRoot] = useState<Root | null>(null);
  // Whether the Cmd/Ctrl+K command palette is open.
  const [paletteOpen, setPaletteOpen] = useState(false);
  // The scan that runs, so that an old one does not report on the new one.
  const scanSeq = useRef(0);
  // The directory that is being scanned, or none when every directory is
  // scanned at once.
  const [scanScope, setScanScope] = useState<string | null>(null);
  // What the scan said when it ended.
  const [scanDone, setScanDone] = useState<string | null>(null);
  // The newest scan the page has heard of, so that a late report of an
  // older scan is ignored.
  const scanId = useRef(0);
  // What the last scan found to be changed.
  const [diff, setDiff] = useState<ScanDiff | null>(null);
  // What the scans that were kept found, and when they ran.
  const [summaries, setSummaries] = useState<ScanSummary[]>([]);
  const [settings, setSettings] = useState<Settings>({
    lang: "zh-CN",
    theme: "system",
    maxDepth: 4,
    sidebar: true,
    version: "0.1.0",
    defaultEditor: "",
    defaultTerminal: "",
    openAtLogin: false,
  });
  const [openAtLoginBusy, setOpenAtLoginBusy] = useState(false);
  const [openAtLoginError, setOpenAtLoginError] = useState<string | null>(null);
  const [options, setOptions] = useState<ScanOptions>({
    root: "",
    maxDepth: 4,
    includeHidden: false,
    includeGoCache: true,
  });
  // The language of the interface and how the app is shown.
  const [lang, setLang] = useState<Lang>("zh-CN");
  const [theme, setTheme] = useState<Theme>("system");
  // The text of the app, in the language it is shown in.
  const t2 = useCallback(
    (key: MessageKey, vars?: Record<string, string | number>) =>
      translate(lang, key, vars),
    [lang],
  );
  // The projects are shown as cards by default.
  const [listMode, setListMode] = useState<ListMode>("cards");
  // The navigation on the left can be folded away.
  const [sidebarOpen, setSidebarOpen] = useState(true);
  // The directory whose projects are shown; none means every directory
  // that was scanned.
  const [scope, setScope] = useState<string | null>(null);
  // What the analysis of the reclaimable space found.
  const [reclaim, setReclaim] = useState<ReclaimReport | null>(null);
  const [reclaimRunning, setReclaimRunning] = useState(false);
  const [reclaimProgress, setReclaimProgress] = useState<ReclaimProgress | null>(null);
  // How the list of projects is narrowed down.
  const [projectView, setProjectView] = useState<ProjectView>("all");
  // The projects that are picked in the list, for the work on many of them
  // at once.
  const [picked, setPicked] = useState<string[]>([]);
  // Whether the list is in the mode where projects are picked.
  const [picking, setPicking] = useState(false);

  const scan = useCallback(async (root?: string, force = false) => {
    const seq = ++scanSeq.current;
    setScanning(true);
    setScanScope(root ? (roots.find((r) => r.path === root)?.name ?? root) : null);
    setError(null);
    setProgress(null);
    setDiff(null);
    setPendingRoot(null);
    setSelected(null);
    setScanDone(null);
    // Only the projects of the directory that is scanned are replaced by
    // what the scan finds. The projects of the other directories stay in
    // the list, for they were not looked at again.
    const existing = projects;
    const others = root ? existing.filter((p) => !underDir(p.path, root)) : [];
    // The projects of the directory that is scanned are shown as they were
    // until the scan finds them again, so that the list does not empty
    // itself while the scan runs.
    const found = new Map<string, Project>();
    for (const p of root ? existing.filter((p) => underDir(p.path, root)) : []) {
      found.set(normalizePathKey(p.path), p);
    }
    setProjects(dedupeProjects([...others, ...found.values()]));
    try {
      const channel = new Channel<Project>();
      const done = RepoService.scan({ ...options, root: root ?? "", force }, channel);
      const buffer: Project[] = [];
      let dirty = false;
      let flushTimer: ReturnType<typeof setTimeout> | null = null;
      const scheduleFlush = () => {
        if (flushTimer !== null) return;
        flushTimer = setTimeout(() => {
          flushTimer = null;
          if (!dirty || scanSeq.current !== seq) return;
          dirty = false;
          setProjects(dedupeProjects([...others, ...found.values()]));
        }, 120);
      };
      try {
        for await (const project of channel) {
          if (scanSeq.current !== seq) break;
          buffer.push(project);
          found.set(normalizePathKey(project.path), project);
          dirty = true;
          scheduleFlush();
        }
      } finally {
        if (flushTimer !== null) clearTimeout(flushTimer);
      }
      await done;
      if (scanSeq.current !== seq) return;
      const uniqueScanned = dedupeProjects(buffer);
      const merged = mergeScan(existing, root, uniqueScanned);
      setProjects(merged);
      // 扫完就展示第一个项目。
      setSelected(uniqueScanned[0]?.path ?? merged[0]?.path ?? null);
      setScanDone(t2("scanDone", { count: uniqueScanned.length }));
      const [changes, summaries] = await Promise.all([
        RepoService.lastDiff(),
        RepoService.scanSummaries(),
      ]);
      if (scanSeq.current !== seq) return;
      setDiff(changes);
      setSummaries(summaries);
    } catch (e) {
      if (scanSeq.current === seq) setError(message(e));
    } finally {
      if (scanSeq.current === seq) setScanning(false);
    }
  }, [options, projects, roots, t2]);

  const cancelScan = useCallback(() => {
    scanSeq.current += 1;
    setScanning(false);
    setProgress(null);
    setScanDone(t2("scanStopped"));
    void RepoService.cancelScan();
  }, [t2]);

  // The report of what can be taken back. It is about the machine, and
  // the space analysis reads it as it is.
  const runReclaim = useCallback(async () => {
    setReclaimRunning(true);
    setReclaimProgress(null);
    try {
      setReclaim(await RepoService.reclaim({ topFiles: 30, staleDays: 180 }));
    } catch (e) {
      setError(message(e));
    } finally {
      setReclaimRunning(false);
    }
  }, []);

  // Keep the open-at-login switch in sync when toggled from the native tray menu.
  useEffect(() => {
    const off = events.openAtLoginChanged.on((enabled) => {
      setSettings((prev) => ({ ...prev, openAtLogin: enabled }));
      setOpenAtLoginError(null);
    });
    return off;
  }, []);

  const toggleOpenAtLogin = useCallback(async (next: boolean) => {
    setOpenAtLoginBusy(true);
    setOpenAtLoginError(null);
    setSettings((prev) => ({ ...prev, openAtLogin: next }));
    try {
      await RepoService.setOpenAtLogin(next);
    } catch (e) {
      setOpenAtLoginError(message(e));
      try {
        const current = await RepoService.settings();
        setSettings(current);
      } catch {
        setSettings((prev) => ({ ...prev, openAtLogin: !next }));
      }
    } finally {
      setOpenAtLoginBusy(false);
    }
  }, []);

  // The report tells how far it has come.
  useEffect(() => {
    const off = events.reclaimProgress.on((p) => setReclaimProgress(p));
    return off;
  }, []);

  // The projects are read again, so that what the app keeps about them is
  // shown.
  const reloadProjects = useCallback(async () => {
    try {
      setProjects(dedupeProjects(await RepoService.cachedProjects()));
    } catch (e) {
      setError(message(e));
    }
  }, []);

  const reloadAll = useCallback(async () => {
    try {
      const [roots, tags, rules, cached, summaries, nextSettings] = await Promise.all([
        RepoService.roots(),
        RepoService.tags(),
        RepoService.tagRules(),
        RepoService.cachedProjects(),
        RepoService.scanSummaries(),
        RepoService.settings(),
      ]);
      setRoots(roots);
      setTags(tags);
      setRules(rules);
      setProjects(dedupeProjects(cached));
      setSummaries(summaries);
      setSettings(nextSettings);
    } catch (e) {
      setError(message(e));
    }
  }, []);

  const refreshProject = useCallback(async (path: string) => {
    try {
      const updated = await RepoService.refreshProject(path);
      setProjects((current) =>
        current.map((p) => (p.path === path ? updated : p)),
      );
      setSummaries(await RepoService.scanSummaries());
    } catch (e) {
      setError(message(e));
    }
  }, []);

  const openInDefault = useCallback(
    async (path: string, kind: "editor" | "terminal") => {
      try {
        await RepoService.openInDefault(path, kind);
        await reloadProjects();
      } catch (e) {
        setError(message(e));
      }
    },
    [reloadProjects],
  );

  const setDefaultOpener = useCallback(
    async (kind: "editor" | "terminal", id: string) => {
      try {
        await RepoService.setDefaultOpener(kind, id);
        setSettings((prev) =>
          kind === "terminal"
            ? { ...prev, defaultTerminal: id }
            : { ...prev, defaultEditor: id },
        );
      } catch (e) {
        setError(message(e));
      }
    },
    [],
  );

  const saveRootExcludes = useCallback(async (rootPath: string, patterns: string[]) => {
    setExcludingRoot(null);
    try {
      await RepoService.setRootExcludes(rootPath, patterns);
      setRoots(await RepoService.roots());
    } catch (e) {
      setError(message(e));
    }
  }, []);

  // The view of the list.
  const changeView = useCallback((next: ProjectView) => {
    setProjectView(next);
  }, []);

  // The scan tells how far it has come.
  useEffect(() => {
    const off = events.scanProgress.on((p) => {
      if (p.id < scanId.current) return;
      scanId.current = p.id;
      setProgress(p);

    });
    return off;
  }, []);

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        // 上次扫描的结果已经存在，不用再扫一遍。
        const [roots, tags, options, cached, summaries, settings, rules] =
          await Promise.all([
            RepoService.roots(),
            RepoService.tags(),
            RepoService.options(),
            RepoService.cachedProjects(),
            RepoService.scanSummaries(),
            RepoService.settings(),
            RepoService.tagRules(),
          ]);
        if (!alive) return;
        setRoots(roots);
        setTags(tags);
        setRules(rules);
        setOptions(options);
        const uniqueCached = dedupeProjects(cached);
        setProjects(uniqueCached);
        setSummaries(summaries);
        if (uniqueCached[0]) setSelected(uniqueCached[0].path);
        setSidebarOpen(settings.sidebar);
        setSettings(settings);
        // Keep the language that is kept in the settings, whichever of the
        // four it is.
        const kept = LANGS.includes(settings.lang as Lang)
          ? (settings.lang as Lang)
          : "zh-CN";
        setLang(kept);
        setTheme(settings.theme === "light" || settings.theme === "dark" ? settings.theme : "system");
      } catch (e) {
        if (alive) setError(message(e));
      } finally {
        if (alive) setLoaded(true);
      }
    })();
    return () => {
      alive = false;
    };
  }, []);

  const addRoot = async () => {
    try {
      const root = await RepoService.pickRoot();
      if (!root.path) return;
      setRoots(await RepoService.roots());
      setScope(root.path);
      setPendingRoot(root);
    } catch (e) {
      setError(message(e));
    }
  };

  const removeRoot = async (root: Root) => {
    setRemovingRoot(null);
    try {
      await RepoService.removeRoot(root.path);
      const [nextRoots, cached, nextSummaries] = await Promise.all([
        RepoService.roots(),
        RepoService.cachedProjects(),
        RepoService.scanSummaries(),
      ]);
      setRoots(nextRoots);
      setProjects(dedupeProjects(cached));
      setSummaries(nextSummaries);
      if (scope === root.path) setScope(null);
    } catch (e) {
      setError(message(e));
    }
  };

  const changeLang = async (next: Lang) => {
    setLang(next);
    try {
      await RepoService.setLanguage(next);
    } catch (e) {
      setError(message(e));
    }
  };

  const toggleSidebar = async () => {
    const next = !sidebarOpen;
    setSidebarOpen(next);
    try {
      await RepoService.setSidebar(next);
    } catch (e) {
      setError(message(e));
    }
  };

  const changeTheme = async (next: Theme) => {
    setTheme(next);
    try {
      await RepoService.setTheme(next);
    } catch (e) {
      setError(message(e));
    }
  };

  const createTag = async (name: string, color: string, icon: string) => {
    try {
      await RepoService.createTag(name, color, icon);
      setTags(await RepoService.tags());
    } catch (e) {
      setError(message(e));
    }
  };

  const updateTag = async (name: string, color: string, icon: string) => {
    try {
      await RepoService.updateTag(name, color, icon);
      setTags(await RepoService.tags());
    } catch (e) {
      setError(message(e));
    }
  };

  const deleteTag = async (name: string) => {
    setRemovingRoot(null);
    try {
      await RepoService.deleteTag(name);
      setTags(await RepoService.tags());
      setRules(await RepoService.tagRules());
      setActiveTags((current) => current.filter((t) => t !== name));
      setProjects((current) =>
        current.map((p) => ({ ...p, tags: p.tags.filter((t) => t !== name) })),
      );
    } catch (e) {
      setError(message(e));
    }
  };

  const toggleProjectTag = async (project: Project, tag: string) => {
    const auto = project.autoTags ?? [];
    const manual = project.manualTags ?? [];
    const off = project.offTags ?? [];
    const on = project.tags.includes(tag);

    // A label that a rule put on is turned off by remembering it, so that
    // the rule does not put it on again. A label the user put on by hand
    // is simply taken away.
    let nextManual = manual;
    let nextOff = off;
    if (auto.includes(tag)) {
      nextManual = manual.filter((t) => t !== tag);
      nextOff = on ? [...off.filter((t) => t !== tag), tag] : off.filter((t) => t !== tag);
    } else {
      nextManual = on ? manual.filter((t) => t !== tag) : [...manual, tag];
    }

    const next = on ? project.tags.filter((t) => t !== tag) : [...project.tags, tag];
    setProjects((current) =>
      current.map((p) =>
        p.path === project.path
          ? { ...p, tags: next, manualTags: nextManual, offTags: nextOff }
          : p,
      ),
    );
    try {
      await RepoService.setProjectTags(project.path, nextManual, nextOff);
    } catch (e) {
      setError(message(e));
    }
  };

  // What the user wrote about the project is kept.
  const saveNote = async (path: string, note: string) => {
    setProjects((current) =>
      current.map((p) => (p.path === path ? { ...p, note } : p)),
    );
    try {
      await RepoService.setNote(path, note);
    } catch (e) {
      setError(message(e));
    }
  };

  // The project is kept at the top of the list, or taken off the top.
  const togglePin = async (project: Project) => {
    const next = !project.pinned;
    setProjects((current) =>
      current.map((p) => (p.path === project.path ? { ...p, pinned: next } : p)),
    );
    try {
      await RepoService.setPinned(project.path, next);
    } catch (e) {
      setError(message(e));
    }
  };

  // The work on many projects at once.
  const batchTag = async (tag: string, on: boolean) => {
    try {
      await RepoService.setTagBatch(picked, tag, on);
      const cached = await RepoService.cachedProjects();
      setProjects(dedupeProjects(cached));
    } catch (e) {
      setError(message(e));
    }
  };

  const batchPin = async (pinned: boolean) => {
    try {
      await RepoService.setPinnedBatch(picked, pinned);
      const cached = await RepoService.cachedProjects();
      setProjects(dedupeProjects(cached));
    } catch (e) {
      setError(message(e));
    }
  };

  const togglePick = (path: string) => {
    setPicked((current) =>
      current.includes(path)
        ? current.filter((p) => p !== path)
        : [...current, path],
    );
  };

  // The rules are kept, and the projects are labelled again with them.
  const refreshRules = async () => {    try {
      const [rules, cached] = await Promise.all([
        RepoService.tagRules(),
        RepoService.cachedProjects(),
      ]);
      const uniqueCached = dedupeProjects(cached);
      setRules(rules);
      setProjects(uniqueCached);
      setSelected((current) => current ?? uniqueCached[0]?.path ?? null);
    } catch (e) {
      setError(message(e));
    }
  };

  const saveRule = async (rule: TagRule) => {
    try {
      await RepoService.saveTagRule(rule);
      await refreshRules();
    } catch (e) {
      setError(message(e));
    }
  };

  const deleteRule = async (id: string) => {
    try {
      await RepoService.deleteTagRule(id);
      await refreshRules();
    } catch (e) {
      setError(message(e));
    }
  };

  // The scope: the directory that is looked at, and the labels and the
  // ecosystem that are picked. It is the same for every way of putting the
  // projects in order.
  const scoped = useMemo(() => {
    let list = projects;
    if (scope) {
      list = list.filter((p) => underDir(p.path, scope));
    }
    if (activeTags.length) {
      list = list.filter((p) => activeTags.every((t) => p.tags.includes(t)));
    }
    if (ecosystem) {
      list = list.filter((p) => p.ecosystem === ecosystem);
    }
    return list;
  }, [projects, scope, activeTags, ecosystem]);

  // How many projects are in each group, within the scope. The numbers are
  // of the scope, so that they say how many there are to see.
  const viewCounts = useMemo<ViewCounts>(() => {
    let attention = 0;
    let pinned = 0;
    let recent = 0;
    for (const p of scoped) {
      if (p.state?.dirty || (p.state?.unpushed ?? 0) > 0 || (p.state?.behind ?? 0) > 0) {
        attention++;
      }
      if (p.pinned) pinned++;
      if (p.lastOpened) recent++;
    }
    return { all: scoped.length, attention, pinned, recent };
  }, [scoped]);

  const filtered = useMemo(() => {
    let list = scoped;
    if (query.trim()) {
      list = list.filter((p) => matchesProjectQuery(p, query));
    }
    if (projectView === "attention") {
      list = list.filter(
        (p) => p.state?.dirty || (p.state?.unpushed ?? 0) > 0 || (p.state?.behind ?? 0) > 0,
      );
    } else if (projectView === "pinned") {
      list = list.filter((p) => p.pinned);
    } else if (projectView === "recent") {
      list = list.filter((p) => p.lastOpened);
    }
    const sorted = [...list];
    sorted.sort((a, b) => {
      if (projectView === "recent") {
        return b.lastOpened.localeCompare(a.lastOpened);
      }
      switch (sort) {
        case "name":
          return a.name.localeCompare(b.name, "zh-Hans-CN");
        case "modified":
          return b.modified.localeCompare(a.modified);
        case "source":
          return b.sourceSize - a.sourceSize;
        default:
          return b.totalSize - a.totalSize;
      }
    });
    return sorted;
  }, [scoped, query, sort, projectView]);

  const selectedProject = useMemo(
    () => projects.find((p) => p.path === selected) ?? null,
    [projects, selected],
  );

  const totalSize = useMemo(
    () => projects.reduce((sum, p) => sum + p.totalSize, 0),
    [projects],
  );

  // Global keyboard shortcuts:
  // - Cmd/Ctrl+K toggles the quick-jump command palette (no system conflict;
  //   conflicting system shortcuts like Cmd+C/Cmd+F/Cmd+W are never bound).
  // - Escape stops the scan, closes the palette, or closes the detail drawer.
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.isComposing) return;
      if (
        (event.metaKey || event.ctrlKey) &&
        !event.altKey &&
        !event.shiftKey &&
        event.key.toLowerCase() === "k"
      ) {
        event.preventDefault();
        setPaletteOpen((open) => !open);
        return;
      }
      if (event.key !== "Escape") return;
      if (paletteOpen) {
        setPaletteOpen(false);
        return;
      }
      if (excludingRoot) {
        setExcludingRoot(null);
        return;
      }
      if (scanning) {
        cancelScan();
        return;
      }
      if (selectedProject) setSelected(null);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [selectedProject, scanning, paletteOpen, excludingRoot, cancelScan]);

  return (
    <I18nProvider lang={lang} theme={theme} onLang={changeLang} onTheme={changeTheme}>
    <div className="flex h-full flex-col bg-canvas text-ink">
      <TopBar
        view={view}
        onView={setView}
        query={query}
        onQuery={setQuery}
        projectCount={projects.length}
        totalSize={totalSize}
        scanning={scanning}
        scanningLabel={
          progress?.phase === "measure"
            ? `扫描中 ${progress.done}/${progress.total}`
            : "扫描中"
        }
        error={error}
        canScan={roots.length > 0}
        onScan={(force) => (scanning ? cancelScan() : void scan(undefined, force))}
        scanAllLabel={t2("scanAll")}
        onCancel={cancelScan}
        onOpenPalette={() => setPaletteOpen(true)}
        openAtLogin={settings.openAtLogin}
        openAtLoginBusy={openAtLoginBusy}
        openAtLoginError={openAtLoginError}
        onToggleOpenAtLogin={(next) => void toggleOpenAtLogin(next)}
      />

      <CommandPalette
        open={paletteOpen}
        projects={projects}
        onClose={() => setPaletteOpen(false)}
        onSelectProject={(path) => {
          setView("list");
          setSelected(path);
        }}
        onOpenEditor={(path) => void openInDefault(path, "editor")}
        onOpenTerminal={(path) => void openInDefault(path, "terminal")}
        onReveal={(path) => {
          void RepoService.reveal(path).catch((e: unknown) => setError(message(e)));
        }}
      />

      {excludingRoot && (
        <ExcludesModal
          root={excludingRoot}
          onSave={(rootPath, patterns) => void saveRootExcludes(rootPath, patterns)}
          onClose={() => setExcludingRoot(null)}
        />
      )}

      {removingRoot && (
        <RemoveFolderModal
          root={removingRoot}
          onConfirm={() => void removeRoot(removingRoot)}
          onCancel={() => setRemovingRoot(null)}
        />
      )}

      {diff && !diff.empty && <DiffStrip diff={diff} onClose={() => setDiff(null)} />}

      {rulesOpen && (
        <TagRulesModal
          tags={tags}
          rules={rules}
          onClose={() => setRulesOpen(false)}
          onSave={(rule) => void saveRule(rule)}
          onDelete={(id) => void deleteRule(id)}
        />
      )}

      {tagEditor && (
        <TagEditorModal
          tag={tagEditor.tag}
          onClose={() => setTagEditor(null)}
          onSave={(name, color, icon) => {
            setTagEditor(null);
            if (tagEditor.tag) void updateTag(tagEditor.tag.name, color, icon);
            else void createTag(name, color, icon);
          }}
        />
      )}

      <ScanModal
        pending={pendingRoot}
        onStart={() => {
          const root = pendingRoot?.path;
          setPendingRoot(null);
          void scan(root);
        }}
        onClose={() => setPendingRoot(null)}
      />

      <ReclaimModal
        running={reclaimRunning}
        progress={reclaimProgress}
        onCancel={() => void RepoService.cancelReclaim()}
      />

      <div className="flex min-h-0 flex-1">
        {(view === "list" || view === "space") && (
        <Sidebar
          roots={roots}
          tags={tags}
          projects={projects}
          summaries={summaries}
          activeTags={activeTags}
          ecosystem={ecosystem}
          scanning={scanning}
          onToggleTag={(name) =>
            setActiveTags((current) =>
              current.includes(name)
                ? current.filter((t) => t !== name)
                : [...current, name],
            )
          }
          onEcosystem={setEcosystem}
          onAddRoot={() => void addRoot()}
          onRemoveRoot={(root) => setRemovingRoot(root)}
          onScanRoot={(root) => void scan(root.path)}
          onConfigureExcludes={(root) => setExcludingRoot(root)}
          onNewTag={() => setTagEditor({ tag: null })}
          onEditTag={(tag) => setTagEditor({ tag })}
          onDeleteTag={(name) => void deleteTag(name)}
          onOpenRules={() => setRulesOpen(true)}
          open={sidebarOpen}
          onToggle={toggleSidebar}
          scope={scope}
          onSelectScope={setScope}
          showFilters={view === "list"}
        />
        )}

        <main className="flex min-w-0 flex-1">
          {view === "about" ? (
            <AboutView
              version={settings.version}
              openAtLogin={settings.openAtLogin}
              openAtLoginBusy={openAtLoginBusy}
              openAtLoginError={openAtLoginError}
              onToggleOpenAtLogin={(next) => void toggleOpenAtLogin(next)}
              onConfigImported={() => void reloadAll()}
            />
          ) : view === "space" ? (
            <SpaceView
              roots={roots}
              scope={scope}
              onSelectScope={setScope}
              selected={selected}
              onSelect={setSelected}
              onReveal={(path) => {
                void RepoService.reveal(path).catch((e: unknown) => setError(message(e)));
              }}
              report={reclaim}
              onRunReclaim={() => void runReclaim()}
              onAfterTrash={() => {
                void reloadProjects();
                void runReclaim();
              }}
            />
          ) : view === "cleanup" ? (
            <SystemCleanupView
              report={reclaim}
              onRunReclaim={() => void runReclaim()}
              onReveal={(path) => {
                void RepoService.reveal(path).catch((e: unknown) => setError(message(e)));
              }}
            />
          ) : (
            <>
              {/* The list of projects, of a fixed width. */}
              <div className="flex min-h-0 w-[440px] shrink-0 flex-col border-r border-line">
                <ProjectList
                  projects={filtered}
                  total={projects.length}
                  tags={tags}
                  selected={selected}
                  sort={sort}
                  onSort={setSort}
                  onSelect={setSelected}
                  onOpenDefault={(path) => void openInDefault(path, "editor")}
                  onToggleTag={(project, tag) => void toggleProjectTag(project, tag)}
                  mode={listMode}
                  onMode={setListMode}
                  picking={picking}
                  picked={picked}
                  onPicking={(next) => {
                    setPicking(next);
                    if (!next) setPicked([]);
                  }}
                  onTogglePick={togglePick}
                  view={projectView}
                  onView={changeView}
                  counts={viewCounts}
                  empty={
                    projectView === "attention"
                      ? { title: t2("attentionEmpty"), hint: t2("attentionEmptyHint") }
                      : projectView === "recent"
                        ? { title: t2("recentEmpty"), hint: t2("recentEmptyHint") }
                        : undefined
                  }
                />
                <BatchBar
                  paths={picked}
                  tags={tags}
                  onAddTag={(tag) => void batchTag(tag, true)}
                  onRemoveTag={(tag) => void batchTag(tag, false)}
                  onPin={(pinned) => void batchPin(pinned)}
                  onClear={() => setPicked([])}
                />
              </div>
              {/* The details of the project that is picked. */}
              <div className="flex min-h-0 min-w-0 flex-1">
                <DetailPanel
                  project={selectedProject}
                  tags={tags}
                  onToggleTag={(project, tag) => void toggleProjectTag(project, tag)}
                  onClose={() => setSelected(null)}
                  onReveal={(path) => {
                    void RepoService.reveal(path).catch((e: unknown) => setError(message(e)));
                  }}
                  onOpenRemote={(url) => {
                    void RepoService.openExternal(url).catch((e: unknown) =>
                      setError(message(e)),
                    );
                  }}
                  onError={(e: unknown) => setError(message(e))}
                  onSaveNote={(path, note) => void saveNote(path, note)}
                  onTogglePin={(project) => void togglePin(project)}
                  onOpened={() => void reloadProjects()}
                  defaultEditor={settings.defaultEditor}
                  defaultTerminal={settings.defaultTerminal}
                  onSetDefaultOpener={(kind, id) => void setDefaultOpener(kind, id)}
                  onOpenTerminal={(path) => void openInDefault(path, "terminal")}
                  onRefreshProject={refreshProject}
                  onSearchQuery={(q) => {
                    setView("list");
                    setQuery(q);
                  }}
                />
              </div>
            </>
          )}
        </main>
      </div>
      <ScanStatus
        scanning={scanning}
        progress={progress}
        scope={scanScope}
        done={scanDone}
        onCancel={cancelScan}
      />
    </div>
    </I18nProvider>
  );
}
