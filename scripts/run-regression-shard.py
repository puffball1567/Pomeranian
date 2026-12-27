#!/usr/bin/env python3
"""Run one partition of a Go test package, including its selected subtests."""

import argparse
import re
import subprocess


def list_tests(package):
    result = subprocess.run(
        ["go", "test", "-buildvcs=false", "-list", "^(Test|Fuzz|Example)", package],
        check=True,
        stdout=subprocess.PIPE,
        text=True,
    )
    names = [
        line for line in result.stdout.splitlines()
        if re.fullmatch(r"(?:Test|Fuzz|Example)\w*", line)
    ]
    if not names or len(names) != len(set(names)):
        raise SystemExit(f"Invalid test inventory for {package}:\n{result.stdout}")
    return sorted(names)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("package")
    parser.add_argument("shard", type=int, help="one-based shard number")
    parser.add_argument("total", type=int, help="number of shards")
    args = parser.parse_args()
    if not 1 <= args.shard <= args.total:
        parser.error("shard must be between 1 and total")

    names = list_tests(args.package)
    selected = names[args.shard - 1::args.total]
    if not selected:
        parser.error(f"{args.package} has fewer tests than shards")
    print(
        f"{args.package}: shard {args.shard}/{args.total} "
        f"runs {len(selected)} of {len(names)} top-level tests",
        flush=True,
    )
    pattern = "^(" + "|".join(selected) + ")$"
    return subprocess.run([
        "go", "test", "-v", "-buildvcs=false", "-p=1", "-parallel=1",
        "-count=1", "-timeout=2h", "-run", pattern, args.package,
    ]).returncode


if __name__ == "__main__":
    raise SystemExit(main())
