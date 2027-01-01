import { createInterface } from "node:readline";
import { handleRpcRequest, type JsonRpcRequest } from "./server";

const apiBaseUrl = process.env.KASETE_API_URL || "http://localhost:8080";

const rl = createInterface({
  input: process.stdin,
  crlfDelay: Infinity,
});

rl.on("line", async (line) => {
  const trimmed = line.trim();
  if (!trimmed) return;

  try {
    const req = JSON.parse(trimmed) as JsonRpcRequest;
    const res = await handleRpcRequest(req, apiBaseUrl);
    if (res !== null) {
      process.stdout.write(JSON.stringify(res) + "\n");
    }
  } catch (err) {
    process.stdout.write(
      JSON.stringify({
        jsonrpc: "2.0",
        id: null,
        error: {
          code: -32700,
          message: err instanceof Error ? err.message : "Parse error",
        },
      }) + "\n",
    );
  }
});
