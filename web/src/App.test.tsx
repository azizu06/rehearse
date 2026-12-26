import { render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { App } from "./App";

describe("App", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("shows a connecting status before the version request resolves", () => {
    vi.stubGlobal("fetch", vi.fn().mockReturnValue(new Promise(() => {})));

    render(<App />);

    expect(screen.getByText("Connecting to the local control plane")).toBeVisible();
  });

  it("shows the control-plane version after connecting", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ version: "test" }), {
          status: 200,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    render(<App />);

    expect(
      screen.getByRole("heading", {
        name: "Know your recovery works before the incident.",
      }),
    ).toBeVisible();
    expect(await screen.findByText("Connected to Rehearse test")).toBeVisible();
  });

  it("shows a useful status when the local control plane cannot be reached", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("failed to fetch")));

    render(<App />);

    expect(
      await screen.findByText("Unable to reach the local control plane"),
    ).toBeVisible();
  });

  it("shows a useful status when the control plane responds with an error status", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        new Response(JSON.stringify({ version: "test" }), {
          status: 500,
          headers: { "Content-Type": "application/json" },
        }),
      ),
    );

    render(<App />);

    expect(
      await screen.findByText("Unable to reach the local control plane"),
    ).toBeVisible();
  });

  it("aborts the in-flight version request on unmount", () => {
    let capturedSignal: AbortSignal | undefined;
    vi.stubGlobal(
      "fetch",
      vi.fn((_url: string, init?: RequestInit) => {
        capturedSignal = init?.signal ?? undefined;
        return new Promise(() => {});
      }),
    );

    const { unmount } = render(<App />);
    expect(capturedSignal?.aborted).toBe(false);

    unmount();

    expect(capturedSignal?.aborted).toBe(true);
  });
});
