#!/usr/bin/env python3
"""Check adapted LLVM integer comparison cases against handwritten C++20 using the host standard library."""

import argparse
import json
from pathlib import Path
import runpy
import shutil
import sys
import tempfile
from types import SimpleNamespace

sys.dont_write_bytecode = True
from llvm_bit_cases import inventory
from llvm_integer_cases import OPS, TYPES, check_rejections, check_constants, expected_inputs, write_pairs
from native_parity import run


FIXTURE = "examples/llvm-integer-parity"
INPUTS = ("scripts/verify_llvm_integers.py", "scripts/llvm_bit_cases.py", "scripts/llvm_integer_cases.py",
          *(f"{FIXTURE}/{name}" for name in ("tests.json", "pairs.pome", "order.pome", "reference.cpp")))


def verify(root, checks, driver, checker, work, *, memory=False, lsan=False, checkout=None):
    work.mkdir(exist_ok=True)
    fixture = root / FIXTURE
    doc = inventory(fixture, checkout)
    tools = {"driver": driver, "frontend": driver.parent / "pomeranian-frontend",
             "koichiro": checker, "cxx": Path(shutil.which("clang++"))}
    result = {"llvmRevision": doc["revision"], "inventorySHA256": checks.digest(fixture / "tests.json"),
              "sourceFiles": {name: checks.digest(root / name) for name in INPUTS},
              "upstreamHashesChecked": checkout is not None,
              "toolSHA256": {k: checks.digest(path) for k, path in tools.items()},
              "versions": {k: run([tools[k], "--version"], work).splitlines()[0] for k in ("koichiro", "cxx")}}
    if {entry["operation"] for entry in doc["tests"]} != set(OPS) | {"fitsInteger", "invalidTypes"}:
        raise RuntimeError("integer test inventory does not match predicates")
    result["rejections"] = check_rejections(tools["frontend"], work)
    result["foldedConstants"] = check_constants(tools["frontend"], work)
    result["evaluationOrder"] = run([driver, "run", "-koichiro", checker, "-cxx", tools["cxx"],
                                      fixture / "order.pome"], work).splitlines()
    if result["evaluationOrder"] != ["-1", "2", "3", "42"]:
        raise RuntimeError("integer predicate operands must execute exactly once in source order")
    program = write_pairs(fixture, work)
    generated, header = work / "generated.cpp", work / "pairs.h"
    for unit, options in ((header, ["-cabi-header"]), (generated, [])):
        run([driver, "emit", "-frontend", tools["frontend"], "-koichiro", checker,
             "-library", "integer_api", *options, "-o", unit, program], work)
    units = [generated, fixture / "reference.cpp"]
    result["koichiro"] = {src.name: checks.gate(checker, src, [work], work) for src in units}
    result["sha256"] = {p.name: checks.digest(p) for p in [program, header, work / "cases.inc", *units]}
    modes = {"O0": ["-O0"], "O2": ["-O2"]}
    if memory:
        modes["asan"] = ["-O2", "-fsanitize=address,undefined", "-fno-sanitize-recover=all"]
    if lsan:
        modes["lsan"] = ["-O2", "-fsanitize=leak"]
    outputs = {}
    for mode, flags in modes.items():
        binary = work / mode
        run([tools["cxx"], "-std=c++20", "-Wall", "-Wextra", "-Werror", "-I", work,
             "-fno-pie", "-no-pie", "-gdwarf-4", *flags, *units, "-o", binary], work)
        outputs[mode] = run([binary], work)
    if memory:
        outputs["valgrind"] = run(["valgrind", "--quiet", "--leak-check=full", "--error-exitcode=99",
                                   "--show-leak-kinds=all", "--errors-for-leak-kinds=all", work / "O2"], work)
    total = int(outputs["O2"])
    # Sum sample counts independently for the eight source types.
    expected = expected_inputs()
    if len(set(outputs.values())) != 1 or total != expected:
        raise RuntimeError(f"incomplete integer parity: {outputs}, expected {expected}")
    result.update(profiles=list(outputs), orderedTypePairs=len(TYPES)**2,
                  inputsPerProfile=total, checksPerProfile=8 * total)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--llvm-source", type=Path, help="check the inventoried LLVM source hashes")
    parser.add_argument("--memory", action="store_true")
    parser.add_argument("--lsan", action="store_true")
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    checks = SimpleNamespace(**runpy.run_path(str(root / "scripts/verify-bootstrap.py")))
    with tempfile.TemporaryDirectory(prefix="pome-integer-tests-") as work:
        result = verify(root, checks, args.driver.resolve(), args.koichiro.resolve(), Path(work),
                        memory=args.memory, lsan=args.lsan, checkout=args.llvm_source)
    args.report.write_text(json.dumps(result, sort_keys=True, indent=2) + "\n")
    print("Runtime checks per profile:", result["checksPerProfile"])
    print("Folded constants:", result["foldedConstants"])
    print("Rejected inputs:", len(result["rejections"]))


if __name__ == "__main__":
    main()
