"""Controls for balanced two-program measurements."""

import unittest

from text_order import order_schedule, summarize


class OrderTest(unittest.TestCase):
    def test_balance(self):
        first = order_schedule(40, 42)
        self.assertEqual(first, order_schedule(40, 42))
        self.assertEqual(first.count(0), 20)
        for i in range(0, 40, 2):
            self.assertEqual(sorted(first[i:i+2]), [0, 1])
        for count in (0, 1, 7):
            with self.assertRaises(ValueError):
                order_schedule(count, 42)

    def test_position_effect(self):
        # Left takes half as long, but going first triples either duration.
        result = summarize([0, 1, 1, 0], [30, 10, 10, 30], [20, 60, 60, 20])
        self.assertEqual(result["leftFirstRatio"], 1.5)
        self.assertEqual(result["rightFirstRatio"], 1/6)
        self.assertEqual(result["balancedRatio"], 0.5)
        self.assertEqual(result["leftFasterBlocks"], 2)

    def test_invalid_pairs(self):
        for first in ([0, 0], [1, 0, 1], []):
            with self.assertRaises(ValueError):
                summarize(first, [1, 1], [1, 1])
        with self.assertRaises(ValueError):
            summarize([1, 0], [1, 0], [1, 1])
