package cppfrontendtest

import (
	"context"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendNumericConditionsDifferential(t *testing.T) {
	checkDecisionConditionMatrix(t, "numeric_conditions", "clang++", "g++")
}

func TestCPPFrontendNumericConditionsRejections(t *testing.T) {
	const prefix = `function Take(p:Box<int64>):int64{const moved=p;return boxRead(moved);}
function result():int64{let p=box(1);`
	for _, tc := range []struct{ name, body, want string }{
		{"if owner", `if(Take(p)){}return boxRead(p);`, "used after consume"},
		{"while owner", `while(Take(p)){continue;}return 0;`, "ownership backedges"},
		{"for owner", `for(;Take(p);){continue;}return 0;`, "ownership backedges"},
		{"do owner", `do {continue;} while(Take(p));return 0;`, "ownership backedges"},
		{"string", `if("1"){return 1;}return 0;`, "condition requires"},
		{"record", `while({value:1}){break;}return 0;`, "condition requires"},
		{"boolean binding", `const b:boolean=1;return 0;`, "type mismatch"},
		{"ternary", `return 1?2:3;`, "boolean condition"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(prefix+tc.body+"}"))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q with no output, got %v (%d bytes)", tc.want, err, len(out))
			}
		})
	}
}
