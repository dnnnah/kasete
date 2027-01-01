from __future__ import annotations

import wave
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


def _load_wav_float32(wav_path: Path) -> Any:
    """Load a 16kHz mono PCM s16le WAV file into a float32 numpy array."""
    import numpy as np

    with wave.open(str(wav_path), "rb") as wf:
        frames = wf.readframes(wf.getnframes())
    return np.frombuffer(frames, dtype=np.int16).astype(np.float32) / 32768.0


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

    audio_array = _load_wav_float32(Path(wav_path))
    model = WhisperModel(model_size, device=device, compute_type=compute_type)
    raw_segments, info = model.transcribe(
        audio_array,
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
