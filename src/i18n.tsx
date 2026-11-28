import { createContext, useContext, useEffect, useMemo, type ReactNode } from "react";
import { translate, type Lang, type MessageKey } from "./lib/i18n";

/** Theme is how the app is shown. */
export type Theme = "system" | "light" | "dark";

interface I18nValue {
  lang: Lang;
  theme: Theme;
  setLang: (lang: Lang) => void;
  setTheme: (theme: Theme) => void;
  /** t gives the text of a key in the language of the app. */
  t: (key: MessageKey, vars?: Record<string, string | number>) => string;
}

const I18nContext = createContext<I18nValue | null>(null);

/** applyTheme puts the theme on the document, so the styles follow it. */
export function applyTheme(theme: Theme) {
  const root = document.documentElement;
  if (theme === "system") {
    delete root.dataset.theme;
    return;
  }
  root.dataset.theme = theme;
}

export function I18nProvider({
  lang,
  theme,
  onLang,
  onTheme,
  children,
}: {
  lang: Lang;
  theme: Theme;
  onLang: (lang: Lang) => void;
  onTheme: (theme: Theme) => void;
  children: ReactNode;
}) {
  useEffect(() => {
    applyTheme(theme);
  }, [theme]);

  useEffect(() => {
    document.documentElement.lang = lang === "en-US" ? "en" : "zh-CN";
  }, [lang]);

  const value = useMemo<I18nValue>(
    () => ({
      lang,
      theme,
      setLang: onLang,
      setTheme: onTheme,
      t: (key, vars) => translate(lang, key, vars),
    }),
    [lang, theme, onLang, onTheme],
  );

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

/** useI18n gives the language, the theme and the text of the app. */
export function useI18n(): I18nValue {
  const value = useContext(I18nContext);
  if (!value) throw new Error("useI18n must be used inside I18nProvider");
  return value;
}
