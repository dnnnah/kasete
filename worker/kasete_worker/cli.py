from __future__ import annotations

import argparse
import json
import os
import sys
import tempfile
from pathlib import Path

from .analyze import analyze_transcript
from .audio import extract_audio_16k_mono
from .transcribe import transcribe_audio


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(description="Kasete multimedia & AI worker")
    p.add_argument("--input", required=True, help="Ruta al archivo multimedia")
    p.add_argument("--model", default=os.getenv("WHISPER_MODEL", "base"))
    p.add_argument("--language", default="", help="Idioma ISO-639-1 opcional")
    p.add_argument(
        "--enable-ai",
        action="store_true",
        default=os.getenv("ENABLE_AI_ANALYSIS", "false").lower() == "true",
    )
    p.add_argument("--ollama-host", default=os.getenv("OLLAMA_HOST", "http://localhost:11434"))
    p.add_argument("--ollama-model", default=os.getenv("OLLAMA_MODEL", "qwen2.5:7b"))
    return p


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)
    try:
        with tempfile.TemporaryDirectory(prefix="kasete-worker-") as tmpdir:
            wav_path = Path(tmpdir) / "audio_16k.wav"
            extract_audio_16k_mono(args.input, wav_path)
            segments, detected_lang = transcribe_audio(
                wav_path,
                model_size=args.model,
                language=args.language or None,
            )

        summary = None
        if args.enable_ai:
            summary = analyze_transcript(
                segments,
                host=args.ollama_host,
                model=args.ollama_model,
            )

        result = {
            "status": "ready",
            "language": detected_lang,
            "segments": [s.to_dict() for s in segments],
            "summary": summary,
        }
        print(json.dumps(result, ensure_ascii=False))
        return 0
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"status": "error", "error": str(exc)}, ensure_ascii=False), file=sys.stderr)
        return 1
