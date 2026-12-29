#!/usr/bin/env python3
"""Verify check/emit/help through public commands without publishing artifacts."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


def verify_red(checks, driver, checker, work, program, library, env):
    proxy = work / "red-checker"
    proxy.write_text(
        '#!/usr/bin/env python3\n'
        'import json, os, subprocess, sys\n'
        'result = subprocess.run([os.environ["POMEC_TEST_KOICHIRO"], *sys.argv[1:]], capture_output=True)\n'
        'if result.returncode == 0:\n'
        '    report = json.loads(result.stdout)\n'
        '    assert not report["findings"] and report["coverage"]["red"] == 0\n'
        '    report["coverage"]["red"] = 1\n'
        '    print(json.dumps(report))\n'
        'else:\n'
        '    sys.stdout.buffer.write(result.stdout)\n'
        '    sys.stderr.buffer.write(result.stderr)\n'
        'sys.exit(result.returncode)\n'
    )
    proxy.chmod(0o700)
    env = dict(env, KIR_KOICHIRO=str(proxy), POMEC_TEST_KOICHIRO=str(checker))
    kept = work / "previous-artifact"
    kept.write_text("previous successful artifact")
    binary = work / "rejected-binary"
    cases = [
        ("legacy-stdout", ["-executable", program]),
        ("cpp-stdout", ["emit", "-executable", program]),
        ("kir-file", ["emit", "-emit", "kir", "-o", kept, program]),
        ("cpp-header", ["emit", "-library", "command_api", "-header", library]),
        ("cabi-header", ["emit", "-library", "command_api", "-cabi-header", library]),
        ("assembly", ["emit", "-emit", "asm", "-o", kept, program]),
        ("build", ["build", "-o", binary, program]),
        ("check", ["check", program]),
        ("run", ["run", program]),
        ("test", ["test", program]),
    ]
    for name, args in cases:
        rejected = checks.invoke([driver, *args], cwd=work, env=env)
        if (rejected.returncode != 1 or rejected.stdout or "koichiro reported Red" not in rejected.stderr
                or binary.exists() or kept.read_text() != "previous successful artifact"
                or list(Path(env["TMPDIR"]).iterdir()) or list(work.glob(".pomec-*"))):
            raise RuntimeError(f"{name} did not block a Red result and preserve artifacts: {rejected.stderr}")
    return [name for name, _ in cases]


def verify(args):
    root, driver, checker = args.root.resolve(), args.driver.resolve(), args.koichiro.resolve()
    previous = sys.dont_write_bytecode
    sys.dont_write_bytecode = True
    try:
        spec = importlib.util.spec_from_file_location("bootstrap_checks", root / "scripts/verify-bootstrap.py")
        checks = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(checks)
    finally:
        sys.dont_write_bytecode = previous
    files = [root / "scripts/verify-compiler-commands.py", root / "scripts/verify-bootstrap.py",
             root / "examples/compiler-commands/library.kirsrc", root / checks.REFERENCE]
    files += [p for directory in ("examples/quickstart", "examples/native-string-arrays")
              for p in sorted((root / directory).rglob("*")) if p.is_file()]
    identities = {p.relative_to(root).as_posix(): checks.digest(p) for p in files}
    tools = {"pomec": driver, "frontend": driver.parent / "pomeranian-frontend", "koichiro": checker,
             "bindings": args.bindings.resolve(), "go": Path(shutil.which("go")).absolute(),
             "cxx": Path(shutil.which("clang++")).absolute()}
    hashes = {name: checks.digest(path) for name, path in tools.items()}
    report = {"schemaVersion": 2, "profile": "linux/amd64-check-emit", "sourceFiles": identities,
              "toolSHA256": hashes, "examples": [], "rejections": []}
    with tempfile.TemporaryDirectory(prefix="pomec-commands-smoke-") as scratch:
        work = Path(scratch)
        native = work / "native headers"
        native.mkdir()
        for name in ("api.hpp", "selections.json"):
            shutil.copy2(root / "examples/native-string-arrays" / name, native / name)
        header = work / "native-api.cpp"
        header.write_text((native / "api.hpp").read_text().replace("#pragma once\n", ""))
        report["nativeHeader"] = checks.gate(checker, header, [native], work)
        reference, report["referenceKoichiro"] = checks.build_reference(root, checker, tools["cxx"], [native], work)
        catalog = native / "bindings.json"
        catalog.write_text(checks.require_success(checks.invoke(
            [tools["bindings"], "-plan", native / "selections.json", "-I", native], cwd=work), "discovery"))
        temporary = work / "check scratch"
        temporary.mkdir()
        env = os.environ.copy()
        env["TMPDIR"] = str(temporary)
        project = work / "pomec.json"
        persistent = work / "persistent-program"
        persistent.write_bytes(b"existing executable artifact")
        persistent.chmod(0o700)
        cases = [("quickstart", "examples/quickstart/main.kirsrc"),
                 ("modules", "examples/quickstart/modules.kirsrc"),
                 ("native-strings", "examples/native-string-arrays/main.kirsrc")]
        for name, source in cases:
            config = {"version": 1, "entry": str(root / source), "output": str(persistent),
                      "includeDirs": [str(native)], "libraryDirs": ["missing-link-only-directory"],
                      "libraries": ["not_installed_link_only_library"], "tools": {"koichiro": str(checker)}}
            options = ["-cpp-bindings", catalog] if name == "native-strings" else []
            if options:
                config["cppBindings"] = str(catalog)
            project.write_text(json.dumps(config))
            before = checks.digest(persistent)
            checked = checks.invoke([driver, "check", "-project", project], cwd=work, env=env)
            checks.require_success(checked, "public check")
            if checked.stdout or list(temporary.iterdir()) or checks.digest(persistent) != before:
                raise RuntimeError("check emitted/executed/preserved an unexpected artifact")
            entry = {"name": name, "source": source, "check": "passed-no-output", "emissions": []}
            for format, format_options in [("cpp", ["-executable"]), ("kir", ["-emit", "kir"])]:
                legacy = checks.require_success(checks.invoke([driver, "-koichiro", checker, *options, *format_options, root / source], cwd=work), "legacy emission")
                output = work / (name + (".cpp" if format == "cpp" else ".json"))
                emitted = checks.invoke([driver, "emit", "-project", project, *format_options, "-o", output], cwd=work)
                checks.require_success(emitted, "file emission")
                if emitted.stdout or output.read_text() != legacy or checks.digest(persistent) != before:
                    raise RuntimeError("new and legacy emission differ or project output was overwritten")
                stdout = checks.require_success(checks.invoke([driver, "emit", "-project", project, *format_options, "-o", "-"], cwd=work), "stdout emission")
                if stdout != legacy:
                    raise RuntimeError("stdout emission differs from file output")
                if format == "kir":
                    json.loads(stdout)
                entry["emissions"].append({"format": format, "sha256": checks.digest(output), "legacyMatch": True, "stdoutMatch": True})
            report["examples"].append(entry)
            print(name + ": check without linking, C++/KIR file/stdout equality passed", flush=True)
        protected = [root / cases[-1][1], project, catalog, native / "api.hpp"]
        for target in protected:
            before = checks.digest(target)
            failed = checks.invoke([driver, "emit", "-project", project, "-o", target], cwd=work)
            if failed.returncode != 1 or failed.stdout or checks.digest(target) != before:
                raise RuntimeError("emission overwrote an input")
        invalid = work / "invalid.kirsrc"
        invalid.write_text('function result(): int64 { return "invalid"; }')
        output = work / "previous.cpp"
        output.write_text("previous successful artifact")
        for command, options in [("check", []), ("emit", ["-o", output])]:
            failed = checks.invoke([driver, command, "-koichiro", checker, *options, invalid], cwd=work, env=env)
            if failed.returncode != 1 or failed.stdout or output.read_text() != "previous successful artifact" or list(temporary.iterdir()):
                raise RuntimeError("invalid source published a partial artifact")
        report["rejections"] = ["source", "project", "catalog", "native-header", "invalid-check", "invalid-emit"]
        source = root / "examples/compiler-commands/library.kirsrc"
        checked = checks.invoke([driver, "check", "-library", "command_api", "-koichiro", checker, source], cwd=work, env=env)
        checks.require_success(checked, "library source check")
        if checked.stdout or list(temporary.iterdir()):
            raise RuntimeError("library check retained an output")
        library = work / "api.cpp"
        for path, extra in [(library, []), (work / "api.hpp", ["-header"]), (work / "api.h", ["-cabi-header"])]:
            checks.require_success(checks.invoke([driver, "emit", "-koichiro", checker, "-library", "command_api", *extra, "-o", path, source], cwd=work), "library emission")
        client = work / "client.cpp"
        client.write_text('#include "api.hpp"\n#include "api.h"\n#include <iostream>\nint main(){const auto value=command_api::add(41,1);if(value!=::add(41,1)||command_api::twice(21)!=value)return 1;std::cout<<value<<"\\n";}\n// @koichiro\n// @spatial\n// @initcheck\n')
        report["libraryScopes"] = [checks.gate(checker, unit, [work], work) for unit in (library, client)]
        executable = work / "library-client"
        checks.require_success(checks.invoke([tools["cxx"], "-std=c++20", "-O2", library, client, "-o", executable], cwd=work), "library client compile")
        ran = checks.invoke([executable], cwd=work)
        expected = checks.invoke([reference, "emitted-library"], cwd=work)
        if checks.require_success(ran, "emitted library client") != checks.require_success(expected, "C++ library reference"):
            raise RuntimeError("emitted C++/C ABI library results differ from handwritten C++")
        report["library"] = {"stdout": ran.stdout, "cppStdout": expected.stdout, "exit": ran.returncode,
                              "cppHeader": "usable", "cabiHeader": "usable"}
        program = root / cases[0][1]
        report["redRejections"] = verify_red(checks, driver, checker, work, program, source, env)
        missing_checker = work / "missing-koichiro"
        for command in ([], ["emit"]):
            missing = checks.invoke([driver, *command, "-koichiro", missing_checker, program], cwd=work, env=env)
            if missing.returncode != 1 or missing.stdout or str(missing_checker) not in missing.stderr:
                raise RuntimeError("source emission did not reject an unavailable checker")
        select_target = ["-target", "x86_64-unknown-linux-gnu", "-sysroot", "/"]
        compatible = checks.invoke([driver, "emit", "-koichiro", checker, *select_target,
                                    "-data-model", "lp64", program], cwd=work, env=env)
        checks.require_success(compatible, "explicit target verification")
        incompatible = checks.invoke([driver, "emit", "-koichiro", checker, *select_target,
                                      "-data-model", "llp64", program], cwd=work, env=env)
        if incompatible.returncode != 1 or incompatible.stdout:
            raise RuntimeError("incompatible target data model was published")
        report["targetSelection"] = {"lp64": "verified", "incompatibleDataModel": "rejected"}
        help_env = os.environ.copy()
        help_env["PATH"] = ""
        for command in ("build", "run", "check", "emit", "version"):
            checked = checks.invoke([driver, "help", command], cwd=work, env=help_env)
            if not checks.require_success(checked, "tool-independent help") or checked.stderr:
                raise RuntimeError("help unexpectedly needed a native tool")
        if checks.require_success(checks.invoke([driver, "version"], cwd=work, env=help_env), "version") != checks.require_success(checks.invoke([driver, "-version"], cwd=work, env=help_env), "legacy version"):
            raise RuntimeError("version aliases differ")
        report["help"] = "passed-empty-PATH"
        if list(work.glob(".pomec-emit-*")):
            raise RuntimeError("emission staging leaked")
    if identities != {p.relative_to(root).as_posix(): checks.digest(p) for p in files} or hashes != {name: checks.digest(path) for name, path in tools.items()}:
        raise RuntimeError("verification inputs/tools changed")
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path(__file__).resolve().parent.parent)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--bindings", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    args.report.write_text(json.dumps(verify(args), indent=2) + "\n")


if __name__ == "__main__":
    main()
