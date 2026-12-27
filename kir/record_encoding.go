package kir

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Match frontend/cpp/record_encoding.cpp. A length-delimited field embeds
// its type verbatim, keeping nested layouts linear in their storage tree.
func compactRecord(fields []RecordField) bool {
	for _, f := range fields {
		if len(f.Type) >= 128 && strings.Contains(string(f.Type), "record:") {
			return true
		}
	}
	return false
}

func encodeRecord(fields []RecordField, compact bool) Type {
	if !compact {
		encoded, _ := json.Marshal(fields)
		return Type("record:" + string(encoded))
	}
	var b strings.Builder
	b.WriteString("record:!")
	for _, f := range fields {
		b.WriteString(f.Name)
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(len(f.Type)))
		b.WriteByte(':')
		b.WriteString(string(f.Type))
	}
	return Type(b.String())
}

func decodeRecord(body string) ([]RecordField, bool) {
	var fields []RecordField
	rest, compact := strings.CutPrefix(body, "!")
	if !compact {
		// Older KIR also used JSON for large nested records.
		if json.Unmarshal([]byte(body), &fields) != nil || fields == nil {
			return nil, false
		}
		return fields, true
	}
	for rest != "" {
		name, tail, ok := strings.Cut(rest, ":")
		if !ok || name == "" {
			return nil, false
		}
		size, tail, ok := strings.Cut(tail, ":")
		length, err := strconv.Atoi(size)
		if !ok || err != nil || length <= 0 || length > len(tail) {
			return nil, false
		}
		fields = append(fields, RecordField{name, Type(tail[:length])})
		rest = tail[length:]
	}
	return fields, compactRecord(fields)
}
