import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";

describe("kasete web build", () => {
  const distDir = join(import.meta.dir, "..", "dist");

  test("generates static index.html with cassette deck, tabs, and nav", () => {
    const htmlPath = join(distDir, "index.html");
    expect(existsSync(htmlPath)).toBe(true);
    const html = readFileSync(htmlPath, "utf8");

    expect(html).toContain("kasete");
    expect(html).toContain("cassette-deck");
    expect(html).toContain("Video");
    expect(html).toContain("Audio");
    expect(html).toContain("Extra");
    expect(html).toContain("/library");
    expect(html).toContain("/search");
    expect(html).toContain("/system");
    expect(html).not.toContain('id="paste-btn"');
  });

  test("generates dedicated /library, /search, and /system pages", () => {
    const libraryHtml = readFileSync(join(distDir, "library", "index.html"), "utf8");
    expect(libraryHtml).toContain("synced-player-panel");
    expect(libraryHtml).toContain("whisper-model-select");
    expect(libraryHtml).toContain("library-status-filter");

    const searchHtml = readFileSync(join(distDir, "search", "index.html"), "utf8");
    expect(searchHtml).toContain("fts-search-form");
    expect(searchHtml).toContain("SQLITE FTS5");

    const systemHtml = readFileSync(join(distDir, "system", "index.html"), "utf8");
    expect(systemHtml).toContain("/api/docs");
    expect(systemHtml).toContain("mcpServers");
  });
});
