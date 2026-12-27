package lsp

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type diagnostic struct {
	Range    span   `json:"range"`
	Severity int    `json:"severity"`
	Source   string `json:"source"`
	Message  string `json:"message"`
}

func editorDiagnostic(err error, text string) diagnostic {
	result := diagnostic{Severity: 1, Source: "pomec", Message: err.Error()}
	var frontend *sourcecompiler.FrontendError
	if !errors.As(err, &frontend) || strings.TrimSpace(frontend.Diagnostic) == "" {
		return result
	}
	result.Message = strings.TrimSpace(frontend.Diagnostic)
	at := strings.LastIndex(result.Message, " at byte ")
	if at < 0 {
		return result
	}
	start, parseErr := strconv.Atoi(result.Message[at+len(" at byte "):])
	if parseErr != nil || start < 0 || start > len(text) || start < len(text) && !utf8.RuneStart(text[start]) {
		return result
	}
	end := start
	if start < len(text) && text[start] != '\r' && text[start] != '\n' {
		_, width := utf8.DecodeRuneInString(text[start:])
		end += width
	}
	result.Message = result.Message[:at]
	result.Range = span{positionAt(text[:start]), positionAt(text[:end])}
	return result
}

func positionAt(prefix string) position {
	var position position
	previousCR := false
	for _, r := range prefix {
		switch r {
		case '\r':
			position.Line++
			position.Character = 0
		case '\n':
			if !previousCR {
				position.Line++
			}
			position.Character = 0
		default:
			position.Character++
			if r > 0xffff {
				position.Character++
			}
		}
		previousCR = r == '\r'
	}
	return position
}
