#!/usr/bin/env python3
"""Build and relocate both package variants, then verify them from C11."""
import argparse
import json
import os
from pathlib import Path
import runpy
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
EXAMPLE = ROOT / "examples/c-abi-package"
GATE = runpy.run_path(str(ROOT / "scripts/verify-bootstrap.py"))["gate"]


def verify_scalars(run, driver, checker, work):
    fixtures = ROOT / "internal/nativebuild/testdata/cabi"
    api, caller = fixtures / "scalars.pome", fixtures / "scalars.c"
    prefix, impl = work / "scalars", work / "scalars.cpp"
    run(driver, "package", "--c-shared", "-library", "scalars", "-o", prefix, api)
    run(driver, "emit", "-library", "scalars", "-o", impl, api)
    include = prefix / "include"
    GATE(checker, caller, [include], work, standard="c11")
    GATE(checker, impl, [], work)
    flags = ["-O2", "-Wall", "-Wextra", "-Werror"]
    binary = work / "scalars-client"
    run("clang", "-std=c11", *flags, "-I", include, caller, "-L", prefix / "lib",
        "-lscalars", "-Wl,-rpath," + str(prefix / "lib"), "-o", binary)
    if run(binary) != "scalars OK\n":
        raise RuntimeError("unexpected scalar transport")
    # Instrument both sides in a separate executable. Keep the package unchanged.
    flags += ["-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie"]
    obj = work / "scalars.o"
    run("clang", "-std=c11", *flags, "-I", include, "-c", caller, "-o", obj)
    run("clang++", "-std=c++20", *flags, "-no-pie", impl, obj, "-o", binary)
    if run(binary, detect_leaks=True) != "scalars OK\n":
        raise RuntimeError("unexpected sanitized scalar transport")
    print("C ABI scalar endpoints: shared and ASan/LSan/UBSan runs passed")


def verify(driver, checker, work):
    def run(*args, detect_leaks=False):
        env = dict(os.environ, KIR_KOICHIRO=str(checker))
        if detect_leaks:
            env["ASAN_OPTIONS"] = "detect_leaks=1:halt_on_error=1"
        return subprocess.run(args, check=True, cwd=work, text=True, stdout=subprocess.PIPE,
                              env=env, timeout=180).stdout

    verify_scalars(run, driver, checker, work)
    api = EXAMPLE / "api.pome"
    header = work / "sample.h"
    run(driver, "emit", "-library", "sample", "-cabi-header", "-o", header, api)
    if "nativeOnly" in header.read_text():
        raise RuntimeError("native-only export leaked into the C header")
    # Project discovery should select the same interface as the explicit flag.
    (work / "api.pome").write_bytes(api.read_bytes())
    (work / "pomec.json").write_text(json.dumps({
        "version": 1, "entry": "api.pome",
        "package": {"name": "sample", "output": "install", "cShared": True},
    }))
    for kind in ("static", "shared"):
        stage, prefix = work / "install", work / kind
        flags = [] if kind == "shared" else ["--c-shared=false"]
        run(driver, "package", *flags)
        stage.rename(prefix)
        include = prefix / "include"
        if ((include / "sample.h").read_bytes() != header.read_bytes()
                or (include / "sample.hpp").exists() != (kind == "static")):
            raise RuntimeError(f"incorrect {kind} package headers")
        client = EXAMPLE / "client.c"
        GATE(checker, client, [include], work, standard="c11")
        if kind == "shared":
            library = prefix / "lib/libsample.so"
            symbols = run("nm", "-D", "--defined-only", library)
            if sorted(line.split()[-1] for line in symbols.splitlines()) != [
                    "sample_add", "sample_half", "sample_invert"]:
                raise RuntimeError(f"unexpected dynamic exports: {symbols}")
            build = work / "client-build"
            run("cmake", "-S", EXAMPLE, "-B", build, "-G", "Ninja",
                "-DCMAKE_C_COMPILER=clang", f"-Dsample_DIR={prefix}/lib/cmake/sample")
            run("cmake", "--build", build)
            binary = build / "client"
        else:
            obj, binary = work / "client.o", work / "static-client"
            run("clang", "-std=c11", "-Wall", "-Wextra", "-Werror", "-I", include,
                "-c", client, "-o", obj)
            run("clang++", obj, prefix / "lib/libsample.a", "-o", binary)
        for args in ([], ["valgrind", "--quiet", "--leak-check=full",
                          "--errors-for-leak-kinds=all", "--error-exitcode=99"]):
            if run(*args, binary) != "C ABI OK\n":
                raise RuntimeError(f"unexpected {kind} client output")
        print(f"{kind} package: C11 calls, relocation and Valgrind passed")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pomec-c-abi-") as scratch:
        verify(options.driver.resolve(), options.koichiro.resolve(), Path(scratch))
