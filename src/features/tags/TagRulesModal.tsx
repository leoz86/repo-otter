import { useState } from "react";
import { Check, Folder, Globe, Layers, Pencil, Plus, Trash2, User, Wand2, X } from "lucide-react";
import type { Tag, TagRule } from "../../mygo";
import { useI18n } from "../../i18n";
import { tagIcon } from "../../lib/icons";
import { Select } from "../../components/Select";
import { cx } from "../../components/ui";

interface Props {
  tags: Tag[];
  rules: TagRule[];
  onClose: () => void;
  onSave: (rule: TagRule) => void;
  onDelete: (id: string) => void;
}

/** TagRulesModal is where the rules that label the projects on their own
 *  are written. */
export function TagRulesModal({ tags, rules, onClose, onSave, onDelete }: Props) {
  const { t } = useI18n();
  // The rule that is being written, or none when the list is shown.
  const [editing, setEditing] = useState<TagRule | null>(null);
  const [adding, setAdding] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const startAdding = () => {
    setEditing({
      id: "",
      tag: tags[0]?.name ?? "",
      field: "owner",
      patterns: [],
      enabled: true,
      matches: 0,
    });
    setAdding(true);
    setError(null);
  };

  const startEditing = (rule: TagRule) => {
    setEditing(rule);
    setAdding(false);
    setError(null);
  };

  const submit = () => {
    if (!editing) return;
    const tag = editing.tag.trim();
    const patterns = editing.patterns
      .map((p) => p.trim())
      .filter((p) => p.length > 0);
    if (!tag) {
      setError(t("ruleTagRequired"));
      return;
    }
    if (patterns.length === 0) {
      setError(t("rulePatternRequired"));
      return;
    }
    onSave({ ...editing, tag, patterns });
    setEditing(null);
    setAdding(false);
    setError(null);
  };

  const setField = <K extends keyof TagRule>(key: K, value: TagRule[K]) => {
    setEditing((current) => (current ? { ...current, [key]: value } : current));
  };

  // The labels the rule can put on, with their own icon and color.
  const tagOptions = tags.map((tag) => {
    const Icon = tagIcon(tag.icon);
    return {
      value: tag.name,
      label: tag.name,
      icon: <Icon size={13} />,
      color: tag.color,
    };
  });

  const fieldOptions = [
    { value: "owner", label: t("ruleOwner"), icon: <User size={13} /> },
    { value: "remote", label: t("ruleRemote"), icon: <Globe size={13} /> },
    { value: "path", label: t("rulePath"), icon: <Folder size={13} /> },
    { value: "any", label: t("ruleAny"), icon: <Layers size={13} /> },
  ];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-6">
      <div className="flex max-h-[80vh] w-[520px] flex-col rounded-xl border border-line bg-panel p-5 shadow-2xl">
        <div className="flex items-center gap-2">
          <Wand2 size={14} className="text-faint" />
          <h2 className="text-[14px] font-semibold text-ink">{t("tagRulesTitle")}</h2>
          <button
            onClick={onClose}
            className="ml-auto rounded p-1 text-faint transition hover:bg-elevated hover:text-ink"
          >
            <X size={13} />
          </button>
        </div>
        <p className="pt-2 text-[11px] leading-5 text-muted">{t("tagRulesIntro")}</p>

        <div className="min-h-0 flex-1 overflow-y-auto pt-3">
          {rules.length === 0 && !adding && (
            <p className="py-6 text-center text-[12px] text-faint">{t("ruleEmpty")}</p>
          )}

          <div className="space-y-1">
            {rules.map((rule) => {
              const tag = tags.find((item) => item.name === rule.tag);
              const Icon = tagIcon(tag?.icon);
              return (
                <div
                  key={rule.id}
                  className="group flex items-start gap-2 rounded-lg border border-line px-2.5 py-2"
                >
                  <Icon
                    size={13}
                    className="mt-0.5 shrink-0"
                    style={{ color: tag?.color ?? "#94a3b8" }}
                  />
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <span className="text-[12px] font-medium text-ink">{rule.tag}</span>
                      <span className="text-[10px] text-faint">
                        {t(fieldKey(rule.field))}
                      </span>
                      {!rule.enabled && (
                        <span className="rounded border border-line px-1 text-[10px] text-faint">
                          {t("ruleOff")}
                        </span>
                      )}
                    </div>
                    <div className="mt-1 flex flex-wrap gap-1">
                      {rule.patterns.map((pattern) => (
                        <span
                          key={pattern}
                          className="rounded bg-elevated px-1.5 py-px font-mono text-[10px] text-muted"
                        >
                          {pattern}
                        </span>
                      ))}
                    </div>
                    <div className="pt-1 text-[10px] text-faint">
                      {t("ruleMatches", { n: rule.matches })}
                    </div>
                  </div>
                  <button
                    onClick={() => startEditing(rule)}
                    className="shrink-0 rounded p-1 text-faint opacity-0 transition group-hover:opacity-100 hover:text-ink"
                    title={t("ruleEdit")}
                  >
                    <Pencil size={12} />
                  </button>
                  <button
                    onClick={() => onDelete(rule.id)}
                    className="shrink-0 rounded p-1 text-faint opacity-0 transition group-hover:opacity-100 hover:text-danger"
                    title={t("ruleDelete")}
                  >
                    <Trash2 size={12} />
                  </button>
                </div>
              );
            })}
          </div>

          {adding && editing && (
            <div className="mt-3 rounded-lg border border-line bg-elevated p-3">
              <div className="text-[12px] font-medium text-ink">
                {editing.id ? t("ruleEdit") : t("ruleNew")}
              </div>

              <label className="mt-3 block">
                <span className="text-[11px] text-faint">{t("ruleTag")}</span>
                <div className="mt-1">
                  <Select
                    value={editing.tag}
                    options={tagOptions}
                    onChange={(value) => setField("tag", value)}
                    placeholder={t("ruleTagRequired")}
                  />
                </div>
              </label>

              <label className="mt-2 block">
                <span className="text-[11px] text-faint">{t("ruleField")}</span>
                <div className="mt-1">
                  <Select
                    value={editing.field}
                    options={fieldOptions}
                    onChange={(value) => setField("field", value)}
                  />
                </div>
                <span className="mt-1 block text-[10px] text-faint">
                  {t(fieldHintKey(editing.field))}
                </span>
              </label>

              <label className="mt-2 block">
                <span className="text-[11px] text-faint">{t("rulePatterns")}</span>
                <input
                  autoFocus
                  value={editing.patterns.join(", ")}
                  onChange={(e) =>
                    setField(
                      "patterns",
                      e.target.value.split(",").map((p) => p.trim()),
                    )
                  }
                  onKeyDown={(e) => {
                    if (e.key === "Enter") submit();
                    if (e.key === "Escape") {
                      setAdding(false);
                      setEditing(null);
                    }
                  }}
                  placeholder="github.com/acme"
                  className="mt-1 w-full rounded-md border border-line bg-panel px-2 py-1 font-mono text-[12px] text-ink outline-none placeholder:text-faint focus:border-accent"
                />
                <span className="mt-1 block text-[10px] text-faint">
                  {t("rulePatternsHint")}
                </span>
              </label>

              <label className="mt-2 flex items-center gap-2 text-[11px] text-muted">
                <input
                  type="checkbox"
                  checked={editing.enabled}
                  onChange={(e) => setField("enabled", e.target.checked)}
                  className="accent-[var(--color-accent)]"
                />
                {t("ruleEnabled")}
              </label>

              {error && <p className="pt-2 text-[11px] text-danger">{error}</p>}

              <div className="mt-3 flex gap-2">
                <button
                  onClick={submit}
                  className="flex flex-1 items-center justify-center gap-1.5 rounded-lg bg-accent py-1.5 text-[12px] font-medium text-white"
                >
                  <Check size={12} />
                  {t("ruleSave")}
                </button>
                <button
                  onClick={() => {
                    setAdding(false);
                    setEditing(null);
                    setError(null);
                  }}
                  className="rounded-lg border border-line px-3 py-1.5 text-[12px] text-muted transition hover:text-ink"
                >
                  {t("cancel")}
                </button>
              </div>
            </div>
          )}
        </div>

        {!adding &&
          (tags.length === 0 ? (
            <p className="mt-3 rounded-lg border border-dashed border-line-strong px-3 py-2 text-center text-[11px] text-faint">
              {t("ruleNeedTag")}
            </p>
          ) : (
            <button
              onClick={startAdding}
              className={cx(
                "mt-3 flex w-full items-center justify-center gap-1.5 rounded-lg border border-dashed border-line-strong py-1.5 text-[12px] text-muted transition hover:border-accent hover:text-accent",
              )}
            >
              <Plus size={12} />
              {t("ruleNew")}
            </button>
          ))}
      </div>
    </div>
  );
}

/** fieldKey gives the key of the text of where a rule looks. */
function fieldKey(field: string): "ruleOwner" | "ruleRemote" | "rulePath" | "ruleAny" {
  if (field === "owner") return "ruleOwner";
  if (field === "path") return "rulePath";
  if (field === "any") return "ruleAny";
  return "ruleRemote";
}

/** fieldHintKey gives the key of the text that says how the place is
 *  matched. */
function fieldHintKey(field: string): "ruleOwnerHint" | "ruleRemoteHint" | "rulePathHint" | "ruleAnyHint" {
  if (field === "owner") return "ruleOwnerHint";
  if (field === "path") return "rulePathHint";
  if (field === "any") return "ruleAnyHint";
  return "ruleRemoteHint";
}
