#!/usr/bin/env python3
"""Measure selected Pomeranian APIs against handwritten C++20 on Linux x86-64."""

import argparse
import importlib.util
import json
import os
from pathlib import Path
import platform
import shutil
import sys
import tempfile

sys.dont_write_bytecode = True
from api_cost import (NAMES, allocation_elision, heap_profile, paired_timing,
                      require_elision, require_retained, validate_output)
from cost_build import FLAGS, build
from native_parity import run
from native_parity_code import compare_code


ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / "examples/api-cost"
spec = importlib.util.spec_from_file_location("bootstrap", ROOT / "scripts/verify-bootstrap.py")
CHECKS = importlib.util.module_from_spec(spec)
spec.loader.exec_module(CHECKS)
CHECKS.AXES += ("references",)


def emit_and_check(tools, work):
    program = FIXTURE / "kernels.pome"
    units = {"pome": work / "generated.cpp", "cpp": FIXTURE / "reference.cpp",
             "runner": FIXTURE / "runner.cpp"}
    header = work / "kernels.h"
    for output, flags in ((header, ["-cabi-header"]), (units["pome"], [])):
        run([tools["driver"], "emit", "-frontend", tools["frontend"], "-koichiro",
             tools["koichiro"], "-library", "api_cost", *flags, "-o", output, program], work)
    scope = {k: CHECKS.gate(tools["koichiro"], src, [work], work) for k, src in units.items()}
    files = [program, header, *units.values(), Path(__file__), ROOT / "scripts/api_cost.py",
             ROOT / "scripts/cost_build.py", ROOT / "scripts/native_parity_code.py",
             ROOT / "scripts/native_parity.py", ROOT / "scripts/verify-bootstrap.py"]
    return units, {"koichiro": scope, "sourceSHA256": {p.name: CHECKS.digest(p) for p in files}}


def measure(args, work):
    tools = {"driver": args.driver.resolve(), "frontend": args.driver.resolve().parent / "pomeranian-frontend",
             "koichiro": args.koichiro.resolve(), "cxx": Path(shutil.which("clang++"))}
    units, result = emit_and_check(tools, work)
    modes = {"O0": ["-O0"], "O2": ["-O2", "-DNDEBUG"]}
    diagnostic = ["-O2"]
    if args.retained:
        diagnostic.append("-fno-builtin")
        modes["retained"] = [*diagnostic, "-DNDEBUG"]
    if args.memory:
        modes["asan-ubsan"] = [*diagnostic, "-fsanitize=address,undefined", "-fno-sanitize-recover=all"]
    if args.lsan:
        modes["lsan"] = [*diagnostic, "-fsanitize=leak"]
    result.update(toolSHA256={k: CHECKS.digest(p) for k, p in tools.items()},
                  versions={k: run([tools[k], "--version"], work).splitlines()[0] for k in ("koichiro", "cxx")},
                  architecture=platform.machine(), compileFlags=FLAGS, profiles=modes)
    if args.heap or args.memory:
        result["versions"]["valgrind"] = run(["valgrind", "--version"], work).strip()
    if args.heap:
        result["heap"] = {}
    for mode, flags in modes.items():
        objects, binaries = build(tools["cxx"], units, work, mode, flags)
        for label, binary in binaries.items():
            values = validate_output(run([binary], work, "verify 1\n"))
            if values != result.setdefault("verified", values):
                raise RuntimeError(f"input or result mismatch for {label} at {mode}")
        if mode in ("O2", "retained"):
            if mode == "O2":
                release = binaries
                result["machineCode"] = compare_code(objects, NAMES)
            else:
                retained = binaries
                result["retainedMachineCode"] = compare_code(objects, NAMES)
            if args.memory:
                for binary in binaries.values():
                    out = run(["valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full",
                               "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary], work, "verify 1\n")
                    if validate_output(out) != result["verified"]:
                        raise RuntimeError("Valgrind result mismatch")
                result.setdefault("memcheck", {})[mode] = "passed"
        if args.heap and mode in ("O0", "O2", "retained"):
            result["heap"][mode] = {k: heap_profile(v, work, values["checksums"]) for k, v in binaries.items()}
    if args.heap:
        result["allocationElision"] = {
            name: allocation_elision(result["machineCode"], result["heap"], name)
            for name in ("boxTotal", "rawTotal")
        }
    if args.require_elision:
        require_elision(result)
    if args.retained:
        require_retained(result["heap"]["retained"])
        result["retainedTiming"] = paired_timing(retained, work, result["verified"]["checksums"],
                                                 args.samples, args.repeats, args.cpu)
    result["cpuModel"] = next(line.split(":", 1)[1].strip()
                              for line in Path("/proc/cpuinfo").read_text().splitlines()
                              if line.startswith("model name"))
    result["timing"] = paired_timing(release, work, result["verified"]["checksums"],
                                     args.samples, args.repeats, args.cpu)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--samples", type=int, default=12, help="even number of paired batches per operation")
    parser.add_argument("--repeats", type=int, default=2048, help="passes over all inputs per timed batch")
    parser.add_argument("--cpu", type=int, default=min(os.sched_getaffinity(0)))
    parser.add_argument("--heap", action="store_true", help="measure heap use with Valgrind DHAT")
    parser.add_argument("--memory", action="store_true", help="also run ASan, UBSan and Memcheck")
    parser.add_argument("--lsan", action="store_true", help="run standalone LSan outside ptrace")
    parser.add_argument("--require-elision", action="store_true",
                        help="check release heap counts and Box and raw pointer code against value addition (implies --heap)")
    parser.add_argument("--retained", action="store_true",
                        help="also time -O2 -fno-builtin and require one allocation per owner via DHAT")
    args = parser.parse_args()
    args.heap |= args.require_elision or args.retained
    with tempfile.TemporaryDirectory(prefix="pome-cost-") as scratch:
        result = measure(args, Path(scratch))
    args.report.write_text(json.dumps(result, indent=2, sort_keys=True) + "\n")
    for label in ("timing", "retainedTiming"):
        for name, stats in result.get(label, {}).get("kernels", {}).items():
            times = stats["medianNsPerCall"]
            print(f"{label} {name}  Pomeranian {times['pome']:.3f} ns  C++ {times['cpp']:.3f} ns  "
                  f"paired ratio {stats['medianPairedRatio']:.3f}")


if __name__ == "__main__":
    main()
