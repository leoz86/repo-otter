import { useEffect, useState } from "react";
import { X } from "lucide-react";
import type { Root } from "../../mygo";
import { useI18n } from "../../i18n";

interface Props {
  root: Root;
  onSave: (rootPath: string, patterns: string[]) => void;
  onClose: () => void;
}

/** ExcludesModal lets the user configure subdirectory exclude patterns for one
 *  scanned root folder. */
export function ExcludesModal({ root, onSave, onClose }: Props) {
  const { t } = useI18n();
  const [text, setText] = useState((root.excludes ?? []).join("\n"));

  useEffect(() => {
    setText((root.excludes ?? []).join("\n"));
  }, [root]);

  const submit = () => {
    const patterns = text
      .split(/\r?\n/)
      .map((line) => line.trim())
      .filter(Boolean);
    onSave(root.path, patterns);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="w-[440px] rounded-xl border border-line bg-panel p-5 shadow-2xl">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-[14px] font-semibold text-ink">
            {t("rootExcludesTitle")} · {root.name}
          </h3>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <X size={14} />
          </button>
        </div>
        <p className="mt-1 truncate font-mono text-[10px] text-faint" title={root.path}>
          {root.path}
        </p>
        <p className="mt-2 text-[11px] leading-5 text-muted">
          {t("rootExcludesHint")}
        </p>

        <textarea
          value={text}
          onChange={(e) => setText(e.target.value)}
          rows={6}
          placeholder={t("rootExcludesPlaceholder")}
          className="mt-3 w-full resize-none rounded-lg border border-line bg-elevated p-2.5 font-mono text-[12px] leading-5 text-ink outline-none focus:border-accent"
        />

        <div className="mt-4 flex justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
          >
            {t("cancel")}
          </button>
          <button
            type="button"
            onClick={submit}
            className="rounded-lg bg-accent px-3 py-1.5 text-[12px] font-medium text-white transition hover:opacity-90"
          >
            {t("rootExcludesSave")}
          </button>
        </div>
      </div>
    </div>
  );
}
