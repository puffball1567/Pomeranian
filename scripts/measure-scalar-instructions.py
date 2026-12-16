#!/usr/bin/env python3
"""Compare generated and handwritten scalar kernels with Callgrind on Linux."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import tempfile

from cost_build import FLAGS, build
from native_parity import compare_rows, input_pairs, run, validate_inventory
from scalar_lifetime_cases import SUITES as SCALAR_SUITES

ROOT = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location("bootstrap", ROOT / "scripts/verify-bootstrap.py")
checks = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(checks)
checks.AXES += ("references",)


def expected_intervals(x, y):
    def signed(value):
        return value if value < 1 << 63 else value - (1 << 64)

    mask = (1 << 64) - 1
    values = [x, y, (x + y) & mask]
    selected = values[signed(x):signed(y)]
    first = selected[0] if selected else 0
    return f"{(len(values) - len(selected) + first) & mask} {(len(selected) + first) & mask}\n"


# Keep additional measurement fixtures separate from the fixed regression inventory.
SUITES = {**SCALAR_SUITES, "intervals": (("extractInterval", "sliceInterval"), expected_intervals)}


def instructions(path):
    # Callgrind can omit zero-valued trailing counters.
    fields = {}
    for line in path.read_text().splitlines():
        if line.startswith(("events:", "totals:")):
            name, values = line.split(":", 1)
            if name in fields:
                raise ValueError(f"unexpected multiple profiles in {path.name}")
            fields[name] = values.split()
    counts = dict(zip(fields["events"], map(int, fields["totals"])))
    if counts.get("Ir", 0) <= 0:
        raise ValueError(f"no instructions collected in {path.name}")
    return counts["Ir"]


def measure(args, work):
    names, expected = SUITES[args.suite]
    if len(set(args.kernel)) != len(args.kernel) or not set(args.kernel) <= set(names):
        raise ValueError(f"select distinct kernel names from {names}")
    fixture = ROOT / "examples" / ("scalar-" + args.suite)
    source = fixture / "kernels.pome"
    units = {"cpp": fixture / "reference.cpp", "runner": fixture / "runner.cpp"}
    validate_inventory(names, source, units["cpp"])
    tools = {"driver": args.driver.resolve(), "frontend": args.driver.resolve().parent / "pomeranian-frontend",
             "koichiro": args.koichiro.resolve(), "cxx": Path(shutil.which(args.cxx)),
             "valgrind": Path(shutil.which("valgrind"))}
    builds = {"pome": tools["driver"]}
    if args.before:
        tools["before"] = builds["before"] = args.before.resolve()
    header = work / "kernels.h"
    for label, driver in builds.items():
        command = [driver, "emit", "-frontend", tools["frontend"], "-koichiro", tools["koichiro"],
                   "-library", "scalar_lifetimes"]
        candidate = work / (label + ".h")
        run([*command, "-cabi-header", "-o", candidate, source], work)
        if header.exists() and header.read_bytes() != candidate.read_bytes():
            raise ValueError("driver builds produced different C interfaces")
        candidate.replace(header)
        units[label] = work / (label + ".cpp")
        run([*command, "-o", units[label], source], work)
    scope = {k: checks.gate(tools["koichiro"], unit, [work], work) for k, unit in units.items()}
    flags = ["-O2", "-DNDEBUG"]
    if args.retain_allocations:
        flags.append("-fno-builtin")
    objects, binaries = build(tools["cxx"], units, work, "O2", flags)
    pairs = input_pairs()
    stdin = "".join(f"{x} {y}\n" for x, y in pairs)
    oracle = "".join(expected(x, y) for x, y in pairs)
    sizes = {label: int(run(["size", obj], work).splitlines()[-1].split()[0])
             for label, obj in objects.items()}
    results = {}
    for kernel in args.kernel:
        outputs = {"expected": oracle}
        counts = {}
        for label, binary in binaries.items():
            profile = work / f"{kernel}-{label}.out"
            outputs[label] = run([tools["valgrind"], "--tool=callgrind", "--collect-atstart=no",
                                  "--toggle-collect=" + kernel, "--callgrind-out-file=" + str(profile),
                                  binary], work, stdin)
            counts[label] = instructions(profile)
        compare_rows(outputs, pairs, names)
        results[kernel] = counts
        print(kernel, counts, flush=True)
    return {"suite": args.suite, "callsPerKernel": len(pairs), "instructions": results,
            "gnuSizeText": sizes, "compileFlags": [*FLAGS, *flags], "koichiro": scope,
            "inputSHA256": hashlib.sha256(stdin.encode()).hexdigest(),
            "expectedSHA256": hashlib.sha256(oracle.encode()).hexdigest(),
            "versions": {k: run([tools[k], "--version"], work).splitlines()[0]
                         for k in ("cxx", "koichiro", "valgrind")},
            "toolSHA256": {k: checks.digest(v) for k, v in tools.items()},
            "sourceSHA256": {p.name: checks.digest(p) for p in
                             [source, header, *units.values(), Path(__file__), ROOT / "scripts/cost_build.py",
                              ROOT / "scripts/native_parity.py", ROOT / "scripts/scalar_lifetime_cases.py",
                              ROOT / "scripts/verify-bootstrap.py"]}}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--before", type=Path, help="previous driver to run with the same frontend")
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--cxx", default="clang++")
    parser.add_argument("--suite", choices=SUITES, required=True)
    parser.add_argument("--retain-allocations", action="store_true", help="compile with -fno-builtin")
    parser.add_argument("--kernel", action="append", required=True)
    parser.add_argument("--report", type=Path, required=True)
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pome-instructions-") as scratch:
        result = measure(options, Path(scratch))
    options.report.write_text(json.dumps(result, indent=2, sort_keys=True) + "\n")
