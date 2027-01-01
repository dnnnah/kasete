import { openAsBlob, readFileSync, realpathSync } from "node:fs";
import { basename, join, resolve, sep } from "node:path";

export interface McpToolDefinition {
  name: string;
  description: string;
  inputSchema: Record<string, unknown>;
}

interface Segment {
  start_sec: number;
  end_sec: number;
  text: string;
}

interface MediaItem {
  id: string;
  title: string;
  source: string;
  status: string;
  language?: string;
  summary_json?: string;
}

export function loadToolDefinitions(): McpToolDefinition[] {
  const schemaPath = join(import.meta.dir, "..", "..", "docs", "mcp-tools.json");
  const raw = readFileSync(schemaPath, "utf8");
  const parsed = JSON.parse(raw) as { tools: McpToolDefinition[] };
  return parsed.tools;
}

function formatClock(sec: number): string {
  const total = Math.max(0, Math.floor(sec));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const mm = String(m).padStart(2, "0");
  const ss = String(s).padStart(2, "0");
  return h > 0 ? `${String(h).padStart(2, "0")}:${mm}:${ss}` : `${mm}:${ss}`;
}

function resolveAllowedLocalPath(rawPath: string): string {
  const allowedRaw = (process.env.KASETE_MCP_ALLOWED_DIRS ?? "")
    .split(",")
    .map((dir) => dir.trim())
    .filter(Boolean);
  const allowedBases = (allowedRaw.length > 0 ? allowedRaw : [process.cwd()]).map((dir) => {
    const abs = resolve(dir);
    try {
      return realpathSync(abs);
    } catch {
      return abs;
    }
  });

  const resolvedTarget = realpathSync(resolve(rawPath));
  const isAllowed = allowedBases.some(
    (base) => resolvedTarget === base || resolvedTarget.startsWith(base + sep),
  );
  if (!isAllowed) {
    throw new Error(
      "enqueue_media: local file path is outside allowed directories (configure KASETE_MCP_ALLOWED_DIRS)",
    );
  }
  return resolvedTarget;
}

export async function executeTool(
  name: string,
  args: Record<string, unknown>,
  apiBaseUrl: string,
  fetchFn: typeof fetch = fetch,
): Promise<unknown> {
  const base = apiBaseUrl.replace(/\/+$/, "");

  switch (name) {
    case "list_media": {
      const qs = new URLSearchParams();
      if (typeof args.status === "string" && args.status.trim()) {
        qs.set("status", args.status.trim());
      }
      if (typeof args.limit === "number") {
        qs.set("limit", String(args.limit));
      }
      const res = await fetchFn(`${base}/api/media?${qs.toString()}`);
      if (!res.ok) throw new Error(`list_media HTTP ${res.status}`);
      return await res.json();
    }

    case "get_transcript": {
      const mediaId = String(args.mediaId ?? "").trim();
      if (!mediaId) throw new Error("mediaId is required");
      const format = typeof args.format === "string" ? args.format : "json";

      if (format === "markdown" || format === "md" || format === "srt" || format === "vtt") {
        const res = await fetchFn(
          `${base}/api/media/${encodeURIComponent(mediaId)}/export?format=${encodeURIComponent(format)}`,
        );
        if (!res.ok) throw new Error(`get_transcript HTTP ${res.status}`);
        return { mediaId, format, content: await res.text() };
      }

      const res = await fetchFn(`${base}/api/media/${encodeURIComponent(mediaId)}`);
      if (!res.ok) throw new Error(`get_transcript HTTP ${res.status}`);
      return await res.json();
    }

    case "search_media": {
      const query = String(args.query ?? "").trim();
      if (!query) throw new Error("query is required");
      const qs = new URLSearchParams({ q: query });
      if (typeof args.mediaId === "string" && args.mediaId.trim()) {
        qs.set("media_id", args.mediaId.trim());
      }
      const res = await fetchFn(`${base}/api/search?${qs.toString()}`);
      if (!res.ok) throw new Error(`search_media HTTP ${res.status}`);
      return await res.json();
    }

    case "get_summary": {
      const mediaId = String(args.mediaId ?? "").trim();
      if (!mediaId) throw new Error("mediaId is required");
      const res = await fetchFn(`${base}/api/media/${encodeURIComponent(mediaId)}`);
      if (!res.ok) throw new Error(`get_summary HTTP ${res.status}`);
      const data = (await res.json()) as { media: MediaItem };
      if (!data.media?.summary_json) {
        return {
          mediaId,
          aiExecuted: false,
          message: "No hay resumen de IA para este recurso (ENABLE_AI_ANALYSIS=false o aún no procesado).",
        };
      }
      return {
        mediaId,
        aiExecuted: true,
        summary: JSON.parse(data.media.summary_json),
      };
    }

    case "enqueue_media": {
      const source = String(args.source ?? "").trim();
      if (!source) throw new Error("source is required");
      const language = typeof args.language === "string" ? args.language : "";
      const enableAI = Boolean(args.enableAI);

      if (/^https?:\/\//i.test(source)) {
        const res = await fetchFn(`${base}/api/download`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ url: source, preset: "best" }),
        });
        if (!res.ok) throw new Error(`enqueue_media download HTTP ${res.status}`);
        return await res.json();
      }

      const safePath = resolveAllowedLocalPath(source);
      const fileBlob =
        typeof Bun !== "undefined" ? Bun.file(safePath) : await openAsBlob(safePath);
      const form = new FormData();
      form.append("file", fileBlob, basename(safePath));
      if (language) form.append("language", language);

      const upRes = await fetchFn(`${base}/api/upload`, {
        method: "POST",
        body: form,
      });
      if (!upRes.ok) throw new Error(`enqueue_media upload HTTP ${upRes.status}`);
      const uploaded = (await upRes.json()) as MediaItem;

      const procRes = await fetchFn(`${base}/api/media/${encodeURIComponent(uploaded.id)}/process`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ language, enable_ai: enableAI }),
      });
      if (!procRes.ok) throw new Error(`enqueue_media process HTTP ${procRes.status}`);
      return await procRes.json();
    }

    case "export_clip_notes": {
      const mediaId = String(args.mediaId ?? "").trim();
      const startSec = Number(args.startSec ?? 0);
      const endSec = Number(args.endSec ?? 0);
      if (!mediaId) throw new Error("mediaId is required");

      const res = await fetchFn(`${base}/api/media/${encodeURIComponent(mediaId)}`);
      if (!res.ok) throw new Error(`export_clip_notes HTTP ${res.status}`);
      const data = (await res.json()) as { media: MediaItem; segments: Segment[] };

      const clipSegments = (data.segments ?? []).filter(
        (s) => s.end_sec >= startSec && s.start_sec <= endSec,
      );
      const lines = [
        `# Notas de Clip — ${data.media?.title ?? mediaId}`,
        `> Rango: \`${formatClock(startSec)}\` – \`${formatClock(endSec)}\``,
        "",
        ...clipSegments.map((s) => `- **[${formatClock(s.start_sec)}]** ${s.text}`),
      ];
      return {
        mediaId,
        startSec,
        endSec,
        segmentCount: clipSegments.length,
        markdown: lines.join("\n"),
      };
    }

    default:
      throw new Error(`Unknown tool: ${name}`);
  }
}
