#!/usr/bin/env python3
"""Run one partition of a Go test package, including its selected subtests."""

import argparse
import json
from pathlib import Path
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


def select_shards(names, total, weights=None):
    if weights is None:
        return [names[index::total] for index in range(total)]
    durations = weights["seconds"]
    fallback = weights["default_seconds"]
    shards = [[] for _ in range(total)]
    loads = [0] * total
    for name in sorted(names, key=lambda item: (-durations.get(item, fallback), item)):
        index = min(range(total), key=loads.__getitem__)
        shards[index].append(name)
        loads[index] += durations.get(name, fallback)
    return shards


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("package")
    parser.add_argument("shard", type=int, help="one-based shard number")
    parser.add_argument("total", type=int, help="number of shards")
    parser.add_argument("--weights", type=Path, help="recorded test duration estimates")
    args = parser.parse_args()
    if not 1 <= args.shard <= args.total:
        parser.error("shard must be between 1 and total")

    names = list_tests(args.package)
    weights = None
    if args.weights:
        weights = json.loads(args.weights.read_text())
        if not all(
            type(seconds) is int and seconds > 0
            for seconds in [weights["default_seconds"], *weights["seconds"].values()]
        ):
            parser.error("test weights must be positive whole seconds")
    selected = select_shards(names, args.total, weights)[args.shard - 1]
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
