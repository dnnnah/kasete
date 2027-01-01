from __future__ import annotations

import subprocess
from pathlib import Path


def extract_audio_16k_mono(input_path: str | Path, output_wav: str | Path) -> Path:
    """Extract and normalize audio to 16kHz mono PCM WAV using ffmpeg."""
    src = Path(input_path)
    dst = Path(output_wav)
    if not src.exists():
        raise FileNotFoundError(f"Input media not found: {src}")

    dst.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        "ffmpeg",
        "-y",
        "-i",
        str(src),
        "-vn",
        "-ac",
        "1",
        "-ar",
        "16000",
        "-c:a",
        "pcm_s16le",
        str(dst),
    ]
    proc = subprocess.run(cmd, capture_output=True, text=True, check=False)
    if proc.returncode != 0:
        raise RuntimeError(f"ffmpeg failed ({proc.returncode}): {proc.stderr.strip()}")
    return dst
