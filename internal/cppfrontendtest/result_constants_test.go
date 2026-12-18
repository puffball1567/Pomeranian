package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

type resultConstantCase struct{ typ, expression, flag, want string }

func checkResultConstants(t *testing.T, cases []resultConstantCase) {
	t.Helper()
	if len(cases) > 201 {
		t.Fatal("cases exceed differential input range")
	}
	var source strings.Builder
	for i, c := range cases {
		fmt.Fprintf(&source, "const C%d:%s=%s;const R%d:string=§${C%d.%s}|${C%d.value}§;", i, c.typ, c.expression, i, i, c.flag, i)
	}
	source.WriteString("function Evaluate(x:int64):string{switch(x){")
	for i, c := range cases {
		fmt.Fprintf(&source, "case %d:{const live:%s=%s;assert(live==C%d);return R%d;}", i-100, c.typ, c.expression, i, i)
	}
	source.WriteString(`default:return "default";}}function result():int64{return len(Evaluate(0));}`)
	text := templateSource(source.String())
	data, d, err := invoke(t, buildFrontend(t), text)
	if err != nil {
		t.Fatalf("constant result: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Functions) != 2 {
		t.Fatal("constant records introduced runtime functions")
	}
	for _, branch := range m.Functions[0].Body[0].Cases {
		body := branch.Body
		if len(body) == 1 && body[0].Op == "block" {
			body = body[0].Body
		}
		last := body[len(body)-1]
		if last.Value == nil || last.Value.Op != "string-literal" {
			t.Fatal("record projection not folded")
		}
	}
	checkTemplateOutput(t, text, func(x int64) string {
		if x >= -100 && x < int64(len(cases))-100 {
			return cases[x+100].want
		}
		return "default"
	}, false)
	t.Logf("%d result expressions compare folded, runtime and independent Go results", len(cases))
}
