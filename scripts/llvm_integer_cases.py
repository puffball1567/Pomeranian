"""Fixed-width integer matrices for Pomeranian and the C++20 comparison utilities."""

from itertools import product
import json
import operator
import subprocess


TYPES = tuple(f"{prefix}{bits}_t" for bits in (8, 16, 32, 64) for prefix in ("int", "uint"))
OPS = {"cmpEqual": operator.eq, "cmpNotEqual": operator.ne, "cmpLess": operator.lt,
       "cmpLessEqual": operator.le, "cmpGreater": operator.gt, "cmpGreaterEqual": operator.ge}


def write_pairs(fixture, work):
    source = (fixture / "pairs.pome").read_text()
    calls = []
    for index, (a, b) in enumerate(product(TYPES, repeat=2)):
        name = f"pair{index}"
        source += (f"\nexport c function {name}(x: {a}, y: {b}): int64_t "
                   f"{{ return predicates<{a}, {b}>(x, y); }}\n")
        calls.append(f"  if (!check({name}, count)) return {index + 1};")
    (work / "cases.inc").write_text("\n".join(calls) + "\n")
    program = work / "pairs.pome"
    program.write_text(source)
    return program


def invalid_cases():
    for op in OPS:
        for bad in ("true", "1.5"):
            yield f"{op}({bad}, 0)", "integer comparison"
            yield f"{op}(0, {bad})", "integer comparison"
        yield f"{op}(1)", "integer comparison"
        yield f"{op}<int32_t>(0, 1)", "integer comparison"
    for expr in ("fitsInteger<bool>(1)", "fitsInteger<double>(1)", "fitsInteger<uint8_t>(true)",
                 "fitsInteger<int8_t>(1.5)", "fitsInteger(1)", "fitsInteger<int8_t>(1, 2)"):
        yield expr, "fitsInteger requires"


def check_rejections(frontend, work):
    rejected = []
    for expr, diagnostic in invalid_cases():
        source = f"function result(): int64_t {{ return {expr} ? 1 : 0; }}"
        proc = subprocess.run([frontend], cwd=work, text=True, input=source, capture_output=True, timeout=10)
        if proc.returncode <= 0 or proc.stdout or diagnostic not in proc.stderr:
            raise RuntimeError(f"unexpected diagnostic for {expr}: {proc.stderr}")
        rejected.append(expr)
    return rejected


def constants():
    for a, x in (("int8_t", -1), ("int64_t", -(1 << 63)), ("uint64_t", (1 << 64) - 1),
                 ("uint16_t", 256), ("int16_t", -129), ("int32_t", 127), ("uint8_t", 0)):
        for b, y in (("uint64_t", (1 << 64) - 1), ("int8_t", -1), ("int64_t", 0)):
            for name, op in OPS.items():
                yield f"{name}({a}({x}), {b}({y}))", op(x, y)
        for b in TYPES:
            width = int(b.split("int")[1].split("_")[0])
            lo = 0 if b.startswith("u") else -(1 << (width - 1))
            yield f"fitsInteger<{b}>({a}({x}))", lo <= x < lo + (1 << width)


def check_constants(frontend, work):
    cases = list(constants())
    code = [f"const C{i}: bool = {expr}; function test{i}(): bool {{ return C{i}; }}"
            for i, (expr, _) in enumerate(cases)]
    code.append("function result(): int64_t { return 0; }")
    result = subprocess.run([frontend], cwd=work, text=True, input="\n".join(code),
                            capture_output=True, timeout=20)
    if result.returncode:
        raise RuntimeError(result.stderr)
    functions = {f["name"]: f for f in json.loads(result.stdout)["functions"]}
    for i, (expr, expected) in enumerate(cases):
        folded = functions[f"test{i}"]["body"][0]["value"]
        if folded["op"] != "constant" or folded["value"] != str(expected).lower():
            raise RuntimeError(f"incorrect folding for {expr}: {folded}")
    return len(cases)


def expected_inputs():
    total = 0
    for width in (8, 16, 32, 64):
        for signed in (True, False):
            if width == 8:
                total += 256
                continue
            lo = -(1 << (width - 1)) if signed else 0
            hi = lo + (1 << width) - 1
            mid = (lo + hi) // 2
            values = {lo, lo + 1, hi - 1, hi, mid - 1, mid, mid + 1, -2, -1, 0, 1, 2}
            for n in (7, 8, 15, 16, 31, 32, 63):
                values.update(range((1 << n) - 1, (1 << n) + 2))
            total += sum(lo <= x <= hi for x in values)
    return total ** 2
