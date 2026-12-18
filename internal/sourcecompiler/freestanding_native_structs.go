package sourcecompiler

import "github.com/puffball1567/pomeranian/kir"

func freestandingNativeStructUnits(typ kir.Type, limits freestandingLimits, budget uint64) (uint64, bool) {
	if budget == 0 {
		return 0, false
	}
	fields, ok := kir.NativeStructFields(typ)
	if !ok {
		return 0, false
	}
	if !freestandingNativeAlignmentsFit(typ, limits) {
		return 0, false
	}
	var total uint64
	for _, field := range fields {
		units, ok := freestandingNativeMemberUnits(field.Type, limits, budget-total)
		if !ok {
			return 0, false
		}
		total += units
	}
	// An empty C++ struct has nonzero size, including as an array element.
	return max(total, 1), true
}

func freestandingNativeAlignmentsFit(typ kir.Type, limits freestandingLimits) bool {
	for _, alignment := range kir.NativeAggregateAlignmentTypes(typ) {
		if _, ok := freestandingNativeMemberUnits(alignment, limits, limits.recordFields); !ok {
			return false
		}
	}
	return true
}

func freestandingNativeMemberUnits(typ kir.Type, limits freestandingLimits, budget uint64) (uint64, bool) {
	if freestandingScalar(typ, false) {
		return 1, budget > 0
	}
	if fields, ok := kir.NativeUnionFields(typ); ok {
		return 1, budget > 0 && freestandingNativeUnionFits(typ, fields, limits)
	}
	dimensions, element, array := kir.NativeStructArrayShape(typ)
	if !array {
		return freestandingNativeStructUnits(typ, limits, budget)
	}
	slots := uint64(1)
	for _, extent := range dimensions {
		if extent > limits.arrayElements/slots {
			return 0, false
		}
		slots *= extent
	}
	units, ok := freestandingNativeMemberUnits(element, limits, budget/slots)
	return slots * units, ok
}

func freestandingNativeUnionFits(typ kir.Type, fields []kir.RecordField, limits freestandingLimits) bool {
	for _, field := range fields {
		if !freestandingScalar(field.Type, false) {
			return false
		}
	}
	return freestandingNativeAlignmentsFit(typ, limits)
}
