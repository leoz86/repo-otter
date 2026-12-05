import { useCallback, useEffect, useRef, useState } from "react";
import {
  ChevronDown,
  Code2,
  Loader2,
  Settings2,
  Star,
  Terminal,
} from "lucide-react";
import { RepoService, type CustomOpener, type Editor } from "../../mygo";
import { editorIcon } from "../../assets/editors";
import { useI18n } from "../../i18n";
import { cx } from "../../components/ui";
import { CustomOpenersModal } from "./CustomOpenersModal";

interface Props {
  /** path is the project that is opened. */
  path: string;
  defaultEditor: string;
  defaultTerminal: string;
  onSetDefault: (kind: "editor" | "terminal", id: string) => void;
  onError: (error: unknown) => void;
  /** onOpened is called when the project was opened, so that the list can
   *  know which ones were opened last. */
  onOpened?: () => void;
}

/** EditorIcon draws the logo of an editor, or a crisp fallback icon for
 *  terminals and custom openers. */
function EditorIcon({
  editor,
  muted,
  className,
}: {
  editor: Editor;
  muted?: boolean;
  className?: string;
}) {
  const icon = editorIcon(editor.id);
  if (icon.type === "picture") {
    return (
      <img
        src={icon.src}
        alt=""
        className={cx("object-contain", muted && "grayscale opacity-50", className)}
      />
    );
  }
  if (icon.logo.d) {
    return (
      <svg viewBox={icon.logo.viewBox} fill="currentColor" aria-hidden className={className}>
        <path d={icon.logo.d} />
      </svg>
    );
  }
  if (editor.kind === "terminal") {
    return <Terminal size={13} className={cx(muted && "opacity-50", className)} />;
  }
  return <Code2 size={13} className={cx(muted && "opacity-50", className)} />;
}

/** OpenWithMenu opens the project in an editor, terminal, or custom opener,
 *  and lets the user pin defaults or manage custom commands. */
export function OpenWithMenu({
  path,
  defaultEditor,
  defaultTerminal,
  onSetDefault,
  onError,
  onOpened,
}: Props) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [editors, setEditors] = useState<Editor[] | null>(null);
  const [customs, setCustoms] = useState<CustomOpener[]>([]);
  const [manageOpen, setManageOpen] = useState(false);
  const [busy, setBusy] = useState<string | null>(null);
  const box = useRef<HTMLDivElement | null>(null);

  const load = useCallback(() => {
    Promise.all([RepoService.editors(), RepoService.customOpeners()])
      .then(([eds, cust]) => {
        setEditors(eds);
        setCustoms(cust ?? []);
      })
      .catch(() => {
        setEditors([]);
        setCustoms([]);
      });
  }, []);

  useEffect(() => {
    if (!open || editors) return;
    load();
  }, [open, editors, load]);

  useEffect(() => {
    if (!open) return;
    const onDown = (event: MouseEvent) => {
      if (!box.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        event.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  const run = (editor: Editor) => {
    setOpen(false);
    setBusy(editor.id);
    RepoService.openWith(path, editor.id)
      .then(() => onOpened?.())
      .catch(onError)
      .finally(() => setBusy(null));
  };

  const all = editors ?? [];
  const installedEditors = all.filter((e) => e.installed && !e.custom && e.kind !== "terminal");
  const installedTerminals = all.filter((e) => e.installed && !e.custom && e.kind === "terminal");
  const customInstalled = all.filter((e) => e.custom);
  const missing = all.filter((e) => !e.installed);

  const isDefault = (e: Editor) =>
    e.kind === "terminal" ? defaultTerminal === e.id : defaultEditor === e.id;

  const item = (editor: Editor) => {
    const def = isDefault(editor);
    const kind: "editor" | "terminal" = editor.kind === "terminal" ? "terminal" : "editor";
    return (
      <div
        key={editor.id}
        className={cx(
          "group flex w-full items-center gap-1 rounded-md pr-1 transition",
          editor.installed ? "hover:bg-elevated" : "",
        )}
      >
        <button
          role="menuitem"
          disabled={!editor.installed}
          onClick={() => run(editor)}
          className={cx(
            "flex min-w-0 flex-1 items-center gap-2 px-2 py-1.5 text-[12px] transition",
            editor.installed ? "text-ink" : "cursor-default text-faint",
          )}
        >
          <EditorIcon editor={editor} muted={!editor.installed} className="h-3.5 w-3.5 shrink-0" />
          <span className="flex-1 truncate text-left">{editor.name}</span>
          {editor.installed ? (
            busy === editor.id ? (
              <Loader2 size={12} className="shrink-0 animate-spin text-accent" />
            ) : def ? (
              <span className="shrink-0 rounded bg-accent-soft px-1 text-[9px] font-medium text-accent">
                {t("defaultBadge")}
              </span>
            ) : (
              <span className="max-w-[72px] shrink-0 truncate text-[10px] text-faint">
                {editor.command}
              </span>
            )
          ) : (
            <span className="shrink-0 text-[10px] text-faint">{t("notInstalled")}</span>
          )}
        </button>
        {editor.installed && (
          <button
            type="button"
            title={t("setAsDefault")}
            onClick={(e) => {
              e.stopPropagation();
              onSetDefault(kind, def ? "" : editor.id);
            }}
            className={cx(
              "shrink-0 rounded p-1 transition",
              def
                ? "text-amber-500"
                : "text-faint opacity-0 hover:text-ink group-hover:opacity-100",
            )}
          >
            <Star size={11} fill={def ? "currentColor" : "none"} />
          </button>
        )}
      </div>
    );
  };

  return (
    <div className="relative shrink-0" ref={box}>
      <button
        onClick={() => setOpen((value) => !value)}
        title={t("openWith")}
        aria-haspopup="menu"
        aria-expanded={open}
        className="flex items-center gap-1 rounded-md border border-line px-1.5 py-0.5 text-[11px] text-muted transition hover:text-ink"
      >
        {busy ? <Loader2 size={11} className="animate-spin" /> : <Code2 size={11} />}
        <span>{t("openWith")}</span>
        <ChevronDown size={10} className="text-faint" />
      </button>

      {open && (
        <div
          role="menu"
          className="absolute top-8 right-0 z-50 max-h-96 w-64 overflow-y-auto rounded-lg border border-line bg-panel p-1 shadow-lg"
        >
          {!editors ? (
            <div className="flex items-center gap-2 px-2 py-1.5 text-[12px] text-faint">
              <Loader2 size={12} className="animate-spin" />
              {t("lookingForEditors")}
            </div>
          ) : (
            <>
              {installedEditors.length > 0 && (
                <>
                  <div className="px-2 pt-1 pb-0.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
                    {t("openersEditors")}
                  </div>
                  {installedEditors.map(item)}
                </>
              )}

              {installedTerminals.length > 0 && (
                <>
                  <div className="mt-1 border-t border-line px-2 pt-1.5 pb-0.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
                    {t("openersTerminals")}
                  </div>
                  {installedTerminals.map(item)}
                </>
              )}

              {customInstalled.length > 0 && (
                <>
                  <div className="mt-1 border-t border-line px-2 pt-1.5 pb-0.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
                    {t("openersCustom")}
                  </div>
                  {customInstalled.map(item)}
                </>
              )}

              {installedEditors.length === 0 &&
                installedTerminals.length === 0 &&
                customInstalled.length === 0 && (
                  <div className="px-2 py-1.5 text-[12px] text-faint">{t("noEditors")}</div>
                )}

              {missing.length > 0 && (
                <>
                  <div className="my-1 h-px bg-line" />
                  {missing.map(item)}
                </>
              )}

              <div className="mt-1 border-t border-line pt-1">
                <button
                  type="button"
                  onClick={() => {
                    setOpen(false);
                    setManageOpen(true);
                  }}
                  className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-[11px] text-muted transition hover:bg-elevated hover:text-ink"
                >
                  <Settings2 size={12} />
                  <span>{t("manageCustomOpeners")}</span>
                </button>
              </div>
            </>
          )}
        </div>
      )}

      {manageOpen && (
        <CustomOpenersModal
          openers={customs}
          onChanged={load}
          onClose={() => setManageOpen(false)}
        />
      )}
    </div>
  );
}
