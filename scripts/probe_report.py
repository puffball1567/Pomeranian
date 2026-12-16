"""Record native probe builds and render comparable rows from saved runs."""

import argparse
from datetime import datetime, timezone
import hashlib
import json
import math
from pathlib import Path
import platform
import shutil
from statistics import geometric_mean, median
import subprocess


def digest(path):
    result = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            result.update(block)
    return result.hexdigest()


def identity(args, fixture, timer, probes, flags):
    compiler = Path(shutil.which(args.cxx))
    tools = {"compiler": compiler, "frontend": args.frontend, "koichiro": args.koichiro,
             "current": args.driver}
    if args.previous_driver:
        tools["previous"] = args.previous_driver
    sources = {"timer": timer, "source": fixture / "main.pome", "reference": fixture / "reference.cpp"}
    # Hash the actual translation units including benchmark wrappers.
    sources.update({p.stem: p.with_suffix(".cpp") for p in probes})
    return {
        "timestampUTC": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        "target": platform.system() + " " + platform.machine(),
        "flags": flags,
        "versions": {k: subprocess.check_output([tools[k], "--version"], text=True).splitlines()[0]
                     for k in ("compiler", "koichiro")},
        "toolSHA256": {k: digest(p) for k, p in tools.items()},
        "sourceSHA256": {k: digest(p) for k, p in sources.items()},
    }


def verify_samples(data):
    """Recompute archived ratios from per-call times in each link position."""
    for pair, rows in data["ratios"].items():
        b, a = pair.split("/")
        positions = {(r["driverLeft"], r["linkedFirst"]) for r in rows}
        if a == b or len(rows) != 4 or positions != {(a, a), (a, b), (b, a), (b, b)}:
            raise ValueError(f"incomplete positions for {pair}")
        for clock in ("elapsed", "cpu"):
            ratios = []
            for row in rows:
                samples = row["samplesNsPerCall"]
                x, y = samples[clock + "A"], samples[clock + "B"]
                if len(x) != 12 or len(y) != 12 or any(t <= 0 or not math.isfinite(t) for t in x + y):
                    raise ValueError(f"invalid {clock} samples for {pair}")
                ratio = median(j / i for i, j in zip(x, y))
                if not math.isclose(ratio, row[clock + "Ratio"]):
                    raise ValueError(f"incorrect {clock} median for {pair}")
                ratios.append(ratio)
            if not math.isclose(geometric_mean(ratios), data["balanced"][pair][clock + "Ratio"]):
                raise ValueError(f"incorrect {clock} aggregate for {pair}")


def render_row(data):
    pair = "current/handwritten"
    ratio = data["balanced"][pair]
    times = [r["elapsedRatio"] for r in data["ratios"][pair]]
    control = data["balanced"].get("control/current")
    same = f'{control["elapsedRatio"]:.3f}' if control else "—"
    return (f'| {data["workload"]} | {data["compiler"]} | {data["cpu"]} | '
            f'{ratio["elapsedRatio"]:.3f} | {min(times):.3f}–{max(times):.3f} | '
            f'{ratio["cpuRatio"]:.3f} | {same} |')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("reports", nargs="+", type=Path)
    args = parser.parse_args()
    print("| Workload | Compiler | CPU | Elapsed | Position range | CPU time | Control |")
    print("| --- | --- | ---: | ---: | ---: | ---: | ---: |")
    for report in args.reports:
        data = json.loads(report.read_text())
        verify_samples(data)
        print(render_row(data))


if __name__ == "__main__":
    main()
