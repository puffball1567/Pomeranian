package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func ownerProjectionCompilerCases(t *testing.T) []lazyOwnerCompilerCase {
	t.Helper()
	var cases []lazyOwnerCompilerCase
	addFiles := func(files map[string]string, frontendReject, driverReject bool, slots *uint32) {
		dir := writeSourceModules(t, files)
		cases = append(cases, lazyOwnerCompilerCase{filepath.Join(dir, "main.kirsrc"), frontendReject, driverReject, slots})
	}
	addFiles(ownerProjectionFiles(), false, false, nil)
	capacity := uint32(1)
	addFiles(map[string]string{"resources.kirsrc": ownerProjectionHelpers, "main.kirsrc": ownerProjectionBoundedSource}, false, false, &capacity)
	base := `type R={owner:Box<int64>,other:Box<int64>,tag:int64,text:string,data:[2]int64};function Fresh(n:int64):R{return {owner:box(n),other:box(n+1),tag:n+2,text:"record\0"+formatInteger(n),data:[n+3,n+4]};}function Read(p:Box<int64>):int64{return boxRead(p);}function Clone(p:Box<int64>):Box<int64>{return box(boxRead(p));}function Take(p:Box<int64>):int64{const q=p;return boxRead(q);}function Bump(p:Box<int64>):int64{boxWrite(p,boxRead(p)+1);return boxRead(p);}function Pass(r:R):R{return r;}function Pair(a:Box<int64>,b:Box<int64>):int64{return boxRead(a)+boxRead(b);}`
	add := func(body string, frontendReject, driverReject bool) {
		addFiles(map[string]string{"main.kirsrc": base + `function Evaluate(n:int64):int64{const flag=n%2==0;const r=Fresh(n);const s=Fresh(n+10);` + body + `}function result():int64{return Evaluate(7);}`}, frontendReject, driverReject, nil)
	}
	for _, body := range []string{
		`return flag?boxRead(r.owner):r.tag;`,
		`return boxRead(r.owner)>0?r.tag:r.data[1];`,
		`return flag?Read(r.owner):Read(r.other);`,
		`return flag?Pair(r.owner,r.owner):Pair(r.owner,r.other);`,
		`return flag?Read(Fresh(n).owner):boxRead(Fresh(n+1).other);`,
		`const text=flag?Fresh(n).text:r.text;return len(text);`,
		`const data=flag?r.data:s.data;return data[0];`,
		`const copy=flag?Clone(r.owner):Clone(s.other);return boxRead(copy)+boxRead(r.owner);`,
		`return flag?(n>0?r:s).tag:s.tag;`,
		`return flag?boxRead((n>0?r:s).owner):Read(r.other);`,
		`const read=(v:int64):int64=>v<0?Read(Fresh(-v).owner):Fresh(v).tag;return [n,-n].map(read)[0];`,
		`const copy=flag?box(r.tag):box(s.tag);return boxRead(copy);`,
		`const text=flag?Pass(r).text:s.text;return len(text);`,
	} {
		add(body, false, false)
	}
	for _, body := range []string{
		`return flag?Take(r.owner):0;`,
		`return flag?Bump(r.owner):0;`,
		`const owner=flag?r.owner:box(n);return boxRead(owner);`,
		`const owner=r.owner;return boxRead(owner);`,
		`const copy={owner:r.owner,tag:0};return 0;`,
		`const copy=Pass(r);return flag?r.tag:0;`,
		`const copy=flag?Pass(r):Pass(s);return r.tag;`,
		`const tag=flag?(n>0?r:s).tag:0;return boxRead(r.owner);`,
		`const copy=flag?Take(r.owner):0;return boxRead(r.owner);`,
		`return (flag?Pass(r).tag:0)+r.tag;`,
	} {
		add(body, false, true)
	}
	for _, body := range []string{
		`const view=boxRef(Fresh(n).owner);return refRead(view).value;`,
		`return flag?r.unknown:0;`,
		`const values=[r.owner];return 0;`,
		`const values=[r];return 0;`,
		`const wrapped={nested:r};return 0;`,
	} {
		add(body, true, true)
	}
	return cases
}

func testOwnerProjectionInputs(t *testing.T) {
	cases := ownerProjectionCompilerCases(t)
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
					t.Fatal("invalid owner projection emitted", err)
				}
				if !c.frontendReject && !strings.Contains(err.Error(), "KIR") {
					t.Fatal("expected checked KIR rejection", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid owner projection rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d frontend rejections / %d KIR rejections", len(cases), accepted, frontend, driver)
}
