package kir

// Moving these owners transfers existing storage. In particular, an
// ordinary vector field would need a separate check for copying storage.
func cppScalarOwner(t Type) bool {
	if payload, ok := ownedScalarElement(t); ok {
		return nativeAggregateScalar(payload)
	}
	payload, ok := ownedArrayPayload(t)
	return ok && nativeAggregateScalar(payload)
}

func cppScalarMoveType(t Type) bool {
	if !isOwnedRecord(t) {
		return cppScalarOwner(t)
	}
	fields, ok := RecordInfo(t)
	for _, field := range fields {
		if !cppScalarOwner(field.Type) && !cppScalarLocalValue(field.Type) {
			return false
		}
	}
	return ok
}

func cppScalarMoveSource(e Expression, target Type) bool {
	return e.Op == "variable" && len(e.Arguments) == 0 && e.Type == target && cppScalarMoveType(target)
}

// This checks only the evaluation cost and exception boundary. The ownership
// pass still checks availability, mutable access and use after consumption.
func cppScalarMoveStatement(s Statement) bool {
	if s.CPPAlias != "" || s.Value == nil || s.Value.Name == s.Name || s.Condition != nil || len(s.Cases) != 0 {
		return false
	}
	switch s.Op {
	case "declare", "assign":
		return cppScalarMoveSource(*s.Value, s.Type)
	case "record-set", "value-set":
		var field string
		if s.Op == "record-set" && len(s.Fields) == 1 {
			field = s.Fields[0]
		} else if s.Op == "value-set" && len(s.Path) == 1 && s.Path[0].Index == nil {
			field = s.Path[0].Field
		} else {
			return false
		}
		_, target, ok := RecordFieldInfo(s.Type, field)
		return ok && cppScalarOwner(target) && cppScalarMoveSource(*s.Value, target)
	}
	return false
}
