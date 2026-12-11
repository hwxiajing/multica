"use client";

import { cn } from "@multica/ui/lib/utils";
import { useLocale } from "../../i18n";
import { SiteTextLink, focusRing } from "../../site/primitives";
import { osOf, platformOf, type PlatformKey } from "../../utils/download-target";
import type { DownloadAssets, DownloadKey } from "../../utils/parse-release-assets";
import { OSIcon } from "./os-icons";

type FormatLabel = "formatTarGz" | "formatZip";

const ROWS: { platform: PlatformKey; archive: DownloadKey; format: FormatLabel }[] = [
  { platform: "macArm64", archive: "macArm64", format: "formatTarGz" },
  { platform: "macX64", archive: "macX64", format: "formatTarGz" },
  { platform: "winX64", archive: "winX64", format: "formatZip" },
  { platform: "winArm64", archive: "winArm64", format: "formatZip" },
  { platform: "linuxX64", archive: "linuxAmd64", format: "formatTarGz" },
  { platform: "linuxArm64", archive: "linuxArm64", format: "formatTarGz" },
];

const FORMAT_CHIP =
  "inline-flex h-7 items-center rounded-site-inner border px-2.5 font-site-mono text-[0.75rem] transition-colors";

/**
 * Every CLI archive of the release, one row per OS and architecture. The
 * visitor's own platform is marked, and each archive downloads directly.
 */
export function AllPlatforms({
  assets,
  current,
  releasesUrl,
}: {
  assets: DownloadAssets;
  /** The archive offered as this visitor's main download. */
  current?: DownloadKey;
  releasesUrl: string | null;
}) {
  const { t } = useLocale();
  const d = t.download.allPlatforms;
  const currentPlatform = current ? platformOf(current) : undefined;

  return (
    <section
      id="all-platforms"
      aria-labelledby="all-platforms-title"
      className="overflow-hidden rounded-site-panel border border-site-line bg-site-surface"
    >
      <div className="flex items-center justify-between gap-4 border-b border-site-line px-4 py-3">
        <h2 id="all-platforms-title" className="text-site-small text-site-ink">
          {d.title}
        </h2>
        {releasesUrl ? (
          <SiteTextLink href={releasesUrl} external className="text-site-small text-site-muted hover:text-site-ink">
            {d.allReleases}
          </SiteTextLink>
        ) : null}
      </div>
      <ul>
        {ROWS.map(({ platform, archive, format }) => {
          const [osName, arch] = t.download.platforms[platform].split(" · ");
          const isCurrent = platform === currentPlatform;
          const href = assets[archive];
          return (
            <li
              key={platform}
              className={cn(
                "flex flex-wrap items-center gap-x-3 gap-y-2 border-t border-site-rule px-4 py-3 first:border-t-0",
                isCurrent && "bg-site-sunken",
              )}
            >
              <OSIcon os={osOf(archive)} size={16} className="shrink-0 text-site-ink-secondary" aria-hidden />
              <span className="flex min-w-fit flex-1 items-center gap-1.5 text-site-small">
                <span className="text-site-ink">{osName}</span>
                <span className="text-site-muted">{arch}</span>
                {isCurrent ? (
                  <span className="ml-1 rounded-site-inner border border-site-line bg-site-surface px-1.5 py-0.5 text-[0.75rem] text-site-ink-secondary">
                    {d.thisDevice}
                  </span>
                ) : null}
              </span>
              {href ? (
                <a
                  href={href}
                  className={cn(
                    FORMAT_CHIP,
                    "border-site-line bg-site-surface text-site-ink-secondary hover:border-site-line-strong hover:text-site-ink",
                    focusRing,
                  )}
                >
                  {d[format]}
                </a>
              ) : (
                <span
                  aria-disabled="true"
                  title={d.unavailable}
                  className={cn(FORMAT_CHIP, "cursor-not-allowed border-site-rule text-site-faint")}
                >
                  {d[format]}
                </span>
              )}
            </li>
          );
        })}
      </ul>
    </section>
  );
}
