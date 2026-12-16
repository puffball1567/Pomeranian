"""Differential checks, paired timing and heap measurements for API kernels."""

import hashlib
import json
import os
from statistics import median

from native_parity import run


NAMES = ("limitValue", "withinBounds", "valueTotal", "boxTotal", "rawTotal")
ROWS = 4096
MASK = (1 << 64) - 1


def validate_output(text):
    lines = text.splitlines()
    if len(lines) != ROWS:
        raise ValueError(f"expected {ROWS} input rows, got {len(lines)}")
    totals = dict.fromkeys(NAMES, 0)
    for line in lines:
        x, a, b, *actual = map(int, line.split())
        low, high = sorted((a, b))
        total = (x + a + b) & MASK
        expected = [min(max(x, low), high), int(low <= x <= high), total, total, total]
        if actual != expected:
            raise ValueError(f"incorrect results for {x, a, b}: {actual}, expected {expected}")
        for name, value in zip(NAMES, expected):
            totals[name] = (totals[name] + value) & MASK
    return {"rows": ROWS, "checksums": totals,
            "stdoutSHA256": hashlib.sha256(text.encode()).hexdigest()}


def checked_batch(command, work, name, repeats, checksum):
    output = run(command, work, f"{name} {repeats}\n")
    warm, actual, ns, cpu_ns = map(int, output.split())
    if warm != checksum or actual != (repeats * checksum) & MASK or ns <= 0 or cpu_ns <= 0:
        raise ValueError(f"{name}: invalid batch or clock reading: {output}")
    return ns, cpu_ns


def summarize(series, calls):
    ratios = [a / b for a, b in zip(series["pome"], series["cpp"])]
    center = median(ratios)
    return {
        "batchNs": series,
        "medianNsPerCall": {k: median(v) / calls for k, v in series.items()},
        "medianPairedRatio": center,
        "pairedRatioMAD": median(abs(x - center) for x in ratios),
    }


def paired_timing(binaries, work, checksums, samples, repeats, cpu):
    if samples < 4 or samples % 2 or not 1 <= repeats <= 65536:
        raise ValueError("use an even sample count >= 4 and 1 to 65536 repeats")
    previous = os.sched_getaffinity(0)
    if cpu not in previous:
        raise ValueError(f"CPU {cpu} unavailable")
    timings = {name: {"pome": [], "cpp": []} for name in NAMES}
    cpu_times = {name: {"pome": [], "cpp": []} for name in NAMES}
    try:
        os.sched_setaffinity(0, {cpu})
        for i in range(samples):
            for j, name in enumerate(NAMES):
                order = ("cpp", "pome") if (i + j) % 2 else ("pome", "cpp")
                for label in order:
                    duration, cpu_ns = checked_batch([binaries[label]], work, name, repeats, checksums[name])
                    timings[name][label].append(duration)
                    cpu_times[name][label].append(cpu_ns)
    finally:
        os.sched_setaffinity(0, previous)
    result = {name: summarize(series, repeats * ROWS) for name, series in timings.items()}
    for name, series in cpu_times.items():
        result[name]["cpuTime"] = summarize(series, repeats * ROWS)
    return {"cpu": cpu, "pairs": samples, "callsPerBatch": repeats * ROWS, "kernels": result}


def heap_totals(data):
    if data["mode"] != "heap" or not data["pps"]:
        raise ValueError("missing Valgrind DHAT heap observations")
    fields = {"blocks": "tbk", "bytes": "tb", "peakLiveBytes": "gb", "endLiveBytes": "eb"}
    return {label: sum(point[key] for point in data["pps"]) for label, key in fields.items()}


def heap_profile(binary, work, checksums):
    # Subtract runs differing by one batch to remove process startup and warmup.
    result = {}
    report = work / "heap.json"
    for name in NAMES:
        profiles = []
        for repeats in (1, 2):
            report.unlink(missing_ok=True)
            checked_batch(["valgrind", "--tool=dhat", "--mode=heap",
                           f"--dhat-out-file={report}", binary], work, name, repeats, checksums[name])
            profiles.append(heap_totals(json.loads(report.read_text())))
        delta = {key: profiles[1][key] - profiles[0][key] for key in ("blocks", "bytes")}
        if min(delta.values()) < 0:
            raise ValueError(f"{name}: unstable allocation counts: {profiles}")
        result[name] = {"processTotals": profiles, "extraBatch": delta}
    return result


def allocation_elision(code, heap, name):
    evidence = {}
    for label in ("pome", "cpp"):
        direct = code["valueTotal"]["bodySHA256"][label]
        allocated = code[name]["bodySHA256"][label]
        evidence[label] = {
            "sameBodyAsValue": None if None in (direct, allocated) else direct == allocated,
            "sameEntryCost": (code["valueTotal"]["entryJumpBytes"].get(label, 0) ==
                              code[name]["entryJumpBytes"].get(label, 0)),
            "controlBlocks": heap["O0"][label][name]["extraBatch"]["blocks"],
            "releaseBlocks": heap["O2"][label][name]["extraBatch"]["blocks"],
        }
    return evidence


def require_elision(result):
    for name in ("boxTotal", "rawTotal"):
        require_kernel_elision(result, name)
    for label, kernels in result["heap"]["O2"].items():
        for kernel, metrics in kernels.items():
            if any(metrics["extraBatch"].values()):
                raise ValueError(f"unexpected release heap allocation in {label}/{kernel}")


def require_kernel_elision(result, name):
    for label, evidence in result["allocationElision"][name].items():
        if (not evidence["sameBodyAsValue"] or not evidence["sameEntryCost"]
                or evidence["controlBlocks"] != ROWS or evidence["releaseBlocks"] != 0):
            raise ValueError(f"{name} elision unconfirmed for {label}: {evidence}")


def require_retained(profiles):
    for label in ("cpp", "pome"):
        for name in NAMES:
            count = ROWS if name in ("boxTotal", "rawTotal") else 0
            profile = profiles[label][name]
            if profile["extraBatch"] != {"blocks": count, "bytes": count * 8}:
                raise ValueError(f"unexpected retained allocation count for {label}/{name}")
            if any(p["endLiveBytes"] for p in profile["processTotals"]):
                raise ValueError(f"live heap at exit for {label}/{name}")
