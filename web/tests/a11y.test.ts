import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { Window } from "happy-dom";
import axe from "axe-core";

describe("accessibility (axe-core)", () => {
  test("dist/index.html has zero critical or serious axe violations", async () => {
    const htmlPath = join(import.meta.dir, "..", "dist", "index.html");
    const html = readFileSync(htmlPath, "utf8");

    const win = new Window({ url: "http://localhost:4321/" });
    win.document.write(html);
    await win.happyDOM.waitUntilComplete();

    const results = await axe.run(win.document.documentElement as unknown as Element, {
      rules: {
        // happy-dom does not compute layout/color contrast reliably
        "color-contrast": { enabled: false },
      },
    });

    const blocking = results.violations.filter(
      (v) => v.impact === "critical" || v.impact === "serious",
    );

    if (blocking.length > 0) {
      const summary = blocking
        .map((v) => `${v.id} (${v.impact}): ${v.help} [${v.nodes.length} nodes]`)
        .join("\n");
      throw new Error(`Accessibility violations found:\n${summary}`);
    }

    expect(blocking.length).toBe(0);
    await win.happyDOM.close();
  });
});
