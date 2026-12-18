package sourcecompiler

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
)

// Build metadata cannot be selected or overridden by the frontend artifact.
func withBoxSlots(module kir.Module, slots *uint32) (kir.Module, error) {
	if module.BoxSlots != nil && (slots == nil || *module.BoxSlots != *slots) {
		return kir.Module{}, fmt.Errorf("frontend KIR boxSlots does not match requested capacity")
	}
	if slots != nil {
		value := *slots
		module.BoxSlots = &value
	}
	return module, nil
}
