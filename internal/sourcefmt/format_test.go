package sourcefmt

import (
	"strings"
	"testing"
)

func TestFormatPreservesLiteralsAndComments(t *testing.T) {
	literal := "\x60{  ${\x60inner ${\"}\"}\x60}  }\x60"
	input := "{ \n\tlet value = " + literal + "; \t\n // } comment  \nreturn value; \n}\n"
	want := "{\n  let value = " + literal + ";\n  // } comment  \n  return value;\n}\n"
	got, err := Format(input, 1024)
	if err != nil || got != want {
		t.Fatalf("formatted source: %q, %v, want %q", got, err, want)
	}
	if again, err := Format(got, 1024); err != nil || again != want {
		t.Fatalf("formatter changed its own output: %q, %v", again, err)
	}
}

func TestFormatRejectsIncompleteOrOversizedOutput(t *testing.T) {
	for _, tc := range []struct {
		input, diagnostic string
		limit             int
	}{
		{"/* unfinished", "unterminated comment", 1024},
		{"\x60unfinished ${value", "unterminated template interpolation", 1024},
		{"{\nx\n}", "formatted source exceeds 5 bytes", 5},
	} {
		if got, err := Format(tc.input, tc.limit); got != "" || err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
			t.Errorf("Format(%q, %d) = %q, %v, want %q", tc.input, tc.limit, got, err, tc.diagnostic)
		}
	}
}
