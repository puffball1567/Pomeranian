#!/usr/bin/env python3
"""Exercise C record, buffer and callback imports with the public compiler."""
import argparse
import copy
import json
import os
from pathlib import Path
import re
import runpy
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
FIXTURE = ROOT / "internal/cppfrontendtest/testdata/c_projections"
GATE = runpy.run_path(str(ROOT / "scripts/verify-bootstrap.py"))["gate"]


def check_bit_field_layout(run, standard):
    def layouts(compiler, language, dialect):
        dump = run(compiler, "-x", language, "-std=" + dialect, "-Xclang",
                   "-fdump-record-layouts-complete", "-fsyntax-only", "api.h")
        result = {}
        counts = {"Reading": 7, "Frame": 2, "ExtendedBits": 7, "Envelope": 2, "CompactBits": 2}
        for name, count in counts.items():
            record = re.search(rf"^\s*0 \| struct {name}\n((?:[^\n]+\n)+)", dump, re.M)
            if record is None:
                raise RuntimeError(f"{compiler}: layout missing for {name}")
            fields = re.findall(r"^[ \t]*(\d+(?::(?:\d+-\d+|-))?) \|", record[1], re.M)
            dimensions = re.search(r"\[sizeof=(\d+), .*?align=(\d+)", record[1])
            if len(fields) != count or dimensions is None:
                raise RuntimeError(f"{compiler}: incomplete layout for {name}")
            result[name] = fields, dimensions.groups()
        return result

    native = layouts("clang", "c", standard)
    adapter = layouts("clang++", "c++", "c++20")
    if native != adapter or not any(offset.endswith(":-") for offset in native["Reading"][0]):
        raise RuntimeError(f"bit-field layout differs, C={native}, C++={adapter}")
    print(f"C and C++ bit-field ABI layouts matched: {native}")


def verify(driver, checker, work, *, lsan=False, fixture=FIXTURE, cbss=None):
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

    for source in fixture.iterdir():
        shutil.copyfile(source, work / source.name)
    c_source, generated = work / "api.c", work / "generated.cpp"
    cpp_reference = fixture.name == "c_packed_records"
    reference = work / ("reference.cpp" if cpp_reference else "reference.c")
    standard = json.loads((work / "pomec.json").read_text())["cHeaders"][0].get("standard", "c11")
    reference_standard = "c++20" if cpp_reference else standard
    GATE(checker, reference, [work], work, standard=reference_standard)
    flags = ["-O2", "-gdwarf-4", "-Wall", "-Wextra", "-Werror"]
    if cbss:
        link = ["-L.", "-Wl,-rpath,$ORIGIN", "-lcbss"]
    else:
        GATE(checker, c_source, [work], work, standard=standard)
        run("clang", "-std=" + standard, *flags, "-c", c_source, "-o", "fixture.o")
        run("ar", "rcs", "libfixture.a", "fixture.o")
        link = ["fixture.o"]
    run("clang++" if cpp_reference else "clang", "-std=" + reference_standard,
        *flags, reference, *link, "-o", "reference")
    expected = run("./reference")
    actual = run(driver, "run")
    if expected != ("1\n" if cbss else "42\n") or actual != expected:
        raise RuntimeError(f"{fixture.name}: C returned {expected!r}, Pomeranian returned {actual!r}")
    reference_language = "C++" if cpp_reference else "C"
    print(f"{fixture.name}: {reference_language} and Pomeranian returned {actual.strip()}")
    run(driver, "emit", "-executable", "-o", generated, "-project", "pomec.json")
    GATE(checker, generated, [work], work)
    if fixture.name == "c_record_bit_fields":
        check_bit_field_layout(run, standard)
    if fixture == FIXTURE and "std::in_range<unsigned short>" not in generated.read_text():
        raise RuntimeError("missing count narrowing check for the uint16_t buffer length")
    for mode in ("sanitize", "valgrind"):
        sanitize = ["-fsanitize=address,undefined", "-fno-sanitize-recover=all",
                    "-fno-pie"] if mode == "sanitize" else []
        if not cbss:
            run("clang", "-std=" + standard, *flags, *sanitize, "-c", c_source, "-o", "fixture.o")
        run("clang++", "-std=c++20", *flags, *sanitize, "-no-pie", "-I.", generated,
            *link, "-o", "client")
        log = work / "valgrind.log"
        runner = ["valgrind", "--leak-check=full", "--errors-for-leak-kinds=all",
                  "--error-exitcode=99", f"--log-file={log}"] if mode == "valgrind" else []
        if run(*runner, "./client", extra_env={"ASAN_OPTIONS": f"detect_leaks={int(lsan)}:halt_on_error=1"}) != expected:
            raise RuntimeError(f"unexpected result under {mode}")
        if mode == "valgrind":
            summary = log.read_text()
            if "in use at exit: 0 bytes in 0 blocks" not in summary or "ERROR SUMMARY: 0 errors" not in summary:
                raise RuntimeError(f"Valgrind did not establish a clean exit: {summary[-1000:]}")
        print(f"{fixture.name} under {mode}: passed")

    if cbss:
        return
    if fixture.name == "c_packed_records":
        run(driver, "check", "-D", "POME_TEST_PACK_MISMATCH",
            expect="C record layout mismatch: size of struct PackedFrame")
        run(driver, "check", "-D", "POME_TEST_MEMBER_MISMATCH",
            expect="C record layout mismatch: offset of struct PackedReading.tag")
        print("C packed records: incompatible C++ packing and reordered members rejected")
        if shutil.which("gcc") and shutil.which("g++"):
            run("gcc", "-std=" + standard, *flags, "-c", c_source, "-o", "fixture-gcc.o")
            for source, executable in ((reference, "reference-gcc"), (generated, "client-gcc")):
                run("g++", "-std=c++20", *flags, source, "fixture-gcc.o", "-o", executable)
                if run("./" + executable) != expected:
                    raise RuntimeError(f"unexpected result from {executable}")
            print("C packed records: GCC and G++ matched")
        return
    if fixture.name == "c_record_bit_fields":
        header = work / "api.h"
        original = header.read_text()
        field = "    uint8_t flags : 5;\n"
        constructor = ("#ifdef __cplusplus\n"
                       "    CompactBits(const CompactBits& other) : kind(other.kind), flags(other.flags) {}\n"
                       "#endif\n")
        try:
            header.write_text(original.replace(field, field + constructor, 1))
            run(driver, "check", expect="expected a trivial C record result")
        finally:
            header.write_text(original)
        (work / "main.pome").write_text(
            'import c { VolatileBits } from "telemetry";\nfunction result(): int64_t { return 0; }\n')
        run(driver, "check", expect="C bit-field requires a supported integer or boolean member")
        print("C record bit-fields: volatile field and nontrivial C++ return rejected")
        return
    if fixture.name == "c_record_anonymous":
        (work / "main.pome").write_text(
            'import c { Ambiguous } from "packets";\nfunction result(): int64_t { return 0; }\n')
        run(driver, "check", expect="active-member contract")
        print("C anonymous records: untagged union with multiple alternatives rejected")
        return
    if fixture.name == "c_static_array_minimum":
        project = work / "pomec.json"
        original = json.loads(project.read_text())
        for extent, nullable, diagnostic in ((3, False, "below the static C array minimum 4"),
                                             (4, True, "requires a non-nullable buffer")):
            changed = copy.deepcopy(original)
            changed["cHeaders"][0]["functions"][0]["buffers"][0].update(extent=extent, nullable=nullable)
            project.write_text(json.dumps(changed))
            run(driver, "check", expect=diagnostic)
        project.write_text(json.dumps(original))
        (work / "main.pome").write_text(
            'import c { runtime_minimum } from "minimum";\nfunction result(): int64_t { return 0; }\n')
        run(driver, "check", expect="requires a positive constant minimum extent")
        print("C static array parameters: short fixed extent, nullable buffer and variable bound rejected")
        return
    if fixture.name == "c_fixed_array_declarators":
        project = work / "pomec.json"
        base = json.loads(project.read_text())
        for function_index, changes, expected in (
            (1, {"extent": 1}, "fixed row extent 1 is below the static C array minimum 2"),
            (2, {"extent": None}, "C row buffer requires a fixed row extent"),
            (2, {"countUnit": "bytes"}, "C row buffer count measures rows"),
            (2, {"extent": 86}, "C row buffer requires supported scalars and at most 256 elements"),
        ):
            changed = copy.deepcopy(base)
            buffer = changed["cHeaders"][0]["functions"][function_index]["buffers"][0]
            buffer.update(changes)
            if buffer["extent"] is None:
                del buffer["extent"]
            project.write_text(json.dumps(changed))
            run(driver, "check", expect=expected)
        project.write_text(json.dumps(base))
        (work / "main.pome").write_text(
            'import c { mutable_rows } from "rows";\nfunction result(): int64_t { return 0; }\n')
        run(driver, "check", expect="C row buffer requires a non-nullable read-only pointer to const rows")
        print("C fixed rows: short and oversized extents, dynamic and byte counts, and mutable rows rejected")
        return
    if fixture.name == "c_writable_rows":
        adapter = generated.read_text()
        call = adapter.index("const auto status = ::edit_rows(")
        writeback = adapter.index("p0[1][2] = static_cast<std::int32_t>(p0_rows[1][2]);")
        finish = adapter.index("return static_cast<std::int32_t>(status);", call)
        if not call < writeback < finish:
            raise RuntimeError("C row adapter must write back after the call and before returning its status")
        project = work / "pomec.json"
        base = json.loads(project.read_text())
        for changes, expected in (
            ({"extent": 1}, "below the static C array minimum 2"),
            ({"invalidResult": 2147483648}, "invalidResult is outside the C result type's range"),
            ({"countUnit": "bytes"}, "C row buffer count measures rows"),
        ):
            changed = copy.deepcopy(base)
            changed["cHeaders"][0]["functions"][0]["buffers"][0].update(changes)
            project.write_text(json.dumps(changed))
            run(driver, "check", expect=expected)
        project.write_text(json.dumps(base))
        source = work / "main.pome"
        original = source.read_text()
        source.write_text(original.replace("let matrix:", "const matrix:"))
        run(driver, "check", expect="writable C buffer requires mutable array storage")
        source.write_text(original.replace("edit_rows(matrix, 6)", "edit_rows([[2, -3, 1], [7, 11, 4]], 6)"))
        run(driver, "check", expect="writable C buffer requires an array variable of the exact type")
        source.write_text(original.replace("edit_rows(matrix, 6)", "edit_rows(matrix, matrix[0][1])"))
        run(driver, "check", expect="ownership alias")
        base["cHeaders"][0]["functions"][0]["name"] = "inspect_rows"
        project.write_text(json.dumps(base))
        source.write_text('import c { inspect_rows } from "rows";\nfunction result(): int64_t { return 0; }\n')
        run(driver, "check", expect="writable C row buffer requires mutable rows")
        print("C writable rows: invalid extent, status, count, and destination storage rejected")
        return
    if fixture.name == "c_record_arrays":
        for name, diagnostic in [("unspecified", "no prototype"), ("Tail", "runtime extent"),
                                 ("Addresses", "unsupported C pointer"), ("LargeGrid", "unsupported C struct")]:
            (work / "main.pome").write_text(
                f'import c {{ {name} }} from "tiles";\nfunction result(): int64_t {{ return 0; }}\n')
            run(driver, "check", expect=diagnostic)
        print("C record arrays and prototypes: 4 invalid imports rejected")
        return
    if fixture.name == "c_retained":
        verify_retained_rejections(run, driver, work)
        return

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
         "retained callback with a context requires a queue adapter"),
        ("invalid-context", lambda c: c["functions"][3]["callbacks"][0].update(context="value"),
         "requires a borrowing contract"),
        ("nullable-dynamic-buffer", lambda c: c["functions"][5]["buffers"][0].pop("extent"),
         "positive fixed extent"),
        ("invalid-count-unit", lambda c: c["functions"][7]["buffers"][0].update(countUnit="words"),
         "countUnit must be elements or bytes"),
        ("layout-with-element-count", lambda c: c["functions"][6]["buffers"][0].pop("countUnit"),
         "layout requires a non-nullable buffer counted in bytes"),
        ("layout-missing-field", lambda c: c["functions"][6]["buffers"][0]["layout"].update(width="region.missing"),
         "selects a missing C struct field"),
        ("layout-borrowed-pointer", lambda c: c["functions"][6]["buffers"][0]["layout"].update(height="bytes"),
         "must refer to an independent C parameter"),
        ("layout-out-of-range-status", lambda c: c["functions"][6]["buffers"][0]["layout"].update(invalidResult=4294967296),
         "invalidResult is outside the C result type's range"),
        ("write-without-status", lambda c: c["functions"][8]["buffers"][0].pop("invalidResult"),
         "needs an explicit invalidResult"),
        ("write-without-count", lambda c: c["functions"][8]["buffers"][0].pop("count"),
         "non-nullable counted writable buffer"),
        ("write-to-const-pointer", lambda c: c["functions"][7]["buffers"][0].update(writable=True, invalidResult=0),
         "requires a pointer to mutable scalar elements"),
        ("undeclared-write", lambda c: c["functions"][8].update(buffers=[{"pointer": "dst", "count": "count"}]),
         "requires a pointer to const scalar elements"),
        ("write-out-of-range-status", lambda c: c["functions"][8]["buffers"][0].update(invalidResult=2147483648),
         "invalidResult is outside the C result type's range"),
    ]:
        config = copy.deepcopy(original)
        update(config["cHeaders"][0])
        project.write_text(json.dumps(config))
        run(driver, "check", expect=expected)
        print(f"{name}: rejected")
    project.write_text(json.dumps(original))
    source = work / "main.pome"
    original_source = source.read_text()
    for old, new, expected in [
        ("let dst:", "const dst:", "requires mutable array storage"),
        ("let words:", "const words:", "requires mutable array storage"),
        ("fill_bytes(dst, paint())", "fill_bytes([uint8_t(0)], paint())", "requires an array variable"),
        ("update_words(words)", "update_words([uint16_t(1), uint16_t(2)])", "requires an array variable"),
        ("fill_bytes(dst, paint())", "fill_bytes(dst, arrayRead(dst, 0).value)", "ownership alias"),
    ]:
        source.write_text(original_source.replace(old, new))
        run(driver, "check", expect=expected)
        print(f"{new.rstrip(':')}: rejected")
    source.write_text(original_source.replace("pair_sum(right)", "pair_sum([uint16_t(7)])"))
    run(driver, "check", expect="array")
    print("fixed extent mismatch: rejected")
    source.write_text(original_source.replace("optional_pair_sum(present)",
                                               "optional_pair_sum({present: true, value: [uint16_t(7)]})"))
    run(driver, "check", expect="array")
    print("nullable fixed extent mismatch: rejected")
    source.write_text(original_source)
    header = work / "api.h"
    header.write_text(header.read_text().replace("/* @borrows(left) */", ""))
    run(driver, "check", expect='projected C pointer "left" requires a borrowing contract')
    print("missing buffer ownership contract: rejected")


def verify_retained_rejections(run, driver, work):
    project = work / "pomec.json"
    original = json.loads(project.read_text())
    for change, expected in [
        ({"capacity": 0}, "capacity 1..4096"),
        ({"fields": ["transient"]}, "must be scalar"),
        ({"fields": ["missing"]}, "missing or unsupported event field"),
        ({"unregister": "publish"}, "matching integer statuses"),
        ({"poll": "open_source"}, "conflicts with a C declaration"),
        ({"owner": "absent"}, "expected (owner"),
    ]:
        config = copy.deepcopy(original)
        config["cHeaders"][0]["functions"][0]["callbacks"][0]["queue"].update(change)
        project.write_text(json.dumps(config))
        run(driver, "check", expect=expected)
        print(f"invalid queue {change}: rejected")
    project.write_text(json.dumps(original))
    source = work / "main.pome"
    prefix = 'import c { open_source, close_source, open_view, close_view, View } from "events";\n'
    for action, expected in [
        ("close_source(source);", "while dependent handle"),
        ("source = open_source();", "while dependent handle"),
        ("if (true) { close_source(source); }", "while dependent handle"),
        ("const other = view;", "cannot escape"),
        ("const other = open_view(source); close_view(view); close_source(source);", "while dependent handle"),
    ]:
        source.write_text(prefix + "function result(): int64_t { let source = open_source(); "
                          "const view = open_view(source); " + action + " return 0; }")
        run(driver, "check", expect=expected)
        print(f"{action}: rejected")
    source.write_text(prefix + "function escape(): View { let source = open_source(); "
                      "const view = open_view(source); return view; } function result(): int64_t { return 0; }")
    run(driver, "check", expect="cannot escape")
    print("dependent handle return: rejected")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver", type=Path, required=True)
    parser.add_argument("--koichiro", type=Path, required=True)
    parser.add_argument("--lsan", action="store_true", help="enable leak detection in the ASan run")
    parser.add_argument("--cbss-dir", type=Path, help="run only the raster test with cbss.h and libcbss.so from this directory")
    options = parser.parse_args()
    names = ("c_raster",) if options.cbss_dir else (
        "c_projections", "c_retained", "c_record_arrays", "c_packed_records", "c_record_bit_fields",
        "c_record_anonymous", "c_static_array_minimum", "c_fixed_array_declarators", "c_writable_rows")
    fixtures = [FIXTURE.with_name(name) for name in names]
    for fixture in fixtures:
        with tempfile.TemporaryDirectory(prefix="pomec-c-projections-") as scratch:
            if options.cbss_dir:
                for name in ("cbss.h", "libcbss.so"):
                    shutil.copyfile(options.cbss_dir / name, Path(scratch) / name)
            verify(options.driver.resolve(), options.koichiro.resolve(), Path(scratch),
                   lsan=options.lsan, fixture=fixture, cbss=options.cbss_dir)
