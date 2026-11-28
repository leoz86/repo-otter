import { useState } from "react";
import { Check, X } from "lucide-react";
import type { Tag } from "../../mygo";
import { useI18n } from "../../i18n";
import { TAG_ICONS, tagIcon } from "../../lib/icons";
import { cx } from "../../components/ui";

interface Props {
  /** tag is the label that is being changed, or none for a new one. */
  tag: Tag | null;
  onClose: () => void;
  onSave: (name: string, color: string, icon: string) => void;
}

/** The colors a label can have. */
const COLORS = [
  "#6366f1",
  "#0ea5e9",
  "#10b981",
  "#f59e0b",
  "#ef4444",
  "#ec4899",
  "#8b5cf6",
  "#64748b",
];

/** TagEditorModal is where a label gets its name, its icon and its color. */
export function TagEditorModal({ tag, onClose, onSave }: Props) {
  const { t } = useI18n();
  const [name, setName] = useState(tag?.name ?? "");
  const [color, setColor] = useState(tag?.color ?? COLORS[0]!);
  const [icon, setIcon] = useState(tag?.icon ?? TAG_ICONS[0]!.key);
  const [error, setError] = useState<string | null>(null);

  const submit = () => {
    const trimmed = name.trim();
    if (!trimmed) {
      setError(t("tagNameEmpty"));
      return;
    }
    onSave(trimmed, color, icon);
    setError(null);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="flex max-h-[80vh] w-[420px] flex-col rounded-xl border border-line bg-panel p-5 shadow-2xl">
        <div className="flex items-center gap-2">
          <h2 className="text-[14px] font-semibold text-ink">
            {tag ? t("editTag") : t("newTag")}
          </h2>
          <button
            onClick={onClose}
            className="ml-auto rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <X size={13} />
          </button>
        </div>

        <label className="mt-3 block">
          <span className="text-[11px] text-faint">{t("tagName")}</span>
          <input
            autoFocus
            value={name}
            onChange={(e) => setName(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") submit();
              if (e.key === "Escape") onClose();
            }}
            placeholder={t("tagName")}
            className="mt-1 w-full rounded-md border border-line bg-elevated px-2 py-1 text-[12px] text-ink outline-none placeholder:text-faint focus:border-accent"
          />
        </label>

        <div className="mt-3">
          <span className="text-[11px] text-faint">{t("tagIcon")}</span>
          <div className="mt-1 grid max-h-[168px] grid-cols-9 justify-items-center gap-1 overflow-y-auto rounded-md border border-line bg-elevated p-1.5">
            {TAG_ICONS.map((item) => {
              const Icon = item.Icon;
              const picked = item.key === icon;
              return (
                <button
                  key={item.key}
                  onClick={() => setIcon(item.key)}
                  title={item.key}
                  className={cx(
                    "grid h-6 w-6 place-items-center rounded-md transition",
                    picked ? "bg-accent-soft text-accent" : "text-muted hover:bg-panel hover:text-ink",
                  )}
                >
                  <Icon size={13} />
                </button>
              );
            })}
          </div>
        </div>

        <div className="mt-3">
          <span className="text-[11px] text-faint">{t("tagColor")}</span>
          <div className="mt-1.5 flex items-center gap-2">
            {COLORS.map((item) => (
              <button
                key={item}
                onClick={() => setColor(item)}
                className={cx(
                  "h-5 w-5 rounded-full border-2 transition",
                  color === item ? "border-ink" : "border-transparent",
                )}
                style={{ background: item }}
              />
            ))}
          </div>
        </div>

        <div className="mt-3 flex items-center gap-2 rounded-lg border border-line bg-elevated px-2.5 py-2">
          <IconPreview icon={icon} color={color} />
          <span className="text-[12px] text-ink">{name.trim() || t("tagName")}</span>
        </div>

        {error && <p className="pt-2 text-[11px] text-danger">{error}</p>}

        <div className="mt-4 flex gap-2">
          <button
            onClick={submit}
            className="flex flex-1 items-center justify-center gap-1.5 rounded-lg bg-accent py-1.5 text-[12px] font-medium text-white"
          >
            <Check size={12} />
            {t("ruleSave")}
          </button>
          <button
            onClick={onClose}
            className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
          >
            {t("cancel")}
          </button>
        </div>
      </div>
    </div>
  );
}

/** IconPreview is how the label will look once it is made. */
function IconPreview({ icon, color }: { icon: string; color: string }) {
  const Icon = tagIcon(icon);
  return <Icon size={13} className="shrink-0" style={{ color }} />;
}
