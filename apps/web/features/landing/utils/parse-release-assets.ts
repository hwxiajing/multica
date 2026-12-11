/**
 * Parses the GitHub Releases API asset array into a structured download asset
 * map. Skips auxiliary files (checksums) — only the CLI archives are relevant
 * on the /download page.
 *
 * CLI archive naming (see .goreleaser.yml):
 *   multica-cli-{version}-{darwin|windows|linux}-{amd64|arm64}.{tar.gz|zip}
 */

export interface GitHubAsset {
  name: string;
  browser_download_url: string;
  size?: number;
}

export interface DownloadAssets {
  macArm64?: string;
  macX64?: string;
  winX64?: string;
  winArm64?: string;
  linuxAmd64?: string;
  linuxArm64?: string;
}

const CLI_ARCHIVE_RE = /^multica-cli-.+-(darwin|windows|linux)-(amd64|arm64)\.(?:tar\.gz|zip)$/;

export type DownloadKey = keyof DownloadAssets;

const ASSET_KEYS: Record<string, Partial<Record<string, DownloadKey>>> = {
  darwin: { amd64: "macX64", arm64: "macArm64" },
  windows: { amd64: "winX64", arm64: "winArm64" },
  linux: { amd64: "linuxAmd64", arm64: "linuxArm64" },
};

/** Which CLI archive a release file is, if any. */
function assetKey(name: string): DownloadKey | undefined {
  const match = CLI_ARCHIVE_RE.exec(name);
  if (!match) return undefined;
  return ASSET_KEYS[match[1]!]?.[match[2]!];
}

export function parseReleaseAssets(raw: GitHubAsset[]): DownloadAssets {
  const out: DownloadAssets = {};
  for (const asset of raw) {
    const key = assetKey(asset.name);
    if (key) out[key] = asset.browser_download_url;
  }
  return out;
}

/** Byte size per CLI archive, for the download page's file details. */
export type DownloadSizes = Partial<Record<DownloadKey, number>>;

export function parseReleaseAssetSizes(raw: GitHubAsset[]): DownloadSizes {
  const out: DownloadSizes = {};
  for (const asset of raw) {
    const key = assetKey(asset.name);
    if (key && typeof asset.size === "number") out[key] = asset.size;
  }
  return out;
}

/** Whether any CLI archive was parsed. Used for UI degradation. */
export function hasAnyAsset(assets: DownloadAssets): boolean {
  return Object.values(assets).some((v) => typeof v === "string");
}

/**
 * The six CLI archives a finished release carries: macOS, Windows and Linux,
 * each for x64 and arm64.
 */
const REQUIRED_ASSET_KEYS: (keyof DownloadAssets)[] = [
  "macArm64",
  "macX64",
  "winX64",
  "winArm64",
  "linuxAmd64",
  "linuxArm64",
];

/**
 * Whether every platform and architecture the /download page offers resolved
 * to a URL. A release that fails this is mid-flight, so its buttons would be
 * dead. See `pickRelease` in `github-release.ts`.
 */
export function hasCompleteAssetSet(assets: DownloadAssets): boolean {
  return REQUIRED_ASSET_KEYS.every((key) => typeof assets[key] === "string");
}
