package kir

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// Parse only the current storage node. Recursive type validators would reset
// the caller's depth budget when mixed Map/array/record/function shapes nest.
func storageArrayElement(typ Type) (Type, bool) {
	body, ok := strings.CutPrefix(string(typ), "array:")
	if !ok {
		return "", false
	}
	length, element, split := strings.Cut(body, ":")
	n, err := strconv.ParseUint(length, 10, 32)
	return Type(element), split && err == nil && n <= math.MaxInt32 && strconv.FormatUint(n, 10) == length
}

func storageRecordFields(typ Type) ([]RecordField, bool) {
	shape, ok := recordShape(typ)
	return shape.fields, ok
}

func storageFunctionShape(typ Type) ([]Type, Type, bool) {
	body, ok := strings.CutPrefix(string(typ), "function:")
	if !ok {
		return nil, "", false
	}
	var shape functionSignature
	if json.Unmarshal([]byte(body), &shape) != nil || FunctionType(shape.Parameters, shape.Result) != typ {
		return nil, "", false
	}
	return shape.Parameters, shape.Result, true
}
