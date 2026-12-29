package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

type lazyOwnerCompilerCase struct {
	path                         string
	frontendReject, driverReject bool
	slots                        *uint32
}

func lazyOwnerCompilerCases(t *testing.T) []lazyOwnerCompilerCase {
	t.Helper()
	var cases []lazyOwnerCompilerCase
	addFiles := func(files map[string]string, frontendReject, driverReject bool, slots *uint32) {
		dir := writeSourceModules(t, files)
		cases = append(cases, lazyOwnerCompilerCase{filepath.Join(dir, "main.kirsrc"), frontendReject, driverReject, slots})
	}
	addFiles(lazyOwnerFiles(), false, false, nil)
	capacity := uint32(1)
	addFiles(map[string]string{"main.kirsrc": lazyBoundedOwnerSource}, false, false, &capacity)
	base := `function Take(p:Box<int64>):int64{const q=p;return boxRead(q);}function Bump(p:Box<int64>):int64{boxWrite(p,boxRead(p)+1);return boxRead(p);}function TakePositive(p:Box<int64>):boolean{return Take(p)>=0;}function Pair(p:Box<int64>,q:Box<int64>):int64{boxWrite(p,1);return boxRead(q);}`
	add := func(body string, frontReject, driverReject bool) {
		source := base + `function Evaluate(n:int64):int64{let p=box(n);const flag=n%2==0;` + body + `}function result():int64{return Evaluate(7);}`
		addFiles(map[string]string{"main.kirsrc": source}, frontReject, driverReject, nil)
	}
	for _, body := range []string{
		`return flag?boxRead(p):0;`,
		`const v=(boxRead(p)>0)?Bump(p):Bump(p);return v;`,
		`const v=flag?Take(p):Take(p);return v;`,
		`const v=flag?Take(p):Bump(p);p=box(42);return v+boxRead(p);`,
		`const v=flag?Bump(p):Take(p);p=box(42);return v+boxRead(p);`,
		`const b=(Bump(p)>0)&&(Bump(p)>0);return b?1:0;`,
		`const b=(Bump(p)>0)||(Bump(p)>0);return b?1:0;`,
		`const b=flag&&TakePositive(p);return b?1:0;`,
		`const b=flag||TakePositive(p);return b?1:0;`,
		`const v=flag?(n>0?Take(p):Bump(p)):Take(p);return v;`,
		`const v=flag?boxRead(p):Bump(p);return v;`,
		`const v=flag?formatInteger(Bump(p)):formatInteger(Bump(p));return len(v);`,
		`const view=flag?boxRef(p):boxRef(p);return refRead(view).value;`,
		`return flag?Bump(box(1)):0;`,
	} {
		add(body, false, false)
	}
	for _, body := range []string{
		`const v=flag?Take(p):0;return v+boxRead(p);`,
		`const v=flag?0:Take(p);return v+boxRead(p);`,
		`const v=flag?Take(p):Take(p);return v+boxRead(p);`,
		`const b=flag&&TakePositive(p);return boxRead(p);`,
		`const b=flag||TakePositive(p);return boxRead(p);`,
		`return TakePositive(p)?boxRead(p):0;`,
		`const b=TakePositive(p)&&TakePositive(p);return b?1:0;`,
		`const b=TakePositive(p)||TakePositive(p);return b?1:0;`,
		`return flag?Pair(p,p):0;`,
		`return (flag?Bump(p):0)+boxRead(p);`,
		`const view=boxRef(p);const v=flag?Bump(p):0;return refRead(view).value+v;`,
		`const q=p;return flag?boxRead(p):0;`,
		`const q=flag?p:p;return boxRead(p);`,
		`const q=flag?box(1):box(2);const r=q;return boxRead(q);`,
		`const view=flag?boxRef(p):boxRef(p);Bump(p);return refRead(view).value;`,
		`const v=flag?Bump(p):Take(p);return v+boxRead(p);`,
	} {
		add(body, false, true)
	}
	addFiles(map[string]string{"main.kirsrc": base + `function result():int64{const p:Box<int64>=box(1);return true?Bump(p):0;}`}, false, true, nil)
	for _, body := range []string{`return 1?boxRead(p):0;`, `const v=flag?boxRead(p):"incompatible";return 0;`, `const b=flag&&boxRead(p);return 0;`, `const b=flag||boxRead(p);return 0;`} {
		add(body, true, true)
	}
	return cases
}

func testLazyOwnerInputs(t *testing.T) {
	cases := lazyOwnerCompilerCases(t)
	accepted, frontRejected, driverRejected := 0, 0, 0
	for i, c := range cases {
		if !c.driverReject {
			accepted++
		} else if c.frontendReject {
			frontRejected++
		} else {
			driverRejected++
		}
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp", BoxSlots: c.slots}, nil)
			if c.driverReject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid lazy owner emitted", err)
				}
				if !c.frontendReject && !strings.Contains(err.Error(), "KIR") {
					t.Fatal("rejection did not reach checked KIR", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid lazy owner rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d frontend rejections / %d KIR rejections", len(cases), accepted, frontRejected, driverRejected)
}
