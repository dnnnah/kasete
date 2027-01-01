import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

describe("kasete web build", () => {
  const distHtmlPath = join(import.meta.dir, "..", "dist", "index.html");

  test("generates static index.html with cassette deck and tabs", () => {
    expect(existsSync(distHtmlPath)).toBe(true);
    const html = readFileSync(distHtmlPath, "utf8");

    expect(html).toContain("kasete");
    expect(html).toContain("cassette-deck");
    expect(html).toContain("Video");
    expect(html).toContain("Audio");
    expect(html).toContain("Extra");
    expect(html).toContain("media-analyzer");
    expect(html).toContain("synced-player-panel");
    expect(html).toContain("whisper-model-select");
    expect(html).toContain("whisper-lang-select");
    expect(html).toContain("library-status-filter");
    expect(html).toContain("api-health-pill");
    expect(html).not.toContain('id="paste-btn"');
  });
});
