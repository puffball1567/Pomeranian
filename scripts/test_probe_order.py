"""Check caller and linker position effects in paired native probes."""

import importlib.util
import itertools
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location(
    "measure", Path(__file__).with_name("measure-temporary-members.py"))
measure = importlib.util.module_from_spec(spec)
spec.loader.exec_module(measure)


class ProbeOrderTest(unittest.TestCase):
    def setUp(self):
        self.rows = []
        for left, first in itertools.product(("a", "b"), repeat=2):
            position = (2 if left == "a" else 1/2) * (3 if first == "a" else 1/3)
            self.rows.append({"driverLeft": left, "linkedFirst": first,
                              "elapsedRatio": position, "cpuRatio": 0.75 * position})

    def test_reciprocal_bias(self):
        result = measure.balanced_ratios(self.rows)
        self.assertAlmostEqual(result["elapsedRatio"], 1)
        self.assertAlmostEqual(result["cpuRatio"], 0.75)

    def test_missing_or_duplicate_position(self):
        for rows in (self.rows[:3], self.rows[:3] + self.rows[:1]):
            with self.assertRaises(ValueError):
                measure.balanced_ratios(rows)


if __name__ == "__main__":
    unittest.main()
