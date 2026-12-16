"""Track LLVM source provenance and validate bit diagnostics and constant folding."""

import hashlib
import json
from pathlib import Path
import subprocess


WIDTHS = (8, 16, 32, 64)


def inventory(fixture, checkout=None):
    document = json.loads((fixture / "tests.json").read_text())
    rows = document["tests"]
    if not rows or any(len({row[key] for row in rows}) != len(rows) for key in ("source", "operation")):
        raise ValueError("empty or duplicate LLVM test inventory")
    if checkout:
        for row in rows:
            source = Path(checkout) / row["source"]
            if hashlib.sha256(source.read_bytes()).hexdigest() != row["sha256"]:
                raise ValueError(f"LLVM source changed: {source}")
    return document


def check_rejections(rows, frontend, work):
    rejected = {}
    for row in rows:
        op = row["operation"]
        if op == "<< >>":
            cases = [("uint32_t", f"uint32_t(1) {shift} -1") for shift in ("<<", ">>")]
        else:
            count = ", 1" if op in ("rotateLeft", "rotateRight") else ""
            cases = [("int64_t", f"{op}({arg}{count})") for arg in ("int32_t(-1)", "true")]
        for typ, expr in cases:
            text = f"const invalid: {typ} = {expr}; function result(): int64_t {{ return 0; }}"
            result = subprocess.run([frontend], cwd=work, input=text, text=True, capture_output=True, timeout=10)
            if result.returncode <= 0 or result.stdout or row["diagnostic"] not in result.stderr:
                raise RuntimeError(f"unexpected diagnostic for {expr}: {result.stderr}")
            rejected.setdefault(op, []).append(expr)
    return rejected


def constant_cases(width):
    typ = f"uint{width}_t"
    mask = (1 << width) - 1
    for x in (0, 1, 3, mask, mask - 1, mask - 3, 1 << (width - 1), mask >> 1):
        bits = f"{x:0{width}b}"
        for op, expected in [
            ("popcount", bits.count("1")),
            ("countLeadingZeros", width - len(bits.lstrip("0"))),
            ("countTrailingZeros", width - len(bits.rstrip("0"))),
            ("countLeadingOnes", width - len(bits.lstrip("1"))),
            ("countTrailingOnes", width - len(bits.rstrip("1"))),
        ]:
            yield "int64_t", f"{op}({typ}({x}))", expected
    # Oversized shifts have a defined Pomeranian result. Never evaluate these in C++.
    for op in ("<<", ">>"):
        yield typ, f"{typ}({mask}) {op} {width}", 0


def check_constants(frontend, work):
    code, expected = [], {}
    for width in WIDTHS:
        for typ, expr, value in constant_cases(width):
            name = f"probe{len(expected)}"
            code.append(f"const C{name}: {typ} = {expr};")
            code.append(f"function {name}(): {typ} {{ return C{name}; }}")
            expected[name] = (expr, str(value))
    code.append("function result(): int64_t { return 0; }")
    result = subprocess.run([frontend], cwd=work, input="\n".join(code), capture_output=True,
                            text=True, timeout=20, check=True)
    functions = {f["name"]: f for f in json.loads(result.stdout)["functions"]}
    for name, (expr, value) in expected.items():
        folded = functions[name]["body"][0]["value"]
        if folded["op"] != "constant" or folded["value"] != value:
            raise RuntimeError(f"{expr} should fold to {value}, got {folded}")
    return len(expected)
