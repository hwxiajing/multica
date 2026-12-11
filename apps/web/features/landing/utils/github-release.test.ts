// @vitest-environment node
import { afterEach, describe, expect, it, vi } from "vitest";
import { fetchLatestRelease, RELEASE_TIMEOUT_MS } from "./github-release";

const REPO = "owner/repo";

/** The six CLI archives a finished release carries. */
function completeAssets(version: string) {
  return [
    `multica-cli-${version}-darwin-arm64.tar.gz`,
    `multica-cli-${version}-darwin-amd64.tar.gz`,
    `multica-cli-${version}-windows-amd64.zip`,
    `multica-cli-${version}-windows-arm64.zip`,
    `multica-cli-${version}-linux-amd64.tar.gz`,
    `multica-cli-${version}-linux-arm64.tar.gz`,
  ].map((name) => ({
    name,
    browser_download_url: `https://github.test/download/v${version}/${name}`,
  }));
}

/** What a release looks like before the Windows and Linux archives are uploaded. */
function macOnlyAssets(version: string) {
  return completeAssets(version).filter((a) => a.name.includes("-darwin-"));
}

function releasePayload(overrides: {
  tag: string;
  assets?: { name: string; browser_download_url: string }[];
  prerelease?: boolean;
  draft?: boolean;
}) {
  return {
    tag_name: overrides.tag,
    published_at: "2026-08-17T10:00:00Z",
    html_url: `https://github.com/${REPO}/releases/tag/${overrides.tag}`,
    prerelease: overrides.prerelease ?? false,
    draft: overrides.draft ?? false,
    assets: overrides.assets ?? [],
  };
}

function mockFetchWithReleases(releases: unknown[]) {
  const fetchMock = vi.fn().mockResolvedValue(
    new Response(JSON.stringify(releases), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    }),
  );
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe("fetchLatestRelease", () => {
  it("reads the releases of the repository it is given", async () => {
    const fetchMock = mockFetchWithReleases([
      releasePayload({ tag: "v0.2.14", assets: completeAssets("0.2.14") }),
    ]);

    const result = await fetchLatestRelease(REPO);

    expect(fetchMock).toHaveBeenCalledWith(
      `https://api.github.com/repos/${REPO}/releases?per_page=5`,
      expect.objectContaining({ signal: expect.any(AbortSignal) }),
    );
    expect(result.version).toBe("v0.2.14");
    expect(result.releasesUrl).toBe(`https://github.com/${REPO}/releases`);
    expect(result.htmlUrl).toBe(`https://github.com/${REPO}/releases/tag/v0.2.14`);
    expect(result.assets.winX64).toContain("0.2.14");
  });

  it("steps back to the newest complete release when the latest is missing platforms", async () => {
    vi.spyOn(console, "warn").mockImplementation(() => {});
    mockFetchWithReleases([
      releasePayload({ tag: "v0.4.28", assets: macOnlyAssets("0.4.28") }),
      releasePayload({ tag: "v0.4.27", assets: completeAssets("0.4.27") }),
    ]);

    const result = await fetchLatestRelease(REPO);
    expect(result.version).toBe("v0.4.27");
    expect(result.htmlUrl).toContain("v0.4.27");
    expect(result.assets.winX64).toContain("0.4.27");
    expect(result.assets.linuxArm64).toContain("0.4.27");
  });

  it("keeps stepping back regardless of how old the incomplete release is", async () => {
    vi.spyOn(console, "warn").mockImplementation(() => {});
    mockFetchWithReleases([
      {
        ...releasePayload({
          tag: "v0.4.28",
          assets: macOnlyAssets("0.4.28"),
        }),
        published_at: "2020-01-01T00:00:00Z",
      },
      releasePayload({ tag: "v0.4.27", assets: completeAssets("0.4.27") }),
    ]);

    const result = await fetchLatestRelease(REPO);
    expect(result.version).toBe("v0.4.27");
  });

  it("searches past several incomplete releases", async () => {
    vi.spyOn(console, "warn").mockImplementation(() => {});
    mockFetchWithReleases([
      releasePayload({ tag: "v0.5.2", assets: macOnlyAssets("0.5.2") }),
      releasePayload({ tag: "v0.5.1", assets: [] }),
      releasePayload({ tag: "v0.5.0", assets: macOnlyAssets("0.5.0") }),
      releasePayload({ tag: "v0.4.9", assets: completeAssets("0.4.9") }),
    ]);

    const result = await fetchLatestRelease(REPO);
    expect(result.version).toBe("v0.4.9");
  });

  it("falls back to the latest release when no candidate is complete", async () => {
    mockFetchWithReleases([
      releasePayload({ tag: "v0.4.28", assets: macOnlyAssets("0.4.28") }),
      releasePayload({ tag: "v0.4.27", assets: macOnlyAssets("0.4.27") }),
    ]);

    const result = await fetchLatestRelease(REPO);
    expect(result.version).toBe("v0.4.28");
    expect(result.assets.macArm64).toContain("0.4.28");
    expect(result.assets.winX64).toBeUndefined();
  });

  it("skips prereleases and drafts in the candidate list", async () => {
    mockFetchWithReleases([
      releasePayload({ tag: "v0.2.15-rc.1", prerelease: true }),
      releasePayload({ tag: "v0.2.14-draft", draft: true }),
      releasePayload({ tag: "v0.2.14", assets: completeAssets("0.2.14") }),
    ]);

    const result = await fetchLatestRelease(REPO);
    expect(result.version).toBe("v0.2.14");
  });

  it("returns an empty release shape when the API errors", async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response("rate limited", { status: 403 }),
    );
    vi.stubGlobal("fetch", fetchMock);
    const warnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});

    const result = await fetchLatestRelease(REPO);
    expect(result).toEqual({
      version: null,
      publishedAt: null,
      htmlUrl: null,
      releasesUrl: `https://github.com/${REPO}/releases`,
      assets: {},
      sizes: {},
    });
    expect(warnSpy).toHaveBeenCalled();
  });

  it("gives up on a stalled request and returns the empty release", async () => {
    vi.useFakeTimers();
    try {
      const fetchMock = vi.fn(
        (_url: string, init: RequestInit) =>
          new Promise<Response>((_resolve, reject) => {
            init.signal?.addEventListener("abort", () => reject(init.signal?.reason));
          }),
      );
      vi.stubGlobal("fetch", fetchMock);
      const warnSpy = vi.spyOn(console, "warn").mockImplementation(() => {});

      const pending = fetchLatestRelease(REPO);
      await vi.advanceTimersByTimeAsync(RELEASE_TIMEOUT_MS);

      await expect(pending).resolves.toMatchObject({ version: null, assets: {} });
      expect(warnSpy).toHaveBeenCalled();
    } finally {
      vi.useRealTimers();
    }
  });

  it("gives up when the response body stalls after the headers arrive", async () => {
    vi.useFakeTimers();
    try {
      const fetchMock = vi.fn(async (_url: string, init: RequestInit) => {
        const body = new ReadableStream({
          start(controller) {
            init.signal?.addEventListener("abort", () => controller.error(init.signal?.reason));
          },
        });
        return new Response(body, { status: 200 });
      });
      vi.stubGlobal("fetch", fetchMock);
      vi.spyOn(console, "warn").mockImplementation(() => {});

      const pending = fetchLatestRelease(REPO);
      await vi.advanceTimersByTimeAsync(RELEASE_TIMEOUT_MS);

      await expect(pending).resolves.toMatchObject({ version: null, assets: {} });
    } finally {
      vi.useRealTimers();
    }
  });

  it("returns an empty release shape when all candidates are filtered out", async () => {
    mockFetchWithReleases([
      releasePayload({ tag: "v0.2.15-rc.1", prerelease: true }),
      releasePayload({ tag: "v0.2.14-draft", draft: true }),
    ]);

    const result = await fetchLatestRelease(REPO);
    expect(result.version).toBeNull();
    expect(result.assets).toEqual({});
  });
});
