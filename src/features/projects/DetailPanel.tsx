import { useEffect, useMemo, useState } from "react";
import {
  Check,
  Copy,
  FileText,
  FolderOpen,
  GitBranch,
  Loader2,
  Pin,
  RefreshCw,
  ShieldAlert,
  Terminal,
  Wand2,
  X,
} from "lucide-react";
import { RepoService, type GitLog, type Project, type SpaceAnalysis, type Tag } from "../../mygo";
import { errorMessage, formatBytes, formatDate, percent } from "../../lib/format";
import { renderMarkdown } from "../../lib/markdown";
import { groupLabel } from "../../lib/labels";
import { tagIcon } from "../../lib/icons";
import { useI18n } from "../../i18n";
import { SpaceTreemap, type SpaceMode } from "../space/SpaceTreemap";
import { StructureTree } from "./StructureTree";
import { RemoteLink } from "./RemoteLink";
import { OpenWithMenu } from "./OpenWithMenu";
import { Chip, cx, Field, Label } from "../../components/ui";

type Tab = "overview" | "readme" | "deps" | "space" | "structure" | "history";

interface Props {
  project: Project | null;
  tags: Tag[];
  onToggleTag: (project: Project, tag: string) => void;
  onClose: () => void;
  onReveal: (path: string) => void;
  onOpenRemote: (url: string) => void;
  onError: (error: unknown) => void;
  /** onSaveNote keeps what the user wrote about the project. */
  onSaveNote: (path: string, note: string) => void;
  /** onTogglePin keeps the project at the top of the list, or takes it off. */
  onTogglePin: (project: Project) => void;
  /** onOpened is called when a project was opened in an editor. */
  onOpened: () => void;
  defaultEditor: string;
  defaultTerminal: string;
  onSetDefaultOpener: (kind: "editor" | "terminal", id: string) => void;
  onOpenTerminal: (path: string) => void;
  onRefreshProject: (path: string) => Promise<void>;
  onSearchQuery: (query: string) => void;
}

export function DetailPanel({
  project,
  tags,
  onToggleTag,
  onClose,
  onReveal,
  onOpenRemote,
  onError,
  onSaveNote,
  onTogglePin,
  onOpened,
  defaultEditor,
  defaultTerminal,
  onSetDefaultOpener,
  onOpenTerminal,
  onRefreshProject,
  onSearchQuery,
}: Props) {
  const { t } = useI18n();
  const [tab, setTab] = useState<Tab>("overview");
  const [copied, setCopied] = useState(false);
  const [analysis, setAnalysis] = useState<SpaceAnalysis | null>(null);
  const [analyzing, setAnalyzing] = useState(false);
  const [analysisError, setAnalysisError] = useState<string | null>(null);
  const [mode, setMode] = useState<SpaceMode>("tree");
  // The README of a project that came from the kept scan is read when the
  // tab is opened.
  const [readme, setReadme] = useState<{ name: string; content: string } | null>(null);
  const [readmeLoading, setReadmeLoading] = useState(false);
  // The history of the project.
  const [history, setHistory] = useState<GitLog | null>(null);
  // The branch whose commits are shown.
  const [branch, setBranch] = useState("");
  const [historyLoading, setHistoryLoading] = useState(false);
  const [historyError, setHistoryError] = useState<string | null>(null);
  // What the user wrote about the project, and whether it is being written.
  const [note, setNote] = useState("");
  const [noteSaved, setNoteSaved] = useState(false);
  const [refreshing, setRefreshing] = useState(false);

  const readmeText = project?.readme || readme?.content || "";

  const html = useMemo(
    () => (tab === "readme" ? renderMarkdown(readmeText) : ""),
    [tab, readmeText],
  );

  useEffect(() => {
    if (tab !== "readme" || !project || project.readme) return;
    let alive = true;
    setReadmeLoading(true);
    RepoService.readme(project.path)
      .then((info) => {
        if (alive) setReadme({ name: info.name, content: info.content });
      })
      .catch(() => {
        if (alive) setReadme({ name: "", content: "" });
      })
      .finally(() => {
        if (alive) setReadmeLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [tab, project]);

  // The space of the project is measured when the tab is opened, so the
  // scan itself stays quick.
  useEffect(() => {
    setAnalysis(null);
    setAnalysisError(null);
    if (tab !== "space" && tab !== "structure") return;
    if (!project) return;
    let alive = true;
    setAnalyzing(true);
    RepoService.analyze(project.path, {
      maxDepth: 4,
      maxChildren: 40,
      includeDeps: true,
    })
      .then((result) => {
        if (alive) setAnalysis(result);
      })
      .catch((error: unknown) => {
        if (alive) setAnalysisError(errorMessage(error));
      })
      .finally(() => {
        if (alive) setAnalyzing(false);
      });
    return () => {
      alive = false;
    };
  }, [tab, project]);

  // The history of the project, read when its tab is opened.
  useEffect(() => {
    if (tab !== "history" || !project) return;
    let alive = true;
    setHistoryLoading(true);
    setHistoryError(null);
    RepoService.history(project.path, branch, 100)
      .then((log) => {
        if (alive) setHistory(log);
      })
      .catch((error: unknown) => {
        if (alive) setHistoryError(errorMessage(error));
      })
      .finally(() => {
        if (alive) setHistoryLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [tab, project, branch]);

  // The note of the project is the one it has when it is looked at. It
  // follows the project that is picked, not what is typed, so that the
  // words being written are not thrown away.
  useEffect(() => {
    setNote(project?.note ?? "");
    setNoteSaved(false);
  }, [project?.path]);

  const saveNote = () => {
    if (!project) return;
    const next = note.trim();
    if (next === (project.note ?? "")) return;
    onSaveNote(project.path, next);
    setNoteSaved(true);
    setTimeout(() => setNoteSaved(false), 1600);
  };

  const colorOf = (name: string) => tags.find((t) => t.name === name)?.color;
  const total = project?.totalSize || 1;

  const copy = async () => {
    if (!project) return;
    await navigator.clipboard.writeText(project.path);
    setCopied(true);
    setTimeout(() => setCopied(false), 1200);
  };

  const tabs: { key: Tab; label: string }[] = [
    { key: "overview", label: t("tabOverview") },
    { key: "readme", label: t("tabReadme") },
    { key: "deps", label: t("tabDeps") },
    { key: "space", label: t("tabSpace") },
    { key: "structure", label: t("tabStructure") },
    { key: "history", label: t("tabHistory") },
  ];

  if (!project) {
    return (
      <div className="flex h-full w-full items-center justify-center px-8">
        <p className="text-center text-[12px] leading-6 text-faint">{t("pickProject")}</p>
      </div>
    );
  }

  return (
    <aside className="flex h-full w-full min-w-0 flex-col border-l border-line bg-panel">
      <div className="flex items-start gap-2 border-b border-line px-4 py-3">
        <div className="min-w-0 flex-1">
          <div className="flex items-center gap-2">
            <h2 className="truncate text-[15px] font-semibold text-ink">{project.name}</h2>
            {project.hasGit && (
              <Chip>
                <GitBranch size={10} />
                {project.branch || "—"}
              </Chip>
            )}
            {project.isWorktree && (
              <span
                className="shrink-0 rounded border border-violet-500/30 bg-violet-500/10 px-1.5 py-0.5 text-[10px] font-medium text-violet-600 dark:text-violet-400"
                title={project.worktreeMain || t("worktreeBadge")}
              >
                {t("worktreeBadge")}
              </span>
            )}
            <button
              onClick={() => onTogglePin(project)}
              title={project.pinned ? t("unpin") : t("pin")}
              className={cx(
                "shrink-0 rounded p-1 transition",
                project.pinned
                  ? "text-amber-500 hover:bg-elevated"
                  : "text-faint hover:bg-elevated hover:text-ink",
              )}
            >
              <Pin size={12} fill={project.pinned ? "currentColor" : "none"} />
            </button>
          </div>
          <div className="mt-1 flex items-center gap-2">
            <span className="min-w-0 flex-1 truncate font-mono text-[11px] text-faint" title={project.path}>
              {project.path}
            </span>
            <button
              onClick={copy}
              title={t("copyPath")}
              className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
            >
              {copied ? <Check size={12} /> : <Copy size={12} />}
            </button>
            <button
              onClick={() => onReveal(project.path)}
              title={t("openInFinder")}
              className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
            >
              <FolderOpen size={12} />
            </button>
            <button
              onClick={() => {
                if (refreshing) return;
                setRefreshing(true);
                void onRefreshProject(project.path).finally(() => setRefreshing(false));
              }}
              disabled={refreshing}
              title={refreshing ? t("refreshingProject") : t("refreshProject")}
              className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink disabled:opacity-50"
            >
              <RefreshCw size={12} className={refreshing ? "animate-spin text-accent" : ""} />
            </button>
            <button
              onClick={() => onOpenTerminal(project.path)}
              title={t("openInTerminal")}
              className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
            >
              <Terminal size={12} />
            </button>
            <OpenWithMenu
              path={project.path}
              defaultEditor={defaultEditor}
              defaultTerminal={defaultTerminal}
              onSetDefault={onSetDefaultOpener}
              onError={onError}
              onOpened={onOpened}
            />
          </div>
        </div>
        <button
          onClick={onClose}
          className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
        >
          <X size={13} />
        </button>
      </div>

      <div className="flex gap-1 border-b border-line px-3 py-1.5">
        {tabs.map((t) => (
          <button
            key={t.key}
            onClick={() => setTab(t.key)}
            className={cx(
              "rounded-md px-2.5 py-1 text-[12px] transition",
              tab === t.key
                ? "bg-accent-soft font-medium text-accent"
                : "text-muted hover:bg-elevated hover:text-ink",
            )}
          >
            {t.label}
          </button>
        ))}
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
        {tab === "overview" && (
          <div className="space-y-5">
            <div>
              <Label large>{t("sectionSource")}</Label>
              <Field label={t("name")} mono>
                {project.name}
                <span className="ml-2 text-[10px] text-faint">
                  {project.nameSource === "git" ? t("nameFromGit") : t("nameFromFolder")}
                </span>
              </Field>
              {project.remote && (
                <Field label={t("remote")}>
                  <RemoteLink project={project} onOpen={onOpenRemote} />
                </Field>
              )}
              {project.manifests.length > 0 && (
                <Field label={t("manifests")}>
                  <span className="flex flex-wrap gap-1">
                    {project.manifests.map((m) => (
                      <Chip key={m}>{m}</Chip>
                    ))}
                  </span>
                </Field>
              )}
            </div>

            <div>
              <Label large>{t("sectionNote")}</Label>
              <div className="flex items-start gap-2">
                <textarea
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                  onBlur={saveNote}
                  onKeyDown={(e) => {
                    if (e.key === "Enter" && !e.shiftKey) {
                      e.preventDefault();
                      saveNote();
                      (e.target as HTMLTextAreaElement).blur();
                    }
                  }}
                  rows={2}
                  placeholder={t("notePlaceholder")}
                  className="min-h-[44px] flex-1 resize-none rounded-lg border border-line bg-elevated px-2.5 py-1.5 text-[12px] leading-5 outline-none focus:border-accent"
                />
                {noteSaved && (
                  <span className="shrink-0 pt-1 text-[10px] text-positive">
                    {t("noteSaved")}
                  </span>
                )}
              </div>
            </div>

            <div>
              <Label large>{t("sectionState")}</Label>
              <StateFacts project={project} />
            </div>

            <div>
              <Label large>{t("sectionHealth")}</Label>
              <div className="space-y-1.5 rounded-lg border border-line bg-elevated/50 px-3 py-2">
                {project.hasGit && (
                  <Field label={t("healthGitEmail")} mono>
                    {project.gitEmail ? (
                      <button
                        type="button"
                        onClick={() => onSearchQuery(`email:${project.gitEmail}`)}
                        className="text-left text-accent hover:underline"
                      >
                        {project.gitEmail}
                      </button>
                    ) : (
                      <span className="font-sans text-faint">{t("healthGitEmailGlobal")}</span>
                    )}
                  </Field>
                )}
                {project.isWorktree && project.worktreeMain && (
                  <Field label={t("worktreeMain")} mono>
                    <button
                      type="button"
                      onClick={() => onReveal(project.worktreeMain!)}
                      className="truncate text-left text-accent hover:underline"
                      title={project.worktreeMain}
                    >
                      {project.worktreeMain}
                    </button>
                  </Field>
                )}
                {(project.state?.untracked ?? 0) > 0 && (
                  <Field label={t("healthUntracked")}>
                    <span className="text-warning">
                      {t("healthUntrackedCount", { count: project.state?.untracked ?? 0 })}
                    </span>
                  </Field>
                )}
                {project.envFiles && project.envFiles.length > 0 && (
                  <div className="pt-1">
                    <div className="flex items-center gap-1.5 text-[11px] font-medium text-warning">
                      <ShieldAlert size={12} className="shrink-0" />
                      <span>{t("healthEnvFiles")}</span>
                    </div>
                    <div className="mt-1 flex flex-wrap gap-1">
                      {project.envFiles.map((file) => (
                        <span
                          key={file}
                          className="rounded border border-warning/30 bg-warning/10 px-1.5 py-px font-mono text-[10px] text-warning"
                        >
                          {file}
                        </span>
                      ))}
                    </div>
                    <p className="mt-1 text-[10px] text-faint">{t("healthEnvHint")}</p>
                  </div>
                )}
              </div>
            </div>

            <div>
              <Label large>{t("sectionTags")}</Label>
              {tags.length === 0 ? (
                <p className="text-[12px] text-faint">{t("noTags")}</p>
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {tags.map((tag) => {
                    const on = project.tags.includes(tag.name);
                    const automatic = (project.autoTags ?? []).includes(tag.name);
                    const Icon = tagIcon(tag.icon);
                    return (
                      <button
                        key={tag.name}
                        onClick={() => onToggleTag(project, tag.name)}
                        title={automatic ? t("ruleAutoTag") : undefined}
                        className={cx(
                          "flex items-center gap-1 rounded-md border px-2 py-0.5 text-[11px] transition",
                          on
                            ? "border-transparent"
                            : "border-line text-muted hover:border-line-strong hover:text-ink",
                        )}
                        style={
                          on
                            ? { background: `${tag.color}1f`, color: tag.color, borderColor: `${tag.color}55` }
                            : undefined
                        }
                      >
                        <Icon size={11} className="shrink-0" />
                        {tag.name}
                        {automatic && <Wand2 size={9} className="opacity-70" />}
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div>
              <Label large>{t("sectionStack")}</Label>
              {project.stack.length ? (
                <div className="flex flex-wrap gap-1">
                  {project.stack.map((item) => (
                    <Chip key={item}>{item}</Chip>
                  ))}
                </div>
              ) : (
                <p className="text-[12px] text-faint">{t("noManifest")}</p>
              )}
            </div>

            {project.aiModels.length > 0 && (
              <div>
                <Label large>{t("sectionAIModels")}</Label>
                <div className="space-y-1">
                  {project.aiModels.slice(0, 8).map((model) => (
                    <div
                      key={model.path}
                      className="flex items-baseline gap-2 rounded-md border border-line px-2 py-1"
                    >
                      <span className="min-w-0 flex-1 truncate text-[11px] text-ink">
                        {model.name}
                      </span>
                      <span className="shrink-0 rounded bg-accent-soft px-1 text-[10px] text-accent">
                        {model.format}
                      </span>
                      <span className="shrink-0 text-[11px] tabular-nums text-muted">
                        {formatBytes(model.size)}
                      </span>
                    </div>
                  ))}
                  {project.aiModels.length > 8 && (
                    <p className="text-[11px] text-faint">
                      {t("aiModelMore", { count: project.aiModels.length - 8 })}
                    </p>
                  )}
                  <p className="text-[11px] text-faint">
                    {t("aiModelTotal", { size: formatBytes(project.aiModelSize) })}
                  </p>
                </div>
              </div>
            )}

            <div>
              <Label large>{t("sectionLanguages")}</Label>
              <div className="space-y-1">
                {project.languages.slice(0, 6).map((lang) => (
                  <div key={lang.name} className="flex items-center gap-2">
                    <span className="w-24 shrink-0 truncate text-[11px] text-muted">{lang.name}</span>
                    <div className="h-1.5 min-w-0 flex-1 overflow-hidden rounded-full bg-line">
                      <div
                        className="h-full rounded-full"
                        style={{
                          width: `${percent(lang.size, project.languages[0]?.size || 1)}%`,
                          background: lang.color || "#94a3b8",
                        }}
                      />
                    </div>
                    <span className="w-16 shrink-0 text-right text-[10px] tabular-nums text-faint">
                      {formatBytes(lang.size)}
                    </span>
                  </div>
                ))}
                {!project.languages.length && (
                  <p className="text-[12px] text-faint">{t("noSourceFiles")}</p>
                )}
              </div>
            </div>

            <div>
              <Label large>{t("sectionSize")}</Label>
              <div className="mb-2 flex h-2 overflow-hidden rounded-full bg-line">
                {[
                  { label: t("sourceSize"), value: project.sourceSize, color: "#4f46e5" },
                  { label: t("depSize"), value: project.depSize, color: "#f59e0b" },
                  { label: t("buildSize"), value: project.buildSize, color: "#94a3b8" },
                  { label: t("vcsSize"), value: project.vcsSize, color: "#a78bfa" },
                ].map((part) =>
                  part.value > 0 ? (
                    <div
                      key={part.label}
                      style={{ width: `${percent(part.value, total)}%`, background: part.color }}
                      title={`${part.label} ${formatBytes(part.value)}`}
                    />
                  ) : null,
                )}
              </div>
              <div className="grid grid-cols-2 gap-x-4">
                <Field label={t("total")}>{formatBytes(project.totalSize)}</Field>
                <Field label={t("fileCount")}>{project.fileCount.toLocaleString()}</Field>
                <Field label={t("sourceSize")}>{formatBytes(project.sourceSize)}</Field>
                <Field label={t("depSize")}>{formatBytes(project.depSize)}</Field>
                {project.buildSize > 0 && (
                  <Field label={t("buildSize")}>{formatBytes(project.buildSize)}</Field>
                )}
                {project.vcsSize > 0 && (
                  <Field label={t("vcsSize")}>{formatBytes(project.vcsSize)}</Field>
                )}
                {project.ideSize > 0 && (
                  <Field label={t("categoryIde")}>{formatBytes(project.ideSize)}</Field>
                )}
                {project.cacheSize > 0 && (
                  <Field label={t("categoryCache")}>{formatBytes(project.cacheSize)}</Field>
                )}
                {project.goCacheSize > 0 && (
                  <Field label={t("goCache")}>{formatBytes(project.goCacheSize)}</Field>
                )}
                <Field label={t("lastModified")}>{formatDate(project.modified, t)}</Field>
              </div>
            </div>
          </div>
        )}

        {tab === "readme" && (
          <div>
            {readmeText ? (
              <>
                <div className="mb-3 flex items-center gap-2 text-[11px] text-faint">
                  <FileText size={11} />
                  {project.readmeName || readme?.name}
                </div>
                <div className="prose-app" dangerouslySetInnerHTML={{ __html: html }} />
              </>
            ) : readmeLoading ? (
              <p className="text-[12px] text-faint">{t("readingReadme")}</p>
            ) : (
              <p className="text-[12px] text-faint">{t("noReadme")}</p>
            )}
          </div>
        )}

        {tab === "deps" && (
          <div className="space-y-4">
            {project.depGroups.length ? (
              <div className="space-y-2.5">
                {project.depGroups.map((group) => (
                  <div key={`${group.class}/${group.tool}`} className="rounded-lg border border-line p-2.5">
                    <div className="flex items-baseline justify-between gap-2">
                      <span className="flex min-w-0 items-baseline gap-1.5">
                        <span className="text-[12px] font-medium text-ink">
                          {groupLabel(group.class, group.class, t)}
                        </span>
                        <span className="truncate text-[11px] text-faint">{group.tool}</span>
                        {group.count > 1 && (
                          <span className="shrink-0 text-[10px] text-faint">×{group.count}</span>
                        )}
                      </span>
                      <span className="shrink-0 text-[12px] tabular-nums text-muted">
                        {formatBytes(group.size)}
                      </span>
                    </div>
                    <div className="mt-1 truncate font-mono text-[10px] text-faint" title={group.path}>
                      {group.path}
                    </div>
                  </div>
                ))}
                {project.goCacheSize > 0 && (
                  <div className="rounded-lg border border-line p-2.5">
                    <div className="flex items-baseline justify-between gap-2">
                      <span className="text-[12px] font-medium text-ink">{t("goCache")}</span>
                      <span className="text-[12px] tabular-nums text-muted">
                        {formatBytes(project.goCacheSize)}
                      </span>
                    </div>
                    <div className="mt-1 text-[10px] text-faint">
                      {t("goCacheHint")}
                    </div>
                  </div>
                )}
              </div>
            ) : (
              <p className="text-[12px] text-faint">{t("noDeps")}</p>
            )}

            {project.dependencies && project.dependencies.length > 0 && (
              <div>
                <div className="flex items-baseline justify-between gap-2">
                  <Label large>{t("sectionDependencies")}</Label>
                  <span className="text-[10px] text-faint">
                    {t("depsCount", { count: project.dependencies.length })}
                  </span>
                </div>
                <p className="mb-2 text-[11px] text-faint">{t("depsClickToSearch")}</p>
                <div className="flex flex-wrap gap-1.5">
                  {project.dependencies.map((dep) => (
                    <button
                      key={dep}
                      type="button"
                      onClick={() => onSearchQuery(`dep:${dep}`)}
                      className="rounded-md border border-line bg-elevated px-2 py-0.5 font-mono text-[11px] text-muted transition hover:border-accent hover:text-accent"
                    >
                      {dep}
                    </button>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}

        {tab === "structure" && (
          <div>
            {analyzing && (
              <div className="flex items-center justify-center gap-2 py-16 text-[12px] text-faint">
                <Loader2 size={13} className="animate-spin" />
                {t("measuringSpace")}
              </div>
            )}
            {analysis?.tree && !analyzing && (
              <StructureTree node={analysis.tree} />
            )}
            {!analysis && !analyzing && !analysisError && (
              <p className="text-[12px] text-faint">{t("noStructure")}</p>
            )}
          </div>
        )}

        {tab === "history" && (
          <div className="flex gap-3">
            {/* The local branches on the left. */}
            <div className="w-40 shrink-0">
              <div className="pb-1.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
                {t("branches")}
              </div>
              {history?.branches.map((item) => (
                <button
                  key={item.name}
                  onClick={() => setBranch(item.name)}
                  className={cx(
                    "flex w-full items-center gap-1.5 rounded-md px-2 py-1 text-left transition",
                    (branch || history?.branch) === item.name
                      ? "bg-accent-soft text-accent"
                      : "text-muted hover:bg-elevated hover:text-ink",
                  )}
                  title={item.message}
                >
                  <GitBranch size={12} className="shrink-0" />
                  <span className="min-w-0 flex-1 truncate text-[12px]">{item.name}</span>
                  {item.current && (
                    <span className="shrink-0 text-[9px] text-faint">●</span>
                  )}
                  {item.ahead > 0 && (
                    <span className="shrink-0 rounded bg-amber-500/15 px-1 text-[9px] text-amber-600 dark:text-amber-400">
                      {item.ahead}
                    </span>
                  )}
                </button>
              ))}
              {history && history.branches.length === 0 && (
                <p className="px-1 text-[11px] text-faint">{t("noBranches")}</p>
              )}
            </div>

            {/* The commits of the branch that is picked, on the right. */}
            <div className="min-w-0 flex-1">
              {historyLoading && (
                <div className="flex items-center justify-center gap-2 py-16 text-[12px] text-faint">
                  <Loader2 size={13} className="animate-spin" />
                  {t("readingHistory")}
                </div>
              )}
              {historyError && <p className="text-[12px] text-faint">{t("notAGitRepo")}</p>}
              {history && (
                <>
                  <div className="mb-2 flex items-center gap-2 rounded-lg border border-line px-3 py-2 text-[11px]">
                    <GitBranch size={13} className="shrink-0 text-faint" />
                    <span className="font-medium text-ink">{history.branch || "—"}</span>
                    {history.remote && (
                      <span className="truncate text-faint">
                        {history.remote}/{history.remoteBranch}
                      </span>
                    )}
                    <span className="ml-auto shrink-0 text-faint">
                      {t("ahead", { count: history.ahead })}
                      {history.behind > 0 && ` · ${t("behind", { count: history.behind })}`}
                    </span>
                  </div>

                  {history.commits.length === 0 ? (
                    <p className="text-[12px] text-faint">{t("noCommits")}</p>
                  ) : (
                    <div className="space-y-0.5">
                      {history.commits.map((commit) => (
                        <div
                          key={commit.hash}
                          className="rounded-md px-2 py-1.5 transition hover:bg-elevated"
                        >
                          <div className="flex items-baseline gap-2">
                            <span className="shrink-0 font-mono text-[10px] text-faint">
                              {commit.short}
                            </span>
                            <span className="min-w-0 flex-1 truncate text-[12px] text-ink">
                              {commit.message}
                            </span>
                            {commit.local ? (
                              <span className="shrink-0 rounded bg-amber-500/15 px-1 text-[10px] text-amber-600 dark:text-amber-400">
                                {t("localOnly")}
                              </span>
                            ) : (
                              <span className="shrink-0 rounded bg-emerald-500/15 px-1 text-[10px] text-emerald-600 dark:text-emerald-400">
                                {t("onRemote")}
                              </span>
                            )}
                          </div>
                          <div className="mt-0.5 flex items-center gap-2 pl-[62px] text-[10px] text-faint">
                            <span className="truncate">{commit.author}</span>
                            <span className="shrink-0">
                              {new Date(commit.date).toLocaleDateString()}
                            </span>
                          </div>
                        </div>
                      ))}
                    </div>
                  )}
                </>
              )}
            </div>
          </div>
        )}

        {tab === "space" && (
          <div className="space-y-3">
            {analyzing && (
              <div className="flex items-center justify-center gap-2 py-16 text-[12px] text-faint">
                <Loader2 size={13} className="animate-spin" />
                {t("measuringSpace")}
              </div>
            )}
            {analysisError && (
              <p className="text-[12px] text-danger">{analysisError}</p>
            )}
            {analysis && !analyzing && (
              <>
                <div className="flex items-baseline gap-2 text-[11px] text-faint">
                  <span className="text-[13px] tabular-nums text-ink">
                    {formatBytes(analysis.total)}
                  </span>
                  <span>
                    {t("filesAndDirs", {
                      files: analysis.files.toLocaleString(),
                      dirs: analysis.dirs.toLocaleString(),
                    })}
                  </span>
                </div>
                {analysis.truncated && (
                  <p className="text-[11px] text-faint">
                    {t("analysisTruncated")}
                  </p>
                )}
                <SpaceTreemap analysis={analysis} mode={mode} onMode={setMode} height={320} />
              </>
            )}
          </div>
        )}
      </div>
    </aside>
  );
}

/** StateFacts tells what git says about the project: whether there is work
 *  in it that is not finished. */
function StateFacts({ project }: { project: Project }) {
  const { t } = useI18n();
  const state = project.state;
  if (!state) {
    return <p className="text-[12px] text-faint">{t("stateNotChecked")}</p>;
  }
  if (!state.hasGit) {
    return <p className="text-[12px] text-faint">{t("notAGitRepo")}</p>;
  }

  const rows: { label: string; tone: string }[] = [];
  if (state.dirty) {
    rows.push({
      label: t("stateDirtyDetail", { count: state.changed }),
      tone: "text-warning",
    });
  } else {
    rows.push({ label: t("stateClean"), tone: "text-muted" });
  }
  if (state.unpushed > 0) {
    rows.push({
      label: t("stateUnpushed", { count: state.unpushed }),
      tone: "text-warning",
    });
  }
  if (state.behind > 0) {
    rows.push({
      label: t("stateBehind", { count: state.behind }),
      tone: "text-info",
    });
  }
  if (state.noRemote) {
    rows.push({ label: t("stateNoRemote"), tone: "text-faint" });
  }

  return (
    <div className="space-y-1">
      {rows.map((row) => (
        <div key={row.label} className={cx("text-[12px]", row.tone)}>
          {row.label}
        </div>
      ))}
      {state.lastCommit && (
        <div className="pt-1 text-[11px] text-faint">
          {t("stateLastCommit", { when: formatDate(state.lastCommit, t) })}
          {state.lastCommitMessage && (
            <span className="ml-1 truncate">
              {t("stateLastCommitSubject", { message: state.lastCommitMessage })}
            </span>
          )}
        </div>
      )}
    </div>
  );
}
