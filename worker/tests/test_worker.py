import io
import json
import tempfile
import unittest
from contextlib import redirect_stdout
from pathlib import Path
from unittest import mock

from kasete_worker import analyze, audio, cli, transcribe


class WorkerTests(unittest.TestCase):
    def test_chunk_segments_splits_by_word_budget(self) -> None:
        segs = [
            transcribe.TranscriptSegment(0.0, 2.0, "uno dos tres cuatro cinco"),
            transcribe.TranscriptSegment(2.0, 4.0, "seis siete ocho nueve diez"),
        ]
        chunks = analyze.chunk_segments(segs, max_words=8)
        self.assertEqual(len(chunks), 2)
        self.assertIn("uno dos", chunks[0])
        self.assertIn("seis siete", chunks[1])

    def test_analyze_gracefully_returns_none_when_ollama_unreachable(self) -> None:
        segs = [transcribe.TranscriptSegment(0.0, 1.5, "hola mundo")]
        with mock.patch(
            "kasete_worker.analyze._ollama_generate",
            side_effect=OSError("connection refused"),
        ):
            res = analyze.analyze_transcript(segs, host="http://127.0.0.1:11434")
        self.assertIsNone(res)

    def test_extract_audio_invokes_ffmpeg_16k_mono(self) -> None:
        with tempfile.TemporaryDirectory() as tmpdir:
            src = Path(tmpdir) / "sample.mp4"
            src.write_bytes(b"fake-video")
            dst = Path(tmpdir) / "out.wav"

            with mock.patch("subprocess.run") as run_mock:
                run_mock.return_value = mock.Mock(returncode=0, stderr="")
                out = audio.extract_audio_16k_mono(src, dst)

            self.assertEqual(out, dst)
            cmd = run_mock.call_args[0][0]
            self.assertIn("ffmpeg", cmd[0])
            self.assertIn("16000", cmd)
            self.assertIn("1", cmd)

    def test_cli_outputs_valid_json_without_ai(self) -> None:
        segs = [transcribe.TranscriptSegment(0.0, 3.2, "Prueba local sin Ollama")]
        buf = io.StringIO()
        with (
            mock.patch("kasete_worker.cli.extract_audio_16k_mono") as ext_mock,
            mock.patch(
                "kasete_worker.cli.transcribe_audio",
                return_value=(segs, "es"),
            ),
            redirect_stdout(buf),
        ):
            code = cli.main(["--input", "demo.mp3", "--model", "base"])

        self.assertEqual(code, 0)
        ext_mock.assert_called_once()
        payload = json.loads(buf.getvalue())
        self.assertEqual(payload["status"], "ready")
        self.assertEqual(payload["language"], "es")
        self.assertEqual(len(payload["segments"]), 1)
        self.assertIsNone(payload["summary"])


if __name__ == "__main__":
    unittest.main()
