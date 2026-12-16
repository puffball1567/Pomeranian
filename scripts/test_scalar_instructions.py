"""Checks for interval semantics and Callgrind profile interpretation."""

import importlib.util
from pathlib import Path
import tempfile
import unittest

SPEC = importlib.util.spec_from_file_location(
    "measurement", Path(__file__).with_name("measure-scalar-instructions.py"))
measurement = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(measurement)


class InstructionTest(unittest.TestCase):
    def test_owned_interval_results(self):
        maximum = (1 << 64) - 1
        cases = [
            (0, 3, "0 3"),
            (1, 2, "4 3"),
            (3, 1, "3 0"),
            (maximum, 3, "4 3"),
            (1 << 63, maximum, f"{(1 << 63) + 1} {(1 << 63) + 2}"),
            (1, maximum, "1 0"),
        ]
        for x, y, output in cases:
            with self.subTest(x=x, y=y):
                self.assertEqual(measurement.expected_intervals(x, y), output + "\n")

    def test_callgrind_instruction_column(self):
        with tempfile.TemporaryDirectory() as directory:
            report = Path(directory) / "callgrind.out"
            report.write_text("events: Dr Ir Dw\nsummary: 1 70 3\ntotals: 10 72\n")
            self.assertEqual(measurement.instructions(report), 72)
            for invalid in ["events: Ir\ntotals: 0", "events: Dr\ntotals: 50",
                            "events: Ir\ntotals: 9\ntotals: 42"]:
                report.write_text(invalid)
                with self.assertRaises(ValueError):
                    measurement.instructions(report)
