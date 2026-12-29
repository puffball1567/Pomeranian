#!/usr/bin/env python3
"""Verify .pome locations in the native CLI, debugger and checker diagnostics."""

import argparse
from pathlib import Path
import runpy
import tempfile


ROOT = Path(__file__).resolve().parents[1]
CHECKS = runpy.run_path(str(ROOT / "scripts/verify-bootstrap.py"))


def verify(driver, checker, work):
    def run(args, phase):
        return CHECKS["require_success"](CHECKS["invoke"](args, cwd=work), phase)

    source = work / "driver.pome"
    dependency = work / "worker module.pome"
    source.write_text('import { adjust } from "./worker module.pome";\n'
                      'function result(): int64_t { return adjust(40); }\n')
    dependency.write_text('export function adjust(a: int64_t): int64_t {\n'
                          '  let s = a + 2;\n  return s;\n}\n')
    reference = work / "reference.cpp"
    reference.write_text("// @koichiro file\n// @spatial file\n// @initcheck file\n"
                         "#include <cstdio>\n"
                         "long long adjust(long long a) { const auto s = a + 2; return s; }\n"
                         'int main() { std::printf("%lld\\n", adjust(40)); }\n')
    CHECKS["gate"](checker, reference, [work], work)
    reference_app = work / "reference"
    run(["clang++", "-std=c++20", "-O0", reference, "-o", reference_app], "handwritten C++")
    expected = run([reference_app], "handwritten C++ output")
    flags = ["-koichiro", checker]
    binary = work / "debug-app"
    run([driver, "build", *flags, "-g", "-O", "0", "-o", binary, source], "debug build")
    if expected != "42\n" or run([binary], "native output") != expected:
        raise RuntimeError("debug build changed the result")
    location = run(["gdb", "-q", "-nx", "-batch", "-ex",
                    f"info line '{dependency}':3", binary], "DWARF source location")
    if f'Line 3 of "{dependency}" starts at address ' not in location:
        raise RuntimeError(f"gdb could not resolve the dependency line: {location}")
    generated = work / "program.cpp"
    run([driver, "emit", *flags, "-g", "-executable", "-o", generated, source], "debug emission")
    data = generated.read_text()
    if f'#line 3 "{dependency}" // pomec-source:3' not in data:
        raise RuntimeError("generated C++ is missing the dependency location")
    CHECKS["gate"](checker, generated, [work], work)
    flags_cpp = ["-std=c++20", "-g", "-gdwarf-4", "-O1", "-fno-pie", "-no-pie"]
    for mode in ("valgrind", "sanitize"):
        app = work / mode
        extra = ["-fsanitize=address,undefined", "-fno-sanitize-recover=all"] if mode == "sanitize" else []
        run(["clang++", *flags_cpp, *extra, generated, "-o", app], mode + " compile")
        args = ["valgrind", "--leak-check=full", "--errors-for-leak-kinds=all",
                "--error-exitcode=99", app] if mode == "valgrind" else [app]
        if run(args, mode) != expected:
            raise RuntimeError(f"unexpected {mode} result")

    dependency.write_text("// @invariant(value >= 2)\n"
                          "function positive(value: int64_t): int64_t { return value; }\n"
                          "export function adjust(a: int64_t): int64_t {\n"
                          "  return positive(1);\n}\n")
    for debug in ([], ["-g"]):
        rejected = CHECKS["invoke"]([driver, "check", *flags, *debug, source], cwd=work)
        if rejected.returncode != 1 or "INVARIANT_NOT_MAINTAINED" not in rejected.stderr:
            raise RuntimeError(f"expected the checker to reject both builds: {rejected.stderr}")
        if (f"{dependency}:4:3:" in rejected.stderr) != bool(debug):
            raise RuntimeError(f"incorrect source diagnostic: {rejected.stderr}")
    review = work / "review.pome"
    review.write_text("// @llm Review the result calculation.\n"
                      "function result(): int64_t { return 42; }\n")
    checked = CHECKS["invoke"]([driver, "check", *flags, "-g", review], cwd=work)
    CHECKS["require_success"](checked, "source review annotation")
    if "Review the result calculation." not in checked.stderr:
        raise RuntimeError("the debug build did not report the source review")
    print("C++ locations, GDB, Koichiro diagnostic, ASan/UBSan and Valgrind passed")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pomec-debug-locations-") as work:
        verify(options.driver.resolve(), options.koichiro.resolve(), Path(work))


if __name__ == "__main__":
    main()
