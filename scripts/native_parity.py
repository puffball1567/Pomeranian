"""Compare generated code with C++20, and actual C imports with C17."""

import hashlib
import json
import os
from pathlib import Path
import random
import re
import shutil
import subprocess

from native_parity_code import compare_code


INPUTS = ("scripts/native_parity.py", "scripts/native_parity_code.py",
          "scripts/native_parity_constants.py",
          "examples/native-parity/kernels.pome", "examples/native-parity/reference.c",
          "examples/native-parity/reference.cpp", "examples/native-parity/expected.cpp",
          "examples/native-parity/c-imports.pome",
          "examples/native-parity/c-bindings.json", "examples/native-parity/c-operations.h",
          "examples/native-parity/c-expected.c")


def validate_inventory(names, source, reference):
    # A missing export must fail even if the shared caller no longer invokes it.
    exports = re.findall(r"^export c function (\w+)\(", source.read_text(), re.MULTILINE)
    if sorted(exports) != sorted(names):
        raise RuntimeError("C ABI header and source exports differ")
    definitions = re.findall(r"^uint(?:32|64)_t (\w+)\(", reference.read_text(), re.MULTILINE)
    if sorted(definitions) != sorted(names):
        raise RuntimeError(f"{reference.name} reference and C ABI header differ")


def verify_c_imports(catalog, undefined):
    """Require the generated object to call each declared C symbol across the link boundary."""
    contracts = [fn["contract"] for lib in catalog["libraries"] for fn in lib["functions"]]
    if not contracts or any(c.get("languageLinkage") != "c" for c in contracts):
        raise RuntimeError("C parity requires explicit C linkage for all imported functions")
    expected = {c["symbol"] for c in contracts}
    actual = set(re.findall(r"^\s*U\s+(\S+)$", undefined, re.MULTILINE))
    if expected - actual:
        raise RuntimeError(f"missing C imports: {sorted(expected - actual)}")
    return sorted(expected)


def input_pairs():
    edges = [0, 1, 2, 3, 7, 8, 9, 10, 15, 16, 31, 32, 33, 63, 64, 65,
             0x55555555, 0xaaaaaaaa, 0x7fffffff, 0x80000000, 0xfffffffe, 0xffffffff,
             1 << 32, (1 << 63) - 1, 1 << 63, (1 << 64) - 1]
    pairs = [(x, y) for x in edges for y in edges]
    rng = random.Random(0x504f4d45)
    pairs.extend((rng.getrandbits(64), rng.getrandbits(64)) for _ in range(2048))
    return pairs


def make_driver(header, source):
    # Only the shared caller is generated. Each reference is handwritten.
    calls = {}
    signatures = {}
    for line in header.read_text().splitlines():
        if not line.endswith(")"):
            continue
        match = re.fullmatch(r"(uint(?:32|64)_t) (\w+)\(\1 p0(, \1 p1)?\)", line)
        if not match:
            raise ValueError(f"unsupported parity declaration: {line}")
        typ, name, second = match.groups()
        args = ", ".join(f"static_cast<{typ}>({v})" for v in ("xy" if second else "x"))
        if name in calls:
            raise ValueError(f"duplicate C ABI function: {name}")
        calls[name] = f"{name}({args})"
        signatures[name] = (32 if typ == "uint32_t" else 64, 2 if second else 1)
    if not calls:
        raise ValueError("no C ABI functions to compare")
    source.write_text("""// @koichiro file
// @spatial file
// @initcheck file
#include "kernels.h"
#include <iostream>
int main() {
    uint64_t x = 0, y = 0;
    while (std::cin >> x >> y) {
        std::cout << """ + " << ' ' << ".join(calls.values()) + r""" << '\n';
    }
}
""")
    return signatures


def distinct_inputs(pairs, signatures):
    # Narrowing and unused second arguments can repeat otherwise unique rows.
    counts = {}
    for width, arity in set(signatures.values()):
        mask = (1 << width) - 1
        counts[width, arity] = len({tuple(v & mask for v in row[:arity]) for row in pairs})
    return {name: counts[sig] for name, sig in signatures.items()}


def run(command, work, stdin=None):
    result = subprocess.run(command, cwd=work, timeout=90, capture_output=True, text=True,
                            input=stdin, env=dict(os.environ, ASAN_OPTIONS="detect_leaks=0:halt_on_error=1",
                                                 UBSAN_OPTIONS="halt_on_error=1", LSAN_OPTIONS="exitcode=23"))
    if result.returncode != 0:
        raise RuntimeError(f"{command[0]} exited {result.returncode}: {result.stderr}")
    return result.stdout


def compare_rows(outputs, pairs, names):
    rows = {k: text.splitlines() for k, text in outputs.items()}
    for k, lines in rows.items():
        if len(lines) != len(pairs):
            raise RuntimeError(f"{k} returned {len(lines)} rows for {len(pairs)} inputs")
    for index, pair in enumerate(pairs):
        values = {k: lines[index].split() for k, lines in rows.items()}
        if any(len(row) != len(names) for row in values.values()):
            raise RuntimeError(f"wrong column count at {pair}")
        for col, name in enumerate(names):
            results = {k: row[col] for k, row in values.items()}
            if len(set(results.values())) != 1:
                raise RuntimeError(f"{name}, inputs {pair}: {results}")


def verify_bit_positions(objects, names, work):
    """Probe every possible first differing bit, in both operand orders, and equality."""
    cases = [(0, 0, 32)]
    for i in range(32):
        cases.extend([(0, 1 << i, i), (1 << i, 0, i)])
    inputs = "".join(f"{x} {y}\n" for x, y, _ in cases)
    columns = {name: names.index(name) for name in ("firstBit", "trailingBit")}
    for label, obj in objects.items():
        rows = run([obj.with_suffix(".exe")], work, inputs).splitlines()
        if len(rows) != len(cases):
            raise RuntimeError(f"{label}: incomplete bit position results")
        for line, (x, y, expected) in zip(rows, cases):
            values = line.split()
            if len(values) != len(names):
                raise RuntimeError(f"{label}: wrong column count at {(x, y)}")
            for name, col in columns.items():
                if values[col] != str(expected):
                    raise RuntimeError(f"{label} {name}{(x, y)}: {values[col]} != {expected}")
    return {"inputs": len(cases), "functions": list(columns), "implementations": sorted(objects)}


def build(work, tools, units, mode, inputs, fixture):
    flags = ["-Wall", "-Wextra", "-Werror", "-I", work, "-I", fixture, "-fno-pie", "-gdwarf-4",
             "-O0" if mode == "O0" else "-O2"]
    if mode == "asan":
        flags.extend(["-fsanitize=address,undefined", "-fno-sanitize-recover=all"])
    if mode == "lsan":
        flags.append("-fsanitize=leak")
    objects = {}
    for name, src in units.items():
        obj = work / f"{name}-{mode}.o"
        cc, std = (tools["cc"], "c17") if src.suffix == ".c" else (tools["cxx"], "c++20")
        run([cc, "-std=" + std, *flags, "-c", src, "-o", obj], work)
        objects[name] = obj
    caller = objects.pop("caller")
    library = objects.pop("imported", None)
    outputs = {}
    for name, obj in objects.items():
        binary = obj.with_suffix(".exe")
        linked = [library] if name == "pome" and library else []
        run([tools["cxx"], *flags, "-no-pie", caller, obj, *linked, "-o", binary], work)
        outputs[name] = run([binary], work, inputs)
    return objects, outputs


def verify_native_parity(root, checks, driver, checker, work, *, memory=False, lsan=False):
    fixture = root / "examples/native-parity"
    report = verify_suite(fixture, checks, driver, checker, work, memory, lsan, c_imports=False)
    c_work = work / "c-imports"
    c_work.mkdir()
    report["cImports"] = verify_suite(fixture, checks, driver, checker, c_work, memory, lsan, c_imports=True)
    return report


def verify_suite(fixture, checks, driver, checker, work, memory, lsan, *, c_imports):
    if not shutil.which("clang++") or (c_imports and not shutil.which("clang")):
        raise RuntimeError("native parity needs clang++ and C imports need clang")
    tools = {"driver": driver, "frontend": driver.parent / "pomeranian-frontend",
             "koichiro": checker, "cxx": Path(shutil.which("clang++"))}
    reference = "c" if c_imports else "cpp"
    source = fixture / ("c-imports.pome" if c_imports else "kernels.pome")
    units = {reference: fixture / ("c-expected.c" if c_imports else "reference.cpp"),
             "pome": work / "generated.cpp", "caller": work / "caller.cpp"}
    extra, bindings = [], []
    if c_imports:
        tools["cc"] = Path(shutil.which("clang"))
        units["imported"] = fixture / "reference.c"
        catalog = fixture / "c-bindings.json"
        extra = [catalog, fixture / "c-operations.h"]
        bindings = ["-cpp-bindings", catalog]
    else:
        # Keep the independent C++ algorithms out of the machine-code comparison.
        units["cppExpected"] = fixture / "expected.cpp"
    header = work / "kernels.h"
    for out, options in ((header, ["-cabi-header"]), (units["pome"], [])):
        run([driver, "emit", "-frontend", tools["frontend"], "-koichiro", checker,
             "-library", "parity", *bindings, *options, "-o", out, source], work)
    signatures = make_driver(header, units["caller"])
    names = list(signatures)
    validate_inventory(names, source, units[reference])
    baseline_label = "c" if c_imports else "cppExpected"
    if not c_imports:
        validate_inventory(names, source, units[baseline_label])
    gates = {k: checks.gate(checker, src, [work, fixture], work, standard="c17" if src.suffix == ".c" else "c++20")
             for k, src in units.items()}
    pairs = input_pairs()
    inputs = "".join(f"{x} {y}\n" for x, y in pairs)
    report = {"schemaVersion": 2, "reference": reference, "inputs": len(pairs), "functions": names, "koichiro": gates,
              "toolSHA256": {k: checks.digest(v) for k, v in tools.items()},
              "versions": {k: run([tools[k], "--version"], work).splitlines()[0]
                           for k in ("koichiro", "cc", "cxx") if k in tools},
              "sourceSHA256": {p.name: checks.digest(p) for p in [source, header, *units.values(), *extra]},
              "comparisons": {}}
    report["resultBaseline"] = units[baseline_label].name
    report["distinctInputs"] = distinct_inputs(pairs, signatures)
    report["inputSHA256"] = hashlib.sha256(inputs.encode()).hexdigest()
    baseline = None
    modes = ["O0", "O2"] + (["asan"] if memory else []) + (["lsan"] if lsan else [])
    for mode in modes:
        objects, outputs = build(work, tools, units, mode, inputs, fixture)
        if baseline is None:
            baseline = outputs[baseline_label]
            report["outputSHA256"] = hashlib.sha256(baseline.encode()).hexdigest()
        compare_rows({**outputs, baseline_label + "-O0": baseline}, pairs, names)
        report["comparisons"][mode] = len(names) * len(pairs)
        if mode == "O2":
            # A separately linked C call and independent arithmetic have different bodies.
            if c_imports:
                undefined = run(["nm", "-u", objects["pome"]], work)
                report["importedSymbols"] = verify_c_imports(json.loads(catalog.read_text()), undefined)
            else:
                report["machineCodeReference"] = units[reference].name
                report["machineCode"] = compare_code(objects, names)
                report["bitPositionsO2"] = verify_bit_positions(objects, names, work)
            if memory:
                checked = run(["valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full",
                               "--show-leak-kinds=all", "--errors-for-leak-kinds=all",
                               objects["pome"].with_suffix(".exe")], work, inputs)
                compare_rows({"valgrind": checked, baseline_label + "-O0": baseline}, pairs, names)
                report["comparisons"]["valgrind"] = len(names) * len(pairs)
    return report
