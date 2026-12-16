"""Check explicit release, private resource management and Box borrow contracts."""

import json
from native_parity import run


FIXTURE = "examples/memory-policy"
INPUTS = ("scripts/verify_memory_policy.py", f"{FIXTURE}/main.pome", f"{FIXTURE}/reference.cpp")


def verify_memory_policy(root, checks, driver, checker, cxx, work, *, lsan=False):
    work.mkdir()
    source = root / FIXTURE / "main.pome"
    reference = source.with_name("reference.cpp")
    generated = work / "generated.cpp"
    run([driver, "emit", "-koichiro", checker, "-executable", "-o", generated, source], work)
    units = (generated, reference)
    report = {"scope": {unit.name: checks.gate(checker, unit, [], work) for unit in units},
              "sha256": {unit.name: checks.digest(unit) for unit in (*units, source)}}
    data = json.loads(run([checker, "--emit-contracts", generated, "--", "-std=c++20"], work))
    contracts = [c for c in data["contracts"] if c["effect"] in ("@borrows", "@frees")]
    if (sorted(c["effect"] for c in contracts) != ["@borrows", "@borrows", "@frees"]
            or any(c["status"] != "verified" or not c["implementationSeen"] for c in contracts)):
        raise RuntimeError(f"unverified Box borrow or release: {contracts}")
    report["contracts"] = [{k: v for k, v in c.items() if k != "file"} for c in contracts]

    # Reject invalid transfers statically. Never build or run the invalid program.
    report["rejected"] = []
    for name, statement in (("read", "readCounter(owner);"), ("write", "add(owner, 1);"),
                            ("second-release", "release(owner);")):
        program = work / (name + ".pome")
        program.write_text(source.read_text().replace("  return first", f"  {statement}\n  return first"))
        artifact = work / (name + ".cpp")
        rejected = checks.invoke([driver, "emit", "-koichiro", checker, "-o", artifact, program], cwd=work)
        if rejected.returncode != 1 or "used after consume" not in rejected.stderr or artifact.exists():
            raise RuntimeError(f"expected rejection after release for {name}: {rejected.stderr}")
        report["rejected"].append(name)

    report["programs"] = {}
    for unit in units:
        results = [checks.check_program(cxx, unit, [], work, mode, "42\n")
                   for mode in ("asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")]
        if lsan:
            binary = work / (unit.stem + "-lsan")
            run([cxx, "-std=c++20", "-O2", "-fno-pie", "-no-pie", "-fsanitize=leak", "-o", binary, unit], work)
            if run([binary], work) != "42\n":
                raise RuntimeError("unexpected LSan output")
            results.append({"mode": "lsan-O2", "exit": 0, "stdout": "42\n"})
        report["programs"][unit.name] = results
    return report


def main():
    import argparse
    from pathlib import Path
    import runpy
    import shutil
    import tempfile
    from types import SimpleNamespace

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--lsan", action="store_true")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    checks = SimpleNamespace(**runpy.run_path(str(root / "scripts/verify-bootstrap.py")))
    driver, checker = args.driver.resolve(), args.koichiro.resolve()
    cxx = Path(shutil.which("clang++"))
    with tempfile.TemporaryDirectory(prefix="pome-memory-policy-") as work:
        result = verify_memory_policy(root, checks, driver, checker, cxx, Path(work) / "test", lsan=args.lsan)
        result["toolSHA256"] = {p.name: checks.digest(p) for p in
                                (checker, driver, driver.parent / "pomeranian-frontend", cxx)}
        result["versions"] = {p.name: run([p, "--version"], Path(work)).splitlines()[0]
                              for p in (checker, cxx)}
    args.report.write_text(json.dumps(result, indent=2, sort_keys=True) + "\n")


if __name__ == "__main__":
    main()
