package kir

import (
	"go/token"
	"slices"
	"sort"
	"strings"
)

// RecordField describes a structural field, including supported move-only owners.
type RecordField struct {
	Name string `json:"name"`
	Type Type   `json:"type"`
}

// RecordType canonicalizes layout independently of construction order. Aliases
// of the same structural type share its representation; nominal types do not.
func RecordType(fields []RecordField) Type {
	fields = append([]RecordField{}, fields...)
	sort.Slice(fields, func(i, j int) bool { return fields[i].Name < fields[j].Name })
	return encodeRecord(fields, compactRecord(fields))
}

// RecordInfo returns an independent field slice. Callers may change it while
// constructing another type.
func RecordInfo(typ Type) ([]RecordField, bool) {
	fields, ok := recordFields(typ)
	return slices.Clone(fields), ok
}

// recordFields returns immutable metadata for use inside the compiler.
func recordFields(typ Type) ([]RecordField, bool) {
	shape, ok := recordShape(typ)
	if !ok {
		return nil, false
	}
	if !shape.valueFieldsChecked {
		for _, field := range shape.fields {
			if !(isOwnedScalar(field.Type) || isOwnedArray(field.Type) || validArrayElementType(field.Type)) {
				return nil, false
			}
		}
		parsedRecords.markValueFieldsChecked(typ)
	}
	return shape.fields, true
}

// recordShape checks only the current record. Storage validators walk the
// fields themselves so they retain their own nesting limits and value rules.
// matchesRecordLayout keeps legacy inline records readable beside compact ones.
func matchesRecordLayout(typ Type, fields []RecordField) bool {
	actual, ok := recordFields(typ)
	if !ok || len(actual) != len(fields) {
		return false
	}
	expected := slices.Clone(fields)
	sort.Slice(expected, func(i, j int) bool { return expected[i].Name < expected[j].Name })
	return slices.Equal(actual, expected)
}

func recordShape(typ Type) (recordInfoEntry, bool) {
	body, ok := strings.CutPrefix(string(typ), "record:")
	if !ok {
		return recordInfoEntry{}, false
	}
	if shape, ok := parsedRecords.lookup(typ); ok {
		return shape, true
	}
	fields, ok := decodeRecord(body)
	if !ok || encodeRecord(fields, strings.HasPrefix(body, "!")) != typ {
		return recordInfoEntry{}, false
	}
	for i, field := range fields {
		if !token.IsIdentifier(field.Name) || field.Name == "_" || i > 0 && fields[i-1].Name >= field.Name {
			return recordInfoEntry{}, false
		}
	}
	parsedRecords.remember(typ, fields)
	return recordInfoEntry{fields: fields}, true
}

func isRecord(typ Type) bool { _, ok := recordFields(typ); return ok }

func RecordFieldInfo(typ Type, name string) (int, Type, bool) {
	fields, ok := recordFields(typ)
	if ok {
		for i, field := range fields {
			if field.Name == name {
				return i, field.Type, true
			}
		}
	}
	return 0, "", false
}

func recordPath(typ Type, path []string) (string, Type, bool) {
	var target string
	for _, field := range path {
		i, next, ok := RecordFieldInfo(typ, field)
		if !ok {
			return "", "", false
		}
		target += "." + recordSlot(i)
		typ = next
	}
	return target, typ, len(path) != 0
}
