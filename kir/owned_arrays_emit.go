package kir

import (
	"fmt"
	"strings"
)

func cppOwnedArrayOperand(e Expression, code string) string {
	if e.Op == "variable" && isMoveOnly(e.Type) {
		return "std::move(" + code + ")"
	}
	return code
}
func emitCPPOwnedArray(e Expression, args []string) string {
	// With named storage, neither vector expression has observable effects.
	if e.Op == "dynamic-box-empty" && cppNamedReceiver(e.Arguments[0]) {
		return "(" + args[0] + ").empty()"
	}
	if e.Op == "dynamic-box-swap-storage" && cppNamedReceiver(e.Arguments[0]) && cppNamedReceiver(e.Arguments[1]) {
		return "(" + args[0] + ").swap(" + args[1] + ")"
	}
	// A stable receiver and a read-only index need no capture or staging.
	if e.Op == "dynamic-box-read" && cppNamedReceiver(e.Arguments[0]) && cppReadOnlyOperand(e.Arguments[1]) {
		return fmt.Sprintf("kir_box_read<%s>(%s, %s)", cppType(e.Type), args[0], args[1])
	}
	if ownedArrayFind(e.Op) {
		return emitCPPOwnedArrayFind(e, args)
	}
	if ownedArrayFold(e.Op) {
		return emitCPPOwnedArrayFold(e, args)
	}
	if e.Op == "dynamic-new" {
		return emitCPPOwnedArrayLiteral(e, args)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, a := range args {
		mode := ownedArrayArgumentMode(e, i)
		binding := "auto"
		if (i == 0 || ownedArrayComparison(e.Op) && i == 1) && mode == OwnershipBorrow {
			binding = "const auto&"
		}
		if (i == 0 || ownedArrayTransfer(e.Op) && i == 1) && mode == OwnershipBorrowMut {
			binding = "auto&&"
		}
		if mode == OwnershipConsume {
			a = cppOwnedArrayOperand(e.Arguments[i], a)
		}
		fmt.Fprintf(&out, "%s kir_box_arg%d = %s; ", binding, i, a)
	}
	if ownedArrayClone(e.Op) {
		return emitCPPOwnedArrayClone(e, out.String())
	}
	if ownedArraySplice(e.Op) {
		return emitCPPOwnedArraySplice(e, out.String())
	}
	if ownedArrayRangeMutation(e.Op) {
		return emitCPPOwnedArrayRangeMutation(e, out.String())
	}
	if ownedArrayComparison(e.Op) {
		return emitCPPOwnedArrayComparison(e, out.String())
	}
	if ownedArrayValueAccess(e.Op) {
		return emitCPPOwnedArrayValueAccess(e, out.String())
	}
	if ownedArrayCallback(e.Op) {
		return emitCPPOwnedArrayCallback(e, out.String())
	}
	switch e.Op {
	case "dynamic-len":
		out.WriteString("return static_cast<std::int64_t>(kir_box_arg0.size()); ")
	case "dynamic-append":
		for i := 1; i < len(args); i++ {
			fmt.Fprintf(&out, "kir_box_arg0.push_back(std::move(kir_box_arg%d)); ", i)
		}
		out.WriteString("return kir_box_arg0; ")
	case "dynamic-concat":
		fmt.Fprintf(&out, "%s kir_box_out; ", cppType(e.Type))
		for i := range args {
			fmt.Fprintf(&out, "for (auto& kir_box_item : kir_box_arg%d) kir_box_out.push_back(std::move(kir_box_item)); ", i)
		}
		out.WriteString("return kir_box_out; ")
	case "dynamic-reversed":
		out.WriteString("std::reverse(kir_box_arg0.begin(), kir_box_arg0.end()); return kir_box_arg0; ")
	case "dynamic-slice":
		return emitCPPOwnedArraySegment(e, out.String())
	case "dynamic-box-empty", "dynamic-box-reserve", "dynamic-box-capacity":
		return emitCPPOwnedArrayStorage(e, out.String())
	case "dynamic-box-push", "dynamic-box-insert":
		return emitCPPOwnedArrayInsert(e, out.String())
	case "dynamic-box-transfer-range", "dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange", "dynamic-box-swap-storage":
		return emitCPPOwnedArrayTransfer(e, out.String())
	case "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate":
		return emitCPPOwnedArrayLayout(e, out.String())
	case "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove":
		return emitCPPOwnedArrayExtraction(e, out.String())
	case "dynamic-box-read":
		fmt.Fprintf(&out, "%s kir_box_out{}; kir_box_out.F0 = kir_dynamic_in_range(kir_box_arg0, kir_box_arg1); if (kir_box_out.F0) kir_box_out.F1 = kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg1)).read(); return kir_box_out; ", cppType(e.Type))
	case "dynamic-box-write", "dynamic-box-replace":
		out.WriteString("const bool kir_box_ok = kir_dynamic_in_range(kir_box_arg0, kir_box_arg1); if (kir_box_ok) ")
		if e.Op == "dynamic-box-write" {
			out.WriteString("kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg1)).write(std::move(kir_box_arg2)); ")
		} else {
			out.WriteString("kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg1)) = std::move(kir_box_arg2); ")
		}
		out.WriteString("return kir_box_ok; ")
	}
	out.WriteString("}())")
	return out.String()
}
