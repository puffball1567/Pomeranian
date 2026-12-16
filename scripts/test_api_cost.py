"""Controls for the API measurement harness."""

import unittest
from unittest.mock import patch

from api_cost import (MASK, NAMES, ROWS, allocation_elision, checked_batch, heap_totals, paired_timing,
                      require_elision, require_retained, validate_output)


class APICostTest(unittest.TestCase):
    def test_reversed_bounds_and_wrapping(self):
        row = f"{MASK} 2 1 2 0 2 2 2\n"
        self.assertEqual(validate_output(row * ROWS)["checksums"]["boxTotal"], 2 * ROWS)
        with self.assertRaisesRegex(ValueError, "incorrect results"):
            validate_output(row * (ROWS - 1) + "1 1 2 1 1 4 4 5\n")
        with self.assertRaisesRegex(ValueError, "rows"):
            validate_output(row)

    def test_retained_heap_rejects_elision_and_leaks(self):
        def profile(name):
            blocks = ROWS if name in ("rawTotal", "boxTotal") else 0
            return {"extraBatch": {"blocks": blocks, "bytes": blocks * 8},
                    "processTotals": [{"endLiveBytes": 0}, {"endLiveBytes": 0}]}

        data = {label: {name: profile(name) for name in NAMES} for label in ("pome", "cpp")}
        require_retained(data)
        for label in data:
            for name in ("rawTotal", "boxTotal"):
                with patch.dict(data[label][name]["extraBatch"], blocks=0, bytes=0):
                    with self.assertRaisesRegex(ValueError, "retained allocation"):
                        require_retained(data)
                with patch.dict(data[label][name]["processTotals"][1], endLiveBytes=8):
                    with self.assertRaisesRegex(ValueError, "live heap"):
                        require_retained(data)

    def test_dhat_global_peak(self):
        points = [{"tb": 30, "tbk": 2, "gb": 10, "mb": 30, "eb": 0},
                  {"tb": 80, "tbk": 3, "gb": 60, "mb": 80, "eb": 5}]
        self.assertEqual(heap_totals({"mode": "heap", "pps": points}),
                         {"blocks": 5, "bytes": 110, "peakLiveBytes": 70, "endLiveBytes": 5})
        with self.assertRaises(ValueError):
            heap_totals({"mode": "heap", "pps": []})

    def test_elision_needs_visible_control_and_comparable_code(self):
        code = {name: {"bodySHA256": {"cpp": "abc", "pome": "abc"}, "entryJumpBytes": {}}
                for name in ("boxTotal", "rawTotal", "valueTotal")}
        heap = {opt: {lang: {name: {"extraBatch": {"blocks": blocks, "bytes": blocks * 8}}
                             for name in ("boxTotal", "rawTotal")}
                      for lang in ("cpp", "pome")} for opt, blocks in (("O0", ROWS), ("O2", 0))}

        def check():
            require_elision({"allocationElision": {name: allocation_elision(code, heap, name)
                                                    for name in ("boxTotal", "rawTotal")}, "heap": heap})

        check()
        for opt, count in (("O0", 0), ("O2", 1)):
            with patch.dict(heap[opt]["pome"]["boxTotal"]["extraBatch"], blocks=count):
                with self.assertRaisesRegex(ValueError, "elision unconfirmed"):
                    check()
        for digest in ("different", None):
            with patch.dict(code["rawTotal"]["bodySHA256"], cpp=digest):
                with self.assertRaisesRegex(ValueError, "elision unconfirmed"):
                    check()
        with patch.dict(code["boxTotal"]["entryJumpBytes"], pome=5):
            with self.assertRaisesRegex(ValueError, "elision unconfirmed"):
                check()

    @patch("api_cost.os.sched_getaffinity", return_value={1})
    @patch("api_cost.os.sched_setaffinity")
    @patch("api_cost.checked_batch")
    def test_balances_first_runner(self, batch, _set, _get):
        batch.side_effect = lambda command, *args: (ROWS, ROWS) if command[0] == "cpp" else (2 * ROWS, ROWS)
        with patch("api_cost.NAMES", ("limitValue",)):
            result = paired_timing({"pome": "pome", "cpp": "cpp"}, None, {"limitValue": 0}, 4, 1, 1)
        self.assertEqual([c.args[0][0] for c in batch.call_args_list],
                         ["pome", "cpp", "cpp", "pome"] * 2)
        self.assertEqual(result["kernels"]["limitValue"]["medianPairedRatio"], 2)
        self.assertEqual(result["kernels"]["limitValue"]["cpuTime"]["medianPairedRatio"], 1)

    @patch("api_cost.run", return_value="2 1 300 200")
    def test_checksum_failure(self, _run):
        with self.assertRaisesRegex(ValueError, "invalid batch"):
            checked_batch([], None, "boxTotal", 2, 2)

    @patch("api_cost.os.sched_getaffinity", return_value={1, 2})
    @patch("api_cost.os.sched_setaffinity")
    @patch("api_cost.checked_batch", side_effect=RuntimeError("execution failed"))
    def test_failure_restores_affinity(self, _batch, set_affinity, _get):
        with self.assertRaisesRegex(RuntimeError, "execution failed"):
            paired_timing({"pome": "test"}, None, {"limitValue": 1}, 4, 1, 1)
        set_affinity.assert_called_with(0, {1, 2})


if __name__ == "__main__":
    unittest.main()
