import { useEffect, useRef, useState } from "react";
import {
  Check,
  Languages,
  Monitor,
  Moon,
  RefreshCw,
  Search,
  Settings,
  Sun,
  X,
} from "lucide-react";
import { useI18n, type Theme } from "../i18n";
import type { ScanDiff } from "../mygo";
import type { Lang } from "../lib/i18n";
import { formatBytes } from "../lib/format";
import { cx } from "../components/ui";

export type View = "list" | "space" | "cleanup" | "about";

interface Props {
  view: View;
  onView: (view: View) => void;
  query: string;
  onQuery: (query: string) => void;
  projectCount: number;
  totalSize: number;
  scanning: boolean;
  scanningLabel: string;
  /** scanAllLabel says what the scan button does: every directory at once,
   *  or the one that is picked. */
  scanAllLabel: string;
  error: string | null;
  canScan: boolean;
  onScan: (force?: boolean) => void;
  onCancel: () => void;
  onOpenPalette: () => void;
  openAtLogin: boolean;
  openAtLoginBusy: boolean;
  openAtLoginError: string | null;
  onToggleOpenAtLogin: (next: boolean) => void;
}

/** TopBar is the bar at the top of the window. */
export function TopBar({
  view,
  onView,
  query,
  onQuery,
  projectCount,
  totalSize,
  scanning,
  scanningLabel,
  scanAllLabel,
  error,
  canScan,
  onScan,
  onCancel,
  onOpenPalette,
  openAtLogin,
  openAtLoginBusy,
  openAtLoginError,
  onToggleOpenAtLogin,
}: Props) {
  const { t } = useI18n();

  return (
    <header className="flex h-12 shrink-0 items-center gap-3 border-b border-line bg-panel px-4">
      <div className="flex items-center gap-2">
        <img src="/icon.png" alt="" className="h-6 w-6 shrink-0 rounded-[6px]" />
        <div className="leading-tight">
          {/* The name of the app is the same in every language. */}
          <div className="font-brand text-[14px] font-bold">RepoOtter</div>
          <div className="text-[10px] text-faint">
            {t("projectCount", { count: projectCount })} ·{" "}
            {t("totalSize", { size: formatBytes(totalSize) })}
          </div>
        </div>
      </div>

      <div className="flex items-center gap-0.5 rounded-lg border border-line p-0.5">
        {([
          { key: "list" as View, label: t("viewProjects") },
          { key: "space" as View, label: t("viewSpace") },
          { key: "cleanup" as View, label: t("viewCleanup") },
          { key: "about" as View, label: t("viewAbout") },
        ]).map((item) => (
          <button
            key={item.key}
            onClick={() => onView(item.key)}
            className={cx(
              "rounded-md px-2.5 py-1 text-[12px] transition",
              view === item.key
                ? "bg-accent-soft font-medium text-accent"
                : "text-muted hover:text-ink",
            )}
          >
            {item.label}
          </button>
        ))}
      </div>

      <div className="relative ml-2 max-w-md min-w-0 flex-1">
        <Search size={13} className="absolute top-1/2 left-2.5 -translate-y-1/2 text-faint" />
        <input
          value={query}
          onChange={(e) => onQuery(e.target.value)}
          placeholder={t("searchPlaceholder")}
          title={t("searchTips")}
          className="w-full rounded-lg border border-line bg-elevated py-1.5 pr-16 pl-8 text-[12px] outline-none focus:border-accent"
        />
        <div className="absolute top-1/2 right-2 flex -translate-y-1/2 items-center gap-1">
          {query && (
            <button
              type="button"
              onClick={() => onQuery("")}
              className="rounded p-0.5 text-faint hover:text-ink"
            >
              <X size={12} />
            </button>
          )}
          <button
            type="button"
            onClick={onOpenPalette}
            title={t("commandPaletteTrigger")}
            className="rounded border border-line bg-panel px-1.5 py-px font-mono text-[10px] text-faint transition hover:border-accent hover:text-ink"
          >
            {typeof navigator !== "undefined" && /Mac|iPhone|iPad/i.test(navigator.platform)
              ? "⌘K"
              : "Ctrl+K"}
          </button>
        </div>
      </div>

      <div className="ml-auto flex items-center gap-2">
        {error && (
          <span className="max-w-72 truncate text-[11px] text-danger" title={error}>
            {error}
          </span>
        )}

        <LanguageMenu />

        <ThemeMenu />

        <SettingsMenu
          openAtLogin={openAtLogin}
          busy={openAtLoginBusy}
          error={openAtLoginError}
          onToggleOpenAtLogin={onToggleOpenAtLogin}
        />

        <button
          onClick={(e) => onScan(e.shiftKey)}
          disabled={!scanning && !canScan}
          title={`${scanAllLabel} (Shift+Click: full rescan)`}
          className={cx(
            "flex items-center gap-1.5 rounded-lg bg-accent px-3 py-1.5 text-[12px] font-medium text-white transition",
            "disabled:cursor-not-allowed disabled:opacity-50",
          )}
        >
          <RefreshCw size={13} className={scanning ? "animate-spin" : ""} />
          {scanning ? scanningLabel : t("scan")}
        </button>
      </div>
    </header>
  );
}

/** DiffStrip tells what the last scan found to be changed. */
export function DiffStrip({ diff, onClose }: { diff: ScanDiff; onClose: () => void }) {
  const { t } = useI18n();
  return (
    <div className="flex items-center gap-3 border-b border-line bg-panel px-4 py-1.5 text-[11px]">
      <span className="shrink-0 text-muted">{t("vsLastScan")}</span>
      {diff.added.length > 0 && (
        <span className="text-positive" title={diff.added.join(", ")}>
          {t("added", { count: diff.added.length })}
        </span>
      )}
      {diff.removed.length > 0 && (
        <span className="text-danger" title={diff.removed.join(", ")}>
          {t("removed", { count: diff.removed.length })}
        </span>
      )}
      {diff.grown.length > 0 && (
        <span
          className="text-warning"
          title={diff.grown
            .map((c) => `${c.name} ${formatBytes(c.before)} → ${formatBytes(c.after)}`)
            .join("\n")}
        >
          {t("grown", { count: diff.grown.length })}
        </span>
      )}
      {diff.shrunk.length > 0 && (
        <span
          className="text-info"
          title={diff.shrunk
            .map((c) => `${c.name} ${formatBytes(c.before)} → ${formatBytes(c.after)}`)
            .join("\n")}
        >
          {t("shrunk", { count: diff.shrunk.length })}
        </span>
      )}
      <button
        onClick={onClose}
        className="ml-auto shrink-0 rounded p-0.5 text-faint transition hover:text-ink"
      >
        <X size={11} />
      </button>
    </div>
  );
}

/** ThemeMenu lets the theme be picked from a list. */
function ThemeMenu() {
  const { t, theme, setTheme } = useI18n();
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement | null>(null);

  // The menu closes when the user clicks away or presses escape.
  useEffect(() => {
    if (!open) return;
    const onDown = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const options: { key: Theme; label: string; Icon: typeof Monitor }[] = [
    { key: "system", label: t("themeSystem"), Icon: Monitor },
    { key: "light", label: t("themeLight"), Icon: Sun },
    { key: "dark", label: t("themeDark"), Icon: Moon },
  ];
  const current = options.find((option) => option.key === theme) ?? options[0]!;
  const Current = current.Icon;

  return (
    <div className="relative" ref={box}>
      <button
        onClick={() => setOpen((value) => !value)}
        title={`${t("theme")} · ${current.label}`}
        aria-haspopup="menu"
        aria-expanded={open}
        className="grid h-7 w-7 place-items-center rounded-lg border border-line text-muted transition hover:text-ink"
      >
        <Current size={13} />
      </button>

      {open && (
        <div
          role="menu"
          className="absolute top-9 right-0 z-50 w-40 rounded-lg border border-line bg-panel p-1 shadow-lg"
        >
          {options.map((option) => (
            <button
              key={option.key}
              role="menuitem"
              onClick={() => {
                setTheme(option.key);
                setOpen(false);
              }}
              className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-[12px] text-ink transition hover:bg-elevated"
            >
              <option.Icon size={13} className="shrink-0 text-faint" />
              <span className="flex-1 text-left">{option.label}</span>
              {option.key === theme && <Check size={12} className="shrink-0 text-accent" />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

/** LanguageMenu lets the language be picked from a list. */
function LanguageMenu() {
  const { t, lang, setLang } = useI18n();
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const options: { key: Lang; label: string }[] = [
    { key: "zh-CN", label: "简体中文" },
    { key: "zh-TW", label: "繁體中文" },
    { key: "ja-JP", label: "日本語" },
    { key: "en-US", label: "English" },
  ];
  const current = options.find((option) => option.key === lang) ?? options[0]!;

  return (
    <div className="relative" ref={box}>
      <button
        onClick={() => setOpen((value) => !value)}
        title={t("language")}
        aria-haspopup="menu"
        aria-expanded={open}
        className="flex h-7 items-center gap-1 rounded-lg border border-line px-2 text-[11px] text-muted transition hover:text-ink"
      >
        <Languages size={12} />
        {current.key === "zh-CN" ? "中" : current.key === "zh-TW" ? "繁" : current.key === "ja-JP" ? "日" : "EN"}
      </button>

      {open && (
        <div
          role="menu"
          className="absolute top-9 right-0 z-50 w-36 rounded-lg border border-line bg-panel p-1 shadow-lg"
        >
          {options.map((option) => (
            <button
              key={option.key}
              role="menuitem"
              onClick={() => {
                setLang(option.key);
                setOpen(false);
              }}
              className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-[12px] text-ink transition hover:bg-elevated"
            >
              <span className="flex-1 text-left">{option.label}</span>
              {option.key === lang && <Check size={12} className="shrink-0 text-accent" />}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

/** SettingsMenu exposes quick startup and tray preferences in the top bar. */
function SettingsMenu({
  openAtLogin,
  busy,
  error,
  onToggleOpenAtLogin,
}: {
  openAtLogin: boolean;
  busy: boolean;
  error: string | null;
  onToggleOpenAtLogin: (next: boolean) => void;
}) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div className="relative" ref={box}>
      <button
        type="button"
        onClick={() => setOpen((value) => !value)}
        title={t("appSettings")}
        aria-label={t("appSettings")}
        aria-haspopup="dialog"
        aria-expanded={open}
        className={cx(
          "grid h-7 w-7 place-items-center rounded-lg border transition",
          open
            ? "border-accent bg-accent-soft text-accent"
            : "border-line text-muted hover:text-ink",
        )}
      >
        <Settings size={13} />
      </button>

      {open && (
        <div
          role="dialog"
          aria-label={t("appSettings")}
          className="absolute top-9 right-0 z-50 w-72 rounded-lg border border-line bg-panel p-3 shadow-lg"
        >
          <div className="mb-2 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("startupSection")}
          </div>

          <div className="flex items-start justify-between gap-3">
            <div className="min-w-0">
              <div className="text-[12px] font-medium text-ink">
                {t("openAtLogin")}
              </div>
              <p className="mt-0.5 text-[11px] leading-4 text-muted">
                {t("openAtLoginHint")}
              </p>
            </div>
            <button
              type="button"
              role="switch"
              aria-checked={openAtLogin}
              aria-label={t("openAtLogin")}
              disabled={busy}
              onClick={() => onToggleOpenAtLogin(!openAtLogin)}
              className={cx(
                "relative mt-0.5 inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors disabled:opacity-50",
                openAtLogin ? "bg-accent" : "bg-line-strong",
              )}
            >
              <span
                className={cx(
                  "inline-block h-3.5 w-3.5 rounded-full bg-white shadow-sm transition-transform",
                  openAtLogin ? "translate-x-[18px]" : "translate-x-[3px]",
                )}
              />
            </button>
          </div>

          {error && (
            <p className="mt-2 text-[11px] leading-4 text-danger">{error}</p>
          )}

          <div className="mt-3 border-t border-line pt-2.5">
            <div className="text-[11px] font-medium text-ink">
              {t("trayResidentTitle")}
            </div>
            <p className="mt-0.5 text-[11px] leading-4 text-faint">
              {t("trayResidentHint")}
            </p>
          </div>
        </div>
      )}
    </div>
  );
}
