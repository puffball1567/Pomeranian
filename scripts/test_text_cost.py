"""Controls for the text API measurement harness."""

import unittest
from unittest.mock import patch

from text_cost import checked_run, per_call, sample, verify


class TextCostTest(unittest.TestCase):
    def test_complete_bytes(self):
        values = [sample(n) for n in (0, 1, 2, 15, 16, 17, 32, 255, 256, 1024, 8192)]
        values.extend([b",,a,,b,", b"a\0B,\xff,z", b"," * 257])
        stream = "".join(result.hex() + "\n" for value in values for result in
                         (value.lower(), value.upper(), value.replace(b",", b"::"),
                          b"".join(value.split(b","))))
        self.assertEqual(verify(stream)["results"], 56)
        for bad in (stream[1:], stream[:-1], stream.replace("ff", "00", 1)):
            with self.assertRaises(ValueError):
                verify(bad)

    def test_allocations(self):
        start = {"blocks": 4, "bytes": 125}
        self.assertEqual(per_call(start, {"blocks": 12, "bytes": 389}, 8),
                         {"blocks": 1, "bytes": 33})
        for bad in ({"blocks": 13, "bytes": 389}, {"blocks": 4, "bytes": 117}):
            with self.assertRaises(ValueError):
                per_call(start, bad, 8)

    @patch("text_cost.run")
    def test_timed_work(self, run):
        # One comma becomes two colons. Exercise checksum wraparound.
        run.return_value = "2 180 123\n"
        self.assertEqual(checked_run([], None, "rejoin", 1, 3), 123)
        for bad in ("2 179 123", "2 180 0", "1 180 123"):
            run.return_value = bad
            with self.assertRaises(ValueError):
                checked_run([], None, "rejoin", 1, 3)
