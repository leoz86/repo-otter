import { ExternalLink } from "lucide-react";
import { useI18n } from "../../i18n";
import type { MessageKey } from "../../lib/i18n";
import { cx } from "../../components/ui";

/** One open source project the app is made of. */
interface Library {
  name: string;
  repo: string;
  license: string;
  /** desc is the key of the line that says what it is for. */
  desc: MessageKey;
}

/** The libraries, by what they are for. */
const GROUPS: { title: MessageKey; items: Library[] }[] = [
  {
    title: "aboutGroupBackend",
    items: [
      {
        name: "mygo",
        repo: "github.com/egoist/mygo",
        license: "MIT",
        desc: "aboutMygo",
      },
      {
        name: "go-git/go-git/v5",
        repo: "github.com/go-git/go-git",
        license: "Apache-2.0",
        desc: "aboutGoGit",
      },
      {
        name: "go-enry/go-enry/v2",
        repo: "github.com/go-enry/go-enry",
        license: "Apache-2.0",
        desc: "aboutGoEnry",
      },
    ],
  },
  {
    title: "aboutGroupFrontend",
    items: [
      { name: "React", repo: "github.com/facebook/react", license: "MIT", desc: "aboutReact" },
      { name: "Vite", repo: "github.com/vitejs/vite", license: "MIT", desc: "aboutVite" },
      {
        name: "TypeScript",
        repo: "github.com/microsoft/TypeScript",
        license: "Apache-2.0",
        desc: "aboutTypeScript",
      },
      {
        name: "Tailwind CSS",
        repo: "github.com/tailwindlabs/tailwindcss",
        license: "MIT",
        desc: "aboutTailwind",
      },
      {
        name: "d3-hierarchy",
        repo: "github.com/d3/d3-hierarchy",
        license: "ISC",
        desc: "aboutD3",
      },
      { name: "marked", repo: "github.com/markedjs/marked", license: "MIT", desc: "aboutMarked" },
      {
        name: "DOMPurify",
        repo: "github.com/cure53/DOMPurify",
        license: "Apache-2.0",
        desc: "aboutDomPurify",
      },
      {
        name: "lucide",
        repo: "github.com/lucide-icons/lucide",
        license: "ISC",
        desc: "aboutLucide",
      },
      {
        name: "clsx · tailwind-merge · class-variance-authority",
        repo: "github.com/lukeed/clsx",
        license: "MIT",
        desc: "aboutUtils",
      },
    ],
  },
  {
    title: "aboutGroupAssets",
    items: [
      {
        name: "Material Icon Theme",
        repo: "github.com/material-extensions/vscode-material-icon-theme",
        license: "MIT + Apache-2.0",
        desc: "aboutMaterialIcons",
      },
      {
        name: "github/gitignore",
        repo: "github.com/github/gitignore",
        license: "CC-BY-4.0",
        desc: "aboutGitignore",
      },
      {
        name: "simple-icons",
        repo: "github.com/simple-icons/simple-icons",
        license: "CC0-1.0",
        desc: "aboutSimpleIcons",
      },
      {
        name: "Visual Studio Code",
        repo: "github.com/microsoft/vscode",
        license: "MIT",
        desc: "aboutVscodeIcon",
      },
    ],
  },
];

/** The features the app has. */
const FEATURES: MessageKey[] = [
  "aboutFeatureScan",
  "aboutFeatureSpace",
  "aboutFeatureReclaim",
  "aboutFeatureCleanup",
  "aboutFeatureStack",
  "aboutFeatureTree",
  "aboutFeatureHistory",
  "aboutFeatureState",
  "aboutFeatureNote",
  "aboutFeaturePin",
  "aboutFeatureBatch",
  "aboutFeatureTags",
  "aboutFeatureRules",
  "aboutFeatureLanguage",
];

interface Props {
  version: string;
}

/** AboutView tells what the app does, and what it is made of. */
export function AboutView({ version }: Props) {
  const { t } = useI18n();

  return (
    <div className="min-w-0 flex-1 overflow-y-auto px-6 py-6">
      <div className="mx-auto max-w-3xl space-y-8">
        <header className="flex items-start gap-4">
          <img src="/icon.png" alt="" className="h-16 w-16 shrink-0 rounded-xl" />
          <div className="min-w-0">
            <h1 className="text-[18px] font-semibold text-ink">RepoOtter</h1>
            <div className="mt-0.5 text-[11px] text-faint">
              {t("aboutVersion", { version: version || "0.1.0" })}
            </div>
            <p className="mt-2 text-[12px] leading-6 text-muted">{t("aboutTagline")}</p>
            <p className="mt-1 text-[12px] leading-6 text-muted">{t("aboutOffline")}</p>
          </div>
        </header>

        <section>
          <h2 className="pb-2 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("aboutFeatures")}
          </h2>
          <ul className="space-y-1.5">
            {FEATURES.map((key) => (
              <li key={key} className="flex gap-2 text-[12px] leading-6 text-muted">
                <span className="mt-2 h-1 w-1 shrink-0 rounded-full bg-accent" />
                <span>{t(key)}</span>
              </li>
            ))}
          </ul>
        </section>

        <section>
          <h2 className="pb-2 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("aboutLibraries")}
          </h2>
          <div className="space-y-5">
            {GROUPS.map((group) => (
              <div key={group.title}>
                <div className="pb-1.5 text-[11px] font-medium text-ink">{t(group.title)}</div>
                <div className="overflow-hidden rounded-lg border border-line">
                  <table className="w-full text-left text-[11px]">
                    <tbody>
                      {group.items.map((item) => (
                        <tr key={item.name} className="border-b border-line/60 last:border-0">
                          <td className="px-3 py-2 align-top">
                            <div className="font-medium text-ink">{item.name}</div>
                            <div className="mt-0.5 flex items-center gap-1 text-faint">
                              <span className="truncate font-mono">{item.repo}</span>
                              <ExternalLink size={9} className="shrink-0" />
                            </div>
                          </td>
                          <td className="w-28 px-3 py-2 align-top">
                            <span className="rounded border border-line px-1 py-px text-[10px] text-muted">
                              {item.license}
                            </span>
                          </td>
                          <td className="px-3 py-2 align-top text-muted">{t(item.desc)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </div>
            ))}
          </div>
        </section>

        <section>
          <h2 className="pb-2 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("aboutLicense")}
          </h2>
          <p className="text-[12px] leading-6 text-muted">{t("aboutLicenseText")}</p>
          <p className={cx("mt-1 text-[11px] text-faint")}>{t("aboutNotice")}</p>
        </section>
      </div>
    </div>
  );
}
