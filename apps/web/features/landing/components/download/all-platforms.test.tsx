import { render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { createEnDict } from "../../i18n/en";
import { AllPlatforms } from "./all-platforms";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));
vi.mock("../../i18n", () => ({ useLocale: () => ({ t: { download: createEnDict().download } }) }));

const RELEASES_URL = "https://github.com/owner/repo/releases";

const ASSETS = {
  macArm64: "https://downloads.test/multica-cli-0.8.1-darwin-arm64.tar.gz",
  macX64: "https://downloads.test/multica-cli-0.8.1-darwin-amd64.tar.gz",
};

function row(arch: string) {
  return screen.getByText(arch).closest("li")!;
}

describe("AllPlatforms", () => {
  it("links each platform to its CLI archive and points at the releases page", () => {
    render(<AllPlatforms assets={ASSETS} releasesUrl={RELEASES_URL} />);

    const intel = within(row("Intel"));
    expect(intel.getByRole("link", { name: ".tar.gz" })).toHaveAttribute("href", ASSETS.macX64);
    expect(screen.getByRole("link", { name: "All releases" })).toHaveAttribute("href", RELEASES_URL);
  });

  it("marks the visitor's platform and disables archives the release lacks", () => {
    render(<AllPlatforms assets={ASSETS} current="macArm64" releasesUrl={RELEASES_URL} />);

    expect(within(row("Apple Silicon")).getByText("This computer")).toBeInTheDocument();
    expect(within(row("Intel")).queryByText("This computer")).toBeNull();
    const windows = screen.getAllByText("Windows")[0]!.closest("li")!;
    expect(within(windows).queryByRole("link")).toBeNull();
  });
});
