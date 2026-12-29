package kir

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

const cppGeneratedSourceLine = "#line 1 \"<pomec-generated>\" // pomec-source:0\n"

func writeCPPSourceLine(out *strings.Builder, file string, line, column uint32) {
	if file == "" {
		return
	}
	if line == 0 || strings.ContainsFunc(file, unicode.IsControl) {
		out.WriteString(cppGeneratedSourceLine)
		return
	}
	fmt.Fprintf(out, "#line %d %s // pomec-source:%d\n", line, strconv.Quote(file), column)
}
