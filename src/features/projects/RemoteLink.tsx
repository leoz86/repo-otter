import { ExternalLink, Globe } from "lucide-react";
import type { Project } from "../../mygo";
import { useI18n } from "../../i18n";
import { cx } from "../../components/ui";

/** hostKind is the name of the service that holds the repository. */
export function hostKind(host: string): string {
  switch (host.toLowerCase()) {
    case "github.com":
      return "GitHub";
    case "gitee.com":
      return "Gitee";
    case "gitlab.com":
      return "GitLab";
    case "bitbucket.org":
      return "Bitbucket";
    case "codeberg.org":
      return "Codeberg";
    case "git.sr.ht":
      return "SourceHut";
    default:
      return host;
  }
}

/** RemoteLink shows the address of the repository, and opens it in the
 *  browser of the desktop when it is on a server the browser can open. */
export function RemoteLink({
  project,
  onOpen,
}: {
  project: Project;
  onOpen: (url: string) => void;
}) {
  const { t } = useI18n();
  if (!project.remote) return null;
  const kind = hostKind(project.host);
  const label = project.remoteWeb
    ? project.remoteWeb.replace(/^https?:\/\//, "")
    : project.remote;
  const openable = Boolean(project.remoteWeb);

  return (
    <button
      onClick={() => openable && onOpen(project.remoteWeb)}
      disabled={!openable}
      title={openable ? `${t("openInBrowser")} ${label}` : project.remote}
      className={cx(
        "flex w-full items-center gap-1.5 rounded-md px-1 py-0.5 text-left transition",
        openable ? "hover:bg-elevated" : "cursor-default",
      )}
    >
      <span className="flex shrink-0 items-center gap-1 rounded border border-line px-1 py-px text-[10px] text-muted">
        <Globe size={9} />
        {kind}
      </span>
      <span className="min-w-0 flex-1 truncate font-mono text-[11px] text-ink">{label}</span>
      {openable && <ExternalLink size={11} className="shrink-0 text-faint" />}
    </button>
  );
}
