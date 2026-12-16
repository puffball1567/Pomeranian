"""Check saved benchmark data and the summary rows built from it."""

import hashlib
from pathlib import Path
from types import SimpleNamespace
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from probe_report import identity, render_row, verify_samples


class ProbeReportTest(unittest.TestCase):
    def test_validate_archive(self):
        pair = "current/handwritten"
        samples = {"elapsedA": [2] * 12, "elapsedB": [3] * 12,
                   "cpuA": [4] * 12, "cpuB": [3] * 12}
        ratios = {"elapsedRatio": 1.5, "cpuRatio": 0.75}
        rows = [dict(ratios, driverLeft=a, linkedFirst=b, samplesNsPerCall=samples)
                for a in pair.split("/") for b in pair.split("/")]
        data = {"balanced": {pair: ratios.copy()}, "ratios": {pair: rows}}
        verify_samples(data)
        data["balanced"][pair]["cpuRatio"] = 1
        with self.assertRaisesRegex(ValueError, "cpu aggregate"):
            verify_samples(data)
        data["balanced"][pair]["cpuRatio"] = 0.75
        samples["elapsedA"].pop()
        with self.assertRaisesRegex(ValueError, "elapsed samples"):
            verify_samples(data)

    def test_render_elapsed_range_and_control(self):
        data = {
            "workload": "matrix", "compiler": "clang++", "cpu": 3,
            "balanced": {"current/handwritten": {"elapsedRatio": 1, "cpuRatio": 0.99}},
            "ratios": {"current/handwritten": [{"elapsedRatio": r} for r in (1, 1.2, 0.9, 1.03)]},
        }
        self.assertEqual(render_row(data), "| matrix | clang++ | 3 | 1.000 | 0.900–1.200 | 0.990 | — |")
        data["balanced"]["control/current"] = {"elapsedRatio": 1.001}
        self.assertTrue(render_row(data).endswith(" | 1.001 |"))

    def test_record_build_inputs_without_local_paths(self):
        with TemporaryDirectory() as tmp:
            root = Path(tmp)
            for name in ("main.pome", "reference.cpp", "current.cpp", "timer.cpp", "tool"):
                (root / name).write_text(name)
            tool = root / "tool"
            args = SimpleNamespace(cxx="clang++", koichiro=tool, frontend=tool,
                                   driver=tool, previous_driver=None)
            with patch("probe_report.shutil.which", return_value=str(tool)), \
                    patch("probe_report.subprocess.check_output", return_value="version\n"):
                report = identity(args, root, root / "timer.cpp", [root / "current.o"], ["-O2"])
            self.assertNotIn(tmp, str(report))
            self.assertNotIn("previous", report["toolSHA256"])
            self.assertEqual(report["sourceSHA256"]["current"], hashlib.sha256(b"current.cpp").hexdigest())


if __name__ == "__main__":
    unittest.main()
