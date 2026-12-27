package sourcecompiler

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/puffball1567/pomeranian/internal/koichirogate"
)

// LocateKoichiroError adds source context after the gate has made its decision.
func LocateKoichiroError(path string, err error) error {
	var report *koichirogate.FindingsError
	if !errors.As(err, &report) {
		return err
	}
	absolute, pathErr := filepath.Abs(path)
	if pathErr != nil {
		return err
	}
	atLine := make(map[int][]koichirogate.Finding)
	for _, finding := range report.Findings {
		file, fileErr := filepath.Abs(finding.File)
		if fileErr == nil && file == absolute && finding.Line > 0 {
			atLine[finding.Line] = append(atLine[finding.Line], finding)
		}
	}
	if len(atLine) == 0 {
		return err
	}
	unit, readErr := os.Open(path)
	if readErr != nil {
		return err
	}
	defer unit.Close()
	reader := bufio.NewReader(unit)
	var out strings.Builder
	var source sourcePosition
	for line := 1; len(atLine) != 0; line++ {
		row, readErr := reader.ReadString('\n')
		if row == "" && readErr != nil {
			break
		}
		if next, found := parseSourceLine(strings.TrimSpace(row)); found {
			source = next
		} else if source.file != "" {
			for _, finding := range atLine[line] {
				fmt.Fprintf(&out, "%s:%d:%d: %s: %s (generated C++ line %d)\n",
					source.file, source.line, source.column, finding.Code, finding.Message, finding.Line)
			}
		}
		delete(atLine, line)
	}
	if out.Len() == 0 {
		return err
	}
	return fmt.Errorf("%s%w", out.String(), err)
}

type sourcePosition struct {
	file         string
	line, column int
}

func parseSourceLine(row string) (sourcePosition, bool) {
	payload, found := strings.CutPrefix(row, "#line ")
	if !found {
		return sourcePosition{}, false
	}
	const marker = " // pomec-source:"
	at := strings.LastIndex(payload, marker)
	if at < 0 {
		return sourcePosition{}, true
	}
	presumed, columnText := payload[:at], payload[at+len(marker):]
	lineText, quotedFile, valid := strings.Cut(presumed, " ")
	line, lineErr := strconv.Atoi(lineText)
	column, colErr := strconv.Atoi(columnText)
	file, fileErr := strconv.Unquote(quotedFile)
	if !valid || lineErr != nil || colErr != nil || fileErr != nil || line <= 0 || column <= 0 ||
		file == "" || strings.ContainsAny(file, "\r\n") {
		return sourcePosition{}, true
	}
	return sourcePosition{file: file, line: line, column: column}, true
}
