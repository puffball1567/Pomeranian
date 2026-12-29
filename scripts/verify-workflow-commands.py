#!/usr/bin/env python3
"""Verify Pomeranian workflow commands and native artifacts against C++."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

from native_parity import INPUTS as NATIVE_PARITY_INPUTS, verify_native_parity
from verify_llvm_bits import INPUTS as LLVM_BIT_INPUTS, verify as verify_llvm_bits
from verify_llvm_integers import INPUTS as LLVM_INTEGER_INPUTS, verify as verify_llvm_integers
from verify_memory_policy import INPUTS as MEMORY_POLICY_INPUTS, verify_memory_policy
from verify_freestanding_mmio import INPUTS as MMIO_INPUTS, verify_mmio
from verify_tagged_unions import INPUTS as UNION_INPUTS, verify_tagged_unions
from verify_native_unions import INPUTS as NATIVE_UNION_INPUTS, verify_native_unions
from verify_cpp_api_parity import REFERENCE as PARITY_REFERENCE, verify_cpp_api_parity


def load_checks(root):
    spec = importlib.util.spec_from_file_location("bootstrap_checks", root / "scripts/verify-bootstrap.py")
    checks = importlib.util.module_from_spec(spec)
    saved = sys.dont_write_bytecode
    sys.dont_write_bytecode = True
    try:
        spec.loader.exec_module(checks)
    finally:
        sys.dont_write_bytecode = saved
    return checks


def check_format(command, work, checker):
    source = work / "format.kirsrc"
    original = (
        'function result(): int64 {  \r\n'
        '\t/* { comment\r\n'
        ' * original indentation } */  \r\n'
        '\tconst text = `x${`y${1}`}`\r\n'
        '\tassert(text == "xy1"); // keep  \r\n'
        '\treturn 42; \r\n'
        '}\r\n'
    ).encode()
    source.write_bytes(original)
    before = command("emit", "-koichiro", checker, "-emit", "kir", source)
    rejected = command("fmt", "--check", source)
    if rejected.returncode != 1 or rejected.stdout or source.read_bytes() != original:
        raise RuntimeError("fmt --check changed the source or did not report changes")
    command("fmt", "-w", source, success="format in place")
    after = command("emit", "-koichiro", checker, "-emit", "kir", source)
    result = source.read_bytes()
    if (before.returncode or after.returncode or before.stdout != after.stdout
            or b'  const text = `x${`y${1}`}`\r\n' not in result
            or b'  /* { comment\r\n * original indentation } */\r\n' not in result
            or b'// keep  \r\n' not in result):
        raise RuntimeError("formatting changed literal/comment content or source meaning")
    command("fmt", "--check", source, success="format idempotence")
    large = work / "format-limit.kirsrc"
    compact = ("function result(): int64 {\n" + "{\n" * 30
               + "let x: int64 = 0;\n" * 22_000 + "}\n" * 30 + "return 42;\n}\n").encode()
    large.write_bytes(compact)
    failed = command("fmt", "-w", large)
    if failed.returncode != 1 or "formatted source exceeds" not in failed.stderr or large.read_bytes() != compact:
        raise RuntimeError("formatting crossed the source size limit")


def check_artifacts(command, checks, checker, cxx, work, root, reference, env):
    source = root / "examples/quickstart/modules.kirsrc"
    expected = checks.require_success(checks.invoke([reference, "modules"], cwd=work), "module C++ reference")
    results = []
    for level in (0, 2):
        obj, asm = work / f"module-O{level}.o", work / f"module-O{level}.s"
        outputs = [
            (obj, ["build", "-c"]),
            (asm, ["emit", "-emit", "asm", "-executable"]),
        ]
        for artifact, args in outputs:
            built = command(*args, "-koichiro", checker, "-O", level, "-o", artifact, source,
                            env=env, success="checked native artifact")
            if built.stdout or "koichiro positive control passed;" not in built.stderr:
                raise RuntimeError("artifact did not use the native Koichiro gate")
            exe = artifact.with_suffix(artifact.suffix + ".bin")
            checks.require_success(checks.invoke([cxx, artifact, "-o", exe], cwd=work), "link native artifact")
            ran = checks.invoke([exe], cwd=work)
            if checks.require_success(ran, "run linked artifact") != expected or ran.stderr:
                raise RuntimeError("linked artifact differs from handwritten C++")
            results.append({"optimization": level, "kind": artifact.suffix, "stdout": ran.stdout,
                            "cppStdout": expected, "exit": ran.returncode})
        stdout = command("emit", "-emit", "asm", "-executable", "-koichiro", checker,
                         "-O", level, source, env=env, success="assembly stdout")
        if stdout.stdout != asm.read_text():
            raise RuntimeError("assembly differs between stdout and file output")
    core = work / "core.kirsrc"
    core.write_text("function result(): int64 { return 17 + 25; }\n")
    obj, asm = work / "core.o", work / "core.s"
    command("build", "-c", "-freestanding", "-koichiro", checker, "-o", obj, core,
            env=env, success="freestanding ELF object")
    command("emit", "-emit", "asm", "-freestanding", "-koichiro", checker, "-o", asm, core,
            env=env, success="freestanding assembly")
    if b"source_fn_0" not in asm.read_bytes() or obj.read_bytes()[:4] != b"\x7fELF":
        raise RuntimeError("freestanding core artifacts are missing")
    old = checks.digest(obj)
    failed = command("build", "-c", "-koichiro", checker, "-o", obj, work / "invalid.kirsrc", env=env)
    if failed.returncode != 1 or checks.digest(obj) != old:
        raise RuntimeError("failed object build changed a previous artifact")
    return results


def check_annotations(command, checks, checker, cxx, work, root, reference, env):
    source = root / "examples/compiler-commands/annotations.kirsrc"
    missing = command("emit", "-koichiro", work / "missing", source, env=env)
    if missing.returncode != 1 or missing.stdout or "source Koichiro" not in missing.stderr:
        raise RuntimeError("source annotations did not require a checker")
    invalid = work / "invalid-borrow.kirsrc"
    invalid.write_text("\n// @borrows(x)\nfunction f(x: int64): int64 { return x; }\n"
                       "function result(): int64 { return f(42); }\n")
    rejected = command("emit", "-koichiro", checker, invalid, env=env)
    if rejected.returncode != 1 or rejected.stdout or "@borrows requires" not in rejected.stderr:
        raise RuntimeError("unsupported annotated borrow did not fail closed")
    ir = command("emit", "-emit", "kir", "-koichiro", checker, source, env=env, success="annotated KIR")
    marked = [fn for fn in json.loads(ir.stdout)["functions"] if fn.get("sourceKoichiro")]
    if len(marked) != 3:
        raise RuntimeError("function, borrow or block verification obligation was lost")
    cpp = command("emit", "-executable", "-koichiro", checker, source, env=env, success="annotated C++")
    if "// @borrows(p0)" not in cpp.stdout:
        raise RuntimeError("annotated borrow did not lower to a C++ contract")
    ran = command("run", "-koichiro", checker, "-cxx", cxx, source, env=env, success="annotated native run")
    expected = checks.require_success(checks.invoke([reference, "annotated-task"], cwd=work), "task C++ reference")
    if ran.stdout != expected or ran.stderr.count("koichiro positive control passed;") != 1:
        raise RuntimeError("annotated executable differed from C++ or used an unexpected gate")
    unit = work / "annotated.cpp"
    unit.write_text(cpp.stdout)
    scope = checks.gate(checker, unit, [], work)
    memory = [checks.check_program(cxx, unit, [], work, mode, expected)
              for mode in ("asan-O2", "valgrind-O2")]
    return {"obligations": len(marked), "cppStdout": expected, "koichiro": scope, "memory": memory}


def check_freestanding_atomics(command, checks, checker, cxx, work, root, reference, env):
    source = root / "examples/freestanding-atomics.pome"
    options = ("-freestanding", "-freestanding-max-record-fields", 2, "-koichiro", checker)
    expected = checks.require_success(checks.invoke([reference, "freestanding-atomics"], cwd=work),
                                      "freestanding atomics C++ reference")
    if expected != "42\n":
        raise RuntimeError("freestanding atomics reference failed its operation checks")
    harness = work / "atomic-harness.cpp"
    harness.write_text("// @koichiro file\n// @spatial file\n// @initcheck file\n"
                       "#include <cstdint>\n#include <iostream>\n"
                       'extern "C" std::uint32_t source_fn_0() noexcept;\n'
                       "int main() { std::cout << source_fn_0() << '\\n'; }\n")
    checks.gate(checker, harness, [], work)
    objects = []
    for level in (0, 2):
        obj, exe = work / f"atomic-O{level}.o", work / f"atomic-O{level}"
        command("build", "-c", *options, "-O", level, "-o", obj, source, env=env,
                success="audited freestanding atomic ELF object")
        undefined = checks.require_success(checks.invoke(["nm", "-u", obj], cwd=work), "inspect atomic dependencies")
        if undefined:
            raise RuntimeError("atomic core references external symbols: " + undefined)
        checks.require_success(checks.invoke([cxx, "-std=c++20", harness, obj, "-o", exe], cwd=work),
                               "link audited atomic core")
        if checks.require_success(checks.invoke([exe], cwd=work), "run atomic core") != expected:
            raise RuntimeError("atomic core differs from handwritten C++")
        objects.append({"optimization": level, "stdout": expected, "undefinedSymbols": []})

    unit = work / "atomic-instrumented.cpp"
    code = command("emit", *options, source, env=env, success="freestanding atomic C++").stdout
    unit.write_text(harness.read_text() + code)
    checks.gate(checker, unit, [], work)
    memory = [checks.check_program(cxx, unit, [], work, mode, expected)
              for mode in ("asan-O2", "valgrind-O2")]
    small = command("emit", "-freestanding", "-freestanding-max-record-fields", 1,
                    "-koichiro", checker, source, env=env)
    if small.returncode != 1 or small.stdout or "freestanding core" not in small.stderr:
        raise RuntimeError("atomic compare-exchange bypassed the record-field cap")
    shared = work / "shared-atomic.pome"
    shared.write_text('function result():int64 { const value = new Atomic<int64>(42); return atomicLoad(value,"acquire").value; }\n')
    hosted = command("emit", *options, shared, env=env)
    if hosted.returncode != 1 or hosted.stdout or "nonallocating" not in hosted.stderr:
        raise RuntimeError("freestanding profile accepted a heap-backed Atomic handle")
    return {"objects": objects, "cppStdout": expected, "memory": memory}


def verify(root, driver, checker, cxx):
    checks = load_checks(root)
    frontend = driver.parent / "pomeranian-frontend"
    inputs = checks.smoke_inputs(root)
    script = "scripts/verify-workflow-commands.py"
    concurrent_examples = ("examples/task-data.kirsrc", "examples/channel-data.kirsrc")
    extra = {path: checks.digest(root / path) for path in
             (script, "scripts/verify_freestanding_mmio.py", "scripts/verify_tagged_unions.py", "scripts/verify_native_unions.py",
              "scripts/verify_cpp_api_parity.py", PARITY_REFERENCE, *NATIVE_PARITY_INPUTS, *LLVM_BIT_INPUTS, *LLVM_INTEGER_INPUTS,
              "examples/compiler-commands/annotations.kirsrc", "examples/freestanding-atomics.pome",
              *MEMORY_POLICY_INPUTS, *MMIO_INPUTS, *UNION_INPUTS, *NATIVE_UNION_INPUTS, *concurrent_examples)}
    inputs.update(extra)
    tools = {"pomec": driver, "frontend": frontend, "koichiro": checker, "cxx": cxx}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    result = {"schemaVersion": 1, "sourceFiles": inputs, "toolSHA256": hashes}
    with tempfile.TemporaryDirectory(prefix="pomec-workflow-") as scratch:
        work = Path(scratch)

        def command(*args, env=None, success=None):
            result = checks.invoke([driver, *args], cwd=work, env=env)
            if success is not None:
                checks.require_success(result, success)
            return result

        env = dict(os.environ, PATH="")
        for name in ("doctor", "init", "test", "fmt", "bindings", "deps"):
            command("help", name, env=env, success="tool-independent help")
        project_dir = work / "new project"
        command("init", project_dir, env=env, success="project creation")
        config, main = project_dir / "pomec.json", project_dir / "main.pome"
        created = [path.read_bytes() for path in (config, main)]
        if (command("init", project_dir, env=env).returncode != 1
                or [path.read_bytes() for path in (config, main)] != created):
            raise RuntimeError("init overwrote an existing project")
        config_data = json.loads(config.read_text())
        config_data["tools"] = {"koichiro": str(checker), "cxx": str(cxx)}
        config.write_text(json.dumps(config_data))
        doctor = command("doctor", "-project", config, success="configured toolchain probe")
        if not all(name in doctor.stdout for name in ("frontend:", "Koichiro:", "C++:")):
            raise RuntimeError("doctor did not report selected tools")
        if command("doctor", "-project", config, "-cxx", work / "missing").returncode != 1:
            raise RuntimeError("doctor did not detect the missing tool")
        check_format(command, work, checker)
        native = root / "examples/native-string-arrays"
        reference, result["referenceKoichiro"] = checks.build_reference(root, checker, cxx, [native], work)
        catalog = work / "bindings.json"
        catalog.write_text(command("bindings", "-plan", native / "selections.json", "-I", native,
                                   success="selected binding catalog").stdout)
        result["bindingLibraries"] = len(json.loads(catalog.read_text())["libraries"])
        modules = root / "examples/quickstart/modules.kirsrc"
        graph = json.loads(command("deps", modules, success="resolved file dependencies").stdout)
        if graph["sources"] != sorted(map(str, [modules, modules.with_name("numbers.kirsrc")])):
            raise RuntimeError("deps lost an imported source file")
        foreign = json.loads(command("deps", "-cpp-bindings", catalog, native / "main.kirsrc",
                                     success="catalog dependencies").stdout)
        if foreign["nativeHeaders"] != ["api.hpp"] or foreign["cppBindings"] != str(catalog):
            raise RuntimeError("deps lost a selected native header or catalog")
        std = work / "standard.kirsrc"
        std.write_text('import { clamp } from "std/numeric";\nfunction result(): int64 { return clamp(42, 0, 99); }\n')
        standard = json.loads(command("deps", std, success="standard module dependencies").stdout)
        if standard["standardModules"] != ["std/numeric"]:
            raise RuntimeError("deps lost a standard module")
        (project_dir / "value.pome").write_text("export const value: int64 = 42;\n")
        (project_dir / "bridge.kirsrc").write_text('export { value } from "./value.pome";\n')
        main.write_text('import { value } from "./bridge.kirsrc";\nfunction result(): int64 { return value; }\n')
        source_graph = json.loads(command("deps", main, success="mixed source extensions").stdout)
        if source_graph["sources"] != sorted(str(project_dir / name)
                                             for name in ("main.pome", "bridge.kirsrc", "value.pome")):
            raise RuntimeError("deps lost a .pome or .kirsrc source file")
        invalid = work / "invalid.kirsrc"
        invalid.write_text('function result(): int64 { return "invalid"; }\n')
        run_temp = work / "test scratch"
        run_temp.mkdir()
        env = dict(os.environ, TMPDIR=str(run_temp))
        expected = checks.require_success(checks.invoke([reference, "quickstart"], cwd=work), "quickstart C++ reference")
        passed = command("test", "-project", config, env=env, success="project test")
        mixed = command("test", "-koichiro", checker, invalid, modules, main, env=env)
        expected_modules = checks.require_success(checks.invoke([reference, "modules"], cwd=work), "module C++ reference")
        if (passed.stdout != expected or mixed.returncode != 1 or mixed.stdout != expected_modules + expected
                or mixed.stderr.count("\nPASS ") != 2 or "FAIL " not in mixed.stderr or list(run_temp.iterdir())):
            raise RuntimeError("test did not aggregate cases or clean its temporary artifacts")
        result["artifactRuns"] = check_artifacts(command, checks, checker, cxx, work, root, reference, env)
        result["sourceAnnotations"] = check_annotations(command, checks, checker, cxx, work, root, reference, env)
        result["freestandingAtomics"] = check_freestanding_atomics(command, checks, checker, cxx, work, root, reference, env)
        result["freestandingMMIO"] = verify_mmio(command, checks, checker, cxx, work, root, env)
        result["freestandingTaggedUnions"] = verify_tagged_unions(command, checks, checker, cxx, work, root, env)
        result["freestandingNativeUnions"] = verify_native_unions(command, checks, checker, cxx, work, root, env)
        parity_dir = work / "native-parity"
        parity_dir.mkdir()
        result["nativeParity"] = verify_native_parity(root, checks, driver, checker, parity_dir)
        result["llvmBitParity"] = verify_llvm_bits(root, checks, driver, checker, work / "llvm-bits")
        result["llvmIntegerParity"] = verify_llvm_integers(root, checks, driver, checker, work / "llvm-integers")
        result["memoryPolicy"] = verify_memory_policy(root, checks, driver, checker, cxx, work / "memory-policy")
        result["cppAPIParity"] = verify_cpp_api_parity(command, checks, checker, cxx, work, root, env)
        result["concurrentExamples"] = {}
        for source in concurrent_examples:
            run = command("run", "-koichiro", checker, "-cxx", cxx, "-run-timeout", "10s",
                          root / source, env=env, success="checked concurrent example")
            if run.stdout != "42\n":
                raise RuntimeError(f"unexpected result for {source}: {run.stdout!r}")
            result["concurrentExamples"][source] = run.stdout
        if list(run_temp.iterdir()) or any(work.glob(".pomec-*")):
            raise RuntimeError("temporary build or output staging remains")
        result["workflows"] = ["doctor", "init", "test", "fmt", "bindings", "deps",
                               "build-object", "emit-assembly", "freestanding-core"]
        result["sourceExtensions"] = {".pome": "default", ".kirsrc": "accepted"}
    if (inputs != checks.smoke_inputs(root) | {path: checks.digest(root / path) for path in extra}
            or hashes != {name: checks.digest(path) for name, path in tools.items()}):
        raise RuntimeError("verification inputs changed")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    cxx = Path(shutil.which("clang++")).absolute()
    result = verify(args.root.resolve(), args.driver.resolve(), args.koichiro.resolve(), cxx)
    args.report.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
