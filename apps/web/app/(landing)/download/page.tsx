import type { Metadata } from "next";
import { pageMetadata } from "@/features/landing/utils/page-metadata";
import { getRequestPlatform } from "@/features/landing/utils/request-platform";
import { DownloadClient } from "./download-client";

export function generateMetadata(): Promise<Metadata> {
  return pageMetadata("download", "/download");
}

// The page renders per request so its first paint names the visitor's
// platform. The release is then read in the browser from the repository the
// server names in /api/config.
export default async function DownloadPage() {
  const platform = await getRequestPlatform();
  return <DownloadClient platform={platform} />;
}
