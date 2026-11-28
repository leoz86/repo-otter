import { useEffect, useRef, useState } from "react";
import { ChevronDown, Code2, Loader2 } from "lucide-react";
import { RepoService, type Editor } from "../../mygo";
import { editorIcon } from "../../assets/editors";
import { useI18n } from "../../i18n";
import { cx } from "../../components/ui";

interface Props {
  /** path is the project that is opened. */
  path: string;
  onError: (error: unknown) => void;
  /** onOpened is called when the project was opened, so that the list can
   *  know which ones were opened last. */
  onOpened?: () => void;
}

/** EditorIcon draws the logo of an editor. */
function EditorIcon({ id, muted, className }: { id: string; muted?: boolean; className?: string }) {
  const icon = editorIcon(id);
  if (icon.type === "picture") {
    return (
      <img
        src={icon.src}
        alt=""
        className={cx("object-contain", muted && "grayscale opacity-50", className)}
      />
    );
  }
  return (
    <svg viewBox={icon.logo.viewBox} fill="currentColor" aria-hidden className={className}>
      <path d={icon.logo.d} />
    </svg>
  );
}

/** OpenWithMenu opens the project in another editor. */
export function OpenWithMenu({ path, onError, onOpened }: Props) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [editors, setEditors] = useState<Editor[] | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const box = useRef<HTMLDivElement | null>(null);

  // The editors are looked for on this machine when the menu is opened.
  useEffect(() => {
    if (!open || editors) return;
    RepoService.editors()
      .then(setEditors)
      .catch(() => setEditors([]));
  }, [open, editors]);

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

  const run = (editor: Editor) => {
    setOpen(false);
    setBusy(editor.id);
    RepoService.openWith(path, editor.id)
      .then(() => onOpened?.())
      .catch(onError)
      .finally(() => setBusy(null));
  };

  const installed = (editors ?? []).filter((editor) => editor.installed);
  const missing = (editors ?? []).filter((editor) => !editor.installed);

  const item = (editor: Editor) => (
    <button
      key={editor.id}
      role="menuitem"
      disabled={!editor.installed}
      onClick={() => run(editor)}
      className={cx(
        "flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-[12px] transition",
        editor.installed ? "text-ink hover:bg-elevated" : "cursor-default text-faint",
      )}
    >
      <EditorIcon id={editor.id} muted={!editor.installed} className="h-3.5 w-3.5 shrink-0" />
      <span className="flex-1 truncate text-left">{editor.name}</span>
      {editor.installed ? (
        busy === editor.id ? (
          <Loader2 size={12} className="shrink-0 animate-spin text-accent" />
        ) : (
          <span className="shrink-0 text-[10px] text-faint">{editor.command}</span>
        )
      ) : (
        <span className="shrink-0 text-[10px] text-faint">{t("notInstalled")}</span>
      )}
    </button>
  );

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
          className="absolute top-8 right-0 z-50 max-h-80 w-56 overflow-y-auto rounded-lg border border-line bg-panel p-1 shadow-lg"
        >
          {!editors ? (
            <div className="flex items-center gap-2 px-2 py-1.5 text-[12px] text-faint">
              <Loader2 size={12} className="animate-spin" />
              {t("lookingForEditors")}
            </div>
          ) : (
            <>
              {installed.length === 0 && (
                <div className="px-2 py-1.5 text-[12px] text-faint">{t("noEditors")}</div>
              )}
              {installed.map(item)}
              {installed.length > 0 && missing.length > 0 && (
                <div className="my-1 h-px bg-line" />
              )}
              {missing.map(item)}
            </>
          )}
        </div>
      )}
    </div>
  );
}
