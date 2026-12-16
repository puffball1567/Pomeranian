"""Independent uint64 calculations and invalid scalar ownership paths."""


def expected_lifetimes(x, y):
    mask = (1 << 64) - 1
    pair = x ^ (x + 2 * y) if x < y else (x ^ (x + y)) + (x + y)
    early = x + y if x == y else y + (x ^ y)
    partial = x + y if x > y else x ^ y
    count, value = y & 7, x
    while count:
        count -= 1
        if count != 4:
            value = ((value ^ count) + y) & mask
        if count == 2:
            break
    total = x
    for i in range(min(y & 7, 5)):
        if i != 1:
            total = (total + (total ^ i)) & mask
    nested = x
    additions = (0, 1, 1, 2)[y & 3]
    for i in range(x & 3):
        nested ^= (y + i + additions * nested) & mask
    end = y & 7
    post = (x + end * (end - 1) // 2 - (2 if end > 2 else 0)) ^ end
    columns = pair, early, partial, value + count, total, nested, post
    return " ".join(str(n & mask) for n in columns) + "\n"


def expected_exits(x, y):
    mask = (1 << 64) - 1
    limit, target = y & 7, x & 3
    hit = 0 < target <= limit
    first = target if hit else 1
    found = x + (first + limit) * (limit - first + 1) // 2
    if hit:
        found ^= y

    nested = x
    for i in range(y & 3):
        offset = (x & 7) - i
        if 0 <= offset < 3:
            nested = (nested + offset * (y + i)) ^ (y + i)
            break
        nested += 3 * (y + i)

    acc = y + x * min(limit, target)
    finish = (target ^ acc) + acc if target < limit else x ^ acc
    return f"{found & mask} {nested & mask} {finish & mask}\n"


def expected_bitwise(x, y):
    inverted = 255 - ((x ^ y) & 255)
    low = (x | y) & 255
    high = (x & ~y) & 0xff00
    signed = low + high
    if signed >= 0x8000:
        signed += (1 << 64) - (1 << 16)
    merged = (x ^ ((x ^ y) & (y >> 32))) & 0xffffffff
    return f"{inverted} {signed} {merged}\n"


def expected_arithmetic(x, y):
    product = (x * y) % (1 << 16)
    delta = (x - y + 128) % 256
    balance = -(x + y) % (1 << 64)
    words = [(y >> shift) & 0xffff for shift in (0, 16, 32, 48)]
    accumulated = x * 257**4 + sum(w * 257**(3 - i) for i, w in enumerate(words))
    return f"{product} {delta} {balance} {accumulated % (1 << 32)}\n"


def expected_bounded(x, y):
    packed = (x * 8 + y % 8) % 256
    sample = (x + 32768) % 65536 - 32768
    shifted = (sample // (1 << (y % 16))) % (1 << 64)
    window = (x >> (y % 29)) & 15
    value = ((x ^ y) + (1 << 63)) % (1 << 64) - (1 << 63)
    # C++ signed division truncates toward zero.
    quotient = abs(value) // 7 * (-1 if value < 0 else 1)
    buckets = (quotient ^ (value - quotient * 7)) % (1 << 64)
    odd = y + 1 - y % 2
    remainder = (x % (1 << 32)) % (odd % (1 << 32))
    return f"{packed} {shifted} {window} {buckets} {x // odd} {remainder}\n"


def expected_transforms(x, y):
    xor = x ^ y
    word = int(f"{xor & 0xffffffff:032b}"[::-1], 2)
    wide = int(f"{(x + y) % (1 << 64):064b}"[::-1], 2)
    octets = xor.to_bytes(8, "little")
    half = int.from_bytes(octets[:2], "big")
    swapped = int.from_bytes(octets, "big")
    sample = f"{x & 0xffff:016b}"
    # The signed and unsigned counts have the same residue modulo 16.
    right = -(y % 16)
    turned = int(sample[right:] + sample[:right], 2)
    value, left = f"{x:064b}", y % 64
    floor = 1 << (y.bit_length() - 1) if y else 0
    masked = int(value[left:] + value[:left], 2) ^ floor
    return f"{word} {wide} {half} {swapped} {turned} {masked}\n"


def expected_boundaries(x, y):
    modulus = 1 << 64
    sign = modulus // 2

    def signed(value):
        return (value + sign) % modulus - sign

    def ceiling(value):
        return 1 << max(value - 1, 0).bit_length()

    byte = min(max(signed(x - y), 0), 255)
    checked = min(x ^ y, 32768)
    magnitude = min(abs(signed(x + y)), sign - 1)
    power = ceiling((x ^ y) % 32768)
    capacity = ceiling((x + y) % (1 << 32)) % (1 << 32)
    aligned = 1
    if y and y & (y - 1) == 0:
        rounded = ((x + y - 1) // y) * y
        if rounded < modulus:
            aligned = rounded
    a, b = signed(x), signed(y)
    middle = (a + b + int(a > b)) // 2
    quotient = 42
    if b and (a, b) != (-sign, -1):
        quotient = abs(a) // abs(b) * (-1 if (a < 0) != (b < 0) else 1)
    results = (byte, checked, magnitude, power, capacity, aligned,
               middle % modulus, quotient % modulus, int(a < y))
    return " ".join(map(str, results)) + "\n"


def expected_overflow(x, y):
    def signed(n, width):
        sign = 1 << (width - 1)
        return (n + sign) % (2 * sign) - sign

    def encoded(n, width, is_signed):
        modulus = 1 << width
        low = -(modulus // 2) if is_signed else 0
        overflow = not low <= n < low + modulus
        return n % modulus + overflow * modulus

    modulus = 1 << 64
    sign = modulus // 2
    a, b = signed(x, 64), signed(y, 64)
    size = x * y + 64
    results = [
        encoded(signed(x, 8) + signed(y, 8), 8, True),
        encoded(x % 65536 - y % 65536, 16, False),
        encoded(signed(x, 32) * signed(y, 32), 32, True),
        size if size < modulus else 0,
    ]
    results.extend(max(0, min(n, modulus - 1)) for n in (x + y, x - y, x * y))
    results.extend(max(-sign, min(n, sign - 1)) % modulus for n in (a + b, a - b, a * b))
    return " ".join(map(str, results)) + "\n"


def expected_bytes(x, y):
    tag = ((x ^ y) % (1 << 32)).to_bytes(4, "big")[0]
    signed = ((x + y) % 65536).to_bytes(2, "little")
    word = ((x - y) % (1 << 32)).to_bytes(4, "big")
    wide = (x ^ y).to_bytes(8, "little")
    replaced = bytearray((x % (1 << 32)).to_bytes(4, "big"))
    replaced[0] = y % 256
    adjusted = bytearray(x.to_bytes(8, "little"))
    adjusted[2] = (adjusted[2] + y) % 256
    original = (x % (1 << 32)).to_bytes(4, "little")
    copy = bytearray(original)
    copy[1] ^= y % 256
    results = (tag, int.from_bytes(signed, "big", signed=True) % (1 << 64),
               int.from_bytes(word, "little"), int.from_bytes(wide, "big"),
               int.from_bytes(replaced, "big"), int.from_bytes(adjusted, "little"),
               x.to_bytes(8, "big")[y % 8], int.from_bytes(copy, "little") + original[1],
               (x + y) % (1 << 32), ((x + y) % (1 << 64)) >> 56)
    return " ".join(map(str, results)) + "\n"


def expected_fields(x, y):
    mask = (1 << 64) - 1
    total = x + y
    updated = x ^ (total & mask) if y & 1 else ((2 * x) & mask) ^ y
    # Both off-diagonal cells start at y. Only one can be overwritten.
    patched = ((x - y) & mask) ^ y if (x ^ y) & 1 else 0
    results = (((x ^ y) + x) & mask, (total & 0xffffffff) ^ y,
               (x - y) & mask, x ^ y, updated, total & mask,
               (total & mask) ^ y, total & mask, patched,
               y if total > mask else total)
    return " ".join(map(str, results)) + "\n"


def expected_borrows(x, y):
    mask = (1 << 64) - 1
    pair = (x, y)
    total = (x + y) & mask
    sample = pair[y % 4] if y % 4 < 2 else x ^ y
    signed = pair[x] if x < 2 else y + 1
    boxed = pair[y] if y < 2 else total
    updated = total ^ pair[1 - x % 4] if x % 4 < 2 else total

    def relative(bits, fallback):
        index = bits if bits < 1 << 63 else bits - (1 << 64)
        return pair[index] if -len(pair) <= index < len(pair) else fallback

    results = (total, (x ^ y) + total, (x ^ y) + 2 * x, x + 2, sample,
               signed, x + pair[x % 2], boxed, updated, x if y % 2 else x ^ y,
               sample, relative(x, y + 1), relative(y, x ^ y))
    return " ".join(str(value & mask) for value in results) + "\n"


def expected_moves(x, y):
    mask = (1 << 64) - 1
    total = x + y
    pair = (x, y)
    replaced = (x ^ y, x, x + 1, x + 1)[y % 4]
    inserted = (x, total, y, y ^ x)[x % 4]
    shifted = y if x % 4 < 2 else total
    drained = y + x if x <= 2 else y ^ 2
    results = (total, (2 * x) ^ y, total ^ (x ^ y), x ^ total, pair[y % 2],
               replaced, total ^ x, inserted, shifted, drained)
    return " ".join(str(value & mask) for value in results) + "\n"


def expected_ranges(x, y):
    mask = (1 << 64) - 1
    pair = [x, y]
    key = x ^ y
    ix, iy = x % 4, y % 4
    swapped = key + pair[x % 2]
    single = pair[iy] + 3 * pair[1 - iy] if iy < 2 else key ^ x
    remaining = pair[:]
    dest = [x + y]
    if ix + iy <= 2:
        dest.extend(remaining[ix:ix + iy])
        del remaining[ix:ix + iy]
        batch = dest[-1] + len(remaining)
    else:
        batch = dest[-1] ^ len(remaining)
    every = [key, x, y, y + 1][iy]
    left, right = pair[:], [key, x + y]
    if ix < 2 and iy < 2:
        left[ix], right[iy] = right[iy], left[ix]
        exchange = left[0] + right[1]
    else:
        exchange = left[0] ^ right[1]

    def signed(bits):
        return bits if bits < 1 << 63 else bits - (1 << 64)

    tail = len(pair[signed(x):])
    overlap = (key + 3 * (x + y) if x % 2 == 0 else x + 3 * y) + 3
    values = [x, y, key]
    pivot = signed(y)
    rotated = (values[pivot:] + values[:pivot])[-1] + 6
    del values[signed(x):signed(y)]
    erased = values[0] + 3 - len(values) if values else y
    results = (swapped, pair[y % 2], single, batch, every, exchange,
               (key if tail else y) + tail, overlap, rotated, erased)
    return " ".join(str(value & mask) for value in results) + "\n"


SUITES = {
    "ranges": (("swapStorage", "swapEmpty", "transferOne", "transferBatch", "transferEvery",
                "exchangeItem", "fillTail", "copyOverlap", "rotateReverse", "eraseSlice"), expected_ranges),
    "moves": (("moveBox", "assignBox", "replaceField", "movePage", "moveList",
               "replaceItem", "growList", "insertItem", "reorderList", "drainList"), expected_moves),
    "borrows": (("addBox", "updateCounter", "copySibling", "countSamples",
                 "readSample", "readSigned", "readField", "readBoxed", "writeBoxed",
                 "writeField", "sampleOr", "relativeSample", "relativeBoxed"), expected_borrows),
    "fields": (("replaceField", "nestedHeader", "replaceHeader", "fieldArray",
                "rowField", "replaceRow", "copyRow", "copyPayload", "patchCell",
                "checkedField"), expected_fields),
    "bytes": (("networkTag", "signedField", "swappedWord", "swappedWide", "replaceTag",
               "adjustByte", "byteAt", "copyBytes", "twoWords", "firstByte"), expected_bytes),
    "overflow": (("addByte", "subtractHalf", "multiplyWord", "allocationSize",
                  "addLimit", "subtractLimit", "multiplyLimit", "signedAddLimit",
                  "signedSubtractLimit", "signedMultiplyLimit"), expected_overflow),
    "boundaries": (("clampByte", "checkedSigned", "magnitude", "nextPower",
                    "roundedCapacity", "alignedSize", "signedMiddle",
                    "safeQuotient", "mixedLess"), expected_boundaries),
    "transforms": (("flipWord", "flipWide", "swapHalf", "swapWide",
                    "turnSample", "turnMask"), expected_transforms),
    "bounded": (("packByte", "signedShift", "windowBits", "signedBuckets",
                 "oddQuotient", "oddRemainder"), expected_bounded),
    "arithmetic": (("narrowProduct", "signedDelta", "reverseBalance", "accumulateWords"),
                   expected_arithmetic),
    "bitwise": (("invertByte", "signedMask", "mergeFlags"), expected_bitwise),
    "lifetimes": (("releasePair", "releaseEarly", "releasePartial", "loopBorrow",
                   "loopLocal", "loopNested", "loopPost"), expected_lifetimes),
    "loop-exits": (("findStep", "nestedExit", "skipOrFinish"), expected_exits),
}


def rejection_cases():
    local = "const item: CppPtr<uint64_t> = new uint64_t(x);"
    return {
        "release-borrow": ("while (x < y) { delete a; break; } delete a; delete b;",
                           "must remain live before break"),
        "release-continue": ("while (x < y) { delete a; delete b; continue; } delete a; delete b;",
                             "must remain live before continue"),
        "release-backedge": ("while (x < y) { delete a; delete b; } delete a; delete b;",
                             "must remain live for the next iteration"),
        "nested-break": ("while (x < y) { while (x == 1) { delete a; delete b; break; } }"
                         " delete a; delete b;", "must remain live before break"),
        "partial-return": ("while (x < y) { delete a; return x; } delete a; delete b;",
                           "release all live"),
        "return-local": ("while (x < y) { " + local + " delete a; delete b; return x; }"
                         " delete a; delete b;", "release all live"),
        "return-borrow": ("while (x < y) { return x; } delete a; delete b;", "release all live"),
        "iteration-leak": ("while (x < y) { " + local + " } delete a; delete b;", "missing delete"),
        "break-leak": ("while (x < y) { " + local + " if (x == 1) { break; } delete item; }"
                       " delete a; delete b;", "before break"),
        "continue-leak": ("for (let i: uint64_t = 0; i < x; i++) { " + local +
                          " if (i == 1) { continue; } delete item; } delete a; delete b;",
                          "before continue"),
        "partial": ("if (x > y) { delete a; } delete b; delete a;", "same lifetime"),
        "different": ("if (x > y) { delete a; } else { delete b; }", "same lifetime"),
        "leak": ("if (x > y) { delete b; return x; } delete a; delete b;", "release all live"),
        "double": ("delete a; delete a; delete b;", "live CppPtr"),
        "read-after-delete": ("delete a; b[0] = a[0]; delete b;", "CppPtr used after delete: a"),
        "write-after-delete": ("delete a; a[0] = x; delete b;", "CppPtr used after delete: a"),
        "borrow-after-delete": ("delete a; const p: CppPtr<uint64_t> = addressOf(a[0]); delete b;",
                                "CppPtr used after delete: a"),
        "new-owner": ("let fresh = box(a[0]); delete a; delete b;", "new permits only"),
        "use-after-join": ("if (x > y) { delete a; } else { delete a; } b[0] = a[0]; delete b;",
                           "not in scope"),
        "local-leak": ("{ const c: CppPtr<uint64_t> = new uint64_t(x); } delete b; delete a;",
                       "missing delete"),
    }
