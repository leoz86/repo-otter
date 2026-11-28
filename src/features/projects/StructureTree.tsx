import { useState } from "react";
import { ChevronDown, ChevronRight, File, Folder, FolderOpen } from "lucide-react";
import type { SpaceNode } from "../../mygo";
import { useI18n } from "../../i18n";
import { formatBytes } from "../../lib/format";
import { categoryLabel } from "../../lib/labels";
import { fileIcon, folderIcon } from "../../assets/materialIcons";
import { cx } from "../../components/ui";

interface Props {
  node: SpaceNode;
  /** openDepth is how many levels are open to begin with. */
  openDepth?: number;
}

/** The color of a folder, by the class it falls into. */
const CLASS_COLORS: Record<string, string> = {
  deps: "text-amber-500",
  build: "text-slate-400",
  vcs: "text-violet-500",
  ide: "text-cyan-500",
  cache: "text-zinc-400",
};

/** StructureTree shows the folders and the files of a project, with the
 *  space each one takes. It shows the names only, never what is in them. */
export function StructureTree({ node, openDepth = 1 }: Props) {
  return (
    <div className="text-[12px]">
      <Row node={node} depth={0} openDepth={openDepth} />
    </div>
  );
}

function Row({
  node,
  depth,
  openDepth,
}: {
  node: SpaceNode;
  depth: number;
  openDepth: number;
}) {
  const { t } = useI18n();
  const children = (node.children ?? []).filter(
    (child): child is SpaceNode => child !== null,
  );
  const isFolder = node.kind === "dir";
  const [open, setOpen] = useState(depth < openDepth);
  // A directory that is one of the known ones has a class and a tool, and
  // is told apart by color and by a note.
  const known = Boolean(node.tool) && node.category !== "source";
  const color = known ? (CLASS_COLORS[node.category] ?? "text-amber-500") : "text-amber-500";
  // The icons of the Material Icon Theme of VS Code, when it has one for
  // this name.
  const theme = isFolder ? folderIcon(node.name) : "";
  const fileTheme = isFolder ? "" : fileIcon(node.name);

  return (
    <div>
      <div
        className="flex items-center gap-1.5 rounded px-1 py-[3px] hover:bg-elevated"
        style={{ paddingLeft: depth * 12 }}
      >
        {isFolder && children.length > 0 ? (
          <button
            onClick={() => setOpen((value) => !value)}
            className="grid h-4 w-4 shrink-0 place-items-center text-faint"
          >
            {open ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
          </button>
        ) : (
          <span className="h-4 w-4 shrink-0" />
        )}

        {isFolder ? (
          theme ? (
            <img src={theme} alt="" className="h-3.5 w-3.5 shrink-0" />
          ) : open ? (
            <FolderOpen size={13} className={cx("shrink-0", color)} />
          ) : (
            <Folder size={13} className={cx("shrink-0", color)} />
          )
        ) : fileTheme ? (
          <img src={fileTheme} alt="" className="h-3.5 w-3.5 shrink-0" />
        ) : (
          <File size={13} className="shrink-0 text-faint" />
        )}

        <span
          className={
            isFolder
              ? "min-w-0 truncate font-medium text-ink"
              : "min-w-0 truncate text-muted"
          }
          title={node.path}
        >
          {node.name}
        </span>

        {known && (
          <span className="shrink-0 truncate text-[10px] text-faint">
            {node.tool} · {categoryLabel(node.category, node.category, t)}
          </span>
        )}

        {children.length > 0 && (
          <span className="shrink-0 text-[10px] text-faint">{children.length}</span>
        )}
        <span className="w-16 shrink-0 text-right text-[11px] tabular-nums text-faint">
          {formatBytes(node.size)}
        </span>
      </div>

      {open &&
        children.map((child) => (
          <Row
            key={`${child.path}/${child.name}`}
            node={child}
            depth={depth + 1}
            openDepth={openDepth}
          />
        ))}
    </div>
  );
}
