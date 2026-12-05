import { useState } from "react";
import { Plus, Terminal, Trash2, Code2, X } from "lucide-react";
import { RepoService, type CustomOpener } from "../../mygo";
import { useI18n } from "../../i18n";
import { errorMessage } from "../../lib/format";
import { cx } from "../../components/ui";

interface Props {
  openers: CustomOpener[];
  onChanged: () => void;
  onClose: () => void;
}

/** CustomOpenersModal manages user-defined editor and terminal commands. */
export function CustomOpenersModal({ openers, onChanged, onClose }: Props) {
  const { t } = useI18n();
  const [name, setName] = useState("");
  const [kind, setKind] = useState<"editor" | "terminal">("editor");
  const [command, setCommand] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);

  const add = async () => {
    setError(null);
    setSaving(true);
    try {
      await RepoService.saveCustomOpener({
        id: "",
        name: name.trim(),
        kind,
        command: command.trim(),
      });
      setName("");
      setCommand("");
      onChanged();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setSaving(false);
    }
  };

  const remove = async (id: string) => {
    setError(null);
    try {
      await RepoService.deleteCustomOpener(id);
      onChanged();
    } catch (e) {
      setError(errorMessage(e));
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="w-[460px] rounded-xl border border-line bg-panel p-5 shadow-2xl">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-[14px] font-semibold text-ink">
            {t("customOpenersTitle")}
          </h3>
          <button
            type="button"
            onClick={onClose}
            className="rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <X size={14} />
          </button>
        </div>
        <p className="mt-1 text-[11px] leading-5 text-muted">
          {t("customOpenersHint")}
        </p>

        {error && (
          <div className="mt-2 rounded-lg border border-danger/30 bg-danger/10 px-2.5 py-1.5 text-[11px] text-danger">
            {error}
          </div>
        )}

        <div className="mt-3 space-y-2 rounded-lg border border-line bg-elevated p-3">
          <div className="flex gap-2">
            <input
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={t("customOpenerName")}
              className="min-w-0 flex-1 rounded-md border border-line bg-panel px-2.5 py-1.5 text-[12px] text-ink outline-none focus:border-accent"
            />
            <div className="flex rounded-md border border-line bg-panel p-0.5 text-[11px]">
              <button
                type="button"
                onClick={() => setKind("editor")}
                className={cx(
                  "rounded px-2 py-1 transition",
                  kind === "editor"
                    ? "bg-accent-soft font-medium text-accent"
                    : "text-muted hover:text-ink",
                )}
              >
                {t("openersEditors")}
              </button>
              <button
                type="button"
                onClick={() => setKind("terminal")}
                className={cx(
                  "rounded px-2 py-1 transition",
                  kind === "terminal"
                    ? "bg-accent-soft font-medium text-accent"
                    : "text-muted hover:text-ink",
                )}
              >
                {t("openersTerminals")}
              </button>
            </div>
          </div>
          <div className="flex gap-2">
            <input
              value={command}
              onChange={(e) => setCommand(e.target.value)}
              placeholder={t("customOpenerPlaceholder")}
              className="min-w-0 flex-1 rounded-md border border-line bg-panel px-2.5 py-1.5 font-mono text-[11px] text-ink outline-none focus:border-accent"
            />
            <button
              type="button"
              disabled={saving || !name.trim() || !command.trim()}
              onClick={() => void add()}
              className="flex shrink-0 items-center gap-1 rounded-md bg-accent px-3 py-1.5 text-[12px] font-medium text-white transition hover:opacity-90 disabled:opacity-50"
            >
              <Plus size={12} />
              {t("add")}
            </button>
          </div>
        </div>

        <div className="mt-3 max-h-52 overflow-y-auto">
          {openers.length === 0 ? (
            <p className="py-3 text-center text-[11px] text-faint">
              {t("customOpenerEmpty")}
            </p>
          ) : (
            openers.map((item) => (
              <div
                key={item.id}
                className="flex items-center gap-2 border-b border-line py-2 last:border-b-0"
              >
                {item.kind === "terminal" ? (
                  <Terminal size={13} className="shrink-0 text-muted" />
                ) : (
                  <Code2 size={13} className="shrink-0 text-muted" />
                )}
                <div className="min-w-0 flex-1">
                  <div className="truncate text-[12px] font-medium text-ink">
                    {item.name}
                  </div>
                  <div className="truncate font-mono text-[10px] text-faint">
                    {item.command}
                  </div>
                </div>
                <button
                  type="button"
                  onClick={() => void remove(item.id)}
                  className="shrink-0 rounded p-1 text-faint transition hover:bg-elevated hover:text-danger"
                >
                  <Trash2 size={12} />
                </button>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
}
