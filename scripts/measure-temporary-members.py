#!/usr/bin/env python3
"""Compare generated and handwritten C++ on a single Linux CPU."""

import argparse
import importlib.util
import itertools
import json
import math
import os
import shutil
from pathlib import Path
from statistics import geometric_mean, median
import subprocess
import sys
import tempfile

sys.dont_write_bytecode = True
import probe_report

SCRIPTS = Path(__file__).resolve().parent
FLAGS = ["-std=c++20", "-O2"]
FIXTURE = SCRIPTS.parent / "internal/cppfrontendtest/testdata/temporary_members"
SCALAR = SCRIPTS / "benchmarks/scalar"
WORKLOADS = {
    # Fixture, Pomeranian entry, second argument passed by the timed caller.
    "temporary-members": (FIXTURE, "Evaluate", "bits"),
    "signed-shift": (SCALAR, "Shift", "bits & 63"),
    "scalar-array": (SCALAR, "Evaluate", "bits & 127"),
    "matrix": (SCRIPTS / "benchmarks/matrix", "Evaluate", "bits"),
    "array-fields": (SCRIPTS / "benchmarks/array-fields", "Evaluate", "bits"),
    "record-fields": (SCRIPTS / "benchmarks/record-fields", "Evaluate", "bits"),
}
spec = importlib.util.spec_from_file_location("bootstrap", SCRIPTS / "verify-bootstrap.py")
checks = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checks)
checks.AXES += ("references",)


def compile_unit(args, work, source):
    checks.gate(args.koichiro.resolve(), source, [], work)
    obj = work / (source.stem + ".o")
    subprocess.run([args.cxx, *FLAGS, "-c", source, "-o", obj], check=True)
    return obj


def make_probe(args, work, name, driver):
    unit = work / (name + ".cpp")
    fixture, entry, count = WORKLOADS[args.workload]
    if driver is None:
        text = (fixture / "reference.cpp").read_text()
        symbol = entry.lower()
        if fixture == FIXTURE:
            signature = "std::int64_t evaluate(std::int64_t x, std::uint64_t bits)"
            if text.count(signature + " {") != 1:
                raise RuntimeError("unexpected handwritten evaluation signature")
            text = text.replace(signature + " {", "static " + signature + " noexcept {")
    else:
        source = fixture / "main.pome"
        kir = json.loads(subprocess.check_output([args.frontend], input=source.read_bytes()))
        symbol, = [f["symbol"] for f in kir["functions"] if f["name"] == entry]
        subprocess.run([driver, "emit", "-frontend", args.frontend, "-koichiro", args.koichiro,
                        "-o", unit, source], check=True, stdout=sys.stderr)
        text = unit.read_text()
        if "// @refcheck file" not in text.splitlines():
            text = "// @refcheck file\n" + text
    unit.write_text(text + '\nextern "C" std::int64_t probe(std::int64_t x, std::uint64_t bits) noexcept {\n'
                    + '  return ' + symbol + '(x, ' + count + ');\n}\n')
    return compile_unit(args, work, unit)


def bind_probe(work, obj, side):
    # Hide exported result functions so two generated objects can coexist.
    symbols = subprocess.check_output(["nm", "-g", "--defined-only", obj], text=True)
    local = ["--localize-symbol=" + row.split()[-1] for row in symbols.splitlines()
             if " T " in row and row.split()[-1] != "probe"]
    output = work / (side + ".o")
    subprocess.run(["objcopy", "--redefine-sym", "probe=" + side, *local, obj, output], check=True)
    return output


def compare(args, work, main, a, b):
    for swapped in (False, True):
        left, right = (b, a) if swapped else (a, b)
        objects = [bind_probe(work, left, "left"), bind_probe(work, right, "right")]
        for order in (1, -1):
            binary = work / "measure"
            subprocess.run([args.cxx, main, *objects[::order], "-o", binary], check=True)
            data = subprocess.check_output([binary], text=True)
            samples = [list(map(float, line.split())) for line in data.splitlines()]
            if len(samples) != 12 or any(len(s) != 4 or any(not math.isfinite(x) or x <= 0 for x in s)
                                         for s in samples):
                raise RuntimeError("incomplete timing samples")
            x, y, cx, cy = zip(*samples)
            if swapped:
                x, y, cx, cy = y, x, cy, cx
            row = {"driverLeft": left.stem, "linkedFirst": (left if order == 1 else right).stem,
                   "elapsedRatio": median(j / i for i, j in zip(x, y)),
                   "cpuRatio": median(j / i for i, j in zip(cx, cy))}
            if args.report:
                row["samplesNsPerCall"] = {"elapsedA": x, "elapsedB": y, "cpuA": cx, "cpuB": cy}
            yield row


def balanced_ratios(rows):
    # Each implementation occupies each caller position and link position
    # equally. Reciprocal multiplicative biases cancel in the geometric mean.
    positions = {(row["driverLeft"], row["linkedFirst"]) for row in rows}
    drivers = {row["driverLeft"] for row in rows}
    if len(rows) != 4 or len(drivers) != 2 or positions != set(itertools.product(drivers, repeat=2)):
        raise ValueError("expected all four caller and link positions")
    return {key: geometric_mean(row[key] for row in rows) for key in ("elapsedRatio", "cpuRatio")}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--previous-driver", type=Path)
    parser.add_argument("--frontend", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--cxx", default="clang++")
    parser.add_argument("--workload", choices=WORKLOADS, default="temporary-members")
    parser.add_argument("--control", action="store_true",
                        help="also compare two copies of the current object to measure position bias")
    parser.add_argument("--cpu", type=int)
    parser.add_argument("--report", type=Path,
                        help="save build identities, paired samples and ratios to a new JSON file")
    args = parser.parse_args()
    if args.report and args.report.exists():
        parser.error("report already exists, choose a new path")
    cpus = os.sched_getaffinity(0)
    cpu = max(cpus) if args.cpu is None else args.cpu
    if cpu not in cpus:
        parser.error("CPU outside the allowed affinity set")
    drivers = {"handwritten": None}
    if args.previous_driver:
        drivers["previous"] = args.previous_driver
    drivers["current"] = args.driver
    with tempfile.TemporaryDirectory(prefix="pome-members-") as directory:
        work = Path(directory).resolve()
        timer_source = SCRIPTS / "benchmarks/temporary_members.cpp"
        timer = compile_unit(args, work, timer_source)
        probes = [make_probe(args, work, name, path) for name, path in drivers.items()]
        if args.report:
            build = probe_report.identity(args, WORKLOADS[args.workload][0], timer_source, probes, FLAGS)
        os.sched_setaffinity(0, {cpu})
        ratios = {b.stem + "/" + a.stem: list(compare(args, work, timer, a, b))
                  for a, b in itertools.combinations(probes, 2)}
        if args.control:
            current = work / "current.o"
            copy = work / "control.o"
            shutil.copyfile(current, copy)
            ratios["control/current"] = list(compare(args, work, timer, current, copy))
        balanced = {key: balanced_ratios(rows) for key, rows in ratios.items()}
        data = {"cpu": cpu, "compiler": Path(args.cxx).name, "workload": args.workload,
                "balanced": balanced, "ratios": ratios}
        if args.report:
            with args.report.open("x") as report:
                json.dump({**data, "build": build}, report, indent=2)
                report.write("\n")
        print(json.dumps(data, indent=2))


if __name__ == "__main__":
    main()
