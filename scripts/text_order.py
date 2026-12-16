"""Counterbalanced two-program comparisons with an identical-binary control."""

import hashlib
import math
import os
import random
import re
from statistics import median

from native_parity import run
from text_cost import OPS, SIZES, checked_run


def order_schedule(rounds, seed):
    """Shuffle within blocks so either program leads exactly once per block."""
    if rounds < 2 or rounds % 2:
        raise ValueError("need a positive even number of rounds")
    rng = random.Random(seed)
    first = []
    for _ in range(rounds // 2):
        side = rng.randrange(2)
        first.extend((side, 1 - side))
    return first


def summarize(first, left, right):
    if not len(first) == len(left) == len(right) or not first or len(first) % 2:
        raise ValueError("incomplete measurements")
    if any(sorted(first[i:i+2]) != [0, 1] for i in range(0, len(first), 2)):
        raise ValueError("unbalanced measurement order")
    if min(left) <= 0 or min(right) <= 0:
        raise ValueError("invalid duration")
    ratios = [a / b for a, b in zip(left, right)]
    # The geometric mean cancels a stable multiplicative first-position bias.
    blocks = [math.sqrt(a*b) for a, b in zip(ratios[::2], ratios[1::2])]
    center = median(blocks)
    return {"leftFirstRatio": median(r for i, r in zip(first, ratios) if i == 0),
            "rightFirstRatio": median(r for i, r in zip(first, ratios) if i == 1),
            "balancedRatio": center, "blockMAD": median(abs(v-center) for v in blocks),
            "leftFasterBlocks": sum(v < 1 for v in blocks)}


def study(binaries, work, cpu, rounds=40, seed=211):
    pairs = [("cpp", "cpp"), ("pome", "cpp")]
    if "baseline" in binaries:
        pairs.append(("baseline", "cpp"))
    if "direct" in binaries:
        pairs.append(("pome", "direct"))
    affinity = os.sched_getaffinity(0)
    result = {}
    try:
        os.sched_setaffinity(0, {cpu})
        for name in OPS:
            result[name] = {}
            for size in SIZES:
                calls = min(65536, (4194304 if name in ("compact", "rejoin") else 8388608) // size)
                case = {}
                result[name][size] = case
                for k, pair in enumerate(pairs):
                    first = order_schedule(rounds, seed + k + size)
                    times = [[], []]
                    for index in first:
                        for side in (index, 1-index):
                            value = checked_run([binaries[pair[side]]], work, name, size, calls)
                            times[side].append(value)
                    case["/".join(pair)] = {
                        "calls": calls, "first": first, "batchNs": times,
                        "medianNsPerCall": [median(t)/calls for t in times],
                        **summarize(first, *times)}
    finally:
        os.sched_setaffinity(0, affinity)
    return {"cpu": cpu, "rounds": rounds, "seed": seed, "operations": result}


def linked_code(binaries, work):
    """Compare linked sections, including resolved calls, constants and the shared runner."""

    result = {}
    for label, binary in binaries.items():
        sections = {}
        for section in (".text", ".rodata"):
            path = work / (label + section)
            run(["objcopy", "-O", "binary", "-j", section, binary, path], work)
            content = path.read_bytes()
            if not content:
                raise ValueError(f"missing {section} for {label}")
            sections[section] = {"bytes": len(content), "sha256": hashlib.sha256(content).hexdigest()}
        headers = run(["objdump", "-h", binary], work)
        start = int(re.search(r"(?m)^\s*\d+\s+\.text\s+[0-9a-f]+\s+([0-9a-f]+)", headers)[1], 16)
        text = (work / (label + ".text")).read_bytes()
        entries = {}
        for line in run(["nm", "-C", "-S", binary], work).splitlines():
            match = re.match(r"^([0-9a-f]+) ([0-9a-f]+) T text_cost::(\w+)\(", line)
            if match and match[3] in OPS:
                addr, size = int(match[1], 16), int(match[2], 16)
                if addr < start or addr + size > start + len(text) or not size:
                    raise ValueError("public entry outside .text")
                body = text[addr-start:addr-start+size]
                instructions = run(["objdump", "-d", "--no-show-raw-insn",
                                    f"--start-address={addr}", f"--stop-address={addr+size}", binary], work)
                # Replace only direct call destinations with resolved symbol names.
                # Keep instruction addresses and every other operand intact.
                listing = [re.sub(r"\bcall\s+[0-9a-f]+ (<[^>]+>)", r"call \1", line)
                           for line in instructions.splitlines() if re.match(r"^\s*[0-9a-f]+:", line)]
                if not listing:
                    raise ValueError("missing disassembly")
                entries[match[3]] = {"address": addr, "bytes": size,
                                     "sha256": hashlib.sha256(body).hexdigest(),
                                     "namedCallsSHA256": hashlib.sha256("\n".join(listing).encode()).hexdigest()}
        if set(entries) != set(OPS):
            raise ValueError(f"missing public functions for {label}")
        result[label] = {"sections": sections, "publicEntries": entries}
    return result
