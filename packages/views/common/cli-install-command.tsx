"use client";

import type { ReactNode } from "react";
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@multica/ui/components/ui/tabs";
import { useConfigStore } from "@multica/core/config";

/**
 * The Multica CLI install commands, one per platform family.
 *
 * Three surfaces render install instructions — the runtimes "add computer"
 * dialog, onboarding's CLI card, and the landing download page. They read the
 * commands from here instead of each hardcoding a string, which is how Windows
 * silently went missing from all of them while scripts/install.ps1 sat in the
 * repo. The scripts' own headers are the source of truth.
 *
 * The commands are built at render time from the release repository the
 * server publishes via /api/config (release_repo): the scripts come from that
 * repository's main branch and the env var passes the repository on to them.
 */
export type CliInstallPlatform = "macosLinux" | "windows";

/**
 * The install commands for the release repository this deployment serves.
 * Empty until the server's config has loaded.
 */
export function useCliInstallCommands(): Record<CliInstallPlatform, string> {
  const repo = useConfigStore((s) => s.releaseRepo);
  if (!repo) return { macosLinux: "", windows: "" };
  return {
    macosLinux: `curl -fsSL https://raw.githubusercontent.com/${repo}/main/scripts/install.sh | MULTICA_RELEASE_REPO=${repo} bash`,
    windows: `$env:MULTICA_RELEASE_REPO='${repo}'; irm https://raw.githubusercontent.com/${repo}/main/scripts/install.ps1 | iex`,
  };
}

/** Tab order. macOS / Linux stays first so the default matches the old single command. */
const PLATFORMS = [
  "macosLinux",
  "windows",
] as const satisfies readonly CliInstallPlatform[];

export interface CliInstallCommandLabels {
  /** Accessible name for the platform switch. */
  group: string;
  macosLinux: string;
  windows: string;
}

/**
 * Platform switch for the install command, built on the shared Tabs primitive
 * so tab semantics and arrow-key navigation come for free.
 *
 * The switch is the only shared UI: `children` receives the selected command
 * and renders it, so each surface keeps its own command row — the product
 * surfaces their token-styled row with an icon copy button, the landing page
 * its marketing palette with a spelled-out one.
 */
export function CliInstallCommand({
  labels,
  classNames,
  children,
}: {
  labels: CliInstallCommandLabels;
  /** Palette overrides for surfaces that do not use the product tokens. */
  classNames?: { list?: string; trigger?: string };
  children: (command: string) => ReactNode;
}) {
  const commands = useCliInstallCommands();
  return (
    <Tabs defaultValue={PLATFORMS[0]}>
      <TabsList
        aria-label={labels.group}
        activateOnFocus
        className={classNames?.list}
      >
        {PLATFORMS.map((platform) => (
          <TabsTrigger
            key={platform}
            value={platform}
            className={classNames?.trigger}
          >
            {labels[platform]}
          </TabsTrigger>
        ))}
      </TabsList>
      {PLATFORMS.map((platform) => (
        <TabsContent key={platform} value={platform}>
          {children(commands[platform])}
        </TabsContent>
      ))}
    </Tabs>
  );
}
