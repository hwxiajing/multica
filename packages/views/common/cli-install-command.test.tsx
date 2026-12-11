// @vitest-environment jsdom
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import { configStore } from "@multica/core/config";
import { CliInstallCommand } from "./cli-install-command";

const LABELS = {
  group: "Choose your platform",
  macosLinux: "macOS / Linux",
  windows: "Windows",
};

const REPO = "owner/multica";
const MACOS_LINUX_CMD = `curl -fsSL https://raw.githubusercontent.com/${REPO}/main/scripts/install.sh | MULTICA_RELEASE_REPO=${REPO} bash`;
const WINDOWS_CMD = `$env:MULTICA_RELEASE_REPO='${REPO}'; irm https://raw.githubusercontent.com/${REPO}/main/scripts/install.ps1 | iex`;

function renderSwitch() {
  return render(
    <CliInstallCommand labels={LABELS}>
      {(command) => <code>{command}</code>}
    </CliInstallCommand>,
  );
}

afterEach(() => {
  configStore.setState({ releaseRepo: "" });
});

describe("CliInstallCommand", () => {
  it("defaults to the macOS / Linux installer built from the release repository", () => {
    configStore.setState({ releaseRepo: REPO });

    renderSwitch();

    expect(
      screen.getByRole("tablist", { name: LABELS.group }),
    ).toBeInTheDocument();
    expect(screen.getByRole("tab", { name: "macOS / Linux" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByText(MACOS_LINUX_CMD)).toBeInTheDocument();
    expect(screen.queryByText(WINDOWS_CMD)).toBeNull();
  });

  it("hands the Windows command to the row when that tab is picked", async () => {
    configStore.setState({ releaseRepo: REPO });
    const user = userEvent.setup();
    renderSwitch();

    await user.click(screen.getByRole("tab", { name: "Windows" }));

    expect(screen.getByRole("tab", { name: "Windows" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    expect(screen.getByText(WINDOWS_CMD)).toBeInTheDocument();
    expect(screen.queryByText(MACOS_LINUX_CMD)).toBeNull();
  });

  // A real tablist: arrow keys move between platforms without a click.
  it("switches platform with the arrow keys", async () => {
    configStore.setState({ releaseRepo: REPO });
    const user = userEvent.setup();
    renderSwitch();

    await user.click(screen.getByRole("tab", { name: "macOS / Linux" }));
    await user.keyboard("{ArrowRight}");

    expect(screen.getByText(WINDOWS_CMD)).toBeInTheDocument();
  });

  it("renders no command until the server's release repository is known", () => {
    renderSwitch();

    expect(screen.queryByText(/raw\.githubusercontent\.com/)).toBeNull();
  });
});
