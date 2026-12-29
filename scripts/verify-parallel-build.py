#!/usr/bin/env python3
"""Exercise concurrent pomec processes with a real checker and Clang on Linux."""

import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

# The first two compiles must meet before either can finish. Preprocessing
# does not count, and every successful command is delegated to real Clang.
WRAPPER = r'''#!/usr/bin/env python3
import json, os, sys, time
from pathlib import Path
root = Path(__file__).parent
args = sys.argv[1:]
if "-c" in args:
    output = Path(args[args.index("-o")+1])
    unit = output.parent.name if output.name == "bridge.cpp.o" else "program"
    (root / f"{os.getpid()}.compile").write_text(unit)
    if (root / "barrier").exists():
        deadline = time.monotonic() + 15
        while len(list(root.glob("*.compile"))) < 2:
            if time.monotonic() > deadline:
                sys.exit("two compiles did not overlap")
            time.sleep(0.01)
    if (root / "fail").exists() and unit == "bridge-0":
        sys.exit("intentional compiler error")
elif any(a.endswith(".cpp.o") for a in args):
    units = [Path(a).parent.name if a.endswith("bridge.cpp.o") else "program"
             for a in args if a.endswith(".cpp.o")]
    (root / f"{os.getpid()}.link").write_text(json.dumps(units))
os.execv(CXX, [CXX, *args])
'''


def verify(root, driver, checker):
    compiler = shutil.which("clang++")
    if not compiler:
        raise RuntimeError("clang++ is required")
    wrapper = root / "clang++"
    wrapper.write_text(WRAPPER.replace("CXX", repr(compiler)))
    wrapper.chmod(0o700)
    cache = root / "cache"
    env = dict(os.environ, XDG_CACHE_HOME=str(cache), KIR_KOICHIRO=str(checker))
    (root / "main.pome").write_text("function result(): int64 { return 42; }\n")
    (root / "pomec.json").write_text(json.dumps({
        "version": 1, "entry": "main.pome", "cache": True,
        "native": {"cpp": {"sources": ["a.cpp", "b.cpp"]}}}))
    header = root / "value.h"
    header.write_text("#define VALUE 3\n")
    (root / "a.cpp").write_text('#include "value.h"\nint a() noexcept {return VALUE;}\n')
    (root / "b.cpp").write_text("int b() noexcept {return 7;}\n")

    def build(out, *flags, fail=False):
        result = subprocess.run([driver, "build", "--cxx", wrapper, "-o", out, *flags],
                                cwd=root, env=env, capture_output=True, text=True, timeout=150)
        if fail:
            assert result.returncode == 1 and "intentional compiler error" in result.stderr, result
        else:
            assert result.returncode == 0, result.stderr
            assert subprocess.check_output([root / out], timeout=10) == b"42\n"
        return result.stderr.count("Reused Koichiro verification and object")

    def events(expected, links=1):
        objects = list(root.glob("*.compile"))
        linked = list(root.glob("*.link"))
        actual = sorted(f.read_text() for f in objects)
        assert actual == sorted(expected), actual
        assert len(linked) == links, linked
        for f in linked:
            assert json.loads(f.read_text()) == order, f.read_text()
        for f in objects + linked:
            f.unlink()
        assert not list(cache.rglob("*.lock")) and not list(cache.rglob("pending-*"))
        assert not list(root.glob(".pomec-build-*"))

    order = ["program", "bridge-0", "bridge-1"]
    barrier = root / "barrier"
    barrier.touch()
    with ThreadPoolExecutor(max_workers=2) as pool:
        jobs = [pool.submit(build, out, "--jobs", "2") for out in ("one", "two")]
        assert sum(job.result() for job in jobs) == 3
    barrier.unlink()
    events(order, links=2)
    assert build("one", "-j", "1") == 3
    events([])
    header.write_text("#define VALUE 4\n")
    (root / "fail").touch()
    previous = (root / "one").read_bytes()
    build("one", fail=True)
    assert (root / "one").read_bytes() == previous
    events(["bridge-0"], links=0)
    (root / "fail").unlink()
    assert build("one") == 2
    events(["bridge-0"])
    assert build("one", "-O", "0") == 0
    events(order)
    assert build("one") == 3
    events([])
    assert build("one", "--no-cache") == 0
    events(order)
    subprocess.run([driver, "clean", "--cache"], cwd=root, env=env, check=True, timeout=10)
    assert not list(cache.rglob("*.object"))
    # Both libraries depend on one common implementation. A header with the
    # same name deliberately has different contents in each private directory.
    groups = []
    for name, value, level, standard, version in [
            ("a", 12, 0, "c++17", 201703), ("b", 21, 2, "c++20", 202002)]:
        directory = root / name
        directory.mkdir()
        (directory / "config.hpp").write_text(f"#define EXPECTED {value}\n")
        (root / f"{name}.cpp").write_text(
            f'#include <config.hpp>\nstatic_assert(EXPECTED == LOCAL && __cplusplus == {version}L);\n'
            f'int common() noexcept; int {name}() noexcept {{return LOCAL + common();}}\n')
        groups.append({"name": name, "sources": [f"{name}.cpp"], "includeDirs": [name],
                       "cppDefines": [f"LOCAL={value}"], "optimization": level, "standard": standard})
    (root / "common.cpp").write_text(
        "#ifdef LOCAL\n#error leaked private flag\n#endif\nint common() noexcept {return 1;}\n")
    config = {"version": 1, "entry": "main.pome", "cache": True,
              "native": {"cpp": {"sources": ["common.cpp"], "libraries": groups}}}
    order = ["program", "bridge-0", "bridge-1", "bridge-2"]
    (root / "pomec.json").write_text(json.dumps(config))
    barrier.touch()
    assert build("one", "-j", "3") == 0
    barrier.unlink()
    events(order)
    groups[0]["optimization"] = 1
    (root / "pomec.json").write_text(json.dumps(config))
    assert build("one", "-j", "2") == 3
    events(["bridge-1"])
    groups[0]["optimization"] = 0
    (root / "pomec.json").write_text(json.dumps(config))
    assert build("one") == 4
    events([])

    # With no bridges, the barrier can only be met by two independent entries.
    (root / "second.pome").write_text("function result(): int64 { return 17; }\n")
    (root / "pomec.json").write_text(json.dumps({
        "version": 1, "cache": True,
        "examples": {"first": {"entry": "main.pome"}, "second": {"entry": "second.pome"}}}))
    order = ["program"]
    barrier.touch()
    subprocess.run([driver, "build", "--cxx", wrapper, "--all-examples", "-j", "2"],
                   cwd=root, env=env, check=True, timeout=150)
    barrier.unlink()
    events(["program", "program"], links=2)
    for name, result in [("first", b"42\n"), ("second", b"17\n")]:
        assert subprocess.check_output([root / "build/examples" / name], timeout=10) == result
    print("PASS: private library settings, concurrent examples, overlapping compiles, 3 shared objects, 2 ordered links, warm reuse, "
          "failed build recovery, header invalidation, optimization variants, cache cleanup")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    args = parser.parse_args()
    if not __debug__:
        raise SystemExit("Run verification without Python optimization")
    with tempfile.TemporaryDirectory(prefix="pomec-parallel-") as folder:
        verify(Path(folder), args.driver.resolve(), args.koichiro.resolve())
