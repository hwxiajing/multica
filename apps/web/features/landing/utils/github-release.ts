import { useEffect, useState } from "react";
import {
  hasCompleteAssetSet,
  parseReleaseAssets,
  parseReleaseAssetSizes,
  type DownloadAssets,
  type DownloadSizes,
  type GitHubAsset,
} from "./parse-release-assets";

/**
 * Fetches the newest downloadable CLI release of a GitHub repository, in the
 * browser.
 *
 * A release can be mid-upload, so a short window of recent releases is pulled
 * and the newest whose archive set is complete is shown — every button on the
 * page then resolves to a real file.
 *
 * On any failure (network, timeout, rate limit, malformed payload) returns a
 * `null`-shaped result and logs — the page degrades to a "version
 * unavailable" view rather than breaking.
 */

export interface LatestRelease {
  version: string | null;
  publishedAt: string | null;
  htmlUrl: string | null;
  /** The repository's releases page, known even when the release list could not be read. */
  releasesUrl: string | null;
  assets: DownloadAssets;
  sizes: DownloadSizes;
}

// A GitHub that accepts the connection but never answers must not hold the
// page in its loading state. Past this, the page renders with the empty
// release instead.
export const RELEASE_TIMEOUT_MS = 3000;

interface GitHubReleasePayload {
  tag_name?: string;
  published_at?: string;
  html_url?: string;
  prerelease?: boolean;
  draft?: boolean;
  assets?: GitHubAsset[];
}

const EMPTY_RELEASE: LatestRelease = {
  version: null,
  publishedAt: null,
  htmlUrl: null,
  releasesUrl: null,
  assets: {},
  sizes: {},
};

function releasesPageUrl(repo: string) {
  return `https://github.com/${repo}/releases`;
}

export async function fetchLatestRelease(repo: string): Promise<LatestRelease> {
  const controller = new AbortController();
  const timer = setTimeout(
    () => controller.abort(new Error(`GitHub API timed out after ${RELEASE_TIMEOUT_MS}ms`)),
    RELEASE_TIMEOUT_MS,
  );
  try {
    const res = await fetch(`https://api.github.com/repos/${repo}/releases?per_page=5`, {
      headers: {
        Accept: "application/vnd.github+json",
        "X-GitHub-Api-Version": "2022-11-28",
      },
      signal: controller.signal,
    });
    if (!res.ok) {
      throw new Error(`GitHub API responded ${res.status}`);
    }
    const data = (await res.json()) as GitHubReleasePayload[];

    // Defensive filter — the release workflow doesn't publish prereleases or
    // drafts, but the endpoint returns them if that ever changes. A
    // prerelease shadowing a stable version on /download would be a
    // regression.
    const stable = data.filter((r) => !r.prerelease && !r.draft);
    const chosen = pickRelease(stable);
    if (!chosen) {
      return { ...EMPTY_RELEASE, releasesUrl: releasesPageUrl(repo) };
    }

    return {
      version: chosen.release.tag_name ?? null,
      publishedAt: chosen.release.published_at ?? null,
      htmlUrl: chosen.release.html_url ?? null,
      releasesUrl: releasesPageUrl(repo),
      assets: chosen.assets,
      sizes: parseReleaseAssetSizes(chosen.release.assets ?? []),
    };
  } catch (err) {
    console.warn("[download] fetchLatestRelease failed:", err);
    return { ...EMPTY_RELEASE, releasesUrl: releasesPageUrl(repo) };
  } finally {
    clearTimeout(timer);
  }
}

/** The latest release of `repo`, starting as the empty release until it has loaded. */
export function useLatestRelease(repo: string): LatestRelease {
  const [release, setRelease] = useState<LatestRelease>(EMPTY_RELEASE);
  useEffect(() => {
    if (!repo) return;
    let active = true;
    void fetchLatestRelease(repo).then((result) => {
      if (active) setRelease(result);
    });
    return () => {
      active = false;
    };
  }, [repo]);
  return release;
}

interface PickedRelease {
  release: GitHubReleasePayload;
  assets: DownloadAssets;
}

/**
 * Newest release whose CLI archives are all present. Falls back to the
 * newest release overall when no candidate is complete — the page then
 * shows what does exist plus its "all releases" escape hatch, which
 * still beats reporting no version at all.
 */
function pickRelease(
  candidates: GitHubReleasePayload[],
): PickedRelease | undefined {
  const parsed = candidates.map((release) => ({
    release,
    assets: parseReleaseAssets(release.assets ?? []),
  }));

  const complete = parsed.find((c) => hasCompleteAssetSet(c.assets));
  if (complete) {
    if (complete !== parsed[0]) {
      // Worth a line in the logs: a release that never completes its
      // asset set is invisible on /download until someone notices.
      console.warn(
        `[download] skipping ${parsed[0]?.release.tag_name ?? "latest release"}` +
          ` — incomplete CLI archives; showing ${complete.release.tag_name}`,
      );
    }
    return complete;
  }
  return parsed[0];
}
