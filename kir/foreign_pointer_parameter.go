package kir

// Pointer inputs borrow wrapper-local snapshots. Optionality is a source
// record, never a native record layout or an exposed raw pointer.
func foreignPointerParameterMode(mode string) bool {
	switch mode {
	case "value-const-pointer", "optional-value-const-pointer", "array-const-pointer", "optional-array-const-pointer", "optional-array-const-buffer":
		return true
	}
	return false
}

func foreignPointerParameterType(typ Type, mode string) bool {
	switch mode {
	case "value-const-pointer":
		return isRuntimeInteger(typ)
	case "optional-value-const-pointer":
		value, ok := foreignPointerOptionalValue(typ)
		return ok && isRuntimeInteger(value)
	case "array-const-pointer":
		n, element, ok := ArrayInfo(typ)
		return ok && n <= 4096 && isRuntimeInteger(element)
	case "optional-array-const-pointer", "optional-array-const-buffer":
		value, valid := foreignPointerOptionalValue(typ)
		n, element, array := ArrayInfo(value)
		return valid && array && n <= 4095 && isRuntimeInteger(element)
	}
	return false
}

func foreignPointerOptionalValue(typ Type) (Type, bool) {
	fields, ok := RecordInfo(typ)
	if !ok || len(fields) != 2 || fields[0].Name != "present" || fields[0].Type != TypeBool || fields[1].Name != "value" {
		return "", false
	}
	return fields[1].Type, true
}

func cppOptionalArrayBufferCount(argument string) string {
	return "(" + argument + "." + recordSlot(0) + " ? " + argument + "." + recordSlot(1) + ".size() : std::size_t{0})"
}

func cppForeignPointerParameter(typ Type, mode, argument string) (string, string, string) {
	element, pointer := typ, "&"+argument
	guard := ""
	switch mode {
	case "optional-value-const-pointer":
		element, _ = foreignPointerOptionalValue(typ)
		pointer = "(" + argument + "." + recordSlot(0) + " ? &" + argument + "." + recordSlot(1) + " : nullptr)"
	case "array-const-pointer":
		n, value, _ := ArrayInfo(typ)
		element = value
		pointer = argument + ".data()"
		if n == 0 {
			pointer = "nullptr"
		}
	case "optional-array-const-pointer", "optional-array-const-buffer":
		value, _ := foreignPointerOptionalValue(typ)
		n, item, _ := ArrayInfo(value)
		element = item
		present := argument + "." + recordSlot(0)
		if n == 0 {
			name := "kir_empty_" + argument
			guard = "  " + cppType(item) + " " + name + "{};\n"
			pointer = "(" + present + " ? &" + name + " : nullptr)"
		} else {
			pointer = "(" + present + " ? " + argument + "." + recordSlot(1) + ".data() : nullptr)"
		}
	}
	return "const " + cppType(element) + "*", pointer, guard
}
