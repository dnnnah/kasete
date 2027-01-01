import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const rootDir = join(import.meta.dir, "..", "..");

describe("MCP contract schemas", () => {
  test("docs/mcp-tools.json defines the 6 expected tools with valid inputSchema", () => {
    const raw = readFileSync(join(rootDir, "docs", "mcp-tools.json"), "utf8");
    const parsed = JSON.parse(raw) as {
      server: { name: string; apiBaseUrlEnv: string };
      tools: Array<{
        name: string;
        description: string;
        inputSchema: {
          type: string;
          required?: string[];
          properties: Record<string, unknown>;
        };
      }>;
    };

    expect(parsed.server.name).toBe("kasete-mcp");
    expect(parsed.server.apiBaseUrlEnv).toBe("KASETE_API_URL");

    const names = parsed.tools.map((t) => t.name);
    expect(names).toEqual([
      "list_media",
      "get_transcript",
      "search_media",
      "get_summary",
      "enqueue_media",
      "export_clip_notes",
    ]);

    for (const tool of parsed.tools) {
      expect(tool.description.length).toBeGreaterThan(10);
      expect(tool.inputSchema.type).toBe("object");
      for (const req of tool.inputSchema.required ?? []) {
        expect(Object.keys(tool.inputSchema.properties)).toContain(req);
      }
    }
  });

  test("docs/mcp-agent-config.json provides a valid mcpServers block", () => {
    const raw = readFileSync(join(rootDir, "docs", "mcp-agent-config.json"), "utf8");
    const parsed = JSON.parse(raw) as {
      mcpServers: {
        kasete: {
          command: string;
          args: string[];
          env: Record<string, string>;
        };
      };
    };

    expect(parsed.mcpServers.kasete.command).toBeTruthy();
    expect(Array.isArray(parsed.mcpServers.kasete.args)).toBe(true);
    expect(parsed.mcpServers.kasete.env.KASETE_API_URL).toBe("http://localhost:8080");
  });
});
