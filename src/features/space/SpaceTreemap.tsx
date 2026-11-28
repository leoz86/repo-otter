import { useEffect, useMemo, useRef, useState } from "react";
import {
  hierarchy,
  treemap,
  treemapSquarify,
  type HierarchyRectangularNode,
} from "d3-hierarchy";
import type { SpaceAnalysis, SpaceNode, SpaceSlice } from "../../mygo";
import { useI18n } from "../../i18n";
import { formatBytes, percent } from "../../lib/format";
import { categoryLabel } from "../../lib/labels";
import { cx } from "../../components/ui";

export type SpaceMode = "tree" | "category" | "language";

const WIDTH = 400;
const HEIGHT = 264;

/** TOP is how many entries are told one by one. */
const TOP = 15;

// The colors the folders of the tree are painted with.
const PALETTE = [
  "#4f46e5",
  "#0ea5e9",
  "#10b981",
  "#f59e0b",
  "#ef4444",
  "#ec4899",
  "#8b5cf6",
  "#14b8a6",
  "#f97316",
  "#64748b",
  "#a855f7",
  "#06b6d4",
];

/** TmDatum is one box of the treemap. */
interface TmDatum {
  name: string;
  size: number;
  path: string;
  kind: string;
  category: string;
  language: string;
  color?: string;
  children?: TmDatum[];
}

/** Box is a box of the treemap, with where it goes on the picture. */
interface Box {
  key: string;
  name: string;
  path: string;
  size: number;
  x: number;
  y: number;
  width: number;
  height: number;
  color: string;
  depth: number;
  isDir: boolean;
  language: string;
}

/** Legend is one line of the legend under the treemap. */
interface Legend {
  name: string;
  size: number;
  color: string;
}

/** childrenOf are the children of a node that are there. */
function childrenOf(node: SpaceNode): SpaceNode[] {
  return (node.children ?? []).filter((child): child is SpaceNode => child !== null);
}

/** toDatum turns a node of the analysis into the data of the treemap. */
function toDatum(node: SpaceNode): TmDatum {
  return {
    name: node.name,
    size: node.size,
    path: node.path,
    kind: node.kind,
    category: node.category,
    language: node.language,
    children: childrenOf(node).map(toDatum),
  };
}

/** flatDatum turns one part of the analysis into the data of the treemap. */
function flatDatum(slice: SpaceSlice): TmDatum {
  return {
    name: slice.name,
    size: slice.size,
    path: slice.name,
    kind: "slice",
    category: slice.kind,
    language: slice.kind === "language" ? slice.name : "",
    color: slice.color,
  };
}

interface Props {
  analysis: SpaceAnalysis;
  mode: SpaceMode;
  onMode: (mode: SpaceMode) => void;
  /** onOpen is called when a box without children is clicked. */
  onOpen?: (path: string, name: string) => void;
  /** showLegend tells the legend under the treemap to be shown. */
  showLegend?: boolean;
  /** height is how tall the drawing is. */
  height?: number;
}

export function SpaceTreemap({
  analysis,
  mode,
  onMode,
  onOpen,
  showLegend = true,
  height = HEIGHT,
}: Props) {
  const { t } = useI18n();
  // The node the treemap shows, and the ones above it.
  const [focus, setFocus] = useState<SpaceNode | null>(null);
  const [trail, setTrail] = useState<SpaceNode[]>([]);
  const [hover, setHover] = useState<{ box: Box; x: number; y: number } | null>(null);
  // The drawing is laid out in the room the box really has.
  const holder = useRef<HTMLDivElement | null>(null);
  const [size, setSize] = useState({ width: WIDTH, height: HEIGHT });

  useEffect(() => {
    const element = holder.current;
    if (!element) return;
    const observer = new ResizeObserver((entries) => {
      const rect = entries[0]?.contentRect;
      if (!rect || rect.width <= 0 || rect.height <= 0) return;
      setSize({ width: Math.round(rect.width), height: Math.round(rect.height) });
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, []);

  const root = focus ?? analysis.tree;

  const { boxes, legend } = useMemo(() => {
    if (!root) return { boxes: [] as Box[], legend: [] as Legend[] };

    const flat = mode !== "tree";
    const parts = flat
      ? mode === "category"
        ? analysis.byCategory
        : analysis.byLanguage
      : [];

    const data: TmDatum = flat
      ? {
          name: root.name,
          size: analysis.total,
          path: root.path,
          kind: "dir",
          category: "",
          language: "",
          children: parts.map((part) => ({
            ...flatDatum(part),
            // The parts are told by a key, so the label is made here.
            name: categoryLabel(part.kind, part.name, t),
          })),
        }
      : toDatum(root);

    const h = hierarchy<TmDatum>(data, (d) => d.children)
      // d3 adds the value of a node to the values of its children, so a
      // node with children must not carry a size of its own.
      .sum((d) => (d.children && d.children.length > 0 ? 0 : d.size))
      .sort((a, b) => (b.value ?? 0) - (a.value ?? 0));
    const laid = treemap<TmDatum>()
      .tile(treemapSquarify)
      .size([size.width, size.height])
      .paddingInner(1.5)
      .round(true)(h) as HierarchyRectangularNode<TmDatum>;

    const painted: Box[] = [];
    let next = 0;
    const walk = (node: HierarchyRectangularNode<TmDatum>, inherited?: string) => {
      if (node.depth === 0) {
        node.children?.forEach((child) => walk(child as HierarchyRectangularNode<TmDatum>));
        return;
      }
      const color =
        node.data.color ?? inherited ?? PALETTE[next++ % PALETTE.length] ?? "#4f46e5";
      painted.push({
        key: `${node.data.path}/${node.data.name}`,
        name: node.data.name,
        path: node.data.path,
        size: node.value ?? 0,
        x: node.x0,
        y: node.y0,
        width: node.x1 - node.x0,
        height: node.y1 - node.y0,
        color,
        depth: node.depth,
        isDir: node.data.kind === "dir",
        language: node.data.language,
      });
      node.children?.forEach((child) =>
        walk(child as HierarchyRectangularNode<TmDatum>, color),
      );
    };
    walk(laid);

    const legend: Legend[] = flat
      ? parts.map((part) => ({
          name: categoryLabel(part.kind, part.name, t),
          size: part.size,
          color: part.color,
        }))
      : childrenOf(root).map((child) => ({
          name: child.name,
          size: child.size,
          color:
            painted.find((box) => box.depth === 1 && box.name === child.name)?.color ??
            "#4f46e5",
        }));

    return { boxes: painted, legend };
  }, [root, mode, analysis, t, size.width, size.height]);

  const zoomTo = (node: SpaceNode) => {
    if (childrenOf(node).length === 0) return;
    if (root) setTrail((current) => [...current, root]);
    setFocus(node);
  };

  const zoomOut = () => {
    setTrail((current) => {
      const next = current.slice(0, -1);
      setFocus(next.length ? next[next.length - 1] ?? null : null);
      return next;
    });
  };

  const modes: { key: SpaceMode; label: string }[] = [
    { key: "tree", label: t("modeByFolder") },
    { key: "category", label: t("modeByCategory") },
    { key: "language", label: t("modeByLanguage") },
  ];
  const hasSlices = analysis.byCategory.length > 0 || analysis.byLanguage.length > 0;

  return (
    <div className="space-y-3">
      {hasSlices && (
        <div className="flex items-center gap-1">
          {modes.map((m) => (
            <button
              key={m.key}
              onClick={() => onMode(m.key)}
              className={cx(
                "rounded-md px-2 py-0.5 text-[11px] transition",
                mode === m.key
                  ? "bg-accent-soft font-medium text-accent"
                  : "text-muted hover:bg-elevated hover:text-ink",
              )}
            >
              {m.label}
            </button>
          ))}
          {mode === "tree" && trail.length > 0 && (
            <button
              onClick={zoomOut}
              className="ml-auto rounded-md border border-line px-2 py-0.5 text-[11px] text-muted transition hover:text-ink"
            >
              {t("upLevel")}
            </button>
          )}
        </div>
      )}

      {boxes.length === 0 ? (
        <div
          className="grid place-items-center rounded-lg border border-line text-[12px] text-faint"
          style={{ height }}
        >
          {t("nothingToShow")}
        </div>
      ) : (
        <div
          ref={holder}
          className="relative"
          style={{ height }}
          onMouseMove={(e) => {
            if (!hover) return;
            const rect = e.currentTarget.getBoundingClientRect();
            setHover({ ...hover, x: e.clientX - rect.left, y: e.clientY - rect.top });
          }}
          onMouseLeave={() => setHover(null)}
        >
          <svg
            viewBox={`0 0 ${size.width} ${size.height}`}
            className="h-full w-full rounded-lg"
            role="img"
            aria-label={t("spaceChart")}
          >
            {boxes.map((box) => {
              const opacity = Math.max(0.42, 1 - (box.depth - 1) * 0.22);
              const showLabel = box.width > 58 && box.height > 24;
              const showSize = box.width > 58 && box.height > 40;
              return (
                <g key={box.key}>
                  <rect
                    x={box.x}
                    y={box.y}
                    width={Math.max(0, box.width)}
                    height={Math.max(0, box.height)}
                    rx={2}
                    fill={box.color}
                    fillOpacity={opacity}
                    stroke="var(--color-panel)"
                    strokeWidth={0.5}
                    className="cursor-pointer"
                    onMouseEnter={() => setHover({ box, x: 0, y: 0 })}
                    onClick={() => {
                      const node = findNode(root, box.path, box.name);
                      if (!node) return;
                      if (childrenOf(node).length > 0) {
                        zoomTo(node);
                        return;
                      }
                      onOpen?.(node.path, node.name);
                    }}
                  />
                  {showLabel && (
                    <text
                      x={box.x + 6}
                      y={box.y + 15}
                      className="pointer-events-none fill-white text-[10px]"
                      style={{ fontWeight: 600 }}
                    >
                      {truncate(box.name, Math.floor((box.width - 10) / 6))}
                    </text>
                  )}
                  {showSize && (
                    <text
                      x={box.x + 6}
                      y={box.y + 28}
                      className="pointer-events-none fill-white text-[9px]"
                      fillOpacity={0.85}
                    >
                      {formatBytes(box.size)}
                    </text>
                  )}
                </g>
              );
            })}
          </svg>

          {hover && (
            <div
              className="pointer-events-none absolute z-10 max-w-64 rounded-lg border border-line bg-panel px-2 py-1.5 text-[11px] shadow-lg"
              style={{
                left: Math.min(hover.x + 12, Math.max(0, size.width - 180)),
                top: Math.max(hover.y - 46, 0),
              }}
            >
              <div className="font-medium text-ink">{hover.box.name}</div>
              <div className="mt-0.5 text-muted">
                {formatBytes(hover.box.size)}
                {hover.box.isDir
                  ? ` · ${t("plainFolder")}`
                  : hover.box.language
                    ? ` · ${hover.box.language}`
                    : ""}
              </div>
              <div className="mt-0.5 truncate font-mono text-[10px] text-faint">
                {hover.box.path}
              </div>
            </div>
          )}
        </div>
      )}

      {showLegend && (
      <div>
        <div className="pb-1.5 text-[10px] font-semibold tracking-wider text-faint uppercase">
          {t("legend")}
        </div>
        <div className="space-y-1">
          {legend.slice(0, TOP).map((item) => (
            <div key={item.name} className="flex items-center gap-2 text-[11px]">
              <span
                className="h-2 w-2 shrink-0 rounded-[2px]"
                style={{ background: item.color }}
              />
              <span className="min-w-0 flex-1 truncate text-ink">{item.name}</span>
              <span className="w-20 shrink-0 text-right tabular-nums text-muted">
                {formatBytes(item.size)}
              </span>
              <span className="w-12 shrink-0 text-right tabular-nums text-faint">
                {percent(item.size, analysis.total).toFixed(1)}%
              </span>
            </div>
          ))}
        </div>
        {legend.length > TOP && (
          <div className="pt-1 text-[11px] text-faint">
            {t("restItems", {
              n: legend.length - TOP,
              size: formatBytes(
                legend.slice(TOP).reduce((sum, item) => sum + item.size, 0),
              ),
            })}
          </div>
        )}
      </div>
      )}
    </div>
  );
}

/** findNode looks a node up in the tree by its path and name. */
function findNode(
  root: SpaceNode | null,
  path: string,
  name: string,
): SpaceNode | null {
  if (!root) return null;
  for (const child of childrenOf(root)) {
    if (child.path === path && child.name === name) return child;
    const found = findNode(child, path, name);
    if (found) return found;
  }
  return null;
}

/** truncate shortens a name to the room a box has. */
function truncate(name: string, length: number): string {
  if (length <= 1) return "";
  return name.length > length ? `${name.slice(0, Math.max(1, length - 1))}…` : name;
}
