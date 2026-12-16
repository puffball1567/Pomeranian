"""Compare x86-64 ELF function bytes without treating unresolved relocations as code."""

from dataclasses import dataclass
import hashlib
import re
import subprocess

from native_parity_constants import local_vectors, vector_loads


@dataclass(frozen=True)
class Function:
    start: int
    code: bytes
    relocated: bool = False
    loads: tuple = ()
    relocations: tuple = ()

    @property
    def digest(self):
        return None if self.relocated else hashlib.sha256(self.code).hexdigest()


def text_functions(obj):
    def dump(*options):
        return subprocess.check_output(["objdump", *options, obj], text=True, timeout=30)

    if "file format elf64-x86-64" not in dump("-f"):
        raise RuntimeError("machine-code comparison requires x86-64 ELF objects")
    raw = obj.with_suffix(".text.bin")
    subprocess.run(["objcopy", "-O", "binary", "-j", ".text", obj, raw], check=True, timeout=30)
    code = raw.read_bytes()
    relocations = []
    for line in dump("-r", "-j", ".text").splitlines():
        if re.match(r"^[0-9a-f]+\s+", line):
            address, kind, target = line.split(maxsplit=2)
            relocations.append((int(address, 16), kind, target.strip()))
    table = dump("-t")
    vectors = local_vectors(obj, dump("-h"), table) if relocations else {}
    symbols = {}
    for line in table.splitlines():
        fields = line.split()
        if len(fields) < 6 or fields[2:4] != ["F", ".text"]:
            continue
        start, size = int(fields[0], 16), int(fields[4], 16)
        if not size or start + size > len(code):
            raise RuntimeError(f"invalid .text function extent: {line}")
        refs = [r for r in relocations if start <= r[0] < start + size]
        data = code[start:start+size]
        loads = vector_loads(start, data, refs, vectors)
        relative = tuple((addr - start, kind, symbol) for addr, kind, symbol in refs)
        symbols[fields[-1]] = Function(start, data, bool(refs), loads or (), relative)
    return symbols


def implementation(entry, functions):
    # Accept one complete direct relative jump to the start of another function.
    # Never compare a byte substring or guess the destination of a relocation.
    if entry.relocated or (len(entry.code), entry.code[:1]) not in ((2, b"\xeb"), (5, b"\xe9")):
        return entry
    offset = int.from_bytes(entry.code[1:], "little", signed=True)
    target = entry.start + len(entry.code) + offset
    candidates = {fn for fn in functions.values() if fn.start == target}
    if len(candidates) != 1:
        raise RuntimeError(f"unresolved local jump to {target:#x}")
    return candidates.pop()


def compare_code(objects, names):
    tables = {label: text_functions(objects[label]) for label in ("pome", "cpp")}
    results = {}
    for name in names:
        entries = {label: table[name] for label, table in tables.items()}
        bodies = {label: implementation(entry, tables[label]) for label, entry in entries.items()}
        results[name] = {
            "entryEqual": equal(entries.values()),
            "entryMatchesReference": matches_reference(entries),
            "bodyEqual": equal(bodies.values()),
            "bodyBytes": {k: len(fn.code) for k, fn in bodies.items()},
            "bodySHA256": {k: fn.digest for k, fn in bodies.items()},
            "entryJumpBytes": {k: len(fn.code) for k, fn in entries.items() if bodies[k] != fn},
        }
        if any(fn.relocated for fn in bodies.values()):
            # Retain the unlinked evidence separately. Matching symbol names
            # alone cannot establish what a linker will resolve them to.
            results[name]["unlinked"] = {
                k: {"textSHA256": hashlib.sha256(fn.code).hexdigest(), "relocations": fn.relocations}
                for k, fn in bodies.items()
            }
            results[name]["vectorLoads"] = {k: fn.loads or None for k, fn in bodies.items()}
            results[name]["bodyWithConstantsEqual"] = equal_with_constants(bodies.values())
    return results


def object_body_matches(row):
    """Compare unlinked code and local relocation records without assuming link targets."""
    if row["bodyEqual"] is not None:
        return row["bodyEqual"]
    unlinked = row["unlinked"]
    vectors = row["vectorLoads"]
    return (unlinked["cpp"] == unlinked["pome"] and vectors["cpp"] == vectors["pome"])


def equal(functions):
    if any(fn.relocated for fn in functions):
        return None
    return len({fn.code for fn in functions}) == 1


def equal_with_constants(functions):
    if any(fn.relocated and not fn.loads for fn in functions):
        return None
    return len({(fn.code, fn.loads) for fn in functions}) == 1


def matches_reference(entries):
    # The ABI spelling of a public entry does not identify its implementation language.
    return equal_with_constants([entries["pome"], entries["cpp"]])
