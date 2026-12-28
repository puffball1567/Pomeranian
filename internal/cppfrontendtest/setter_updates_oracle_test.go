package cppfrontendtest

import (
	"math"
	"reflect"
	"strconv"
)

// These operations use Go's typed arithmetic directly. Every reached update
// invokes a setter, and old values and method receivers are copied explicitly.
func handwrittenSetterInteger[T fixedInteger](seed uint64) []collectionValue {
	value := T(seed)
	old := value
	out := []collectionValue{collectionToken(old), collectionToken(old)}
	save := func() { out = append(out, collectionToken(value)) }
	value += T(seed ^ 0x9e3779b97f4a7c15)
	save()
	value -= T(seed >> 7)
	save()
	value *= T(seed | 1)
	save()
	value /= T(seed%7 + 1)
	save()
	value %= T(3)
	save()
	value &= T(0x55)
	save()
	mask := uint64(0xaa)
	value |= T(mask)
	save()
	value ^= T(0x3f)
	save()
	// C++ promotes narrow integers to int before either shift.
	width := uint64(max(32, reflect.TypeOf(value).Bits()))
	value <<= seed % width
	save()
	value >>= (seed >> 6) % width
	save()
	value++
	save()
	value++
	save()
	value--
	save()
	value--
	save()
	value += T(1)
	save()
	return append(out, collectionToken(T(15)))
}

func handwrittenSetterFloat[T float32 | float64](value T) []collectionValue {
	out := []collectionValue{setterFloatToken(value), setterFloatToken(value)}
	save := func() { out = append(out, setterFloatToken(value)) }
	value += T(3.25)
	save()
	value -= T(.5)
	save()
	value *= T(-2)
	save()
	value /= T(4)
	save()
	value++
	save()
	value++
	save()
	value--
	save()
	value--
	save()
	return append(out, setterFloatToken(T(8)))
}
func setterFloatToken[T float32 | float64](value T) collectionValue {
	if math.IsNaN(float64(value)) {
		return collectionValue{token: "nan"}
	}
	return collectionToken(value)
}
func handwrittenSetterString(seed uint64) []collectionValue {
	old := strconv.FormatUint(seed, 10) + "\x00long-owned-abcdefghijklmnopqrstuvwxyz"
	first := old + "\xff\x00🐱"
	return []collectionValue{collectionToken(old), collectionToken(old), collectionToken(first), collectionToken(first + first), collectionToken("2")}
}
func setterUpdateInputs() []uint64 {
	out := []uint64{0x7f800000, 0xff800000, 0x7fc00001, 0xffc00001, 0x80000000, 0x7f7fffff, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000000001, 0xfff8000000000001, 0x7fefffffffffffff, 0x8000000000000000}
	for _, n := range lazyOwnerInputs() {
		out = append(out, uint64(n))
	}
	return out
}
