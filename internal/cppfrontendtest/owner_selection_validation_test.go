package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func ownerSelectionCompilerCases(t *testing.T) []lazyOwnerCompilerCase {
	t.Helper()
	var cases []lazyOwnerCompilerCase
	addFiles := func(files map[string]string, front, driver bool, slots *uint32) {
		dir := writeSourceModules(t, files)
		cases = append(cases, lazyOwnerCompilerCase{filepath.Join(dir, "main.kirsrc"), front, driver, slots})
	}
	addFiles(ownerSelectionFiles(), false, false, nil)
	capacity := uint32(2)
	addFiles(map[string]string{"main.kirsrc": ownerSelectionBoundedSource}, false, false, &capacity)
	base := `type R={p:Box<int64>,n:int64};function Make(n:int64):Box<int64>{return box(n);}function Pass(p:Box<int64>):Box<int64>{return p;}function Read(p:Box<int64>):int64{return boxRead(p);}function Touch(p:Box<int64>):boolean{boxWrite(p,boxRead(p)+1);return true;}function Record(n:int64):R{return {p:box(n),n:n};}`
	add := func(body string, front, driver bool) {
		source := base + `function Evaluate(n:int64):int64{let a=box(n);let b=box(n+1);const flag=n%2==0;` + body + `}function result():int64{return Evaluate(7);}`
		addFiles(map[string]string{"main.kirsrc": source}, front, driver, nil)
	}
	for _, body := range []string{
		`const chosen=flag?a:b;return boxRead(chosen);`,
		`const chosen=flag?a:a;return boxRead(chosen);`,
		`const chosen=flag?box(1):box(2);return boxRead(chosen);`,
		`const chosen=flag?Make(n):Make(n+1);return boxRead(chosen);`,
		`const chosen=flag?Pass(a):Pass(b);return boxRead(chosen);`,
		`const chosen=flag?(n>0?a:b):Make(n+1);return boxRead(chosen);`,
		`const chosen=Touch(a)?a:b;return boxRead(chosen);`,
		`const chosen=flag?a:b;a=box(40);b=box(2);return boxRead(chosen)+boxRead(a)+boxRead(b);`,
		`return boxRead(flag?box(1):box(2));`,
		`return Read(flag?a:b);`,
		`const chosen=flag?box(boxRead(a)):box(boxRead(b));return boxRead(chosen)+boxRead(a)+boxRead(b);`,
		`const chosen:Box<uint8> = flag?box(255):box(0);return int64(boxRead(chosen));`,
		`const chosen=flag?Record(n):Record(n+1);return boxRead(chosen.p)+chosen.n;`,
		`const x=Record(n);const y=Record(n+1);const chosen=flag?x:y;return boxRead(chosen.p);`,
		`const chosen:R=flag?{p:a,n:1}:{p:b,n:2};return boxRead(chosen.p);`,
		`const touched=Touch(flag?a:b);return touched?1:0;`,
		`const view=flag?boxRef(a):boxRef(b);return refRead(view).value;`,
	} {
		add(body, false, false)
	}
	for _, body := range []string{
		`const chosen=flag?a:b;return boxRead(a);`,
		`const chosen=flag?a:b;return boxRead(b);`,
		`const chosen=flag?a:a;return boxRead(a);`,
		`const moved=a;const chosen=flag?a:b;return boxRead(chosen);`,
		`const view=boxRef(a);const chosen=flag?a:b;return boxRead(chosen)+refRead(view).value;`,
		`const chosen=flag?a:b;const again=flag?a:b;return boxRead(again);`,
		`a=flag?a:box(42);return boxRead(a);`,
		`const r=Record(n);const chosen=flag?r.p:r.p;return boxRead(chosen);`,
		`const r=Record(n);const chosen=flag?Pass(r.p):box(int64(1));return boxRead(chosen);`,
		`const chosen={p:flag?a:b,q:a};return 0;`,
		`const touched=Touch(flag?a:b);return boxRead(a);`,
		`const view=flag?boxRef(a):boxRef(b);Touch(b);return refRead(view).value;`,
	} {
		add(body, false, true)
	}
	// Capturing an owner in a callback remains a frontend error.
	add(`const f=(v:boolean):Box<int64>=>v?a:b;return 0;`, true, true)
	for _, body := range []string{`const chosen=flag?a:b;const values=[chosen];return 0;`, `const chosen=1?a:b;return boxRead(chosen);`, `const chosen=flag?a:box(true);return 0;`, `const chosen=flag?a:42;return 0;`} {
		add(body, true, true)
	}
	return cases
}

func testOwnerSelectionInputs(t *testing.T) {
	cases := ownerSelectionCompilerCases(t)
	accepted, front, driver := 0, 0, 0
	for i, c := range cases {
		if !c.driverReject {
			accepted++
		} else if c.frontendReject {
			front++
		} else {
			driver++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp", BoxSlots: c.slots}, nil)
			if c.driverReject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid owner selection emitted", err)
				}
				if !c.frontendReject && !strings.Contains(err.Error(), "KIR") {
					t.Fatal("rejection stage", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid owner selection rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d frontend rejections / %d KIR rejections", len(cases), accepted, front, driver)
}
