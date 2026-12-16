"""Resolve local x86-64 vector loads for object-level comparisons."""

import re
import subprocess


def local_vectors(obj, sections, symbols):
    """Read only local, aligned constants from a relocation-free read-only section."""
    name = ".rodata.cst16"
    headers = re.findall(r"^\s*\d+\s+\.rodata\.cst16\s+([^\n]+)\n([^\n]+)", sections, re.M)
    if len(headers) != 1:
        return {}
    header, flags = headers[0]
    attributes = {flag.strip() for flag in flags.split(",")}
    if not {"CONTENTS", "READONLY", "DATA"} <= attributes or "RELOC" in attributes:
        return {}
    if not re.search(r"2\*\*(?:[4-9]|[1-9]\d+)\s*$", header):
        return {}
    raw = obj.with_suffix(".cst16.bin")
    subprocess.run(["objcopy", "-O", "binary", "-j", name, obj, raw], check=True, timeout=30)
    data = raw.read_bytes()
    if len(data) != int(header.split()[0], 16):
        raise RuntimeError(f"unexpected {name} length")
    vectors = {}
    for line in symbols.splitlines():
        fields = line.split()
        if len(fields) != 5 or fields[1:3] != ["l", name]:
            continue
        offset = int(fields[0], 16)
        if offset % 16 == 0 and offset + 16 <= len(data):
            vectors[fields[-1]] = data[offset:offset+16].hex()
    return vectors


def vector_loads(start, code, relocations, vectors):
    """Return ordered (displacement offset, bytes) pairs, or None if unresolved."""
    loads = []
    for address, kind, target in sorted(relocations):
        offset = address - start
        if kind != "R_X86_64_PC32" or offset < 4 or offset + 4 > len(code):
            return None
        # RIP-relative movdqa xmm, m128. The PC bias is the four-byte displacement.
        if code[offset-4:offset-1] != b"\x66\x0f\x6f" or code[offset-1] & 0xc7 != 5:
            return None
        match = re.fullmatch(r"([.\w]+)-0x0*4", target)
        if not match or match[1] not in vectors:
            return None
        loads.append((offset, vectors[match[1]]))
    return tuple(loads)
