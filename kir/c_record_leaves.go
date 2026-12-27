package kir

import "strconv"

// Fixed arrays cross the adapter as individual values. Bound the total
// expansion across all dimensions and nested records before emitting code.
const maxCArrayLeaves = 256

// CRecordLeaves uses canonical field order and row-major array indexing.
// Only records can be roots. C array parameters follow separate decay rules.
func CRecordLeaves(typ Type) ([]CRecordLeaf, bool) {
	var leaves []CRecordLeaf
	budget := maxCArrayLeaves
	var visit func(Type, []string, string, int, int) bool
	visit = func(t Type, path []string, slot string, records, arrays int) bool {
		if len(path) > 0 && (cScalar(t) || t == TypeString) {
			if arrays > 0 {
				if budget == 0 || t == TypeString {
					return false
				}
				budget--
			}
			leaves = append(leaves, CRecordLeaf{append([]string(nil), path...), t, slot})
			return true
		}
		if n, item, ok := ArrayInfo(t); ok {
			if len(path) == 0 || n == 0 || n > uint64(budget) || arrays >= 8 {
				return false
			}
			last := len(path) - 1
			name := path[last]
			for i := 0; i < int(n); i++ {
				index := "[" + strconv.Itoa(i) + "]"
				path[last] = name + index
				if !visit(item, path, slot+index, records, arrays+1) {
					return false
				}
			}
			path[last] = name
			return true
		}
		fields, ok := recordFields(t)
		if !ok || len(fields) == 0 || records >= 8 {
			return false
		}
		for i, f := range fields {
			if !visit(f.Type, append(path, f.Name), slot+"."+recordSlot(i), records+1, arrays) {
				return false
			}
		}
		return true
	}
	if !visit(typ, nil, "", 0, 0) {
		return nil, false
	}
	return leaves, true
}
