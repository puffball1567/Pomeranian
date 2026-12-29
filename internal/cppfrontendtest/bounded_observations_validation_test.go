package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func boundedObservationCompilerCases(t *testing.T) []lazyOwnerCompilerCase {
	t.Helper()
	capacity := uint32(2)
	var cases []lazyOwnerCompilerCase
	addFiles := func(files map[string]string, frontendReject, driverReject bool, slots *uint32) {
		dir := writeSourceModules(t, files)
		cases = append(cases, lazyOwnerCompilerCase{filepath.Join(dir, "main.kirsrc"), frontendReject, driverReject, slots})
	}
	addFiles(boundedObservationFiles(), false, false, &capacity)
	base := `type Checked={ok:boolean,value:int64};function Make(n:int64):BoundedBox<int64>{return tryBox(n);}function Pass(p:BoundedBox<int64>):BoundedBox<int64>{return p;}function Choose(flag:boolean,a:BoundedBox<int64>,b:BoundedBox<int64>):Checked{return boxReadChecked(flag?a:b);}function Echo<T>(value:T):T{return value;}`
	add := func(body string, frontendReject, driverReject bool) {
		addFiles(map[string]string{"main.kirsrc": base + `function Evaluate(n:int64):int64{const flag=n%2==0;` + body + `}function result():int64{return Evaluate(7);}`}, frontendReject, driverReject, &capacity)
	}
	for _, body := range []string{
		`return boxHas(tryBox(n))?1:0;`,
		`return boxReadChecked(tryBox(n)).value;`,
		`return boxReadChecked(Make(n)).value;`,
		`return boxReadChecked(Pass(tryBox(n))).value;`,
		`return boxReadChecked(flag?tryBox(n):tryBox(n+1)).value;`,
		`return boxHas(flag?(n<0?Make(n):Make(n+1)):tryBox(n+2))?1:0;`,
		`let a=tryBox(n);let b=tryBox(n+1);const r=boxReadChecked(flag?a:b);a=tryBox(int64(42));b=tryBox(int64(1));return r.value+boxReadChecked(a).value+boxReadChecked(b).value;`,
		`const a=tryBox(n);return boxHas(flag?a:a)?1:0;`,
		`const a=tryBox(n);const b=tryBox(n+1);return Choose(flag,a,b).value;`,
		`const a=tryBox(n);const yes=boxHas(a);return boxReadChecked(a).value+(yes?1:0);`,
		`const read=(v:int64):Checked=>boxReadChecked(tryBox(v));return [n,n+1].map(read)[0].value;`,
		`const r=Echo(boxReadChecked(tryBox(n)));return r.value;`,
		`const guard=boxHas(tryBox(n))&&boxHas(tryBox(n+1));return guard?1:0;`,
		`const guard=boxHas(tryBox(n))||boxHas(tryBox(n+1));return guard?1:0;`,
		`const r=boxHas(tryBox(n))?boxReadChecked(Make(n)):boxReadChecked(Make(n+1));return r.value;`,
	} {
		add(body, false, false)
	}
	for _, body := range []string{
		`const a=tryBox(n);const b=a;return boxHas(a)?1:0;`,
		`const a=tryBox(n);const b=tryBox(n+1);const r=boxReadChecked(flag?a:b);return boxReadChecked(a).value;`,
		`const a=tryBox(n);const b=tryBox(n+1);const r=boxHas(flag?a:b);return boxReadChecked(b).value;`,
		`const a=tryBox(n);const r=boxHas(flag?a:a);return boxHas(a)?1:0;`,
		`let a=tryBox(n);a=flag?a:tryBox(int64(1));return boxReadChecked(a).value;`,
		`const a=tryBox(n);const b=tryBox(n+1);const r={p:boxHas(flag?a:b),q:boxHas(a)};return r.p?1:0;`,
	} {
		add(body, false, true)
	}
	for _, body := range []string{
		`boxWriteChecked(tryBox(n),1);return 0;`,
		`const a=tryBox(n);const b=tryBox(n+1);boxWriteChecked(flag?a:b,1);return 0;`,
		`return boxHas(box(n))?1:0;`,
		`return boxReadChecked(n).value;`,
		`return boxHas()?1:0;`,
		`return boxReadChecked(tryBox(n),1).value;`,
		`const a=tryBox(n);const f=():boolean=>boxHas(a);return f()?1:0;`,
	} {
		add(body, true, true)
	}
	addFiles(map[string]string{"main.kirsrc": `function result():int64{return boxReadChecked(tryBox(42)).value;}`}, false, true, nil)
	return cases
}

func testBoundedObservationInputs(t *testing.T) {
	cases := boundedObservationCompilerCases(t)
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
					t.Fatal("invalid bounded observation emitted", err)
				}
				if !c.frontendReject && !strings.Contains(err.Error(), "KIR") {
					t.Fatal("expected checked KIR rejection", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid bounded observation rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d frontend rejections / %d checked-KIR/configuration rejections", len(cases), accepted, frontend, driver)
}
