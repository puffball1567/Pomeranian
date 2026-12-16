#!/usr/bin/env python3
"""Compare the standard text API with handwritten C++20 and optionally an earlier compiler."""

import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import platform
import runpy
import shutil
import sys
import tempfile

sys.dont_write_bytecode = True
from cost_build import FLAGS, build
from native_parity import run
from text_order import linked_code, study
from text_cost import OPS, SIZES, heap_profile, paired_timing, verify


ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / "examples/text-cost"
CHECKS = runpy.run_path(str(ROOT / "scripts/verify-bootstrap.py"))


def emit_and_check(args, work):
    tools = {"koichiro": args.koichiro.resolve(), "cxx": Path(shutil.which("clang++"))}
    units = {"cpp": FIXTURE / "reference.cpp", "runner": FIXTURE / "runner.cpp"}
    if args.order_study:
        units["direct"] = FIXTURE / "direct.cpp"
    source = FIXTURE / "kernels.pome"
    for label, driver in (("pome", args.driver), ("baseline", args.baseline)):
        if driver is None:
            continue
        tools[label] = driver.resolve()
        frontend = tools[label].parent / "pomeranian-frontend"
        tools[label + "Frontend"] = frontend
        units[label] = work / (label + ".cpp")
        header = work / ("kernels.hpp" if label == "pome" else "baseline.hpp")
        for path, flags in ((header, ["-header"]), (units[label], [])):
            run([tools[label], "emit", "-frontend", frontend, "-koichiro", tools["koichiro"],
                 "-library", "text_cost", *flags, "-o", path, source], work)
        if header.read_bytes() != (work / "kernels.hpp").read_bytes():
            raise ValueError("baseline has a different public interface")
    scope = {k: CHECKS["gate"](tools["koichiro"], src, [work], work) for k, src in units.items()}
    files = [source, work / "kernels.hpp", *units.values(), Path(__file__)]
    files += [ROOT / "scripts" / name for name in ("text_cost.py", "text_order.py", "cost_build.py", "api_cost.py",
                                                   "native_parity.py", "verify-bootstrap.py")]
    result = {"koichiro": scope, "compileFlags": FLAGS, "architecture": platform.machine(),
              "sourceSHA256": {p.name: CHECKS["digest"](p) for p in files},
              "toolSHA256": {k: CHECKS["digest"](p) for k, p in tools.items()},
              "versions": {k: run([tools[k], "--version"], work).splitlines()[0]
                           for k in ("koichiro", "cxx")}}
    if args.heap or args.memory:
        result["versions"]["valgrind"] = run(["valgrind", "--version"], work).strip()
    return tools, units, result


def measure(args, work):
    tools, units, result = emit_and_check(args, work)
    profiles = {"O0": ["-O0"], "O2": ["-O2", "-DNDEBUG"]}
    if args.memory:
        profiles["asan-ubsan"] = ["-O2", "-fsanitize=address,undefined", "-fno-sanitize-recover=all"]
    if args.lsan:
        profiles["lsan"] = ["-O2", "-fsanitize=leak"]
    result["profiles"] = profiles
    for mode, flags in profiles.items():
        _, binaries = build(tools["cxx"], units, work, mode, flags)
        for binary in binaries.values():
            result["verified"] = verify(run([binary], work, "verify 0 0\n"))
        if mode == "O2":
            release = binaries
            if args.memory:
                for binary in binaries.values():
                    verify(run(["valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full",
                                "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary],
                               work, "verify 0 0\n"))
                result["memcheck"] = "passed"
    if args.heap:
        with ThreadPoolExecutor(max_workers=3) as pool:
            tasks = {(op, n, k): pool.submit(heap_profile, binary, work, op, n)
                     for op in OPS for n in SIZES for k, binary in release.items()}
            result["heap"] = {op: {n: {k: tasks[op, n, k].result() for k in release}
                                   for n in SIZES} for op in OPS}
    result["cpuModel"] = next(line.split(":", 1)[1].strip()
                              for line in Path("/proc/cpuinfo").read_text().splitlines()
                              if line.startswith("model name"))
    if args.order_study:
        result["linkedCode"] = linked_code(release, work)
        result["orderStudy"] = study(release, work, args.cpu)
    else:
        result["timing"] = paired_timing(release, work, args.cpu, 12)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--baseline", type=Path, help="earlier pomec with adjacent pomeranian-frontend")
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--cpu", type=int, default=min(os.sched_getaffinity(0)))
    parser.add_argument("--order-study", action="store_true",
                        help="measure balanced two-way comparisons and an identical-binary control")
    parser.add_argument("--heap", action="store_true", help="measure allocation deltas with DHAT")
    parser.add_argument("--memory", action="store_true", help="run ASan, UBSan and Memcheck")
    parser.add_argument("--lsan", action="store_true", help="run standalone LeakSanitizer")
    args = parser.parse_args()
    if args.cpu not in os.sched_getaffinity(0):
        parser.error("CPU outside the available affinity mask")
    with tempfile.TemporaryDirectory(prefix="pome-text-cost-") as temp:
        result = measure(args, Path(temp).resolve())
    args.report.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
