package kir

// A view only observes the wrapper's string snapshot for the duration of
// the native call. Value and owning rvalue parameters can transfer storage.
func (f Function) borrowsStringView(index int) bool {
	c := f.ForeignCPP
	if c == nil || !c.NoEscape || index >= len(c.ParameterPassing) || f.Parameters[index].Type != TypeString {
		return false
	}
	switch c.ParameterPassing[index] {
	case "string-view", "string-view-const-ref", "string-view-rvalue-ref", "string-view-const-rvalue-ref":
		return true
	}
	return false
}

// String parameter modes are explicit: default native value passing remains
// limited to the scalar/fixed-array boundary.
func foreignStringParameterMode(mode string) bool {
	return mode == "string-view" || mode == "string-const-ref" || mode == "string-value" || mode == "c-string" || mode == "string-buffer" || mode == "string-rvalue-ref" || mode == "string-const-rvalue-ref" || mode == "string-view-const-ref" || mode == "string-view-rvalue-ref" || mode == "string-view-const-rvalue-ref"
}
