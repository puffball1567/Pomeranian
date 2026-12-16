#!/usr/bin/env python3
"""Track exact scalar object matches separately from size and runtime results."""

import argparse
import json
from pathlib import Path

from native_parity_code import object_body_matches
from scalar_lifetime_cases import SUITES


def match_kind(row):
    if object_body_matches(row):
        return "exact"
    if row["bodyEqual"] is None:
        refs = row["unlinked"]
        if refs["pome"]["textSHA256"] == refs["cpp"]["textSHA256"]:
            return "sameTextDifferentReferences"
    return "differentText"


def check_inputs(name, before, after):
    for field in ("kernels", "inputSHA256", "expectedSHA256", "compileFlags", "modes",
                  "inputPairs", "checksPerImplementationPerMode"):
        if before[field] != after[field]:
            raise ValueError(f"{name} changed {field}")
    for key in ("frontend", "cxx", "koichiro"):
        if before["toolSHA256"][key] != after["toolSHA256"][key]:
            raise ValueError(f"{name} changed {key}")
    for key in ("kernels.pome", "reference.cpp", "runner.cpp", "kernels.h",
                "native_parity_code.py", "native_parity.py", "cost_build.py",
                "verify-scalar-lifetimes.py", "scalar_lifetime_cases.py"):
        if before["sourceSHA256"][key] != after["sourceSHA256"][key]:
            raise ValueError(f"{name} changed {key}")


def compare_suite(name, before, after):
    check_inputs(name, before, after)
    result = {}
    names = before["kernels"]
    for mode in ("O2", "retained"):
        old, new = (report["machineCode"][mode] for report in (before, after))
        if set(old) != set(names) or set(new) != set(names) or len(set(names)) != len(names):
            raise ValueError(f"{name}/{mode} inventory differs")
        rows = {}
        for kernel in names:
            a, b = old[kernel], new[kernel]
            if a["bodyBytes"]["cpp"] != b["bodyBytes"]["cpp"] or any(
                    a.get(key, {}).get("cpp") != b.get(key, {}).get("cpp")
                    for key in ("bodySHA256", "unlinked", "vectorLoads")):
                raise ValueError(f"{name}/{mode}/{kernel} reference body changed")
            rows[kernel] = {"before": match_kind(a), "after": match_kind(b),
                            "beforeBytes": a["bodyBytes"]["pome"],
                            "afterBytes": b["bodyBytes"]["pome"],
                            "referenceBytes": b["bodyBytes"]["cpp"]}
        result[mode] = rows
    return result


def summarize(suites, mode):
    rows = {f"{suite}/{fn}": row for suite, modes in suites.items()
            for fn, row in modes[mode].items()}
    return {
        "functions": len(rows),
        "before": sum(row["before"] == "exact" for row in rows.values()),
        "after": sum(row["after"] == "exact" for row in rows.values()),
        "gained": [key for key, r in rows.items() if r["before"] != "exact" and r["after"] == "exact"],
        "lost": [key for key, r in rows.items() if r["before"] == "exact" and r["after"] != "exact"],
        "sameTextDifferentReferences": [key for key, r in rows.items() if r["after"] == "sameTextDifferentReferences"],
        "larger": [key for key, r in rows.items() if r["afterBytes"] > r["beforeBytes"]],
    }


def compare_directories(before, after):
    suites = {}
    drivers = {}
    for name in SUITES:
        pair = []
        for label, path in (("before", before), ("after", after)):
            data = json.loads((path / (name + ".json")).read_text())
            driver = data["toolSHA256"]["driver"]
            if drivers.setdefault(label, driver) != driver:
                raise ValueError(f"mixed driver builds in {path}")
            pair.append(data)
        suites[name] = compare_suite(name, *pair)
    return {"drivers": drivers, "suites": suites,
            "summary": {m: summarize(suites, m) for m in ("O2", "retained")}}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--before", type=Path, required=True)
    parser.add_argument("--after", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    report = compare_directories(args.before, args.after)
    args.report.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    print(json.dumps(report["summary"], indent=2))
    if any(summary["lost"] for summary in report["summary"].values()):
        raise SystemExit("previous exact matches lost")
