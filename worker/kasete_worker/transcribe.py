from __future__ import annotations

from dataclasses import dataclass, asdict
from pathlib import Path
from typing import Any


@dataclass(frozen=True)
class TranscriptSegment:
    start_sec: float
    end_sec: float
    text: str

    def to_dict(self) -> dict[str, Any]:
        return asdict(self)


def transcribe_audio(
    wav_path: str | Path,
    model_size: str = "base",
    language: str | None = None,
    device: str = "cpu",
    compute_type: str = "int8",
) -> tuple[list[TranscriptSegment], str]:
    """Transcribe a 16kHz mono WAV file using faster-whisper."""
    try:
        from faster_whisper import WhisperModel  # type: ignore
    except ImportError as exc:
        raise RuntimeError(
            "faster-whisper no está instalado. Instala con: pip install -r worker/requirements.txt"
        ) from exc

    model = WhisperModel(model_size, device=device, compute_type=compute_type)
    raw_segments, info = model.transcribe(
        str(wav_path),
        language=language or None,
        vad_filter=True,
    )

    segments: list[TranscriptSegment] = []
    for seg in raw_segments:
        text = (seg.text or "").strip()
        if not text:
            continue
        segments.append(
            TranscriptSegment(
                start_sec=round(float(seg.start), 3),
                end_sec=round(float(seg.end), 3),
                text=text,
            )
        )

    detected_lang = getattr(info, "language", "") or (language or "")
    return segments, detected_lang
