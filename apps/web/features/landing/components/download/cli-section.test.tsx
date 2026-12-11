import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { configStore } from "@multica/core/config";
import { CliSection } from "./cli-section";

vi.mock("../../i18n", () => ({
  useLocale: () => ({
    t: {
      download: {
        cli: {
          title: "On a server or a remote dev box?",
          sub: "For servers and headless setups.",
          installLabel: "Install",
          platformGroup: "Choose your platform",
          platformMacosLinux: "macOS / Linux",
          platformWindows: "Windows",
          startLabel: "Start daemon",
          copyLabel: "Copy",
          copiedLabel: "Copied",
        },
      },
    },
  }),
}));

const WINDOWS_CMD =
  "$env:MULTICA_RELEASE_REPO='owner/multica'; irm https://raw.githubusercontent.com/owner/multica/main/scripts/install.ps1 | iex";

describe("CliSection", () => {
  // The switch itself is covered in @multica/views; this checks the landing
  // dictionary is wired into it and the connect command names this deployment.
  it("wires the platform switch into the install block", async () => {
    configStore.setState({ releaseRepo: "owner/multica" });
    configStore.getState().setDaemonConfig({
      daemonSetupTarget: "self_host",
      daemonServerUrl: "https://api.example.com",
      daemonAppUrl: "https://app.example.com",
    });
    const user = userEvent.setup();
    render(<CliSection />);

    await user.click(screen.getByRole("tab", { name: "Windows" }));

    expect(screen.getByText(WINDOWS_CMD)).toBeInTheDocument();
    expect(
      screen.getByText(
        "multica setup self-host --server-url https://api.example.com --app-url https://app.example.com",
      ),
    ).toBeInTheDocument();
  });
});
