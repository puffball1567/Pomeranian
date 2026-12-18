package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var ownedSpreadRejections = []string{
	`const r={owner:box(1),tag:2};const s={...r};boxRead(r.owner);`,
	`const r={owner:box(1),tag:2};const s={...r,...r};`,
	`const r={owner:box(1),tag:2};const s={...r,tag:r.tag+1};`,
	`const r={owner:box(1),tag:2};const s={...r};const t={...s,...r};`,
	`const r={owner:box(1),tag:2};const s={...r,owner:0};const t={...r};`,
	`const r={owner:box(1),tag:2};const flag=true;const s=flag?{...r}:r;boxRead(r.owner);`,
	`let r={owner:box(1),tag:2};r={...r,tag:42};`,
	`const r={owner:box(1),tag:2};const p=r.owner;const s={...r};`,
}

func testOwnedSpreadRejections(t *testing.T) {
	for i, body := range ownedSpreadRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, map[string]string{"main.kirsrc": `function result():int64{` + body + `return 0;}`})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: dir + "/main.kirsrc", Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("unsafe owner spread must be rejected by checked KIR: %v", err)
			}
		})
	}
	t.Logf("%d unsafe ownership flows rejected before native compilation", len(ownedSpreadRejections))
}
