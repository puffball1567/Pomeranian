package sourcecompiler

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestFreestandingCoreValidation(t *testing.T) {
	base := Options{Frontend: "unused", Emit: "cpp", Freestanding: true}
	if output, err := Emit(base, sampleModule()); err != nil || !strings.Contains(string(output), "extern \"C\"") {
		t.Fatalf("scalar core: %v", err)
	}
	for _, options := range []Options{
		{Frontend: "unused", Emit: "cpp", FreestandingMaxArrayElements: 3},
		{Frontend: "unused", Emit: "cpp", FreestandingMaxRecordFields: 2},
		{Frontend: "unused", Emit: "cpp", Freestanding: true, Library: "api"},
		{Frontend: "unused", Emit: "cpp", Freestanding: true, Executable: true},
		{Frontend: "unused", Emit: "cpp", Freestanding: true, CPPBindings: "bindings.json"},
	} {
		if options.Validate() == nil {
			t.Fatalf("invalid options accepted: %+v", options)
		}
	}
	for _, change := range []struct {
		name string
		edit func(*kir.Module)
	}{
		{"hosted", func(m *kir.Module) { m.Memory = kir.MemoryHosted }},
		{"array result", func(m *kir.Module) { m.Functions[0].Result = kir.ArrayType(1, kir.TypeI64) }},
		{"foreign", func(m *kir.Module) { m.Functions[0].ForeignCPP = &kir.ForeignCPP{} }},
		{"aggregate expression", func(m *kir.Module) {
			m.Functions[0].Body[0].Value = &kir.Expression{Op: "array-new", Type: kir.ArrayType(1, kir.TypeI64), Arguments: []kir.Expression{{Op: "constant", Type: kir.TypeI64, Value: "1"}}}
		}},
		{"unsupported operation", func(m *kir.Module) {
			m.Functions[0].Body[0].Value = &kir.Expression{Op: "array-map", Type: kir.TypeI64}
		}},
	} {
		t.Run(change.name, func(t *testing.T) {
			module := sampleModule()
			change.edit(&module)
			if validateFreestandingCore(module, freestandingLimits{}) == nil {
				t.Fatal("profile accepted unsupported core")
			}
		})
	}
	array := sampleModule()
	array.Functions[0].Result = kir.ArrayType(3, kir.TypeI64)
	array.Functions[0].Body[0].Value = &kir.Expression{Op: "array-new", Type: kir.ArrayType(3, kir.TypeI64), Arguments: []kir.Expression{
		{Op: "constant", Type: kir.TypeI64, Value: "1"},
		{Op: "constant", Type: kir.TypeI64, Value: "2"},
		{Op: "constant", Type: kir.TypeI64, Value: "3"},
	}}
	if err := validateFreestandingCore(array, freestandingLimits{arrayElements: 2}); err == nil {
		t.Fatal("array over configured element cap accepted")
	}
	if err := validateFreestandingCore(array, freestandingLimits{arrayElements: 3}); err != nil {
		t.Fatalf("bounded array rejected: %v", err)
	}
	array.Functions[0].Result = kir.ArrayType(2, kir.ArrayType(3, kir.TypeI64))
	if err := validateFreestandingCore(array, freestandingLimits{arrayElements: 5}); err == nil {
		t.Fatal("nested array over flattened cap accepted")
	}
	record := kir.RecordType([]kir.RecordField{{Name: "left", Type: kir.TypeI64}, {Name: "right", Type: kir.TypeBool}})
	if !freestandingValue(record, false, freestandingLimits{recordFields: 2}) || freestandingValue(record, false, freestandingLimits{recordFields: 1}) {
		t.Fatal("record flattened field cap not enforced")
	}
	nested := kir.RecordType([]kir.RecordField{{Name: "inner", Type: record}, {Name: "outer", Type: kir.TypeI64}})
	if !freestandingValue(nested, false, freestandingLimits{recordFields: 3}) || freestandingValue(nested, false, freestandingLimits{recordFields: 2}) {
		t.Fatal("nested record flattened field cap not enforced")
	}
	owned := kir.RecordType([]kir.RecordField{{Name: "text", Type: kir.TypeString}})
	if freestandingValue(owned, false, freestandingLimits{recordFields: 2}) {
		t.Fatal("owned record accepted")
	}
	point := kir.RecordType([]kir.RecordField{{Name: "x", Type: kir.TypeI64}, {Name: "y", Type: kir.TypeI64}})
	box := kir.RecordType([]kir.RecordField{{Name: "rows", Type: kir.ArrayType(2, point)}, {Name: "bias", Type: kir.TypeI64}})
	mixed := freestandingLimits{arrayElements: 2, recordFields: 5}
	if !freestandingValue(box, false, mixed) || !freestandingValue(kir.ArrayType(2, box), false, mixed) {
		t.Fatal("bounded mixed aggregate rejected")
	}
	if freestandingValue(box, false, freestandingLimits{arrayElements: 2, recordFields: 4}) ||
		freestandingValue(kir.ArrayType(2, box), false, freestandingLimits{arrayElements: 1, recordFields: 5}) ||
		freestandingValue(box, false, freestandingLimits{recordFields: 5}) ||
		freestandingValue(kir.ArrayType(2, box), false, freestandingLimits{arrayElements: 2}) {
		t.Fatal("mixed aggregate accepted without both sufficient caps")
	}
	zeroOwned := kir.RecordType([]kir.RecordField{{Name: "items", Type: kir.ArrayType(0, kir.TypeString)}})
	if freestandingValue(zeroOwned, false, mixed) {
		t.Fatal("zero-length owned element bypassed profile")
	}
}

func TestFreestandingLayoutQueryTypeLimits(t *testing.T) {
	packet := kir.RecordType([]kir.RecordField{{Name: "tag", Type: kir.TypeU8}, {Name: "value", Type: kir.TypeI64}})
	for _, test := range []struct {
		name   string
		typeOf kir.Type
		limits freestandingLimits
		valid  bool
	}{
		{"scalar", kir.TypeI64, freestandingLimits{}, true},
		{"bounded array", kir.ArrayType(8, kir.TypeU8), freestandingLimits{arrayElements: 8}, true},
		{"array cap", kir.ArrayType(8, kir.TypeU8), freestandingLimits{arrayElements: 7}, false},
		{"bounded record", packet, freestandingLimits{recordFields: 2}, true},
		{"record cap", packet, freestandingLimits{recordFields: 1}, false},
		{"owned field", kir.RecordType([]kir.RecordField{{Name: "text", Type: kir.TypeString}}), freestandingLimits{recordFields: 2}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			query := kir.Expression{Op: "layout-size", Type: kir.TypeI64, TypeArguments: []kir.Type{test.typeOf}}
			if err := freestandingExpression(query, test.limits); (err == nil) != test.valid {
				t.Fatalf("layout query acceptance = %v, want %v: %v", err == nil, test.valid, err)
			}
		})
	}
	unexpected := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "1", TypeArguments: []kir.Type{kir.TypeI64}}
	if freestandingExpression(unexpected, freestandingLimits{}) == nil {
		t.Fatal("unrelated type arguments accepted")
	}
}
