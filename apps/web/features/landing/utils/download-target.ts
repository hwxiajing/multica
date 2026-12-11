import type { DetectResult } from "./os-detect";
import type { DownloadAssets, DownloadKey } from "./parse-release-assets";

/**
 * The desktop operating systems the CLI archives are built for. `DownloadKey`
 * names one archive each, and `PlatformKey` names the row of the platform
 * list it appears in.
 */

export type DesktopOS = "mac" | "windows" | "linux";

/** Rows of the platform list, one per OS and architecture. */
export type PlatformKey = "macArm64" | "macX64" | "winX64" | "winArm64" | "linuxX64" | "linuxArm64";

export function osOf(key: DownloadKey): DesktopOS {
  return key.startsWith("mac") ? "mac" : key.startsWith("win") ? "windows" : "linux";
}

export function platformOf(key: DownloadKey): PlatformKey {
  if (key === "linuxAmd64") return "linuxX64";
  if (key === "linuxArm64") return "linuxArm64";
  return key;
}

/** The archive a detected platform gets by default, or null for phones and unknown systems. */
export function primaryKey(detected: DetectResult): DownloadKey | null {
  const arm = detected.arch === "arm64";
  switch (detected.os) {
    case "mac":
      return detected.arch === "x64" ? "macX64" : "macArm64";
    case "windows":
      return arm ? "winArm64" : "winX64";
    case "linux":
      return arm ? "linuxArm64" : "linuxAmd64";
    default:
      return null;
  }
}

/** A Mac's other-architecture build, offered when detection had to guess. */
export function alternateKey(key: DownloadKey): "macArm64" | "macX64" | null {
  if (key === "macArm64") return "macX64";
  if (key === "macX64") return "macArm64";
  return null;
}

/** The primary download for a platform, when the release has it. */
export function resolvePrimary(detected: DetectResult, assets: DownloadAssets) {
  const key = primaryKey(detected);
  const href = key ? assets[key] : undefined;
  return key && href ? { key, href } : null;
}

export function fileName(href: string): string {
  return decodeURIComponent(href.split("/").pop() ?? href);
}

/** Decimal megabytes, the way download sizes usually read ("248 MB"). */
export function formatSize(bytes: number): string {
  return `${Math.round(bytes / 1_000_000)} MB`;
}
