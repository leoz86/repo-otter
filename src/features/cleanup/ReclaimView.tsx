import { useEffect, useMemo, useState, type ReactNode } from "react";
import {
  CheckSquare,
  ChevronDown,
  ChevronRight,
  FolderOpen,
  HardDrive,
  Loader2,
  RefreshCw,
  Square,
  Trash2,
} from "lucide-react";
import {
  RepoService,
  type CleanableDir,
  type DuplicateGroup,
  type ReclaimReport,
} from "../../mygo";
import { useI18n } from "../../i18n";
import { errorMessage, formatBytes, formatDate } from "../../lib/format";
import { cx } from "../../components/ui";

interface Props {
  /** report is what the analysis found. */
  report: ReclaimReport | null;
  /** scope is the directory the report is about, or none for every
   *  directory that was scanned. */
  scope: string | null;
  onRunReclaim: () => void;
  /** onAfterTrash refreshes project sizes and report after items are trashed. */
  onAfterTrash?: () => void;
  /** onReveal shows a path in the file manager of the desktop. */
  onReveal: (path: string) => void;
}

/** ReclaimView tells what can be taken back in the scope that is shown:
 *  regeneratable dependency/build directories (movable to Trash), duplicate
 *  clones, stale projects, and the biggest files. */
export function ReclaimView({
  report,
  scope,
  onRunReclaim,
  onAfterTrash,
  onReveal,
}: Props) {
  const { t } = useI18n();
  // The group of copies that is open.
  const [open, setOpen] = useState<string | null>(null);
  // Filter & selection for green-light cleanable directories.
  const [onlyStale, setOnlyStale] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [confirmOpen, setConfirmOpen] = useState(false);
  const [trashing, setTrashing] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [trashError, setTrashError] = useState<string | null>(null);

  // The report is made when the view opens, if it is not there yet.
  useEffect(() => {
    if (!report) onRunReclaim();
  }, [report, onRunReclaim]);

  const cleanableAll = useMemo<CleanableDir[]>(
    () =>
      (report?.cleanable ?? []).filter((item) => !scope || item.root === scope),
    [report, scope],
  );

  const cleanable = useMemo<CleanableDir[]>(
    () => (onlyStale ? cleanableAll.filter((item) => item.stale) : cleanableAll),
    [cleanableAll, onlyStale],
  );

  // Drop stale selections whenever the visible cleanable list changes.
  useEffect(() => {
    const valid = new Set(cleanable.map((c) => c.path));
    setSelected((prev) => {
      let changed = false;
      const next = new Set<string>();
      for (const path of prev) {
        if (valid.has(path)) next.add(path);
        else changed = true;
      }
      return changed ? next : prev;
    });
  }, [cleanable]);

  const selectedItems = useMemo(
    () => cleanable.filter((item) => selected.has(item.path)),
    [cleanable, selected],
  );
  const selectedSize = useMemo(
    () => selectedItems.reduce((sum, item) => sum + item.size, 0),
    [selectedItems],
  );

  // The duplicates of the scope, and the room they take there.
  const duplicates = useMemo<DuplicateGroup[]>(() => {
    if (!report) return [];
    const out: DuplicateGroup[] = [];
    for (const group of report.duplicates) {
      const copies = scope
        ? group.copies.filter((copy) => copy.root === scope)
        : group.copies;
      if (!copies.length) continue;
      const keep = group.copies.find((copy) => copy.path === group.keep);
      let reclaim = 0;
      for (const copy of copies) {
        if (copy.path === group.keep) continue;
        reclaim += copy.size;
      }
      if (scope && keep && keep.root !== scope) {
        reclaim = copies.reduce((sum, copy) => sum + copy.size, 0);
      }
      out.push({ ...group, copies, reclaim });
    }
    return out;
  }, [report, scope]);

  const stale = useMemo(
    () =>
      (report?.stale ?? []).filter((project) => !scope || project.root === scope),
    [report, scope],
  );

  const bigFiles = useMemo(
    () =>
      (report?.bigFiles ?? []).filter((file) => !scope || file.root === scope),
    [report, scope],
  );

  const cleanableTotal = cleanableAll.reduce((sum, item) => sum + item.size, 0);
  const duplicateTotal = duplicates.reduce((sum, group) => sum + group.reclaim, 0);
  const reclaim = cleanableTotal + duplicateTotal;

  const toggleOne = (path: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(path)) next.delete(path);
      else next.add(path);
      return next;
    });
  };

  const toggleAll = () => {
    if (selected.size === cleanable.length && cleanable.length > 0) {
      setSelected(new Set());
    } else {
      setSelected(new Set(cleanable.map((item) => item.path)));
    }
  };

  const confirmTrash = async () => {
    if (selectedItems.length === 0) return;
    setTrashing(true);
    setTrashError(null);
    setNotice(null);
    try {
      const res = await RepoService.trashCleanableDirs(
        selectedItems.map((item) => item.path),
      );
      setConfirmOpen(false);
      setSelected(new Set());
      const trashedCount = res.trashed?.length ?? 0;
      const failedCount = res.failed?.length ?? 0;
      if (failedCount > 0) {
        setNotice(
          t("reclaimTrashPartial", {
            count: trashedCount,
            size: formatBytes(res.freed),
            failed: failedCount,
          }),
        );
      } else {
        setNotice(
          t("reclaimTrashDone", {
            count: trashedCount,
            size: formatBytes(res.freed),
          }),
        );
      }
      onAfterTrash?.();
    } catch (e) {
      setTrashError(errorMessage(e));
    } finally {
      setTrashing(false);
    }
  };

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      <div className="flex items-start gap-3 border-b border-line px-4 py-3">
        <div className="min-w-0 flex-1">
          <h2 className="text-[13px] font-semibold text-ink">{t("reclaimTitle")}</h2>
          <p className="mt-0.5 text-[11px] leading-5 text-muted">{t("reclaimIntro")}</p>
        </div>
        {report && (
          <span className="shrink-0 text-[10px] text-faint">
            {t("reclaimAnalyzedAt", { when: formatDate(report.scannedAt, t) })}
          </span>
        )}
        <button
          onClick={onRunReclaim}
          className="flex shrink-0 items-center gap-1.5 rounded-lg border border-line px-2.5 py-1.5 text-[12px] text-muted transition hover:text-ink"
        >
          <RefreshCw size={12} />
          {t("reclaimRefresh")}
        </button>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
        {notice && (
          <div className="mb-3 rounded-lg border border-positive/30 bg-positive/10 px-3 py-2 text-[12px] text-positive">
            {notice}
          </div>
        )}
        {trashError && (
          <div className="mb-3 rounded-lg border border-danger/30 bg-danger/10 px-3 py-2 text-[12px] text-danger">
            {trashError}
          </div>
        )}

        {report && (
          <div className="space-y-5">
            {/* How much space can be taken back in this scope. */}
            <div className="rounded-xl border border-line bg-panel px-4 py-3">
              <div className="flex items-baseline gap-2">
                <HardDrive size={14} className="text-faint" />
                <span className="text-[20px] font-semibold tabular-nums text-ink">
                  {formatBytes(reclaim)}
                </span>
                <span className="text-[12px] text-muted">{t("reclaimCanTake")}</span>
              </div>
              <div className="mt-1.5 flex flex-wrap gap-4 text-[11px] text-faint">
                <span>
                  {t("reclaimCleanable")} · {formatBytes(cleanableTotal)}
                </span>
                <span>
                  {t("reclaimDuplicates")} · {formatBytes(duplicateTotal)}
                </span>
                <span>
                  {t("reclaimStale")} · {stale.length}
                </span>
                <span>
                  {t("reclaimBigFiles")} · {bigFiles.length}
                </span>
              </div>
              {report.canceled && (
                <p className="pt-2 text-[11px] text-muted">{t("reclaimCanceled")}</p>
              )}
            </div>

            {/* Green-light: regeneratable dependency/build/cache directories */}
            <Section
              title={t("reclaimCleanable")}
              hint={t("reclaimCleanableHint")}
              actions={
                cleanableAll.length > 0 ? (
                  <div className="flex flex-wrap items-center gap-2">
                    <div className="flex items-center rounded-md border border-line p-0.5 text-[11px]">
                      <button
                        type="button"
                        onClick={() => setOnlyStale(false)}
                        className={cx(
                          "rounded px-2 py-0.5 transition",
                          !onlyStale
                            ? "bg-accent-soft font-medium text-accent"
                            : "text-muted hover:text-ink",
                        )}
                      >
                        {t("reclaimFilterAll")} ({cleanableAll.length})
                      </button>
                      <button
                        type="button"
                        onClick={() => setOnlyStale(true)}
                        className={cx(
                          "rounded px-2 py-0.5 transition",
                          onlyStale
                            ? "bg-accent-soft font-medium text-accent"
                            : "text-muted hover:text-ink",
                        )}
                      >
                        {t("reclaimFilterStale")} (
                        {cleanableAll.filter((c) => c.stale).length})
                      </button>
                    </div>
                    {cleanable.length > 0 && (
                      <button
                        type="button"
                        onClick={toggleAll}
                        className="rounded-md border border-line px-2 py-1 text-[11px] text-muted transition hover:text-ink"
                      >
                        {selected.size === cleanable.length
                          ? t("reclaimSelectNone")
                          : t("reclaimSelectAll")}
                      </button>
                    )}
                    {selectedItems.length > 0 && (
                      <button
                        type="button"
                        onClick={() => setConfirmOpen(true)}
                        className="flex items-center gap-1.5 rounded-md bg-accent px-2.5 py-1 text-[11px] font-medium text-white transition hover:opacity-90"
                      >
                        <Trash2 size={11} />
                        {t("reclaimMoveSelected", {
                          count: selectedItems.length,
                          size: formatBytes(selectedSize),
                        })}
                      </button>
                    )}
                  </div>
                ) : null
              }
            >
              {cleanable.length === 0 ? (
                <Empty text={t("reclaimNoCleanable")} />
              ) : (
                cleanable.map((item) => {
                  const checked = selected.has(item.path);
                  return (
                    <div
                      key={item.path}
                      className="flex items-center gap-2 border-b border-line py-1.5 last:border-b-0"
                    >
                      <button
                        type="button"
                        onClick={() => toggleOne(item.path)}
                        className={cx(
                          "shrink-0 rounded p-0.5 transition",
                          checked ? "text-accent" : "text-faint hover:text-ink",
                        )}
                      >
                        {checked ? <CheckSquare size={14} /> : <Square size={14} />}
                      </button>
                      <span className="shrink-0 text-[12px] font-medium text-ink">
                        {item.projectName}
                      </span>
                      <span className="shrink-0 rounded bg-elevated px-1.5 py-px font-mono text-[11px] text-muted">
                        {item.name}
                      </span>
                      {item.stale && (
                        <span className="shrink-0 rounded border border-warning/30 bg-warning/10 px-1.5 py-px text-[10px] text-warning">
                          {t("reclaimStaleBadge", { days: item.days })}
                        </span>
                      )}
                      <span
                        className="min-w-0 flex-1 truncate font-mono text-[11px] text-faint"
                        title={item.path}
                      >
                        {item.path}
                      </span>
                      <span className="shrink-0 text-[12px] tabular-nums text-muted">
                        {formatBytes(item.size)}
                      </span>
                      <button
                        type="button"
                        onClick={() => onReveal(item.path)}
                        className="shrink-0 rounded p-0.5 text-faint transition hover:text-ink"
                        title={t("reclaimReveal")}
                      >
                        <FolderOpen size={12} />
                      </button>
                    </div>
                  );
                })
              )}
            </Section>

            {/* The projects that are in more than one place. */}
            <Section title={t("reclaimDuplicates")} hint={t("reclaimDuplicateHint")}>
              {duplicates.length === 0 ? (
                <Empty text={t("reclaimNoDuplicates")} />
              ) : (
                duplicates.map((group) => {
                  const key = group.keep + group.remote;
                  const isOpen = open === key;
                  return (
                    <div key={key} className="border-b border-line last:border-b-0">
                      <button
                        onClick={() => setOpen(isOpen ? null : key)}
                        className="flex w-full items-center gap-2 py-1.5 text-left"
                      >
                        <span className="min-w-0 flex-1 truncate text-[12px] text-ink">
                          {group.name}
                        </span>
                        <span className="shrink-0 text-[11px] text-faint">
                          {t("reclaimCopies", { n: group.copies.length })}
                        </span>
                        <span className="shrink-0 text-[12px] tabular-nums text-muted">
                          {formatBytes(group.reclaim)}
                        </span>
                        {isOpen ? (
                          <ChevronDown size={12} className="shrink-0 text-faint" />
                        ) : (
                          <ChevronRight size={12} className="shrink-0 text-faint" />
                        )}
                      </button>
                      {isOpen && (
                        <div className="pb-2 pl-1">
                          {group.copies.map((copy) => (
                            <div
                              key={copy.path}
                              className="flex items-center gap-2 py-0.5 text-[11px]"
                            >
                              <span
                                className={cx(
                                  "w-14 shrink-0 text-[10px]",
                                  copy.path === group.keep ? "text-accent" : "text-faint",
                                )}
                              >
                                {copy.path === group.keep ? t("reclaimKeep") : ""}
                              </span>
                              <span
                                className="min-w-0 flex-1 truncate font-mono text-faint"
                                title={copy.path}
                              >
                                {copy.path}
                              </span>
                              <span className="shrink-0 tabular-nums text-muted">
                                {formatBytes(copy.size)}
                              </span>
                              <button
                                onClick={() => onReveal(copy.path)}
                                className="shrink-0 rounded p-0.5 text-faint transition hover:text-ink"
                                title={t("reclaimReveal")}
                              >
                                <FolderOpen size={12} />
                              </button>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  );
                })
              )}
            </Section>

            {/* The projects that have not been touched for a long time. */}
            <Section title={t("reclaimStale")} hint={t("reclaimStaleHint")}>
              {stale.length === 0 ? (
                <Empty text={t("reclaimNoStale")} />
              ) : (
                stale.map((project) => (
                  <div
                    key={project.path}
                    className="flex items-center gap-2 border-b border-line py-1.5 last:border-b-0"
                  >
                    <span className="min-w-0 flex-1 truncate text-[12px] text-ink">
                      {project.name}
                    </span>
                    {project.local && (
                      <span className="shrink-0 rounded border border-line px-1 text-[10px] text-faint">
                        {t("reclaimLocalOnly")}
                      </span>
                    )}
                    <span className="shrink-0 text-[11px] text-faint">
                      {t("reclaimLastCommit", {
                        when: formatDate(project.lastCommit, t),
                      })}
                    </span>
                    <span className="shrink-0 text-[12px] tabular-nums text-muted">
                      {formatBytes(project.size)}
                    </span>
                    <button
                      onClick={() => onReveal(project.path)}
                      className="shrink-0 rounded p-0.5 text-faint transition hover:text-ink"
                      title={t("reclaimReveal")}
                    >
                      <FolderOpen size={12} />
                    </button>
                  </div>
                ))
              )}
            </Section>

            {/* The biggest files of the projects. */}
            <Section title={t("reclaimBigFiles")} hint={t("reclaimBigFilesHint")}>
              {bigFiles.length === 0 ? (
                <Empty text={t("reclaimNoBigFiles")} />
              ) : (
                bigFiles.map((file) => (
                  <div
                    key={file.path}
                    className="flex items-center gap-2 border-b border-line py-1.5 last:border-b-0"
                  >
                    <span className="min-w-0 flex-1 truncate text-[12px] text-ink">
                      {file.name}
                    </span>
                    <span
                      className="min-w-0 max-w-[45%] truncate text-[11px] text-faint"
                      title={file.path}
                    >
                      {file.path}
                    </span>
                    <span className="shrink-0 text-[12px] tabular-nums text-muted">
                      {formatBytes(file.size)}
                    </span>
                    <button
                      onClick={() => onReveal(file.path)}
                      className="shrink-0 rounded p-0.5 text-faint transition hover:text-ink"
                      title={t("reclaimReveal")}
                    >
                      <FolderOpen size={12} />
                    </button>
                  </div>
                ))
              )}
            </Section>
          </div>
        )}
      </div>

      {/* Confirmation dialog before moving selected directories to system Trash */}
      {confirmOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
          <div className="flex max-h-[80vh] w-[480px] flex-col rounded-xl border border-line bg-panel p-5 shadow-2xl">
            <h3 className="text-[14px] font-semibold text-ink">
              {t("reclaimConfirmTitle")}
            </h3>
            <p className="mt-1.5 text-[12px] leading-5 text-muted">
              {t("reclaimConfirmDesc", {
                count: selectedItems.length,
                size: formatBytes(selectedSize),
              })}
            </p>
            <div className="mt-3 max-h-56 overflow-y-auto rounded-lg border border-line bg-elevated p-2">
              {selectedItems.map((item) => (
                <div
                  key={item.path}
                  className="flex items-center gap-2 py-1 text-[11px]"
                >
                  <span
                    className="min-w-0 flex-1 truncate font-mono text-ink"
                    title={item.path}
                  >
                    {item.path}
                  </span>
                  <span className="shrink-0 tabular-nums text-muted">
                    {formatBytes(item.size)}
                  </span>
                </div>
              ))}
            </div>
            <div className="mt-4 flex justify-end gap-2">
              <button
                type="button"
                disabled={trashing}
                onClick={() => setConfirmOpen(false)}
                className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink disabled:opacity-50"
              >
                {t("cancel")}
              </button>
              <button
                type="button"
                disabled={trashing}
                onClick={() => void confirmTrash()}
                className="flex items-center gap-1.5 rounded-lg bg-accent px-3 py-1.5 text-[12px] font-medium text-white transition hover:opacity-90 disabled:opacity-60"
              >
                {trashing ? (
                  <>
                    <Loader2 size={12} className="animate-spin" />
                    {t("reclaimTrashing")}
                  </>
                ) : (
                  <>
                    <Trash2 size={12} />
                    {t("reclaimConfirmBtn")}
                  </>
                )}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

/** Section is one part of the report. */
function Section({
  title,
  hint,
  actions,
  children,
}: {
  title: string;
  hint?: string;
  actions?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section>
      <div className="flex flex-wrap items-center justify-between gap-2 pb-1.5">
        <div className="text-[10px] font-semibold tracking-wider text-faint uppercase">
          {title}
        </div>
        {actions}
      </div>
      {hint && <p className="pb-1.5 text-[11px] leading-5 text-faint">{hint}</p>}
      {children}
    </section>
  );
}

/** Empty says there is nothing to show. */
function Empty({ text }: { text: string }) {
  return <p className="py-2 text-[11px] text-faint">{text}</p>;
}
