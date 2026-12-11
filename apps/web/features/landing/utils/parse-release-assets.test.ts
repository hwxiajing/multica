// @vitest-environment node
import { describe, expect, it } from "vitest";
import { hasCompleteAssetSet, parseReleaseAssetSizes, parseReleaseAssets } from "./parse-release-assets";

function asset(name: string) {
  return {
    name,
    browser_download_url: `https://github.test/releases/${name}`,
  };
}

describe("parseReleaseAssets", () => {
  it("keeps one CLI archive per platform and architecture", () => {
    const assets = parseReleaseAssets([
      asset("multica-cli-0.4.2-darwin-arm64.tar.gz"),
      asset("multica-cli-0.4.2-darwin-amd64.tar.gz"),
      asset("multica-cli-0.4.2-windows-amd64.zip"),
      asset("checksums.txt"),
    ]);

    expect(assets).toEqual({
      macArm64: "https://github.test/releases/multica-cli-0.4.2-darwin-arm64.tar.gz",
      macX64: "https://github.test/releases/multica-cli-0.4.2-darwin-amd64.tar.gz",
      winX64: "https://github.test/releases/multica-cli-0.4.2-windows-amd64.zip",
    });
  });

  it("accepts a version that carries a pre-release suffix", () => {
    const assets = parseReleaseAssets([asset("multica-cli-0.11.1-fork.20261211-linux-arm64.tar.gz")]);

    expect(assets).toEqual({
      linuxArm64: "https://github.test/releases/multica-cli-0.11.1-fork.20261211-linux-arm64.tar.gz",
    });
  });

  it("ignores other files in the release", () => {
    const assets = parseReleaseAssets([
      asset("multica-cli-0.4.2-darwin-x86_64.tar.gz"),
      asset("multica-desktop-0.4.2-mac-arm64.dmg"),
      asset("multica_linux_arm64.tar.gz"),
    ]);

    expect(assets).toEqual({});
  });
});

/** Every archive name a finished release publishes. */
const ALL_ARCHIVE_NAMES = [
  "multica-cli-0.4.27-darwin-arm64.tar.gz",
  "multica-cli-0.4.27-darwin-amd64.tar.gz",
  "multica-cli-0.4.27-windows-amd64.zip",
  "multica-cli-0.4.27-windows-arm64.zip",
  "multica-cli-0.4.27-linux-amd64.tar.gz",
  "multica-cli-0.4.27-linux-arm64.tar.gz",
];

describe("hasCompleteAssetSet", () => {
  it("accepts a release carrying all six CLI archives", () => {
    const assets = parseReleaseAssets(ALL_ARCHIVE_NAMES.map(asset));
    expect(hasCompleteAssetSet(assets)).toBe(true);
  });

  it("rejects a release missing any single archive", () => {
    for (const dropped of ALL_ARCHIVE_NAMES) {
      const assets = parseReleaseAssets(
        ALL_ARCHIVE_NAMES.filter((n) => n !== dropped).map(asset),
      );
      expect(hasCompleteAssetSet(assets), `missing ${dropped}`).toBe(false);
    }
  });

  it("rejects an empty asset set", () => {
    expect(hasCompleteAssetSet({})).toBe(false);
  });
});

describe("parseReleaseAssetSizes", () => {
  it("keys sizes like the asset map and skips other files", () => {
    const sizes = parseReleaseAssetSizes([
      { ...asset("multica-cli-0.8.1-darwin-arm64.tar.gz"), size: 24_800_000 },
      { ...asset("multica-cli-0.8.1-linux-amd64.tar.gz"), size: 24_900_000 },
      { ...asset("checksums.txt"), size: 600 },
      asset("multica-cli-0.8.1-windows-amd64.zip"),
    ]);

    expect(sizes).toEqual({ macArm64: 24_800_000, linuxAmd64: 24_900_000 });
  });
});
