#!/usr/bin/env python3
"""Check Pomeranian against C++20 and imported C operations against C17."""

import argparse
import importlib.util
import json
from pathlib import Path
import sys
import tempfile

sys.dont_write_bytecode = True
from native_parity import verify_native_parity

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("bootstrap_checks", ROOT / "scripts/verify-bootstrap.py")
checks = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(checks)


def machine_code_summary(rows):
    """Keep relocated entries separate from actual byte differences."""
    for field in ("entryMatchesReference", "entryEqual", "bodyEqual"):
        different = [name for name, row in rows.items() if row[field] is False]
        relocated = [name for name, row in rows.items() if row[field] is None]
        matches = sum(row[field] is True for row in rows.values())
        yield (f"{field}: {matches} matched, {len(different)} different, "
               f"{len(relocated)} unclassified out of {len(rows)}")
        if different:
            yield "  different: " + ", ".join(different)
        if relocated:
            yield "  unclassified due to relocations: " + ", ".join(relocated)
    for name, row in rows.items():
        if "bodyWithConstantsEqual" in row:
            status = {True: "matched", False: "different", None: "unclassified"}
            yield f"{name} body with referenced constants: {status[row['bodyWithConstantsEqual']]}"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--memory", action="store_true", help="add ASan/UBSan and Valgrind")
    parser.add_argument("--lsan", action="store_true", help="add standalone LeakSanitizer")
    parser.add_argument("--report", type=Path)
    parser.add_argument("--require-body", action="append", default=[], metavar="FUNCTION",
                        help="fail unless C++ and Pomeranian implementation bodies match at -O2")
    parser.add_argument("--require-entry", action="append", default=[], metavar="FUNCTION",
                        help="require matching public entry bytes at -O2 without following jumps")
    parser.add_argument("--require-native-match", action="store_true",
                        help="require every entry to match the same-algorithm C++ reference including vector loads")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pome-parity-") as temp:
        result = verify_native_parity(ROOT, checks, args.driver.resolve(), args.koichiro.resolve(),
                                      Path(temp), memory=args.memory, lsan=args.lsan)
    for suite in (result, result["cImports"]):
        print(f'{suite["resultBaseline"]} matching result cells per profile:', suite["comparisons"])
        print("Distinct function/argument tuples:", sum(suite["distinctInputs"].values()))
    print("Bit position probes at -O2:", result["bitPositionsO2"])
    print("Machine code reference:", result["machineCodeReference"])
    rows = result["machineCode"]
    for line in machine_code_summary(rows):
        print(line)
    if args.report:
        args.report.write_text(json.dumps(result, indent=2, sort_keys=True) + "\n")
    for field, names in (("bodyEqual", args.require_body), ("entryEqual", args.require_entry),
                         ("entryMatchesReference", rows if args.require_native_match else ())):
        for name in names:
            if rows.get(name, {}).get(field) is not True:
                raise SystemExit(f"required machine-code match failed: {name} ({field})")


if __name__ == "__main__":
    main()
