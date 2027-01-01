import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { Window } from "happy-dom";
import axe from "axe-core";

const distDir = join(import.meta.dir, "..", "dist");
const pages = [
  { name: "/", file: join(distDir, "index.html") },
  { name: "/library", file: join(distDir, "library", "index.html") },
  { name: "/search", file: join(distDir, "search", "index.html") },
  { name: "/system", file: join(distDir, "system", "index.html") },
];

describe("accessibility (axe-core)", () => {
  for (const page of pages) {
    test(`${page.name} has zero critical or serious axe violations`, async () => {
      const html = readFileSync(page.file, "utf8");

      const win = new Window({ url: `http://localhost:4321${page.name}` });
      win.document.write(html);
      await win.happyDOM.waitUntilComplete();

      const results = await axe.run(win.document.documentElement as unknown as Element, {
        rules: {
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
        throw new Error(`Accessibility violations on ${page.name}:\n${summary}`);
      }

      expect(blocking.length).toBe(0);
      await win.happyDOM.close();
    });
  }
});
