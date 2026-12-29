package cppfrontendtest

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendLoopGuardOwnershipDifferential(t *testing.T) {
	checkDecisionConditionMatrix(t, "loop_guard_ownership", "clang++", "g++")
}

func TestCPPFrontendLoopGuardOwnershipRejections(t *testing.T) {
	const helper = `function Take(p:Box<int64>):int64{const moved=p;return boxRead(moved);}`
	for _, tc := range []struct{ body, want string }{
		{`let p:Box<int64>=box(1);while(Take(p)>0){}return 0;`, "ownership backedges"},
		{`let p:Box<int64>=box(1);while(Take(p)>0){if(boxRead(box(1))>0){continue;}p=box(0);}return 0;`, "ownership backedges"},
		{`let p:Box<int64>=box(1);while(Take(p)>0){return boxRead(p);}return 0;`, "used after consume"},
		{`let p:Box<int64>=box(0);while(Take(p)>0){p=box(1);}return boxRead(p);`, "used after consume"},
		{`let p:Box<int64>=box(1);while(Take(p)>0){p=box(1);break;}return boxRead(p);`, "used after consume"},
		{`let p:Box<int64>=box(1);const ref=boxRef(p);while(Take(p)>0){p=box(0);}return refRead(ref).value;`, "live read-only reference"},
		{`let p:Box<int64>=box(1);const moved=p;while(Take(p)>0){p=box(0);}return boxRead(moved);`, "used after consume"},
		{`let p:Box<int64>=box(1);while(Take(p)>0 && boxRead(p)>0){p=box(0);}return 0;`, "used after consume"},
		{`let p:Box<int64>=box(1);switch(Take(p)){case 0:p=box(2);break;}return boxRead(p);`, "used after consume"},
		{`let p:Box<int64>=box(1);switch(Take(p)){case 0:p=box(2);case 1:return boxRead(p);default:return 0;}`, "used after consume"},
		{`let p:Box<int64>=box(1);switch(Take(p)){case boxRead(p):break;}return 0;`, "used after consume"},
		{`let p:Box<int64>=box(1);switch(int64(0)){case Take(p):break;}return boxRead(p);`, "used after consume"},
	} {
		dir := writeSourceModules(t, map[string]string{"main.pome": helper + `function result():int64{` + tc.body + `}`})
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.pome"), Emit: "cpp",
		}, nil)
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "KIR") {
			t.Errorf("%s: expected %q from KIR, got %v\n%s", tc.body, tc.want, err, out)
		}
	}
}
