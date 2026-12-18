#!/usr/bin/env python3
"""Exercise the public manager with two trusted, already checked compiler bundles."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile


def verify(current, previous, work):
    root = Path(__file__).resolve().parent.parent
    executable = current / "pomec"
    bin_dir = work / "user's bin"
    launcher = bin_dir / "pomec"
    env = dict(os.environ, POMEC_BIN=str(bin_dir))
    env.pop("KIR_KOICHIRO", None)

    def command(*args, success=True):
        result = subprocess.run(args, cwd=work, capture_output=True, env=env,
                                text=True, timeout=120)
        if (result.returncode == 0) != success:
            raise RuntimeError(f"{args}: {result.stderr}")
        return result.stdout.strip()

    def version(directory):
        return json.loads((directory / "build-manifest.json").read_text())["version"]

    old, new = version(previous), version(current)
    if old == new:
        raise ValueError("the test requires two different releases")

    command(executable, "self", "install", "--from", current)
    command(launcher, "self", "install", "--from", previous)
    assert command(launcher, "version") == "pomec " + old
    assert "* v" + old in command(launcher, "versions").splitlines()
    command(launcher, "use", "--offline", "v" + new)
    assert command(launcher, "version") == "pomec " + new
    assert "Koichiro:" in command(launcher, "doctor")
    assert command(launcher, "run", root / "examples/quickstart/main.pome") == "42"
    command(launcher, "use", "--offline", old)
    assert command(launcher, "version") == "pomec " + old
    command(launcher, "use", "--offline", new)
    retained = bin_dir / "pomec-releases"
    frontend = retained / old / "pomeranian-frontend"
    original = frontend.read_bytes()
    frontend.write_bytes(b"changed")
    command(launcher, "use", "--offline", old, success=False)
    assert command(launcher, "version") == "pomec " + new
    assert not list(retained.glob(".install-*"))
    frontend.write_bytes(original)
    assert "Would remove" in command(launcher, "self", "uninstall", "--dry-run")
    command(launcher, "self", "uninstall", "--yes", "--version", new, success=False)
    command(launcher, "self", "uninstall", "--yes", "--version", old)
    assert not (retained / old).exists()
    assert command(launcher, "version") == "pomec " + new
    sibling = bin_dir / "another-tool"
    sibling.write_text("preserve")
    command(launcher, "self", "uninstall", "--yes")
    assert not launcher.exists() and not retained.exists()
    command(executable, "self", "install", "--from", previous)
    command(launcher, "self", "uninstall", "--yes")
    assert not launcher.exists() and not retained.exists()
    assert sibling.read_text() == "preserve" and (previous / "pomec").is_file()
    print(f"pomec {old} and {new}: switching, execution, rollback and removal passed")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--current", type=Path, required=True)
    parser.add_argument("--previous", type=Path, required=True)
    options = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="pomec-versions-") as scratch:
        verify(options.current.resolve(), options.previous.resolve(), Path(scratch))
