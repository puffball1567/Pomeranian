package kir

import (
	"bytes"
	"fmt"
	"slices"
)

// EmitFreestandingCPP emits the C++ portion of a validated freestanding core.
// The native driver verifies any MMIO C translation unit and audits the object.
func EmitFreestandingCPP(module Module) ([]byte, error) {
	if slices.ContainsFunc(module.Functions, func(f Function) bool { return f.ExportC && cABIUsesRecord(f) }) {
		return nil, fmt.Errorf("C ABI aggregate exports require hosted library output")
	}
	cpp, err := emitCPPModule(module, true)
	if err != nil {
		return nil, err
	}
	cpp, err = appendSourceKoichiroChecks(module, cpp)
	if err != nil {
		return nil, err
	}
	types := map[Type]bool{}
	for _, function := range module.Functions {
		walkStatementExpressions(function.Body, func(expr Expression) {
			if atomicMethod(expr.Op) != "" && atomicPayload(expr.Arguments[0].Type) {
				types[expr.Arguments[0].Type] = true
			}
		})
	}
	ordered := make([]Type, 0, len(types))
	for typ := range types {
		ordered = append(ordered, typ)
	}
	slices.Sort(ordered)
	output := bytes.NewBuffer(cpp)
	if module.UsesNativeStructValues() || module.UsesAggregateBitCasts() {
		output.WriteString(cppFreestandingAggregateMemory)
	}
	for _, typ := range ordered {
		fmt.Fprintf(output, "\nstatic_assert(std::atomic_ref<%s>::is_always_lock_free, \"freestanding atomic storage requires always-lock-free %s\");\n", cppType(typ), typ)
	}
	return output.Bytes(), nil
}
