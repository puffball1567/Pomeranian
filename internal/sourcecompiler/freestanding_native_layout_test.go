package sourcecompiler

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestFreestandingNativeLayoutBudget(t *testing.T) {
	nativeStruct := func(name string, fields []kir.RecordField) kir.Type {
		t.Helper()
		encoded, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		return kir.Type("native-struct:" + name + ":" + string(encoded))
	}
	marker := nativeStruct("Marker", []kir.RecordField{})
	cell := nativeStruct("Cell", []kir.RecordField{
		{Name: "samples", Type: kir.ArrayType(4, kir.TypeI16)},
		{Name: "flag", Type: kir.TypeBool},
	})
	frame := nativeStruct("Frame", []kir.RecordField{
		{Name: "cells", Type: kir.ArrayType(2, cell)},
		{Name: "markers", Type: kir.ArrayType(3, marker)},
		{Name: "tail", Type: kir.TypeU32},
	})
	nestedFloat := nativeStruct("Floating", []kir.RecordField{
		{Name: "cells", Type: kir.ArrayType(1, nativeStruct("Reading", []kir.RecordField{{Name: "sample", Type: kir.TypeF32}}))},
	})
	for _, test := range []struct {
		name   string
		typ    kir.Type
		limits freestandingLimits
		valid  bool
	}{
		{"exact budget", frame, freestandingLimits{arrayElements: 4, recordFields: 14}, true},
		{"inner array cap", frame, freestandingLimits{arrayElements: 3, recordFields: 14}, false},
		{"record cap", frame, freestandingLimits{arrayElements: 4, recordFields: 13}, false},
		{"missing array cap", frame, freestandingLimits{recordFields: 14}, false},
		{"missing record cap", frame, freestandingLimits{arrayElements: 4}, false},
		{"floating array member", nestedFloat, freestandingLimits{arrayElements: 4, recordFields: 14}, false},
		{"empty struct", marker, freestandingLimits{recordFields: 1}, true},
		{"empty struct without cap", marker, freestandingLimits{}, false},
		{"standalone native array", kir.ArrayType(2, cell), freestandingLimits{arrayElements: 4, recordFields: 10}, true},
		{"standalone array expanded cap", kir.ArrayType(2, cell), freestandingLimits{arrayElements: 4, recordFields: 9}, false},
		{"standalone array slot cap", kir.ArrayType(5, marker), freestandingLimits{arrayElements: 4, recordFields: 5}, false},
		{"empty standalone native array", kir.ArrayType(0, marker), freestandingLimits{arrayElements: 1, recordFields: 1}, true},
		{"empty standalone array with floating members", kir.ArrayType(0, nestedFloat), freestandingLimits{arrayElements: 4, recordFields: 14}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, op := range []string{"layout-size", "layout-align", "layout-offset"} {
				query := kir.Expression{Op: op, Type: kir.TypeI64, TypeArguments: []kir.Type{test.typ}}
				err := freestandingExpression(query, test.limits)
				if test.valid && err != nil || !test.valid && (err == nil || !strings.Contains(err.Error(), "layout query type is outside")) {
					t.Errorf("%s with limits %+v: %v", op, test.limits, err)
				}
			}
		})
	}
	if !freestandingValue(frame, false, freestandingLimits{arrayElements: 4, recordFields: 14}) ||
		freestandingValue(frame, false, freestandingLimits{arrayElements: 4, recordFields: 13}) {
		t.Fatal("layout queries and native struct values must share the record cap")
	}
}
