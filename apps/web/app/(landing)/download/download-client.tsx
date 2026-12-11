"use client";

import { useConfigStore } from "@multica/core/config";
import { SitePage } from "@/features/landing/site/site-page";
import { DownloadHero } from "@/features/landing/components/download/hero";
import { CliSection } from "@/features/landing/components/download/cli-section";
import { useDetectedPlatform } from "@/features/landing/components/download/use-detected-platform";
import { useLatestRelease } from "@/features/landing/utils/github-release";
import type { DetectResult } from "@/features/landing/utils/os-detect";

export function DownloadClient({ platform }: { platform: DetectResult }) {
  const detected = useDetectedPlatform(platform);
  const releaseRepo = useConfigStore((state) => state.releaseRepo);
  const release = useLatestRelease(releaseRepo);

  return (
    <SitePage>
      <DownloadHero detected={detected} release={release} />
      <CliSection />
    </SitePage>
  );
}
