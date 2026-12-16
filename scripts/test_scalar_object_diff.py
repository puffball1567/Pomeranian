"""Checks for strict, per-function scalar comparisons."""

from copy import deepcopy
import unittest

from scalar_object_diff import compare_suite, match_kind, summarize


def fixture():
    row = {"bodyBytes": {"cpp": 10, "pome": 10}, "bodyEqual": True,
           "bodySHA256": {"cpp": "abc", "pome": "abc"}}
    files = ["kernels.pome", "reference.cpp", "runner.cpp", "kernels.h", "native_parity_code.py",
             "native_parity.py", "cost_build.py", "verify-scalar-lifetimes.py", "scalar_lifetime_cases.py"]
    return {"kernels": ["one", "two"], "inputSHA256": "inputs", "expectedSHA256": "outputs",
            "inputPairs": 1, "checksPerImplementationPerMode": 2, "compileFlags": ["-std=c++20"],
            "modes": {"O2": ["-O2"], "retained": ["-O2", "-fno-builtin"]},
            "toolSHA256": {"frontend": "a", "koichiro": "b", "cxx": "c"},
            "sourceSHA256": dict.fromkeys(files, "d"),
            "machineCode": {mode: {"one": deepcopy(row), "two": deepcopy(row)}
                            for mode in ("O2", "retained")}}


class ObjectDiffTests(unittest.TestCase):
    def test_equal_count_can_hide_a_regression(self):
        old, new = fixture(), fixture()
        for report, key in ((old, "two"), (new, "one")):
            row = report["machineCode"]["O2"][key]
            row["bodyEqual"] = False
            row["bodySHA256"]["pome"] = "other"
        changes = {"suite": compare_suite("suite", old, new)}
        summary = summarize(changes, "O2")
        self.assertEqual(summary["before"], summary["after"])
        self.assertEqual(summary["lost"], ["suite/one"])
        self.assertEqual(summary["gained"], ["suite/two"])
        self.assertFalse(summarize(changes, "retained")["lost"])

    def test_comparison_requires_the_same_workload_and_reference(self):
        for field in ["kernels", "modes", "inputSHA256", "compileFlags", "expectedSHA256"]:
            changed = fixture()
            changed[field] = None
            with self.assertRaisesRegex(ValueError, field):
                compare_suite("sample", fixture(), changed)
        for category, key in (("toolSHA256", "cxx"), ("sourceSHA256", "reference.cpp")):
            changed = fixture()
            changed[category][key] = "changed"
            with self.assertRaisesRegex(ValueError, key):
                compare_suite("sample", fixture(), changed)
        changed = fixture()
        changed["machineCode"]["O2"]["two"]["bodySHA256"]["cpp"] = "other"
        with self.assertRaisesRegex(ValueError, "reference body"):
            compare_suite("sample", fixture(), changed)
        del changed["machineCode"]["O2"]["two"]
        with self.assertRaisesRegex(ValueError, "inventory"):
            compare_suite("sample", fixture(), changed)

    def test_identical_text_with_different_targets_is_not_exact(self):
        row = {"bodyEqual": None, "vectorLoads": {"cpp": None, "pome": None},
               "unlinked": {k: {"textSHA256": "a", "relocations": [[2, "call", k]]}
                            for k in ("cpp", "pome")}}
        self.assertEqual(match_kind(row), "sameTextDifferentReferences")
        row["unlinked"]["cpp"]["textSHA256"] = "other"
        self.assertEqual(match_kind(row), "differentText")
