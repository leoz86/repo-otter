import { useEffect, useState, type ReactNode } from "react";
import {
  Check,
  ChevronDown,
  ChevronRight,
  Copy,
  FolderOpen,
  HardDrive,
  Loader2,
  RefreshCw,
  Trash2,
} from "lucide-react";
import { RepoService, type CacheEntry, type ReclaimReport } from "../../mygo";
import { useI18n } from "../../i18n";
import { cacheLabel } from "../../lib/labels";
import { errorMessage, formatBytes, formatDate } from "../../lib/format";
import { cx } from "../../components/ui";

interface Props {
  /** report is what the analysis found. */
  report: ReclaimReport | null;
  onRunReclaim: () => void;
  /** onReveal shows a path in the file manager of the desktop. */
  onReveal: (path: string) => void;
}

/** SystemCleanupView tells what can be taken back from the machine itself:
 *  the projects that are in more than one place, and the caches that grow
 *  without a say. It does not follow the directory that is picked in the
 *  navigation; it is about the whole machine. */
export function SystemCleanupView({ report, onRunReclaim, onReveal }: Props) {
  const { t } = useI18n();
  // The group of copies that is open.
  const [open, setOpen] = useState<string | null>(null);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);
  const [confirmCache, setConfirmCache] = useState<CacheEntry | null>(null);
  const [trashing, setTrashing] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [trashError, setTrashError] = useState<string | null>(null);

  // The report is made when the view opens, if it is not there yet.
  useEffect(() => {
    if (!report) onRunReclaim();
  }, [report, onRunReclaim]);

  const copyCommand = async (cache: CacheEntry) => {
    if (!cache.cleanCommand) return;
    await navigator.clipboard.writeText(cache.cleanCommand);
    setCopiedKey(cache.key);
    setTimeout(() => setCopiedKey((cur) => (cur === cache.key ? null : cur)), 1600);
  };

  const confirmTrashCache = async () => {
    if (!confirmCache) return;
    setTrashing(true);
    setTrashError(null);
    setNotice(null);
    try {
      const res = await RepoService.trashCache(confirmCache.key);
      setConfirmCache(null);
      setNotice(
        t("reclaimTrashDone", {
          count: res.trashed?.length ?? 0,
          size: formatBytes(res.freed),
        }),
      );
      onRunReclaim();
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
          <h2 className="text-[13px] font-semibold text-ink">{t("cleanupTitle")}</h2>
          <p className="mt-0.5 text-[11px] leading-5 text-muted">{t("cleanupIntro")}</p>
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
          <div className="space-y-4">
            {/* The whole of it in one line. */}
            <div className="rounded-xl border border-line bg-panel px-4 py-3">
              <div className="flex items-baseline gap-2">
                <HardDrive size={14} className="text-faint" />
                <span className="text-[20px] font-semibold tabular-nums text-ink">
                  {formatBytes(report.reclaim)}
                </span>
                <span className="text-[12px] text-muted">{t("reclaimCanTake")}</span>
              </div>
              <div className="mt-1.5 flex flex-wrap gap-4 text-[11px] text-faint">
                <span>
                  {t("cleanupDuplicates")} · {formatBytes(report.duplicated)}
                </span>
                <span>
                  {t("cleanupCaches")} · {formatBytes(report.cached)}
                </span>
              </div>
            </div>

            {/* The projects that are in more than one place. */}
            <Section title={t("cleanupDuplicates")} hint={t("cleanupDuplicateHint")}>
              {report.duplicates.length === 0 ? (
                <Empty text={t("reclaimNoDuplicates")} />
              ) : (
                report.duplicates.map((group) => {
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

            {/* The caches of the machine (yellow-light: reveal + official CLI command + trash for ephemeral caches). */}
            <Section title={t("cleanupCaches")} hint={t("cleanupCacheHint")}>
              {report.caches.length === 0 ? (
                <Empty text={t("reclaimNoCaches")} />
              ) : (
                report.caches.map((cache) => (
                  <div
                    key={cache.key}
                    className="flex items-center gap-2 border-b border-line py-2 last:border-b-0"
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <span className="truncate text-[12px] font-medium text-ink">
                          {cacheLabel(cache.key, t)}
                        </span>
                        <span
                          className="min-w-0 truncate font-mono text-[11px] text-faint"
                          title={cache.path}
                        >
                          {cache.path}
                        </span>
                      </div>
                      {cache.cleanCommand && (
                        <div className="mt-0.5 truncate font-mono text-[10px] text-muted">
                          $ {cache.cleanCommand}
                        </div>
                      )}
                    </div>
                    <span className="shrink-0 text-[12px] tabular-nums text-muted">
                      {formatBytes(cache.size)}
                    </span>
                    {cache.cleanCommand && (
                      <button
                        type="button"
                        onClick={() => void copyCommand(cache)}
                        title={`${t("cleanupCopyCmd")}: ${cache.cleanCommand}`}
                        className="flex shrink-0 items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-muted transition hover:text-ink"
                      >
                        {copiedKey === cache.key ? (
                          <>
                            <Check size={11} className="text-positive" />
                            <span className="text-positive">{t("cleanupCmdCopied")}</span>
                          </>
                        ) : (
                          <>
                            <Copy size={11} />
                            <span>{t("cleanupCopyCmd")}</span>
                          </>
                        )}
                      </button>
                    )}
                    {cache.canTrash && (
                      <button
                        type="button"
                        onClick={() => setConfirmCache(cache)}
                        title={t("cleanupTrashCache")}
                        className="flex shrink-0 items-center gap-1 rounded-md border border-line px-2 py-1 text-[11px] text-muted transition hover:border-accent hover:text-accent"
                      >
                        <Trash2 size={11} />
                        <span>{t("cleanupTrashCache")}</span>
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => onReveal(cache.path)}
                      className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
                      title={t("reclaimReveal")}
                    >
                      <FolderOpen size={13} />
                    </button>
                  </div>
                ))
              )}
            </Section>
          </div>
        )}
      </div>

      {confirmCache && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
          <div className="w-[420px] rounded-xl border border-line bg-panel p-5 shadow-2xl">
            <h3 className="text-[14px] font-semibold text-ink">
              {t("reclaimConfirmTitle")}
            </h3>
            <p className="mt-1.5 text-[12px] leading-5 text-muted">
              {t("cleanupTrashCacheConfirm", {
                name: cacheLabel(confirmCache.key, t),
                size: formatBytes(confirmCache.size),
              })}
            </p>
            <div className="mt-2 truncate rounded-lg border border-line bg-elevated px-2.5 py-1.5 font-mono text-[11px] text-faint">
              {confirmCache.path}
            </div>
            <div className="mt-4 flex justify-end gap-2">
              <button
                type="button"
                disabled={trashing}
                onClick={() => setConfirmCache(null)}
                className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
              >
                {t("cancel")}
              </button>
              <button
                type="button"
                disabled={trashing}
                onClick={() => void confirmTrashCache()}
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
