#!/usr/bin/env python3
"""Compare the Pomeranian directive inventory with the Koichiro registry and binary."""
import argparse
import json
from pathlib import Path
import re
import subprocess
import tempfile


def registry(source):
    cfront = source / "internal/cfront"
    collectors = cfront / "annotations.go"
    if collectors.is_file():
        core = re.search(r"^var engineCoreDirectives = \[\]string\{(.*?)\}", collectors.read_text(), re.M | re.S)
        plugins = sorted(cfront.glob("ann_*.go"))
        if core is None or not plugins:
            raise ValueError("Koichiro Go directive registry is incomplete")
        keys = set(re.findall(r'"(@\w+)"', core[1]))
        for plugin in plugins:
            keys.update(re.findall(r'^\s*register\w+\("(@\w+)"', plugin.read_text(), re.M))
        return keys
    collectors = source / "src/read_annotations.nim"
    if not collectors.is_file():
        collectors = source / "src/cfront_annotations.nim"
    core = re.search(r"^const engineCoreDirectives\* = \[(.*?)\]", collectors.read_text(), re.M | re.S)
    if core is None:
        raise ValueError("Koichiro core directive registry not found")
    keys = set(re.findall(r'"(@\w+)"', core[1]))
    plugins = source / "src/annotations"
    registrations = re.findall(r"^import (\w+)\s*$", (plugins / "all.nim").read_text(), re.M)
    if not keys or not registrations:
        raise ValueError("Koichiro directive registry is empty")
    for name in registrations:
        keys.update(re.findall(r'^\s*register\w+\("(@\w+)"', (plugins / f"{name}.nim").read_text(), re.M))
    return keys


def compare(label, actual, expected):
    if actual != expected:
        raise ValueError(f"{label}: missing {sorted(expected - actual)}, extra {sorted(actual - expected)}")


def check_binary(tool, keys):
    with tempfile.TemporaryDirectory(prefix="pomec-koichiro-inventory-") as scratch:
        path = Path(scratch) / "annotations.cpp"
        marker = "// @unknown_pomec_inventory_control"
        path.write_text("void probe() {}\n" + "\n".join(f"// {key}" for key in sorted(keys)) + f"\n{marker}\n")
        run = subprocess.run([tool, "strip", "--stdout", path], check=True, capture_output=True,
                             text=True, timeout=30)
        lines = [line for line in run.stdout.splitlines() if line.strip()]
        if lines != ["void probe() {}", marker]:
            raise ValueError(f"selected Koichiro does not strip the expected directives: {lines}")
        if "@valid_after_move" in keys:
            check_valid_after_move(tool, path)
        check_owned_returns(tool, path)


def check_owned_returns(tool, path):
    """Confirm ownership declarations are checked against the function body."""
    for expression, expected in (
        ("std::malloc(8)", set()),
        ("&storage", {"CONTRACT_NOT_HONORED"}),
        ("unknown()", {"OWNED_RETURN_UNPROVEN"}),
    ):
        path.write_text(f"""// @koichiro file
#include <cstdlib>
extern void *unknown();
static int storage;
// @owns(ret)
void *factory() {{ return {expression}; }}
""")
        check_report(tool, path, f"@owns {expression}", expected)


def check_report(tool, path, name, expected):
    run = subprocess.run([tool, "--format=json", path, "--", "-std=c++20"],
                         capture_output=True, text=True, timeout=30)
    report = json.loads(run.stdout)
    compare(name, {entry["code"] for entry in report["findings"]}, expected)
    if (run.returncode != int(bool(expected)) or report["tool"] != "koichiro"
            or report["version"] != 1 or report["coverage"]["unsafeVouches"] != []
            or (not expected and report["coverage"]["red"] != 0)):
        raise ValueError(f"unexpected Koichiro report for {name}")


def check_valid_after_move(tool, path):
    """Check the native class contract without compiling or running a failing case."""
    source = """// @koichiro file
#include <string>
#include <utility>
// @valid_after_move
class Label {
public:
  std::string text;
  Label(Label&& source) noexcept : text(std::move(source.text)) { source.text.clear(); }
};
int read_label(Label value) {
  Label other(std::move(value));
  return value.text.empty() ? 0 : 1;
}
"""
    for name, code, expected in (
        ("reset", source, set()),
        ("unmarked", source.replace("// @valid_after_move", ""), {"USE_AFTER_MOVE"}),
        ("missing reset", source.replace("source.text.clear();", ""),
         {"USE_AFTER_MOVE", "VALID_AFTER_MOVE_NOT_ESTABLISHED"}),
    ):
        path.write_text(code)
        check_report(tool, path, f"@valid_after_move {name}", expected)


def main():
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--koichiro-source", type=Path, required=True)
    args.add_argument("--koichiro", type=Path, required=True)
    options = args.parse_args()
    root = Path(__file__).resolve().parent.parent
    document = (root / "docs/koichiro-annotation-progress.md").read_text()
    rows = re.findall(r"^\| `(@\w+)` \| (Source|Pending) \|", document, re.M)
    listed = {name for name, _ in rows}
    if len(listed) != len(rows):
        raise ValueError("duplicate annotation rows in the inventory")
    keys = registry(options.koichiro_source)
    compare("Koichiro registry", listed, keys)
    direct = {name for name, state in rows if state == "Source"}
    parser = (root / "frontend/cpp/parser.cpp").read_text().split("void read_koichiro_annotation(", 1)[1]
    parser = parser.split("KoichiroAnnotations koichiro_annotations()", 1)[0]
    axis_mapping = (root / "frontend/cpp/source_koichiro.hpp").read_text()
    parsed = re.findall(r'(?:take\(|peek\(\) == )"(\w+)"', parser)
    parsed.extend(re.findall(r'annotation == "(\w+)"', axis_mapping))
    compare("Pomeranian source parser", direct, {"@" + name for name in parsed})
    if f"**{len(direct)} of {len(listed)}**" not in document:
        raise ValueError("inventory summary does not match its source rows")
    check_binary(options.koichiro.resolve(), keys)
    print(f"{len(listed)} Koichiro directive names tracked, {len(direct)} direct source forms, "
          f"{len(listed - direct)} pending")


if __name__ == "__main__":
    main()
