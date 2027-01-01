import { describe, expect, test } from "bun:test";
import { handleRpcRequest } from "../src/server";

const mockApiFetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
  const url = String(input);

  if (url.endsWith("/api/media?status=ready&limit=5")) {
    return new Response(
      JSON.stringify({ items: [{ id: "m1", title: "Demo", status: "ready" }], count: 1 }),
      { status: 200 },
    );
  }
  if (url.endsWith("/api/media/m1/export?format=srt")) {
    return new Response("1\n00:00:00,000 --> 00:00:02,000\nHola\n", { status: 200 });
  }
  if (url.endsWith("/api/media/m1")) {
    return new Response(
      JSON.stringify({
        media: { id: "m1", title: "Demo", status: "ready", summary_json: "" },
        segments: [
          { start_sec: 0, end_sec: 4, text: "Inicio de la charla" },
          { start_sec: 10, end_sec: 15, text: "Hablando de SQLite FTS5" },
          { start_sec: 30, end_sec: 35, text: "Cierre" },
        ],
      }),
      { status: 200 },
    );
  }
  if (url.includes("/api/search?q=FTS5")) {
    return new Response(
      JSON.stringify({ query: "FTS5", hits: [{ media_id: "m1", start_sec: 10 }], count: 1 }),
      { status: 200 },
    );
  }
  if (url.endsWith("/api/download") && init?.method === "POST") {
    return new Response(
      JSON.stringify({ id: "job-1", status: "queued" }),
      { status: 202 },
    );
  }

  return new Response(JSON.stringify({ error: "not found" }), { status: 404 });
}) as typeof fetch;

describe("kasete MCP server", () => {
  test("initialize and tools/list expose the 6 documented tools", async () => {
    const initRes = await handleRpcRequest(
      { jsonrpc: "2.0", id: 1, method: "initialize" },
      "http://localhost:8080",
      mockApiFetch,
    );
    expect((initRes?.result as { serverInfo: { name: string } }).serverInfo.name).toBe("kasete-mcp");

    const listRes = await handleRpcRequest(
      { jsonrpc: "2.0", id: 2, method: "tools/list" },
      "http://localhost:8080",
      mockApiFetch,
    );
    const tools = (listRes?.result as { tools: Array<{ name: string }> }).tools;
    expect(tools.map((t) => t.name)).toEqual([
      "list_media",
      "get_transcript",
      "search_media",
      "get_summary",
      "enqueue_media",
      "export_clip_notes",
    ]);
  });

  test("tools/call executes all 6 tools cleanly", async () => {
    const call = async (name: string, args: Record<string, unknown>) => {
      const res = await handleRpcRequest(
        { jsonrpc: "2.0", id: 10, method: "tools/call", params: { name, arguments: args } },
        "http://localhost:8080",
        mockApiFetch,
      );
      const content = (res?.result as { content: Array<{ text: string }>; isError?: boolean });
      expect(content.isError).toBeUndefined();
      return JSON.parse(content.content[0].text);
    };

    const listed = await call("list_media", { status: "ready", limit: 5 });
    expect(listed.count).toBe(1);

    const srt = await call("get_transcript", { mediaId: "m1", format: "srt" });
    expect(srt.content).toContain("00:00:00,000");

    const search = await call("search_media", { query: "FTS5" });
    expect(search.count).toBe(1);

    const summary = await call("get_summary", { mediaId: "m1" });
    expect(summary.aiExecuted).toBe(false);

    const queued = await call("enqueue_media", { source: "https://youtu.be/dQw4w9WgXcQ" });
    expect(queued.id).toBe("job-1");

    const clip = await call("export_clip_notes", { mediaId: "m1", startSec: 8, endSec: 20 });
    expect(clip.segmentCount).toBe(1);
    expect(clip.markdown).toContain("Hablando de SQLite FTS5");
  });
});
