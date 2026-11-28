import type { MessageKey, Translate } from "./i18n";

/** The keys of the parts the space of a project is divided into. */
const CATEGORY_KEYS: Record<string, MessageKey> = {
  source: "categorySource",
  deps: "categoryDep",
  build: "categoryBuild",
  vcs: "categoryVcs",
  ide: "categoryIde",
  cache: "categoryCache",
  other: "categoryOther",
};

/** The keys of the caches of the machine. */
const CACHE_KEYS: Record<string, MessageKey> = {
  npm: "cacheNpm",
  yarn: "cacheYarn",
  pnpm: "cachePnpm",
  bun: "cacheBun",
  pip: "cachePip",
  uv: "cacheUv",
  go: "cacheGo",
  gradle: "cacheGradle",
  maven: "cacheMaven",
  cargo: "cacheCargo",
  nuget: "cacheNuget",
  composer: "cacheComposer",
  cocoapods: "cacheCocoapods",
  xcode: "cacheXcode",
  homebrew: "cacheHomebrew",
};

/** cacheLabel is the name of one of the caches of the machine. */
export function cacheLabel(key: string, t: Translate): string {
  const message = CACHE_KEYS[key];
  return message ? t(message) : key;
}

/** groupLabel is the name of a group of special directories. */
export function groupLabel(kind: string, name: string, t: Translate): string {
  const key = CATEGORY_KEYS[kind];
  return key ? t(key) : name;
}

/** categoryLabel is the name of a part the space of a project is divided
 *  into. */
export function categoryLabel(kind: string, name: string, t: Translate): string {
  const key = CATEGORY_KEYS[kind];
  return key ? t(key) : name;
}
