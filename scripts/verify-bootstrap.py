#!/usr/bin/env python3
"""Verify a built Pomeranian bundle using public commands and native memory tools."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

AXES = ("ownership", "bounds", "initialisation")
MODES = ("O0", "O2", "asan-O0", "asan-O2", "valgrind-O0", "valgrind-O2")
REFERENCE = "examples/native-build/reference.cpp"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def check_tools(manifest, checker, cxx):
    tools = manifest["toolSHA256"]
    if digest(checker) != tools["koichiro"] or digest(cxx) != tools["cxx"]:
        raise RuntimeError("checker or native compiler does not match the source build")
    if "koichiro-c" in tools:
        companion = checker.resolve().with_name("koichiro-c")
        if not companion.is_file():
            candidate = shutil.which("koichiro-c")
            if candidate is None:
                raise RuntimeError("koichiro-c is missing")
            companion = Path(candidate)
        if digest(companion) != tools["koichiro-c"]:
            raise RuntimeError("koichiro-c does not match the source build")


def invoke(args, *, cwd, env=None, timeout=90):
    return subprocess.run([str(a) for a in args], cwd=cwd, env=env,
                          capture_output=True, text=True, timeout=timeout)


def require_success(result, phase):
    if result.returncode != 0:
        raise RuntimeError(f"{phase} failed ({result.returncode}): {result.stderr}")
    return result.stdout


def gate(checker, unit, include_dirs, work, *, standard="c++20"):
    args = [checker, "--format=json", unit, "--", "-std=" + standard]
    args.extend("-I" + str(p) for p in include_dirs)
    result = invoke(args, cwd=work)
    # The checker writes rejected findings to JSON on stdout. Preserve the
    # location and diagnostic even when the process has no stderr output.
    if result.returncode and result.stdout:
        try:
            report = json.loads(result.stdout)
        except json.JSONDecodeError:
            report = None
        if isinstance(report, dict) and report.get("tool") == "koichiro":
            findings = report.get("findings")
            if isinstance(findings, list) and findings and isinstance(findings[0], dict):
                issue = findings[0]
                raise RuntimeError(
                    f"Koichiro rejected {unit.name} ({len(findings)} findings)\n"
                    f"{issue.get('file', unit.name)}:{issue.get('line', '?')} "
                    f"{issue.get('code', 'unknown')} {issue.get('message', '')}")
    data = json.loads(require_success(result, "Koichiro"))
    if (data.get("version") != 1 or data.get("tool") != "koichiro"
            or data.get("findings") != []
            or data.get("coverage", {}).get("red") != 0
            or data.get("coverage", {}).get("unsafeVouches") != []):
        raise RuntimeError("Koichiro report is incomplete or has findings/vouches")
    scopes = data.get("scope", [])
    if len(scopes) != 1 or Path(scopes[0]["file"]).resolve() != unit.resolve():
        raise RuntimeError("Koichiro did not report the expected translation unit")
    scope = scopes[0]
    for name in AXES:
        axis = scope.get("axes", {}).get(name, {})
        if (axis.get("mode") != "file" or axis.get("checked") != scope.get("functions")
                or axis.get("unchecked", []) != []):
            raise RuntimeError("Koichiro did not enable complete " + name + " checking")
    coverage = data["coverage"]
    return {"functions": scope["functions"], "modeled": coverage.get("memoryFunctions", 0),
            "verified": coverage.get("verified", 0), "axes": list(AXES)}


def build_reference(root, checker, cxx, includes, work):
    unit, program = root / REFERENCE, work / "cpp-reference"
    scope = gate(checker, unit, includes, work)
    flags = ["-std=c++20", "-Wall", "-Wextra", "-Werror"]
    flags += ["-I" + str(path) for path in includes]
    require_success(invoke([cxx, *flags, unit, "-o", program], cwd=work), "handwritten C++ reference build")
    return program, scope


def check_program(cxx, unit, includes, work, mode, expected):
    binary = work / (unit.stem + "-" + mode)
    optimize = "-O0" if mode.endswith("O0") else "-O2"
    flags = ["-std=c++20", "-Wall", "-Wextra", "-Werror", optimize,
             "-gdwarf-4", "-fno-pie", "-no-pie"]
    if mode.startswith("asan"):
        flags += ["-fsanitize=address,undefined", "-fno-sanitize-recover=all"]
    elif not mode.startswith("valgrind"):
        flags += ["-fsanitize=undefined", "-fno-sanitize-recover=all"]
    flags += ["-I" + str(p) for p in includes]
    require_success(invoke([cxx, *flags, unit, "-o", binary], cwd=work), "native compilation")
    args = [binary]
    if mode.startswith("valgrind"):
        args = ["valgrind", "--error-exitcode=99", "--leak-check=full",
                "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary]
    env = os.environ.copy()
    env.update(ASAN_OPTIONS="detect_leaks=0:halt_on_error=1", UBSAN_OPTIONS="halt_on_error=1")
    result = invoke(args, cwd=work, env=env)
    if require_success(result, mode) != expected:
        raise RuntimeError(mode + " output differs from the handwritten C++ reference")
    entry = {"mode": mode, "stdout": result.stdout, "exit": result.returncode}
    if mode.startswith("valgrind"):
        if ("in use at exit: 0 bytes in 0 blocks" not in result.stderr
                or "ERROR SUMMARY: 0 errors" not in result.stderr):
            raise RuntimeError("Valgrind did not establish a clean exit")
        entry["memory"] = [line.split("==", 2)[-1].strip()
                           for line in result.stderr.splitlines()
                           if any(key in line for key in ("in use at exit:", "total heap usage:", "ERROR SUMMARY:"))]
    elif result.stderr:
        raise RuntimeError(mode + " produced unexpected diagnostics: " + result.stderr)
    return entry


def smoke_inputs(root):
    files = [root / "scripts/verify-bootstrap.py", root / REFERENCE]
    for directory in ("examples/quickstart", "examples/native-string-arrays"):
        for path in sorted((root / directory).rglob("*")):
            if path.is_symlink():
                raise RuntimeError("smoke source symlinks are not supported")
            if path.is_file():
                files.append(path)
    return {path.relative_to(root).as_posix(): digest(path) for path in files}


def check_implementation(root, manifest):
    for name, expected in manifest.get("sourceFiles", {}).items():
        relative = Path(name)
        if relative.is_absolute() or ".." in relative.parts or "\\" in name:
            raise RuntimeError("build manifest has an invalid source path")
        source = root / relative
        if source.is_symlink() or not source.resolve().is_relative_to(root):
            raise RuntimeError("build manifest source escapes the selected root")
        if digest(source) != expected:
            raise RuntimeError("implementation changed since bootstrap: " + name)
    if not manifest.get("sourceFiles"):
        raise RuntimeError("build manifest source inventory is missing")


def verify(root, bundle, checker, cxx):
    manifest_path = bundle / "build-manifest.json"
    manifest_hash = digest(manifest_path)
    manifest = json.loads(manifest_path.read_text())
    check_implementation(root, manifest)
    source_hashes = smoke_inputs(root)
    if manifest.get("schemaVersion") != 1 or manifest.get("product") != "Pomeranian":
        raise RuntimeError("unsupported bundle manifest")
    driver_name = "pomec" if "pomec" in manifest.get("artifacts", {}) else "pomeranian"
    expected = {driver_name, "pomeranian-bindings", "pomeranian-frontend"}
    if set(manifest.get("artifacts", {})) != expected:
        raise RuntimeError("bundle artifact inventory is incomplete")
    for name in expected:
        if digest(bundle / name) != manifest["artifacts"][name]:
            raise RuntimeError("bundle artifact changed: " + name)
    check_tools(manifest, checker, cxx)
    result = {"schemaVersion": 3, "version": manifest["version"],
              "profile": "linux/amd64-clang-libstdc++",
              "buildManifestSHA256": manifest_hash, "toolSHA256": manifest["toolSHA256"],
              "sourceFiles": source_hashes,
              "bundleArtifacts": manifest["artifacts"], "examples": []}
    with tempfile.TemporaryDirectory(prefix="pomeranian-release-smoke-") as scratch:
        work = Path(scratch)
        relocated = work / "relocated bundle"
        relocated.mkdir()
        for name in expected:
            shutil.copy2(bundle / name, relocated / name)
        driver = relocated / driver_name
        bindings = relocated / "pomeranian-bindings"
        env = os.environ.copy()
        env["PATH"] = ""
        for name in (driver_name, "pomeranian-bindings"):
            output = require_success(invoke([relocated / name, "-version"], cwd=work, env=env), "version")
            if output != name + " " + manifest["version"] + "\n":
                raise RuntimeError("inconsistent bundle version")
        # Resolve a driver symlink outside the bundle, without frontend flags.
        link = work / driver_name
        link.symlink_to(driver)
        native_sources = root / "examples/native-string-arrays"
        native = work / "native snapshot"
        native.mkdir()
        shutil.copy2(native_sources / "api.hpp", native / "api.hpp")
        shutil.copy2(native_sources / "selections.json", native / "selections.json")
        header = work / "native-api.cpp"
        header.write_text((native / "api.hpp").read_text().replace("#pragma once\n", ""))
        result["nativeHeader"] = gate(checker, header, [native], work)
        reference, result["referenceKoichiro"] = build_reference(root, checker, cxx, [native], work)
        catalog = work / "bindings.json"
        catalog.write_text(require_success(invoke([bindings, "-plan", native / "selections.json", "-I", native], cwd=work), "binding discovery"))
        cases = [("quickstart", root / "examples/quickstart/main.kirsrc", []),
                 ("modules", root / "examples/quickstart/modules.kirsrc", []),
                 ("native-strings", native_sources / "main.kirsrc", ["-cpp-bindings", catalog])]
        for name, source, options in cases:
            unit = work / (name + ".cpp")
            output = require_success(invoke([link, "-koichiro", checker, "-I", native,
                                             *options, "-executable", source], cwd=work), "source generation")
            if not output.startswith("// @koichiro file\n// @spatial file\n// @initcheck file\n"):
                raise RuntimeError("public C++ output lost mandatory checker opt-ins")
            unit.write_text(output)
            ir = require_success(invoke([driver, "-koichiro", checker, "-I", native,
                                         *options, "-emit", "kir", source], cwd=work), "KIR generation")
            if not isinstance(json.loads(ir).get("version"), int):
                raise RuntimeError("invalid public KIR output")
            entry = {"name": name, "source": str(source.relative_to(root)),
                     "cppSHA256": digest(unit), "koichiro": gate(checker, unit, [native], work)}
            entry["cppStdout"] = require_success(invoke([reference, name], cwd=work), "C++ reference")
            entry["executions"] = [check_program(cxx, unit, [native], work, mode, entry["cppStdout"])
                                   for mode in MODES]
            result["examples"].append(entry)
            print(name + ": " + ", ".join(MODES), flush=True)
        invalid = work / "invalid.kirsrc"
        invalid.write_text('function result():int64{return "invalid";}')
        failed = invoke([driver, "-koichiro", checker, "-executable", invalid], cwd=work)
        if failed.returncode != 1 or failed.stdout or not failed.stderr:
            raise RuntimeError("invalid source did not fail without a partial artifact")
        frontend = relocated / "pomeranian-frontend"
        frontend.rename(relocated / "frontend.saved")
        failed = invoke([driver, "-koichiro", checker, "-executable", cases[0][1]], cwd=work)
        if failed.returncode != 1 or failed.stdout:
            raise RuntimeError("missing sibling frontend did not fail closed")
        result["diagnostics"] = {"invalidSource": "rejected-no-artifact", "missingFrontend": "rejected-no-artifact"}
    check_implementation(root, manifest)
    if smoke_inputs(root) != source_hashes or digest(manifest_path) != manifest_hash:
        raise RuntimeError("smoke source/script or build manifest changed during verification")
    for name in expected:
        if digest(bundle / name) != manifest["artifacts"][name]:
            raise RuntimeError("bundle artifact changed during verification: " + name)
    check_tools(manifest, checker, cxx)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bundle", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--cxx", default="clang++")
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    compiler = shutil.which(args.cxx)
    if compiler is None or shutil.which("valgrind") is None:
        parser.error("Clang and Valgrind are required for the complete smoke matrix")
    if os.uname().sysname != "Linux" or os.uname().machine != "x86_64":
        parser.error("this first release smoke profile requires Linux x86_64")
    # Keep clang++'s executable name: resolving its symlink to clang changes
    # driver mode and can omit the C++ standard library at the link step.
    data = verify(args.root.resolve(), args.bundle.resolve(), args.koichiro.resolve(), Path(compiler).absolute())
    args.report.write_text(json.dumps(data, indent=2) + "\n")


if __name__ == "__main__":
    main()
