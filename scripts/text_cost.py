"""Byte-level validation and paired measurements of string operations."""

import hashlib
import json
import os
from statistics import median

from api_cost import heap_totals
from native_parity import run


SIZES = (32, 1024, 8192)
OPS = {"lower": bytes.lower, "upper": bytes.upper,
       "rejoin": lambda x: b"::".join(x.split(b",")),
       "compact": lambda x: x.replace(b",", b"")}


def sample(size):
    return bytes(44 if i % 37 == 0 else (37 * i + 13) % 256 for i in range(size))


def verify(text):
    inputs = [sample(n) for n in (0, 1, 2, 15, 16, 17, 32, 255, 256, 1024, 8192)]
    inputs.extend([b",,a,,b,", b"a\0B,\xff,z", b"," * 257])
    expected = [op(value).hex() for value in inputs for op in OPS.values()]
    if text != "".join(line + "\n" for line in expected):
        raise ValueError("byte mismatch or missing text result")
    return {"results": len(expected), "stdoutSHA256": hashlib.sha256(text.encode()).hexdigest()}


def checked_run(cmd, work, op, size, calls):
    expected = OPS[op](sample(size))
    rounds, tail = divmod(calls, len(expected))
    checksum = calls * len(expected) + rounds * sum(expected) + sum(expected[:tail])
    length, observed, elapsed = map(int, run(cmd, work, f"{op} {size} {calls}\n").split())
    if length != len(expected) or observed != checksum or elapsed <= 0:
        raise ValueError(f"bad sample for {op} size {size}, calls {calls}")
    return elapsed


def per_call(first, last, extra):
    result = {}
    for key in ("blocks", "bytes"):
        amount, remainder = divmod(last[key] - first[key], extra)
        if amount < 0 or remainder:
            raise ValueError(f"unstable allocation delta for {key}")
        result[key] = amount
    return result


def heap_profile(binary, work, op, size):
    report = work / f"{binary.name}-{op}-{size}.json"
    totals = []
    for calls in (1, 9):
        report.unlink(missing_ok=True)
        checked_run(["valgrind", "--tool=dhat", "--mode=heap",
                     f"--dhat-out-file={report}", binary], work, op, size, calls)
        totals.append(heap_totals(json.loads(report.read_text())))
    return {"processTotals": totals, "perCall": per_call(*totals, 8)}


def paired_timing(binaries, work, cpu, samples):
    affinity = os.sched_getaffinity(0)
    result = {}
    try:
        os.sched_setaffinity(0, {cpu})
        for name in OPS:
            result[name] = {}
            for size in SIZES:
                calls = (262144 if name in ("rejoin", "compact") else 2097152) // size
                order = list(binaries)
                times = {label: [] for label in order}
                for _ in range(samples):
                    for label in order:
                        times[label].append(checked_run([binaries[label]], work, name, size, calls))
                    order = order[1:] + order[:1]
                result[name][size] = {
                    "calls": calls, "batchNs": times,
                    "medianNsPerCall": {k: median(v) / calls for k, v in times.items()},
                    "medianPomeRatio": {k: median(t / ref for t, ref in zip(times["pome"], v))
                                        for k, v in times.items() if k != "pome"}}
    finally:
        os.sched_setaffinity(0, affinity)
    return {"cpu": cpu, "samples": samples, "operations": result}
