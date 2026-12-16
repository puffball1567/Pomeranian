#!/usr/bin/env python3
"""Compare isolated vector operations and check the boxed-array source contracts."""

import argparse
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile

sys.dont_write_bytecode = True
from cost_build import FLAGS
from native_parity import run
from native_parity_code import compare_code

ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / "examples/scalar-ranges"
SPEC = importlib.util.spec_from_file_location("bootstrap_checks", ROOT / "scripts/verify-bootstrap.py")
checks = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(checks)
checks.AXES += ("references",)


def check_contracts(command, work):
    source = work / "operation.pome"
    template = """export c function check(x: uint64_t, y: uint64_t): uint64_t {
  let a: Array<Box<uint64_t>> = [box(x)];
  let b: Array<Box<uint64_t>> = [box(y)];
  const word: CppPtr<uint64_t> = new uint64_t(y);
  OPERATION
  delete word;
  return x;
}
"""
    invalid = {
        "readonly-left": ("a.swap(b)", "a", "cannot become mutable"),
        "readonly-right": ("a.swap(b)", "b", "cannot become mutable"),
        "different-type": ("a.swap(b)", "bool", "matching Array<Box<T>>"),
        "scalar": ("a.swap(y)", "", "matching Array<Box<T>>"),
        "void": ("const value = a.swap(b)", "", "void call cannot be used as a value"),
        "empty-arity": ("a.empty(0)", "", "argument count"),
        "range-arity": ("a.transferRange(b, x)", "", "argument count"),
        "transfer-source": ("a.transfer(b, x)", "b", "cannot become mutable"),
        "transfer-target": ("a.transferAll(b)", "a", "cannot become mutable"),
        "exchange-source": ("a.exchange(b, 0, 1)", "b", "cannot become mutable"),
        "fallback-index": ("const r = a.readOr(false, x)", "", "sequence index must be"),
        "fallback-type": ('const r = a.atOr(0, "wrong")', "", "sequence fallback must match"),
        "fallback-alias": ("const r = a.atOr(1, a.pop().value)", "", "ownership alias"),
    }
    for case, (operation, variant, message) in invalid.items():
        program = template.replace("OPERATION", operation + ";")
        if variant == "bool":
            program = program.replace("Box<uint64_t>> = [box(y)]", "Box<boolean>> = [box(true)]")
        elif variant:
            program = program.replace("let " + variant, "const " + variant)
        source.write_text(program)
        output = work / (case + ".cpp")
        result = checks.invoke([*command, "-o", output, source], cwd=work)
        if result.returncode != 1 or message not in result.stderr or output.exists():
            raise RuntimeError(f"{case} failed its rejection check: {result.stderr}")

    methods = []
    for name, args in (("transfer", "b, x"), ("transferAll", "b"),
                       ("transferRange", "b, x, y"), ("exchange", "b, x, y")):
        builtin = "arrayBox" + name[0].upper() + name[1:]
        outputs = []
        for call in (f"a.{name}({args})", f"{builtin}(a, {args})"):
            source.write_text(template.replace("OPERATION", call + ";"))
            output = work / f"operation-{len(outputs)}.cpp"
            run([*command, "-o", output, source], work)
            outputs.append(output.read_bytes())
        if outputs[0] != outputs[1]:
            raise RuntimeError(f"{name} and {builtin} produced different C++")
        methods.append(name)
    return {"rejections": list(invalid), "sameCppAsBuiltin": methods}


def verify(driver, checker, work):
    tools = {"driver": driver, "frontend": driver.parent / "pomeranian-frontend",
             "koichiro": checker}
    command = [driver, "emit", "-frontend", tools["frontend"], "-koichiro", checker,
               "-library", "storage"]
    contracts = check_contracts(command, work)
    example = FIXTURE / "fallback.pome"
    trace = run([driver, "run", "-frontend", tools["frontend"], "-koichiro", checker,
                 "-cxx", "clang++", "-O", "2", example], work)
    if trace != "10\n-1\n91\n10\n-1\n92\n150\n":
        raise RuntimeError(f"unexpected Box fallback evaluation order or result: {trace!r}")
    contracts["fallbackTrace"] = trace.splitlines()
    source = FIXTURE / "storage.pome"
    generated = work / "storage.cpp"
    run([*command, "-o", generated, source], work)
    units = {"pome": FIXTURE / "storage-probe.cpp", "cpp": FIXTURE / "storage-reference.cpp",
             "checked": FIXTURE / "checked-read-reference.cpp"}
    scope = {key: checks.gate(checker, path, [work], work) for key, path in units.items()}
    results = {}
    guarded = {}
    flags = [*FLAGS, "-O2", "-DNDEBUG"]
    for compiler in ("clang++", "g++"):
        tools[compiler] = Path(shutil.which(compiler))
        objects = {}
        for key, path in units.items():
            obj = work / f"{compiler}-{key}.o"
            run([compiler, *flags, "-I", work, "-c", path, "-o", obj], work)
            objects[key] = obj
        results[compiler] = compare_code(objects, ("swapStorage", "isEmpty", "swapElements",
                                                   "exchangeElements", "readDefault", "relativeDefault"))
        guarded[compiler] = compare_code({"pome": objects["pome"], "cpp": objects["checked"]},
                                         ("readDefault", "relativeDefault"))
    return {"scope": scope, "flags": flags, "machineCode": results, "checkedReads": guarded, **contracts,
            "toolSHA256": {k: checks.digest(v) for k, v in tools.items()},
            "sourceSHA256": {p.name: checks.digest(p) for p in
                             [*units.values(), source, generated, example, Path(__file__)]}}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", required=True, type=Path)
    parser.add_argument("--koichiro", required=True, type=Path)
    parser.add_argument("--report", required=True, type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pome-storage-") as directory:
        report = verify(args.driver.resolve(), args.koichiro.resolve(), Path(directory))
    args.report.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    for compiler, rows in report["machineCode"].items():
        for name, row in rows.items():
            print(compiler, name, row["bodyBytes"], "equal" if row["bodyEqual"] else "different or unresolved")
