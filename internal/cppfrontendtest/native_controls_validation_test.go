package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const nativeControlPreludeSource = `import cpp {Create,Read,Add} from "counter";type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;function Drain(c:Counter):int64{const moved=c;return Read(moved);}function Pass(c:Counter):Counter{return c;}`

var nativeControlRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function Bad(c:Counter):int64{while(false){const moved=c;}return 0;}`, "ownership backedges", false},
	{`function Bad(c:Counter,flag:boolean):int64{while(false){const moved=c;if(flag){continue;}c=Create(1);}return 0;}`, "ownership backedges", false},
	{`function Bad(c:Counter):int64{while(false){const moved=c;break;}return Read(c);}`, "used after consume", false},
	{`function Bad(c:Counter):int64{switch(0){case 0:{const moved=c;}default:return Read(c);}}`, "used after consume", false},
	{`function Bad(c:Counter):int64{switch(Drain(c)){default:break;}return Read(c);}`, "used after consume", false},
	{`function Bad(c:Counter):int64{switch(int64(0)){case Drain(c):break;default:break;}return Read(c);}`, "used after consume", false},
	{`function Bad():int64{const c=Create(1);while(false){Add(c,1);}return 0;}`, "read-only", false},
	{`function Bad(c:Counter):int64{while(false){Add(c,Read(c));}return 0;}`, "incompatible within one expression", false},
	{`function Bad(c:Counter):int64{const got=Pass(c);switch(0){default:return Read(c);}}`, "used after consume", false},
	{`function Bad(c:Counter,key:int64):int64{const old=c;switch(key){case 0:{c=Create(1);}break;}return Read(c);}`, "used after consume", false},
	{`function Bad(c:Counter):int64{try{while(false){c=Create(1);}}catch(e){return 0;}return 0;}`, "try/catch cannot rebind or consume", false},
	{`function Bad():int64{while(false){const local=Create(1);}return Read(local);}`, "unknown", true},
	{`function Bad(c:Counter):int64{while(false){const f=():int64=>Read(c);}return 0;}`, "native owner captures", true},
	{`function Bad():int64{switch(0){default:{const record={c:Create(1)};}}return 0;}`, "native owner aggregate storage", true},
	{`function Bad(c:Counter):int64{while(Drain(c)>0){c=Create(1);}return Read(c);}`, "used after consume", false},
}

func nativeControlCompilerCases(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	dir := writeSourceModules(t, nativeControlFiles())
	cases := []standardTextCompilerInput{{dir + "/main.kirsrc", false}}
	for _, c := range nativeControlRejections {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": nativeControlPreludeSource + c.source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{dir + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testNativeControlInputs(t *testing.T) {
	cases := nativeControlCompilerCases(t)
	catalog := nativeControlCatalog(t)
	for i, c := range nativeControlRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[i+1].path, Emit: "cpp", CPPBindings: catalog}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || (!c.frontend && !strings.Contains(err.Error(), "KIR")) {
				t.Fatalf("want %q at declared stage, got %v output=%s", c.diagnostic, err, out)
			}
		})
	}
}
