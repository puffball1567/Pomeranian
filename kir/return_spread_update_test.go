package kir

import (
	"strings"
	"testing"
)

func TestReturnSpreadUpdateExceptionBoundary(t *testing.T) {
	record := RecordType([]RecordField{{"cells", DynamicArrayType(TypeU32)}, {"count", TypeI64}})
	patch := Expression{
		Op: "record-new", Type: RecordType([]RecordField{{"count", TypeI64}}),
		Fields:    []string{"count"},
		Arguments: []Expression{{Op: "constant", Type: TypeI64, Value: "42"}},
	}
	result := Expression{
		Op: "record-merge", Type: record,
		Arguments: []Expression{{Op: "variable", Type: record, Name: "next"}, patch},
	}
	bindings := map[string]string{"next": "l0"}
	fn := Function{Result: record}
	code, err := emitCPPReturnSpreadUpdate(result, fn, bindings, nil, nil, "")
	if err != nil || !strings.Contains(code, "std::move((l0).F0)") {
		t.Fatalf("nonthrowing return did not move its array: %q, %v", code, err)
	}
	fn.Throws = true
	code, err = emitCPPReturnSpreadUpdate(result, fn, bindings, nil, nil, "")
	if err != nil || code != "" {
		t.Fatalf("throwing return must retain the normal spread expression: %q, %v", code, err)
	}
}
