#!/usr/bin/env python3
"""Check mixed-source project builds on Linux using a private tool cache."""

import argparse
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile

checks = runpy.run_path(str(Path(__file__).with_name("verify-bootstrap.py")))


def verify(root, driver, checker, compiler):
    cache = root / "cache"
    project = root / "project with spaces"
    native = project / "native"
    lib = project / "shared libs"
    tests = project / "tests" / "nested"
    tmp = root / "scratch"
    for path in (native, lib, tests, tmp, cache):
        path.mkdir(parents=True)
    env = dict(os.environ, XDG_CACHE_HOME=str(cache), TMPDIR=str(tmp),
               KIR_KOICHIRO=str(checker), APP_MODE="parent")
    env.pop("POMEC_WORKFLOW_MISSING", None)
    env.pop("LD_LIBRARY_PATH", None)

    def invoke(*args, status=0):
        result = subprocess.run(args, cwd=project, env=env, text=True,
                                capture_output=True, timeout=120)
        if result.returncode != status:
            raise RuntimeError(f"{args} returned {result.returncode}\n{result.stderr}")
        return result

    shared = root / "shared.cpp"
    shared.write_text("""// @koichiro file
// @spatial file
// @initcheck file
#include <cstdlib>
#include <cstring>
extern "C" int mode() noexcept {
  const auto* value = std::getenv("APP_MODE");
  return value && std::strcmp(value, "test") == 0 ? 1 : 0;
}
""")
    scope = checks["gate"](checker, shared, [], root)
    invoke(compiler, "-std=c++20", "-O2", "-shared", "-fPIC", shared, "-o", lib / "libworkdemo.so")
    (native / "demo.hpp").write_text("""#pragma once
#include <cstdint>
namespace demo { std::int64_t answer(std::int64_t x) noexcept; }
""")
    bridge = native / "demo.cpp"
    bridge.write_text("""#include "demo.hpp"
#include "value.h"
extern "C" int mode() noexcept;
std::int64_t demo::answer(std::int64_t x) noexcept { return x + VALUE + mode(); }
""")
    value = native / "value.h"
    value.write_text("#define VALUE 2\n")
    plan = {"version": 1, "library": "demo", "header": "demo.hpp", "functions": [
        {"name": "answer", "symbol": "demo::answer", "trustReason": "Reviewed scalar computation."}]}
    (project / "plan.json").write_text(json.dumps(plan))
    source = 'import cpp { answer } from "demo";\nfunction result(): int64 { return answer(40); }\n'
    main = project / "main.pome"
    main.write_text(source)
    (tests / "choices.test.pome").write_text(source)
    (tests / "other.test.pome").write_text(source)
    config = {
        "version": 1, "entry": "main.pome", "output": "build/app", "cache": True,
        "includeDirs": ["native"], "libraryDirs": ["shared libs"],
        "runtimeLibraryDirs": ["shared libs"], "libraries": ["workdemo"],
        "examples": {"choices": {"entry": "main.pome", "libraries": ["m"]},
                     "editor": {"entry": "main.pome", "output": "build/editor"}},
        "native": {"cpp": {"sources": ["native/*.cpp"]}, "bindings": {"plan": "plan.json"}},
        "scripts": {"prebuild": ["echo hook >> hooks.txt"]},
        "tests": {"include": ["tests/**/*.test.pome"], "cases": {
            "choices": {"entry": "tests/nested/choices.test.pome", "env": {"APP_MODE": "test"}},
            "skip": {"entry": "tests/absent.pome", "requiresEnv": ["POMEC_WORKFLOW_MISSING"]}}}}
    settings = project / "pomec.json"

    def save():
        settings.write_text(json.dumps(config))

    def command(action, *args, status=0):
        return invoke(driver, action, "--allow-scripts", "--cxx", compiler, *args, status=status)

    save()
    hook = project / "hooks.txt"
    refused = invoke(driver, "run", status=1)
    assert "--allow-scripts" in refused.stderr and not hook.exists()
    refused = invoke(driver, "run", "main.pome", "--cache", status=1)
    assert "--allow-scripts" in refused.stderr and not hook.exists()
    cold = command("run", "--example", "choices")
    assert cold.stdout == "42\n" and cold.stderr.count("koichiro positive control passed") >= 2
    hot = command("run", "--example", "choices")
    assert hot.stdout == cold.stdout and hot.stderr.count("Reused Koichiro") == 2
    explicit = command("run", "main.pome", "--cache")
    assert explicit.stdout == cold.stdout and explicit.stderr.count("Reused Koichiro") == 2
    main.write_text(source.replace("answer(40)", "answer(41)"))
    changed = command("run", "main.pome", "--cache")
    assert changed.stdout == "43\n" and changed.stderr.count("Reused Koichiro") == 1
    assert "koichiro positive control passed" in changed.stderr
    main.write_text(source)
    value.write_text("#define VALUE 3\n")
    partial = command("run", "--example", "choices")
    assert partial.stdout == "43\n" and partial.stderr.count("Reused Koichiro") == 1
    assert "main.pome" in partial.stderr and "koichiro positive control passed" in partial.stderr
    assert "Reused Koichiro" not in command("run", "--no-cache").stderr
    assert "Reused Koichiro" not in command("run", "--release").stderr
    filtered = command("test", "--filter", "choices")
    assert filtered.stdout == "44\n" and "PASS choices" in filtered.stderr
    before = hook.read_text()
    assert "no tests matched" in command("test", "--filter", "missing", status=1).stderr
    assert hook.read_text() == before
    suite = command("test")
    assert suite.stdout == "44\n43\n" and "SKIP skip" in suite.stderr
    assert hook.read_text() == before + "hook\n"
    config["rpath"] = True
    save()
    before = hook.read_text()
    command("build", "--all-examples")
    assert hook.read_text() == before + "hook\n"
    outputs = [project / "build/examples/choices", project / "build/editor"]
    for output in outputs:
        assert invoke(output).stdout == "43\n"
        assert str(lib) in invoke("readelf", "-d", output).stdout
    memory = invoke("valgrind", "--error-exitcode=99", "--leak-check=full",
                    "--errors-for-leak-kinds=all", outputs[1])
    assert memory.stdout == "43\n" and "ERROR SUMMARY: 0 errors" in memory.stderr
    assert "in use at exit: 0 bytes in 0 blocks" in memory.stderr
    previous = checks["digest"](outputs[1])
    bridge.write_text(bridge.read_text() + "\nvoid invalid(int i){char buf[2]{};buf[i]=0;}\n")
    rejected = command("build", "--example", "editor", status=1)
    assert "koichiro findings" in rejected.stderr and checks["digest"](outputs[1]) == previous
    invoke(driver, "clean", "--cache")
    assert all(f.exists() for f in outputs) and not list(cache.rglob("*.object"))
    outputs[0].write_bytes(b"modified")
    invoke(driver, "clean")
    assert outputs[0].read_bytes() == b"modified" and not outputs[1].exists()
    assert not list(tmp.iterdir())
    return {"sharedLibraryScope": scope, "results": {"cold": cold.stdout.strip(),
            "warm": hot.stdout.strip(), "headerChange": partial.stdout.strip(),
            "testEnvironment": filtered.stdout.strip()}, "warmObjectHits": 2,
            "explicitSourceObjectHits": 2, "sourceChangeObjectHits": 1,
            "headerChangeObjectHits": 1, "rejectedChangedBridge": True,
            "preservedPreviousExecutable": True, "runtimeSearch": ["child environment", "RUNPATH"],
            "valgrind": ["in use at exit: 0 bytes in 0 blocks", "ERROR SUMMARY: 0 errors"]}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    if not __debug__:
        raise SystemExit("Run verification without Python optimization")
    driver, checker = args.driver.resolve(), args.koichiro.resolve()
    compiler = Path(shutil.which("clang++")).absolute()
    with tempfile.TemporaryDirectory(prefix="pomec-project-workflow-") as tmp:
        report = verify(Path(tmp), driver, checker, compiler)
    report["sha256"] = {name: checks["digest"](p) for name, p in {
        "driver": driver, "frontend": driver.parent / "pomeranian-frontend",
        "koichiro": checker, "clang++": compiler, "verification": Path(__file__)}.items()}
    args.report.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
