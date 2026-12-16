#!/usr/bin/env python3
"""Check adapted LLVM bit cases against handwritten C++20 using the host standard library."""

import argparse
import json
from pathlib import Path
import runpy
import shutil
import sys
import tempfile
from types import SimpleNamespace

sys.dont_write_bytecode = True
from llvm_bit_cases import WIDTHS, inventory, check_rejections, check_constants
from native_parity import run


FIXTURE = "examples/llvm-bit-parity"
INPUTS = ("scripts/verify_llvm_bits.py", "scripts/llvm_bit_cases.py",
          *(f"{FIXTURE}/{name}" for name in ("tests.json", "bits.pome", "reference.cpp")))


def verify_width(width, fixture, tools, checks, work, memory, lsan):
    work.mkdir()
    program = work / "bits.pome"
    source = (fixture / program.name).read_text()
    program.write_text(source.replace("type Word = uint8_t", f"type Word = uint{width}_t"))
    generated, header = work / "generated.cpp", work / "bits.h"
    for unit, options in ((header, ["-cabi-header"]), (generated, [])):
        run([tools["driver"], "emit", "-frontend", tools["frontend"], "-koichiro", tools["koichiro"],
             "-library", "bit_api", *options, "-o", unit, program], work)
    units = [generated, fixture / "reference.cpp"]
    gates = {src.name: checks.gate(tools["koichiro"], src, [work], work) for src in units}
    report = {"koichiro": gates, "sha256": {p.name: checks.digest(p) for p in [program, header, *units]}}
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
    got, values, ceilings, rotations, shifts = map(int, outputs["O2"].split())
    expected = (1 << width) if width <= 16 else 5 * width
    valid_ceilings = (1 << (width - 1)) + 1 if width <= 16 else 3 * width + 1
    if (len(set(outputs.values())) != 1 or got != width or values != expected
            or ceilings != valid_ceilings or rotations != 8 * values or shifts != 3 * values):
        raise RuntimeError(f"incomplete bit parity for {width} bits: {outputs}")
    report["profiles"] = list(outputs)
    report["checksPerProfile"] = 8 * values + ceilings + 2 * (rotations + shifts)
    report["cases"] = dict(values=values, ceilings=ceilings, rotations=rotations, shifts=shifts)
    return report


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
    result["rejections"] = check_rejections(doc["tests"], tools["frontend"], work)
    result["foldedConstants"] = check_constants(tools["frontend"], work)
    result["widths"] = {str(w): verify_width(w, fixture, tools, checks, work / str(w), memory, lsan)
                        for w in WIDTHS}
    result["checksPerProfile"] = sum(v["checksPerProfile"] for v in result["widths"].values())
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
    with tempfile.TemporaryDirectory(prefix="pome-bit-tests-") as work:
        result = verify(root, checks, args.driver.resolve(), args.koichiro.resolve(), Path(work),
                        memory=args.memory, lsan=args.lsan, checkout=args.llvm_source)
    args.report.write_text(json.dumps(result, sort_keys=True, indent=2) + "\n")
    print("Runtime checks per profile:", result["checksPerProfile"])
    print("Folded constants:", result["foldedConstants"])
    print("Rejected inputs:", sum(map(len, result["rejections"].values())))


if __name__ == "__main__":
    main()
