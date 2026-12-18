package kir

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestRecordInfoCacheDoesNotShareMutableFields(t *testing.T) {
	typ := RecordType([]RecordField{{"entry", ArrayType(2, RecordType([]RecordField{{"value", TypeI64}}))}})
	original, ok := RecordInfo(typ)
	if !ok {
		t.Fatal("invalid fixture record")
	}
	t.Run("parallel readers", func(t *testing.T) {
		for i := range 8 {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				t.Parallel()
				for range 100 {
					fields, ok := RecordInfo(typ)
					if !ok || !slices.Equal(original, fields) {
						t.Fatalf("record metadata changed: %v", fields)
					}
					fields[0] = RecordField{"wrong", TypeBool}
				}
			})
		}
	})
	nestedInvalid := RecordType([]RecordField{{"entry", Type(`record:[{"name":"x","type":"i64","extra":0}]`)}})
	for range 2 {
		if _, ok := RecordInfo(nestedInvalid); ok {
			t.Fatal("accepted invalid nested field metadata")
		}
	}
}

func TestRecordInfoCacheBudget(t *testing.T) {
	var cache recordInfoCache
	field := strings.Repeat("a", 1<<16)
	for i := range 100 {
		fields := []RecordField{{field + fmt.Sprint(i), TypeBool}}
		cache.remember(RecordType(fields), fields)
	}
	if cache.weight > recordInfoCacheBudget || len(cache.fields) >= 100 {
		t.Fatalf("cache grew past its budget: %d bytes, %d entries", cache.weight, len(cache.fields))
	}
	oversized := RecordType([]RecordField{{strings.Repeat("x", recordInfoCacheBudget/8), TypeI64}})
	cache.remember(oversized, nil)
	if _, ok := cache.lookup(oversized); ok {
		t.Fatal("cached an oversized encoding")
	}
}

func TestRecordShapeDoesNotApproveFieldValues(t *testing.T) {
	typ := RecordType([]RecordField{{"empty", TypeVoid}})
	if _, ok := storageRecordFields(typ); !ok {
		t.Fatal("expected a canonical record shape")
	}
	if _, ok := RecordInfo(typ); ok || dynamicArrayValueElement(typ, 0) {
		t.Fatal("shape metadata bypassed field validation")
	}
}

func TestModuleUsesTypeVisitsDistinctNestedTypes(t *testing.T) {
	inner := RecordType([]RecordField{{"value", TypeI64}})
	outer := RecordType([]RecordField{{"left", inner}, {"right", inner}})
	module := Module{Functions: []Function{{Result: outer, Parameters: []Value{{Type: inner}, {Type: outer}}}}}
	visits := map[Type]int{}
	moduleUsesType(module, func(typ Type) bool {
		visits[typ]++
		return false
	})
	for _, typ := range []Type{outer, inner, TypeI64} {
		if got := visits[typ]; got != 1 {
			t.Fatalf("visits to %s = %d, want 1", typ, got)
		}
	}
	if !moduleUsesType(module, func(typ Type) bool { return typ == TypeI64 }) {
		t.Fatal("nested type was skipped")
	}
}

func TestSubstituteTypeWithCachedRecords(t *testing.T) {
	param := ParameterType("T")
	record := func(typ Type) Type {
		nested := RecordType([]RecordField{{"value", typ}})
		return RecordType([]RecordField{{"items", ArrayType(3, nested)}, {"ready", TypeBool}})
	}
	symbolic := record(param)
	original, ok := RecordInfo(symbolic)
	if !ok {
		t.Fatal("invalid symbolic fixture record")
	}
	for _, target := range []Type{TypeI32, TypeF64} {
		if got, want := substituteType(symbolic, map[string]Type{"T": target}), record(target); got != want {
			t.Fatalf("substituted type = %s, want %s", got, want)
		}
	}
	fields, _ := RecordInfo(symbolic)
	if !slices.Equal(fields, original) || substituteType(symbolic, nil) != symbolic {
		t.Fatal("substitution changed the source type")
	}
}

func BenchmarkSubstituteConcreteRecord(b *testing.B) {
	typ := TypeI64
	for range 7 {
		typ = RecordType([]RecordField{{"value", ArrayType(2, typ)}, {"valid", TypeBool}})
	}
	substitutions := map[string]Type{"T": TypeI32}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if substituteType(typ, substitutions) != typ {
			b.Fatal("concrete type changed")
		}
	}
}
