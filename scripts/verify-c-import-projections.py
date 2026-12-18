#!/usr/bin/env python3
"""Exercise generic C buffer and callback imports with the public compiler."""
import argparse
import copy
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / "internal/cppfrontendtest/testdata/c_projections"
GATE = runpy.run_path(str(ROOT / "scripts/verify-bootstrap.py"))["gate"]


def verify(driver, checker, work):
    def run(*args, expect=None, extra_env=None):
        env = dict(os.environ, KIR_KOICHIRO=str(checker))
        if extra_env:
            env.update(extra_env)
        result = subprocess.run(args, cwd=work, capture_output=True, text=True, env=env, timeout=120)
        if expect is None:
            if result.returncode:
                raise RuntimeError(f"{args}: {result.stderr}")
        elif not result.returncode or expect not in result.stderr:
            raise RuntimeError(f"{args}: expected {expect!r}, got {result.returncode}: {result.stderr}")
        return result.stdout

    for source in FIXTURE.iterdir():
        shutil.copyfile(source, work / source.name)
    c_source, generated = work / "api.c", work / "generated.cpp"
    GATE(checker, c_source, [work], work, standard="c11")
    flags = ["-O2", "-gdwarf-4", "-Wall", "-Wextra", "-Werror"]
    run("clang", "-std=c11", *flags, "-c", c_source, "-o", "fixture.o")
    run("ar", "rcs", "libfixture.a", "fixture.o")
    if run(driver, "run") != "42\n":
        raise RuntimeError("unexpected C adapter result")
    run(driver, "emit", "-executable", "-o", generated, "-project", "pomec.json")
    GATE(checker, generated, [work], work)
    if "std::in_range<unsigned short>" not in generated.read_text():
        raise RuntimeError("missing count narrowing check for the uint16_t buffer length")
    for mode in ("sanitize", "valgrind"):
        sanitize = ["-fsanitize=address,undefined", "-fno-sanitize-recover=all",
                    "-fno-pie"] if mode == "sanitize" else []
        run("clang", "-std=c11", *flags, *sanitize, "-c", c_source, "-o", "fixture.o")
        run("clang++", "-std=c++20", *flags, *sanitize, "-no-pie", "-I.", generated,
            "fixture.o", "-o", "client")
        runner = ["valgrind", "--leak-check=full", "--errors-for-leak-kinds=all",
                  "--error-exitcode=99"] if mode == "valgrind" else []
        if run(*runner, "./client", extra_env={"ASAN_OPTIONS": "detect_leaks=0:halt_on_error=1"}) != "42\n":
            raise RuntimeError(f"unexpected result under {mode}")
        print(f"C projections under {mode}: passed")

    project = work / "pomec.json"
    original = json.loads(project.read_text())

    def remove_review(config):
        config.pop("trustReason")
        config["implementation"] = ["api.c"]

    for name, update, expected in [
        ("missing-trust", remove_review, "needs a trustReason"),
        ("absent-count", lambda c: c["functions"][0]["buffers"][0].update(count="missing"),
         "which the declaration does not have"),
        ("overlap", lambda c: c["functions"][0].update(outputs=["left"]),
         "overlapping buffer projection"),
        ("retained-context", lambda c: c["functions"][3]["callbacks"][0].update(lifetime="retained"),
         "requires lifetime: call"),
        ("invalid-context", lambda c: c["functions"][3]["callbacks"][0].update(context="value"),
         "requires a borrowing contract"),
    ]:
        config = copy.deepcopy(original)
        update(config["cHeaders"][0])
        project.write_text(json.dumps(config))
        run(driver, "check", expect=expected)
        print(f"{name}: rejected")
    project.write_text(json.dumps(original))
    source = work / "main.pome"
    original_source = source.read_text()
    source.write_text(original_source.replace("pair_sum(right)", "pair_sum([uint16_t(7)])"))
    run(driver, "check", expect="array")
    print("fixed extent mismatch: rejected")
    source.write_text(original_source)
    header = work / "api.h"
    header.write_text(header.read_text().replace("/* @borrows(left) */", ""))
    run(driver, "check", expect='projected C pointer "left" requires a borrowing contract')
    print("missing buffer ownership contract: rejected")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pomec-c-projections-") as scratch:
        verify(options.driver.resolve(), options.koichiro.resolve(), Path(scratch))
