"""Controls for failure reporting and direct jump handling."""

import runpy
import unittest
from pathlib import Path
from unittest.mock import patch

from native_parity import compare_rows, distinct_inputs, verify_bit_positions, verify_c_imports
from native_parity_code import (Function, compare_code, equal, equal_with_constants,
                                implementation, matches_reference, object_body_matches)
from native_parity_constants import vector_loads


class NativeParityTest(unittest.TestCase):
    def test_summary_separates_relocations_from_differences(self):
        script = Path(__file__).with_name("verify-native-parity.py")
        summary = runpy.run_path(str(script))["machine_code_summary"]
        rows = {
            "scalar": dict(entryEqual=True, bodyEqual=True, entryMatchesReference=True),
            "vector": dict(entryEqual=None, bodyEqual=None, entryMatchesReference=True,
                           bodyWithConstantsEqual=True),
            "changed": dict(entryEqual=False, bodyEqual=False, entryMatchesReference=False),
            "external": dict(entryEqual=None, bodyEqual=None, entryMatchesReference=None,
                             bodyWithConstantsEqual=None),
        }
        lines = list(summary(rows))
        self.assertIn("entryMatchesReference: 2 matched, 1 different, 1 unclassified out of 4", lines)
        self.assertIn("entryEqual: 1 matched, 1 different, 2 unclassified out of 4", lines)
        self.assertIn("  different: changed", lines)
        self.assertIn("  unclassified due to relocations: vector, external", lines)
        self.assertIn("vector body with referenced constants: matched", lines)
        self.assertIn("external body with referenced constants: unclassified", lines)

    def test_unlinked_body_match_includes_relocations_and_constants(self):
        self.assertTrue(object_body_matches({"bodyEqual": True}))
        self.assertFalse(object_body_matches({"bodyEqual": False}))
        ref = {"textSHA256": "abc", "relocations": [(4, "R_X86_64_PLT32", "release")]}
        row = {"bodyEqual": None, "unlinked": {"cpp": ref, "pome": dict(ref)},
               "vectorLoads": {"cpp": None, "pome": None}}
        self.assertTrue(object_body_matches(row))
        for key, value in (("textSHA256", "def"),
                           ("relocations", [(5, "R_X86_64_PLT32", "release")]),
                           ("relocations", [(4, "R_X86_64_PLT32", "other")])):
            row["unlinked"]["pome"] = {**ref, key: value}
            self.assertFalse(object_body_matches(row))
        row["unlinked"]["pome"] = dict(ref)
        row["vectorLoads"]["pome"] = [(4, "01234567")]
        self.assertFalse(object_body_matches(row))

    def test_data_mismatch_names_input_and_function(self):
        results = {"cpp": "5 9", "pome": "5 8"}
        with self.assertRaisesRegex(RuntimeError, r"blend, inputs \(2, 3\).*pome"):
            compare_rows(results, [(2, 3)], ["sum", "blend"])

    def test_independent_expected_value_catches_shared_error(self):
        results = {"cpp": "31", "pome": "31", "cppExpected": "32"}
        with self.assertRaisesRegex(RuntimeError, "firstBit.*cppExpected"):
            compare_rows(results, [(0, 0)], ["firstBit"])

    def test_bit_probes_cover_each_position_and_equal_inputs(self):
        def answers(command, work, inputs):
            rows = []
            for line in inputs.splitlines():
                x, y = map(int, line.split())
                diff = x ^ y
                index = (diff & -diff).bit_length() - 1 if diff else 32
                rows.append(f"{index} {index}")
            return "\n".join(rows)

        names = ["trailingBit", "firstBit"]
        objects = {"pome": Path("pome.o")}
        with patch("native_parity.run", side_effect=answers) as run:
            self.assertEqual(verify_bit_positions(objects, names, Path("."))["inputs"], 65)
            inputs = run.call_args.args[2]
            self.assertEqual(len(set(inputs.splitlines())), 65)
            self.assertIn("2147483648 0\n", inputs)
            self.assertIn("0 2147483648\n", inputs)
        wrong = answers(None, None, inputs).replace("32 32", "32 0")
        with patch("native_parity.run", return_value=wrong), self.assertRaisesRegex(
                RuntimeError, r"pome firstBit\(0, 0\): 0 != 32"):
            verify_bit_positions(objects, names, Path("."))

    def test_c_boundary_requires_explicit_unmangled_imports(self):
        contract = {"languageLinkage": "c", "symbol": "mix"}
        catalog = {"libraries": [{"functions": [{"contract": contract}]}]}
        self.assertEqual(verify_c_imports(catalog, "  U mix\n"), ["mix"])
        for symbols in ("", "  U _Z3mixjj\n", "  U mixExtra\n"):
            with self.assertRaisesRegex(RuntimeError, "missing C imports"):
                verify_c_imports(catalog, symbols)
        del contract["languageLinkage"]
        with self.assertRaisesRegex(RuntimeError, "explicit C linkage"):
            verify_c_imports(catalog, "  U mix\n")

    def test_missing_result(self):
        for text in ("", "1 2", "1\n1\n"):
            with self.subTest(text=text), self.assertRaises(RuntimeError):
                compare_rows({"c": "1", "pome": text}, [(1, 2)], ["cap"])

    def test_distinct_inputs(self):
        pairs = [(0, 0), (1 << 32, 0), (0, 1)]
        self.assertEqual(distinct_inputs(pairs, {"a": (32, 1), "b": (32, 2), "c": (64, 2)}),
                         {"a": 1, "b": 2, "c": 3})

    def test_relative_jump_requires_exact_destination(self):
        body = Function(16, b"\x31\xc0\xc3")
        for entry in (Function(0, b"\xeb\x0e"), Function(20, b"\xe9\xf7\xff\xff\xff")):
            self.assertEqual(implementation(entry, {"work": body}), body)
        with self.assertRaises(RuntimeError):
            implementation(Function(0, b"\xeb\x0f"), {"work": body})

    @patch("native_parity_code.text_functions")
    def test_unlinked_evidence_retains_distinct_call_targets(self, functions):
        def table(target):
            entry = Function(0, b"\xe8\0\0\0\0", True, relocations=((1, "R_X86_64_PLT32", target),))
            return {"f": entry}

        functions.side_effect = [table("first"), table("second")]
        stats = compare_code({"cpp": "a.o", "pome": "b.o"}, ["f"])["f"]
        self.assertIsNone(stats["bodyEqual"])
        left, right = stats["unlinked"].values()
        self.assertEqual(left["textSHA256"], right["textSHA256"])
        self.assertNotEqual(left["relocations"], right["relocations"])

    def test_relocation_is_inconclusive(self):
        stub = Function(0, b"\xe9\0\0\0\0", relocated=True)
        self.assertEqual(implementation(stub, {}), stub)
        self.assertIsNone(equal([stub, stub]))
        self.assertIsNone(equal_with_constants([stub, stub]))

    def test_vector_comparison_checks_referenced_bytes_and_location(self):
        code = bytes.fromhex("660f6f1500000000") * 2

        def load(symbol, value, offset=4):
            refs = [(32 + offset, "R_X86_64_PC32", symbol + "-0x0004")]
            loads = vector_loads(32, code, refs, {symbol: value})
            return Function(32, code, True, loads)

        first = load(".LCPI1_0", "ab" * 16)
        renamed = load(".LCPI5_3", "ab" * 16)
        self.assertIsNone(equal([first, renamed]))
        self.assertTrue(equal_with_constants([first, renamed]))
        self.assertFalse(equal_with_constants([first, load(".LCPI1_0", "cd" * 16)]))
        self.assertFalse(equal_with_constants([first, load(".LCPI1_0", "ab" * 16, 12)]))

    def test_unresolved_load_prevents_comparison(self):
        code = bytes.fromhex("660f6f1d00000000") * 2
        known = (4, "R_X86_64_PC32", ".L0-0x4")
        for ref in [(12, "R_X86_64_PLT32", ".L0-0x4"), (12, "R_X86_64_PC32", ".L0-0x8"),
                    (12, "R_X86_64_PC32", ".unknown-0x4"), (11, "R_X86_64_PC32", ".L0-0x4")]:
            with self.subTest(ref=ref):
                self.assertIsNone(vector_loads(0, code, [known, ref], {".L0": "00" * 16}))

    def test_extra_instructions_are_not_ignored(self):
        code = Function(0, b"\xeb\x0e\x90")
        self.assertEqual(implementation(code, {}), code)
        self.assertFalse(equal([code, Function(0, b"\x90")]))

    def test_only_paired_cpp_counts_for_machine_code(self):
        entries = {"c": Function(16, b"\xc3"), "cpp": Function(32, b"\x31\xc0\xc3"),
                   "cppExpected": Function(48, b"\x90\xc3")}
        self.assertTrue(matches_reference(dict(entries, pome=entries["cpp"])))
        self.assertFalse(matches_reference(dict(entries, pome=entries["c"])))
        self.assertFalse(matches_reference(dict(entries, pome=entries["cppExpected"])))
        self.assertFalse(matches_reference(dict(entries, pome=Function(0, b"\xeb\x0e"))))
        unresolved = Function(0, b"\xe9\0\0\0\0", relocated=True)
        self.assertIsNone(matches_reference(dict(entries, pome=unresolved)))
        self.assertIsNone(matches_reference(dict(entries, pome=entries["c"], cpp=unresolved)))


if __name__ == "__main__":
    unittest.main()
