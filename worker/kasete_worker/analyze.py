from __future__ import annotations

import json
import urllib.error
import urllib.request
from typing import Any

from .transcribe import TranscriptSegment


def chunk_segments(
    segments: list[TranscriptSegment], max_words: int = 2400
) -> list[str]:
    """Group timestamped segments into chunks suitable for small local LLMs."""
    chunks: list[str] = []
    current_lines: list[str] = []
    current_words = 0

    for seg in segments:
        line = f"[{seg.start_sec:.1f}s - {seg.end_sec:.1f}s] {seg.text}"
        words = len(line.split())
        if current_lines and current_words + words > max_words:
            chunks.append("\n".join(current_lines))
            current_lines = []
            current_words = 0
        current_lines.append(line)
        current_words += words

    if current_lines:
        chunks.append("\n".join(current_lines))
    return chunks


def _ollama_generate(
    host: str, model: str, prompt: str, timeout_sec: int = 60
) -> str:
    url = f"{host.rstrip('/')}/api/generate"
    payload = json.dumps(
        {
            "model": model,
            "prompt": prompt,
            "stream": False,
            "format": "json",
        }
    ).encode("utf-8")
    req = urllib.request.Request(
        url,
        data=payload,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(req, timeout=timeout_sec) as resp:
        data = json.loads(resp.read().decode("utf-8"))
        return str(data.get("response", "")).strip()


def analyze_transcript(
    segments: list[TranscriptSegment],
    host: str = "http://localhost:11434",
    model: str = "qwen2.5:7b",
) -> dict[str, Any] | None:
    """Optionally analyze transcript with local Ollama. Returns None if unavailable."""
    if not segments:
        return None

    chunks = chunk_segments(segments)
    partial_notes: list[str] = []

    try:
        for idx, chunk in enumerate(chunks, start=1):
            prompt = (
                "Resume brevemente en español los puntos clave de este bloque de transcripción "
                f"(bloque {idx}/{len(chunks)}). Responde JSON con la clave 'summary'.\n\n{chunk}"
            )
            raw = _ollama_generate(host, model, prompt)
            partial_notes.append(raw)

        final_prompt = (
            "Genera un análisis estructurado en español basado en estas notas. "
            "Responde exclusivamente JSON con las claves: "
            "'executive_summary' (string), 'chapters' (lista de {title, start_sec}), "
            "'key_concepts' (lista de strings) y 'action_items' (lista de strings).\n\n"
            + "\n".join(partial_notes)
        )
        final_raw = _ollama_generate(host, model, final_prompt)
        parsed = json.loads(final_raw)
        if isinstance(parsed, dict):
            return parsed
        return None
    except (urllib.error.URLError, TimeoutError, ValueError, OSError):
        # Principio clave (ADR-0001): si Ollama no está disponible, se omite limpiamente.
        return None
