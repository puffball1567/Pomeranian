package kir

import (
	"fmt"
	"strings"
)

func validateRecordMerge(e Expression) error {
	if len(e.Arguments) == 0 || len(e.Arguments) > 64 {
		return fmt.Errorf("record merge requires 1..64 record inputs")
	}
	fields := map[string]Type{}
	for _, argument := range e.Arguments {
		input, ok := RecordInfo(argument.Type)
		if !ok || len(input) > 64 {
			return fmt.Errorf("record merge requires bounded record inputs")
		}
		if isOwnedRecord(argument.Type) && !ownerSelectionBranch(argument) {
			return fmt.Errorf("owning record spread requires a supported whole owner")
		}
		for _, field := range input {
			fields[field.Name] = field.Type
		}
	}
	if len(fields) > 64 {
		return fmt.Errorf("record merge exceeds 64 result fields")
	}
	// Legacy inline layouts and compact layouts can describe the same fields.
	result, ok := recordFields(e.Type)
	if !ok || len(result) != len(fields) {
		return fmt.Errorf("record merge result must match last-field-wins types")
	}
	for _, field := range result {
		if fields[field.Name] != field.Type {
			return fmt.Errorf("record merge result must match last-field-wins types")
		}
	}
	if e.Name != "" || e.Target != "" || e.Operator != "" || e.Value != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("record merge carries unrelated metadata")
	}
	return nil
}

func emitCPPRecordMerge(e Expression, args []string) string {
	if recordMergeHasOwners(e) {
		return emitCPPOwnedRecordMerge(e, args)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	owners := map[string]string{}
	for i, argument := range e.Arguments {
		fmt.Fprintf(&out, "[[maybe_unused]] const auto kir_merge_%d = %s; ", i, args[i])
		fields, _ := RecordInfo(argument.Type)
		for slot, field := range fields {
			owners[field.Name] = fmt.Sprintf("kir_merge_%d.%s", i, recordSlot(slot))
		}
	}
	fmt.Fprintf(&out, "%s kir_merge_result{}; ", cppType(e.Type))
	fields, _ := RecordInfo(e.Type)
	for slot, field := range fields {
		fmt.Fprintf(&out, "kir_merge_result.%s = %s; ", recordSlot(slot), owners[field.Name])
	}
	out.WriteString("return kir_merge_result; }())")
	return out.String()
}
