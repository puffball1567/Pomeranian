package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendDestructureTargetsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`const a=[0];[a[0]]=[1];`,
		`const a={x:0};({x:a.x}={x:1});`,
		`[a[0]]=[1];let a=[0];`,
		`let a=[0];[a[-1]]=[1];`,
		`let a=[0];[a[1]]=[1];`,
		`let a=[0];[a[true]]=[1];`,
		`let a=[0];[a["0"]]=[1];`,
		`let a={x:0};({x:a.missing}={x:1});`,
		`let a=0;[a.x]=[1];`,
		`let a={x:0};[a.x]=["bad"];`,
		`let a=[uint8(0)];[a[0]]=[{n:1}];`,
		`let a={x:[1]};[...a.x]=[1,2];`,
		`let a={x:{n:0}};({...a.x}={m:1});`,
		`let a={x:0};let [a.x]=[1];`,
		`let a={x:0};const {x:a.x}={x:1};`,
		`let a={x:[0]};let [...a.x]=[1];`,
		`let a={x:{n:0}};let {...a.x}={n:1};`,
		`let a={x:0};({a.x}={a:1});`,
		`let a={x:0};[a?.x]=[1];`,
		`let a={x:0};[a.x()]=[1];`,
		`let a={x:0};[...a.x,]=[1];`,
		`let a={x:0};for(const [a.x] of [[1]]){}`,
		`let a={x:0};const f=([a.x]:[1]int64):int64=>a.x;`,
		`let a={x:0};function Bad([a.x]:[1]int64):void{}`,
		`let a={x:0};[a.x=2]=[1];`,
		`let a={x:0};([a.x]=[1]);`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid destructuring target accepted: %s: %v %s", body, err, diagnostic)
		}
	}
}

func TestCPPFrontendDestructureTargetsLimits(t *testing.T) {
	frontend := buildFrontend(t)
	path := "a" + strings.Repeat(".x", 33)
	out, diagnostic, err := invoke(t, frontend, `function result():int64{let a={x:1};[`+path+`]=[1];return 0;}`)
	if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "32 selectors") {
		t.Fatalf("selector resource cap missing: %v %s", err, diagnostic)
	}
}

func TestCPPFrontendDestructureTargetsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: destructureTargetsSource},
		{source: destructureTargetsStrings},
		{source: destructureTargetsIteration},
		{source: `function result():int64{const a={x:1};[a.x]=[2];return 0;}`, reject: true},
		{source: `function result():int64{let a={x:[0]};[a.x[1]]=[2];return 0;}`, reject: true},
	})
}
