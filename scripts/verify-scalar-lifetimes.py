#!/usr/bin/env python3
"""Check scalar new/delete paths against C++20 and independent integer arithmetic."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile

sys.dont_write_bytecode = True
from cost_build import FLAGS, build
from native_parity import compare_rows, input_pairs, run, validate_inventory
from native_parity_code import compare_code, object_body_matches
from scalar_lifetime_cases import SUITES, rejection_cases


ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("bootstrap_checks", ROOT / "scripts/verify-bootstrap.py")
checks = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(checks)
checks.AXES += ("references",)


def check_rejections(command, work):
    cases = rejection_cases()
    source, output = work / "invalid.pome", work / "invalid.cpp"
    for name, (body, message) in cases.items():
        source.write_text("""export c function test(x: uint64_t, y: uint64_t): uint64_t {
          const a: CppPtr<uint64_t> = new uint64_t(x);
          const b: CppPtr<uint64_t> = new uint64_t(y);
        """ + body + " return x; }\n")
        result = checks.invoke([*command, "-o", output, source], cwd=work)
        if result.returncode != 1 or message not in result.stderr or output.exists():
            raise RuntimeError(f"{name} escaped its expected diagnostic: {result.stderr}")
    return list(cases)


def verify(args, work):
    driver = args.driver.resolve()
    checker = args.koichiro.resolve()
    frontend = driver.parent / "pomeranian-frontend"
    cxx = Path(shutil.which("clang++"))
    command = [driver, "emit", "-frontend", frontend, "-koichiro", checker,
               "-library", "scalar_lifetimes"]
    rejected = check_rejections(command, work)
    names, expected = SUITES[args.suite]
    fixture = ROOT / "examples" / ("scalar-" + args.suite)
    source = fixture / "kernels.pome"
    header = work / "kernels.h"
    units = {"pome": work / "generated.cpp", "cpp": fixture / "reference.cpp",
             "runner": fixture / "runner.cpp"}
    validate_inventory(names, source, units["cpp"])
    for output, flags in ((header, ["-cabi-header"]), (units["pome"], [])):
        run([*command, *flags, "-o", output, source], work)
    scope = {label: checks.gate(checker, unit, [work], work) for label, unit in units.items()}
    pairs = input_pairs()
    stdin = "".join(f"{x} {y}\n" for x, y in pairs)
    oracle = "".join(expected(x, y) for x, y in pairs)
    modes = {"O0": ["-O0"], "O2": ["-O2", "-DNDEBUG"],
             "retained": ["-O2", "-DNDEBUG", "-fno-builtin"]}
    if args.memory:
        modes["asan-ubsan"] = ["-O2", "-fno-builtin", "-fsanitize=address,undefined",
                               "-fno-sanitize-recover=all"]
    if args.lsan:
        modes["lsan"] = ["-O2", "-fno-builtin", "-fsanitize=leak"]
    code = {}
    for mode, flags in modes.items():
        objects, binaries = build(cxx, units, work, mode, flags)
        outputs = {k: run([binary], work, stdin) for k, binary in binaries.items()}
        compare_rows({**outputs, "expected": oracle}, pairs, names)
        if mode in ("O2", "retained"):
            code[mode] = compare_code(objects, names)
            for row in code[mode].values():
                row["objectBodyEqual"] = object_body_matches(row)
        if args.memory and mode == "retained":
            for binary in binaries.values():
                checked = run(["valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full",
                               "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary], work, stdin)
                compare_rows({"memcheck": checked, "expected": oracle}, pairs, names)
        print(f"{mode}: {len(pairs)} input pairs matched", flush=True)
    tools = {"driver": driver, "frontend": frontend, "koichiro": checker, "cxx": cxx}
    files = [source, *units.values(), header, Path(__file__), ROOT / "scripts/native_parity.py",
             ROOT / "scripts/cost_build.py", ROOT / "scripts/verify-bootstrap.py",
             ROOT / "scripts/native_parity_code.py", ROOT / "scripts/scalar_lifetime_cases.py"]
    versions = {k: run([tools[k], "--version"], work).splitlines()[0] for k in ("koichiro", "cxx")}
    if args.memory:
        versions["valgrind"] = run(["valgrind", "--version"], work).strip()
    return {"koichiro": scope, "inputPairs": len(pairs), "kernels": names,
            "checksPerImplementationPerMode": len(pairs) * len(names), "rejections": rejected,
            "inputSHA256": hashlib.sha256(stdin.encode()).hexdigest(),
            "expectedSHA256": hashlib.sha256(oracle.encode()).hexdigest(),
            "memcheck": "passed" if args.memory else "not run", "compileFlags": FLAGS,
            "modes": modes, "machineCode": code, "versions": versions,
            "toolSHA256": {k: checks.digest(v) for k, v in tools.items()},
            "sourceSHA256": {p.name: checks.digest(p) for p in files}}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--require-object-match", action="store_true",
                        help="fail on different O2 or retained body bytes or relocation records")
    parser.add_argument("--suite", choices=SUITES, default="lifetimes")
    parser.add_argument("--memory", action="store_true", help="run ASan, UBSan and Valgrind Memcheck")
    parser.add_argument("--lsan", action="store_true", help="run standalone LSan outside ptrace")
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pome-lifetimes-") as scratch:
        report = verify(options, Path(scratch))
    options.report.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    different = []
    for mode, rows in report["machineCode"].items():
        mismatches = [name for name, row in rows.items() if not row["objectBodyEqual"]]
        print(f"{mode}: {len(rows) - len(mismatches)}/{len(rows)} unlinked function bodies matched")
        if mismatches:
            print("different:", ", ".join(mismatches))
            different.extend(f"{mode}/{name}" for name in mismatches)
    if options.require_object_match and different:
        raise SystemExit("object comparison failed: " + ", ".join(different))
