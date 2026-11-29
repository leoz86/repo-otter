import { useEffect, useMemo, useState, type ReactNode } from "react";
import { ChevronDown, ChevronRight, FolderOpen, HardDrive, RefreshCw } from "lucide-react";
import type { DuplicateGroup, ReclaimReport } from "../../mygo";
import { useI18n } from "../../i18n";
import { formatBytes, formatDate } from "../../lib/format";
import { cx } from "../../components/ui";

interface Props {
  /** report is what the analysis found. */
  report: ReclaimReport | null;
  /** scope is the directory the report is about, or none for every
   *  directory that was scanned. */
  scope: string | null;
  onRunReclaim: () => void;
  /** onReveal shows a path in the file manager of the desktop. */
  onReveal: (path: string) => void;
}

/** ReclaimView tells what can be taken back in the scope that is shown:
 *  the projects that are in more than one place, the projects that have
 *  not been touched for a long time, and the biggest files. */
export function ReclaimView({ report, scope, onRunReclaim, onReveal }: Props) {
  const { t } = useI18n();
  // The group of copies that is open.
  const [open, setOpen] = useState<string | null>(null);

  // The report is made when the view opens, if it is not there yet.
  useEffect(() => {
    if (!report) onRunReclaim();
  }, [report, onRunReclaim]);

  // The duplicates of the scope, and the room they take there. The copy
  // that is worth keeping is the one that was touched last; the others
  // are spares. When the copy that is kept is in another directory, every
  // copy of this one is a spare.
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

  // What can be taken back in this scope.
  const reclaim = duplicates.reduce((sum, group) => sum + group.reclaim, 0);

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
        {report && (
          <div className="space-y-4">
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
                  {t("reclaimDuplicates")} · {formatBytes(reclaim)}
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
    </div>
  );
}

/** Section is one part of the report. */
function Section({
  title,
  hint,
  children,
}: {
  title: string;
  hint?: string;
  children: ReactNode;
}) {
  return (
    <section>
      <div className="pb-1.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
        {title}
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
