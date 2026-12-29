package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendSwitchDispatchOwnership(t *testing.T) {
	checkDecisionConditionMatrix(t, "switch_dispatch", "clang++", "g++")
}

func TestCPPFrontendSwitchDispatchNative(t *testing.T) {
	dir := filepath.Join("testdata", "native_switch_dispatch")
	source, err := os.ReadFile(filepath.Join(dir, "main.pome"))
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.pome": string(source)}, "main.pome",
		sourcecompiler.Options{CPPBindings: nativeControlCatalog(t)})
	checkDecisionModule(t, dir, module, []string{"-Itestdata"}, "clang++", "g++")
}

func TestCPPFrontendSwitchDispatchRejections(t *testing.T) {
	const helper = `function Take(p:Box<int64>):int64{const moved=p;return boxRead(moved);}
function Pick(p:Box<int64>):int64{switch(int64(0)){case Take(p):return 1;default:return 0;}}`
	frontend := buildFrontend(t)
	for _, tc := range []struct{ name, body, want string }{
		{"later label", `switch(int64(0)){case Take(p):break;case boxRead(p):break;}return 0;`, "used after consume"},
		{"later transfer", `switch(int64(0)){case Take(p):break;case Take(p):break;}return 0;`, "used after consume"},
		{"early default", `switch(int64(0)){default:return boxRead(p);case Take(p):return 0;}`, "used after consume"},
		{"direct match", `switch(int64(0)){case Take(p):return boxRead(p);}return 0;`, "used after consume"},
		{"later body", `switch(int64(0)){case Take(p):return 0;case 1:return boxRead(p);}return 0;`, "used after consume"},
		{"miss after reset", `switch(int64(0)){case Take(p):p=box(2);break;}return boxRead(p);`, "used after consume"},
		{"fallthrough into direct move", `switch(int64(0)){case 0:p=box(2);case Take(p):return boxRead(p);}return 0;`, "used after consume"},
		{"conditional break", `switch(int64(0)){case Take(p):if(true){break;}p=box(3);break;default:p=box(1);}return boxRead(p);`, "used after consume"},
		{"short circuit", `switch(true){case false && Take(p)>0:break;}return boxRead(p);`, "used after consume"},
		{"caller", `Pick(p);return boxRead(p);`, "used after consume"},
		{"live view", `const ref=boxRef(p);switch(int64(0)){case Take(p):break;}return refRead(ref).value;`, "live read-only reference"},
		{"continue", `while(false){switch(int64(0)){case Take(p):continue;}p=box(0);}return 0;`, "ownership backedges"},
		{"try", `try{switch(int64(0)){case Take(p):break;}}catch(e){return 0;}return 1;`, "try/catch cannot rebind or consume"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeSourceModules(t, map[string]string{"main.pome": helper + `function result():int64{let p:Box<int64>=box(1);` + tc.body + `}`})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, SourceFile: filepath.Join(dir, "main.pome"), Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("expected %q from KIR, got %v\n%s", tc.want, err, out)
			}
		})
	}
}
