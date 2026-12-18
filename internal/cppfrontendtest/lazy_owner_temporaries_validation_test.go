package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func lazyOwnerTemporaryCompilerCases(t *testing.T) []lazyOwnerCompilerCase {
	t.Helper()
	var cases []lazyOwnerCompilerCase
	addFiles := func(files map[string]string, frontendReject, driverReject bool, slots *uint32) {
		dir := writeSourceModules(t, files)
		cases = append(cases, lazyOwnerCompilerCase{filepath.Join(dir, "main.kirsrc"), frontendReject, driverReject, slots})
	}
	addFiles(lazyOwnerTemporaryFiles(), false, false, nil)
	capacity := uint32(1)
	addFiles(map[string]string{"main.kirsrc": lazyOwnerTemporaryBoundedSource}, false, false, &capacity)
	base := `type R={p:Box<int64>,n:int64};function Make(n:int64):Box<int64>{return box(n);}function Read(p:Box<int64>):int64{return boxRead(p);}function Take(p:Box<int64>):int64{const q=p;return boxRead(q);}function Bump(p:Box<int64>):int64{boxWrite(p,boxRead(p)+1);return boxRead(p);}function Positive(p:Box<int64>):boolean{return boxRead(p)>0;}function Record(n:int64):R{return {p:box(n),n:n};}function Score(r:R):int64{return boxRead(r.p)+r.n;}function TakeRecord(r:R):int64{const q=r;return Score(q);}`
	add := func(body string, frontendReject, driverReject bool) {
		addFiles(map[string]string{"main.kirsrc": base + `function Evaluate(n:int64):int64{let a=box(n);let b=box(n+1);const flag=n%2==0;` + body + `}function result():int64{return Evaluate(7);}`}, frontendReject, driverReject, nil)
	}
	for _, body := range []string{
		`return flag?boxRead(box(n)):boxRead(Make(n+1));`,
		`return Positive(Make(n))?Read(box(n)):Take(box(n+1));`,
		`const v=flag&&Positive(box(n));return v?1:0;`,
		`const v=flag||Positive(box(n));return v?1:0;`,
		`return flag?Read(flag?a:b):0;`,
		`return flag?boxRead(flag?a:a):0;`,
		`return flag?Score(Record(n)):TakeRecord(Record(n+1));`,
		`const r=Record(n);return flag?Score(r):Score(r);`,
		`const r=Record(n);const s=Record(n+1);return flag?Score(flag?r:s):0;`,
		`return flag?TakeRecord({p:a,n:n}):TakeRecord({p:b,n:n});`,
	} {
		add(body, false, false)
	}
	for _, body := range []string{
		`const v=flag?Read(flag?a:b):0;return boxRead(a);`,
		`const v=flag?boxRead(flag?a:a):0;return boxRead(a);`,
		`const q=a;return flag?Read(a):0;`,
		`const view=boxRef(a);return flag?Read(flag?a:b):refRead(view).value;`,
		`return flag?Bump(Make(n)):0;`,
		`return flag?Bump(flag?a:b):0;`,
		`const r=Record(n);const v=flag?TakeRecord(r):0;return Score(r);`,
		`const r=Record(n);return flag?Take(r.p):0;`,
		`return (flag?Bump(a):0)+Read(a);`,
	} {
		add(body, false, true)
	}
	add(`return flag?Read(true):0;`, true, true)
	return cases
}

func testLazyOwnerTemporaryInputs(t *testing.T) {
	cases := lazyOwnerTemporaryCompilerCases(t)
	accepted, frontend, driver := 0, 0, 0
	for i, c := range cases {
		if !c.driverReject {
			accepted++
		} else if c.frontendReject {
			frontend++
		} else {
			driver++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp", BoxSlots: c.slots}, nil)
			if c.driverReject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid temporary-owner graph emitted", err)
				}
				if !c.frontendReject && !strings.Contains(err.Error(), "KIR") {
					t.Fatal("expected checked KIR rejection", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid temporary-owner graph rejected", err)
			}
		})
	}
	t.Logf("%d source graphs: %d accepted / %d frontend rejections / %d KIR rejections", len(cases), accepted, frontend, driver)
}
