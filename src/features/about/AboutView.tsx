import type { ReactNode } from "react";
import {
  Activity,
  ChartPie,
  CheckSquare,
  Download,
  ExternalLink,
  CodeXml,
  FileCode2,
  FileSpreadsheet,
  FileText,
  FolderSearch,
  FolderTree,
  Globe,
  History,
  Languages,
  Layers,
  Pin,
  Sparkles,
  StickyNote,
  Tags,
  Undo2,
  Upload,
  Wand2,
  type LucideIcon,
} from "lucide-react";
import { useEffect, useState } from "react";
import { isCallError } from "mygo-runtime";
import { useI18n } from "../../i18n";
import { RepoService, type SelfUpdateInfo, type UpdateInfo, type VersionRecord } from "../../mygo";
import { events } from "../../mygo";
import { errorMessage } from "../../lib/format";
import { notesBy } from "../../lib/versions";
import type { MessageKey } from "../../lib/i18n";
import { cx } from "../../components/ui";
import logoLockupCobalt from "../../assets/brand/logo-lockup-cobalt.webp";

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
      {
        name: "Rubik",
        repo: "github.com/googlefonts/rubik",
        license: "OFL-1.1",
        desc: "aboutRubik",
      },
      {
        name: "Resource Han Rounded",
        repo: "github.com/CyanoHao/Resource-Han-Rounded",
        license: "OFL-1.1",
        desc: "aboutResourceHanRounded",
      },
    ],
  },
];

/** The features the app has, and the sign that goes with each. */
const FEATURES: { key: MessageKey; title: MessageKey; Icon: LucideIcon }[] = [
  { key: "aboutFeatureScan", title: "scan", Icon: FolderSearch },
  { key: "aboutFeatureSpace", title: "viewSpace", Icon: ChartPie },
  { key: "aboutFeatureReclaim", title: "viewReclaim", Icon: Undo2 },
  { key: "aboutFeatureCleanup", title: "viewCleanup", Icon: Sparkles },
  { key: "aboutFeatureStack", title: "sectionStack", Icon: Layers },
  { key: "aboutFeatureTree", title: "tabStructure", Icon: FolderTree },
  { key: "aboutFeatureHistory", title: "tabHistory", Icon: History },
  { key: "aboutFeatureState", title: "sectionState", Icon: Activity },
  { key: "aboutFeatureNote", title: "sectionNote", Icon: StickyNote },
  { key: "aboutFeaturePin", title: "filterPinned", Icon: Pin },
  { key: "aboutFeatureBatch", title: "batchActions", Icon: CheckSquare },
  { key: "aboutFeatureTags", title: "sectionTags", Icon: Tags },
  { key: "aboutFeatureRules", title: "tagRules", Icon: Wand2 },
  { key: "aboutFeatureLanguage", title: "languageAndTheme", Icon: Languages },
];

interface Props {
  version: string;
  openAtLogin: boolean;
  openAtLoginBusy: boolean;
  openAtLoginError: string | null;
  onToggleOpenAtLogin: (next: boolean) => void;
  onConfigImported?: () => void;
}

/** REPO is where the source code of the app lives. */
const REPO = "https://github.com/leoz86/repo-otter";

/** SITE is the website of the app. */
const SITE = "https://repootter.dev";

/** NoteGroups shows the notes of a version in every language they are
 *  written in. */
function NoteGroups({
  notes,
}: {
  notes: Record<string, string[]> | undefined;
}) {
  const groups = notesBy(notes);
  if (groups.length === 0) return null;
  return (
    <>
      {groups.map((group) => (
        <div key={group.key} className="mt-1.5">
          <div className="text-[10px] text-faint">{group.label}</div>
          <ul className="space-y-0.5">
            {group.notes.map((note) => (
              <li key={note} className="text-[11px] leading-5 text-muted">
                {note}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </>
  );
}

/** AboutView tells what the app does, and what it is made of. */
export function AboutView({
  version,
  openAtLogin,
  openAtLoginBusy,
  openAtLoginError,
  onToggleOpenAtLogin,
  onConfigImported,
}: Props) {
  const { t } = useI18n();
  const [backupBusy, setBackupBusy] = useState(false);
  const [backupMsg, setBackupMsg] = useState<string | null>(null);
  const [backupErr, setBackupErr] = useState<string | null>(null);
  // The record of the versions is written into the app.
  const [record, setRecord] = useState<VersionRecord | null>(null);
  // What the check for a newer version found.
  const [update, setUpdate] = useState<UpdateInfo | null>(null);
  const [checking, setChecking] = useState(false);
  const [updateError, setUpdateError] = useState("");
  // Whether the app can update itself, and whether a newer version is
  // there to install.
  const [selfUpdate, setSelfUpdate] = useState<SelfUpdateInfo | null>(null);
  // The progress of the download of the update.
  const [installing, setInstalling] = useState(false);
  const [installProgress, setInstallProgress] = useState<number | null>(null);

  useEffect(() => {
    let alive = true;
    RepoService.versions()
      .then((r) => {
        if (alive) setRecord(r);
      })
      .catch(() => undefined);
    return () => {
      alive = false;
    };
  }, []);

  // The download of an update tells how far it has come.
  useEffect(() => {
    const off = events.selfUpdateProgress.on((p) => {
      if (p.total > 0) setInstallProgress(Math.round((p.downloaded / p.total) * 100));
    });
    return off;
  }, []);

  // The notes of the version that runs.
  const current =
    record?.releases.find((release) => release.version === version) ??
    record?.releases[0];

  // checkUpdate asks the website whether there is something newer. It is
  // the only time the app goes to the network.
  const checkUpdate = async () => {
    setChecking(true);
    setUpdateError("");
    try {
      setUpdate(await RepoService.checkUpdate());
      // The app may also be able to update itself, without the website.
      setSelfUpdate(await RepoService.selfUpdate());
    } catch (e) {
      setUpdateError(errorMessage(e));
    } finally {
      setChecking(false);
    }
  };

  // installUpdate downloads the newer version, puts it in place of this
  // one, and starts the app again. The app quits while the new version
  // takes over, so the call ends in an error: that is the expected end,
  // not a failure, and nothing is shown to the user.
  const installUpdate = async () => {
    setInstalling(true);
    setUpdateError("");
    setInstallProgress(0);
    try {
      await RepoService.installUpdate();
    } catch (e) {
      // The app is on its way out; the new version takes over.
      if (!isCallError(e)) {
        setUpdateError(errorMessage(e));
        setInstalling(false);
        setInstallProgress(null);
      }
    }
  };

  const runExportConfig = async () => {
    setBackupBusy(true);
    setBackupMsg(null);
    setBackupErr(null);
    try {
      const res = await RepoService.exportConfig();
      if (!res.canceled) {
        setBackupMsg(t("backupSuccess", { path: res.path, count: res.count }));
      }
    } catch (e) {
      setBackupErr(errorMessage(e));
    } finally {
      setBackupBusy(false);
    }
  };

  const runImportConfig = async () => {
    setBackupBusy(true);
    setBackupMsg(null);
    setBackupErr(null);
    try {
      const res = await RepoService.importConfig();
      if (!res.canceled) {
        setBackupMsg(t("backupImportSuccess", { count: res.count }));
        onConfigImported?.();
      }
    } catch (e) {
      setBackupErr(errorMessage(e));
    } finally {
      setBackupBusy(false);
    }
  };

  const runExportInventory = async (format: "markdown" | "csv" | "clone-script") => {
    setBackupBusy(true);
    setBackupMsg(null);
    setBackupErr(null);
    try {
      const res = await RepoService.exportInventory(format);
      if (!res.canceled) {
        setBackupMsg(t("backupSuccess", { path: res.path, count: res.count }));
      }
    } catch (e) {
      setBackupErr(errorMessage(e));
    } finally {
      setBackupBusy(false);
    }
  };

  return (
    <div className="min-w-0 flex-1 overflow-y-auto">
      <div className="mx-auto max-w-6xl space-y-10 px-8 py-8">
        <header className="space-y-3">
          <div className="flex flex-wrap items-center gap-3">
            <img
              src={logoLockupCobalt}
              alt={`${t("aboutProductName")}${t("aboutProductNameAlt") ? ` ${t("aboutProductNameAlt")}` : ""}`}
              className="h-14 w-auto shrink-0 select-none drop-shadow-sm"
            />
            <h1 className="sr-only">
              {t("aboutProductName")}
              {t("aboutProductNameAlt") ? ` ${t("aboutProductNameAlt")}` : ""}
            </h1>
            <span className="rounded-md border border-line bg-panel px-2 py-0.5 font-mono text-[11px] tabular-nums text-muted">
              {t("aboutVersion", { version: version || "0.1.0" })}
            </span>
          </div>
          <div className="min-w-0">
            <p className="max-w-3xl text-[13px] leading-6 text-ink">{t("aboutTagline")}</p>
            <p className="mt-1 max-w-3xl text-[12px] leading-6 text-muted">
              {t("aboutOffline")}
            </p>
            <div className="mt-2.5 flex flex-wrap items-center gap-x-4 gap-y-1">
              <button
                onClick={() => void RepoService.openExternal(REPO)}
                title={REPO}
                className="flex w-fit items-center gap-1.5 rounded-md text-[12px] text-muted transition hover:text-accent"
              >
                <CodeXml size={13} />
                <span className="text-faint">{t("aboutRepo")}</span>
                <span className="font-mono">github.com/leoz86/repo-otter</span>
                <ExternalLink size={10} className="text-faint" />
              </button>
              <button
                onClick={() => void RepoService.openExternal(SITE)}
                title={SITE}
                className="flex w-fit items-center gap-1.5 rounded-md text-[12px] text-muted transition hover:text-accent"
              >
                <Globe size={13} />
                <span className="text-faint">{t("aboutWebsite")}</span>
                <span className="font-mono">repootter.dev</span>
                <ExternalLink size={10} className="text-faint" />
              </button>
            </div>
          </div>
        </header>

        <section>
          <h2 className="pb-3 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("startupSection")}
          </h2>
          <div className="divide-y divide-line rounded-lg border border-line bg-panel">
            <div className="flex items-center justify-between gap-4 px-4 py-3">
              <div className="min-w-0">
                <div className="text-[12px] font-medium text-ink">
                  {t("openAtLogin")}
                </div>
                <p className="mt-0.5 text-[11px] leading-5 text-muted">
                  {t("openAtLoginHint")}
                </p>
                {openAtLoginError && (
                  <p className="mt-1 text-[11px] leading-5 text-danger">
                    {openAtLoginError}
                  </p>
                )}
              </div>
              <button
                type="button"
                role="switch"
                aria-checked={openAtLogin}
                aria-label={t("openAtLogin")}
                disabled={openAtLoginBusy}
                onClick={() => onToggleOpenAtLogin(!openAtLogin)}
                className={cx(
                  "relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors disabled:opacity-50",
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
            <div className="px-4 py-3">
              <div className="text-[12px] font-medium text-ink">
                {t("trayResidentTitle")}
              </div>
              <p className="mt-0.5 text-[11px] leading-5 text-muted">
                {t("trayResidentHint")}
              </p>
            </div>
          </div>
        </section>

        <section>
          <h2 className="pb-3 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("backupSection")}
          </h2>
          <div className="rounded-lg border border-line bg-panel px-4 py-3">
            <p className="text-[12px] leading-5 text-muted">{t("backupSectionHint")}</p>
            <div className="mt-3 flex flex-wrap gap-2">
              <button
                type="button"
                disabled={backupBusy}
                onClick={() => void runExportConfig()}
                className="flex items-center gap-1.5 rounded-lg border border-line bg-elevated px-3 py-1.5 text-[12px] text-ink transition hover:border-accent disabled:opacity-50"
              >
                <Download size={13} className="text-muted" />
                {t("backupExportConfig")}
              </button>
              <button
                type="button"
                disabled={backupBusy}
                onClick={() => void runImportConfig()}
                className="flex items-center gap-1.5 rounded-lg border border-line bg-elevated px-3 py-1.5 text-[12px] text-ink transition hover:border-accent disabled:opacity-50"
              >
                <Upload size={13} className="text-muted" />
                {t("backupImportConfig")}
              </button>
              <button
                type="button"
                disabled={backupBusy}
                onClick={() => void runExportInventory("markdown")}
                className="flex items-center gap-1.5 rounded-lg border border-line bg-elevated px-3 py-1.5 text-[12px] text-ink transition hover:border-accent disabled:opacity-50"
              >
                <FileText size={13} className="text-muted" />
                {t("backupExportMarkdown")}
              </button>
              <button
                type="button"
                disabled={backupBusy}
                onClick={() => void runExportInventory("csv")}
                className="flex items-center gap-1.5 rounded-lg border border-line bg-elevated px-3 py-1.5 text-[12px] text-ink transition hover:border-accent disabled:opacity-50"
              >
                <FileSpreadsheet size={13} className="text-muted" />
                {t("backupExportCSV")}
              </button>
              <button
                type="button"
                disabled={backupBusy}
                onClick={() => void runExportInventory("clone-script")}
                className="flex items-center gap-1.5 rounded-lg border border-line bg-elevated px-3 py-1.5 text-[12px] text-ink transition hover:border-accent disabled:opacity-50"
              >
                <FileCode2 size={13} className="text-muted" />
                {t("backupExportClone")}
              </button>
            </div>
            {backupMsg && (
              <p className="mt-2.5 truncate font-mono text-[11px] text-positive" title={backupMsg}>
                {backupMsg}
              </p>
            )}
            {backupErr && (
              <p className="mt-2.5 text-[11px] text-danger">{backupErr}</p>
            )}
          </div>
        </section>

        <section>
          <h2 className="pb-3 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("aboutVersions")}
          </h2>
          <div className="rounded-lg border border-line bg-panel px-3 py-2.5">
            {current && (
              <div className="flex items-baseline gap-2">
                <span className="text-[12px] font-medium text-ink">
                  {current.version}
                </span>
                {current.date && (
                  <span className="text-[10px] text-faint">{current.date}</span>
                )}
              </div>
            )}
            <NoteGroups notes={current?.notes} />
            <div className="mt-2 flex flex-wrap items-center gap-2">
              <button
                onClick={() => void checkUpdate()}
                disabled={checking}
                className="rounded-md border border-line px-2 py-1 text-[11px] text-muted transition hover:border-accent hover:text-accent disabled:opacity-50"
              >
                {checking ? t("aboutChecking") : t("aboutCheckUpdate")}
              </button>
              {update && !update.newer && (
                <span className="text-[11px] text-faint">{t("aboutUpToDate")}</span>
              )}
              {update?.newer && (
                <span className="text-[11px] text-accent">
                  {t("aboutNewVersion", { version: update.latest })}
                </span>
              )}
              {update?.newer && (
                <button
                  onClick={() => void RepoService.openExternal(update.url)}
                  className="rounded-md bg-accent-soft px-2 py-1 text-[11px] text-accent transition hover:bg-accent hover:text-white"
                >
                  {t("aboutDownload")}
                </button>
              )}
              {selfUpdate?.available && (
                <button
                  onClick={() => void installUpdate()}
                  disabled={installing}
                  className="rounded-md bg-accent px-2 py-1 text-[11px] text-white transition hover:bg-accent-deep disabled:opacity-50"
                >
                  {installing
                    ? installProgress !== null
                      ? t("aboutInstalling", { percent: installProgress })
                      : t("aboutInstallingWait")
                    : t("aboutInstall")}
                </button>
              )}
            </div>
            {update?.newer && <NoteGroups notes={update.notes} />}
            {selfUpdate?.available && selfUpdate.notes && (
              <div className="mt-1.5">
                <div className="text-[10px] text-faint">{t("aboutUpdateNotes")}</div>
                <p className="whitespace-pre-wrap text-[11px] leading-5 text-muted">
                  {selfUpdate.notes}
                </p>
              </div>
            )}
            {updateError && (
              <p className="mt-1.5 text-[11px] leading-5 text-danger">
                {t("aboutUpdateFailed", { error: updateError })}
              </p>
            )}
          </div>
        </section>

        <section>
          <h2 className="pb-3 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("aboutFeatures")}
          </h2>
          <div className="grid gap-2 sm:grid-cols-2 xl:grid-cols-3">
            {FEATURES.map((feature) => (
              <div
                key={feature.key}
                className="rounded-lg border border-line bg-panel px-3 py-2.5"
              >
                <div className="flex items-center gap-1.5">
                  <feature.Icon size={12} className="shrink-0 text-accent" />
                  <span className="truncate text-[12px] font-medium text-ink">
                    {t(feature.title)}
                  </span>
                </div>
                <p className="mt-1 text-[11px] leading-5 text-muted">{t(feature.key)}</p>
              </div>
            ))}
          </div>
        </section>

        <section>
          <h2 className="pb-3 text-[10px] font-semibold tracking-wider text-faint uppercase">
            {t("aboutLibraries")}
          </h2>
          <div className="grid gap-4 lg:grid-cols-3">
            {GROUPS.map((group) => (
              <div key={group.title}>
                <div className="pb-1.5 text-[11px] font-medium text-ink">
                  {t(group.title)}
                </div>
                <div className="overflow-hidden rounded-lg border border-line bg-panel">
                  {group.items.map((item) => (
                    <div
                      key={item.name}
                      className="border-b border-line/60 px-3 py-2 last:border-b-0"
                    >
                      <div className="flex items-baseline gap-2">
                        <span
                          className="min-w-0 flex-1 truncate text-[12px] font-medium text-ink"
                          title={item.name}
                        >
                          {item.name}
                        </span>
                        <span className="shrink-0 rounded border border-line px-1 py-px text-[10px] text-muted">
                          {item.license}
                        </span>
                      </div>
                      <div className="mt-0.5 flex items-center gap-1 text-[10px] text-faint">
                        <span className="truncate font-mono">{item.repo}</span>
                        <ExternalLink size={9} className="shrink-0" />
                      </div>
                      <div className="mt-1 text-[11px] leading-5 text-muted">
                        {t(item.desc)}
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </section>

        <section className="flex flex-wrap items-center justify-between gap-4 border-t border-line pt-6">
          <div>
            <h2 className="pb-2 text-[10px] font-semibold tracking-wider text-faint uppercase">
              {t("aboutLicense")}
            </h2>
            <p className="text-[12px] leading-6 text-muted">{t("aboutLicenseText")}</p>
            <p className={cx("mt-1 text-[11px] text-faint")}>{t("aboutNotice")}</p>
          </div>
          <img
            src={logoLockupCobalt}
            alt="RepoOtter 獭库"
            className="h-9 w-auto shrink-0 select-none opacity-95"
          />
        </section>
      </div>
    </div>
  );
}
