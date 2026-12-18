package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os/exec"
	"strings"
	"testing"
)

func sourceErrorTypeRejections() []string {
	return []string{
		`function result():int64{throw 1;}`,
		`function result():int64{try{throw true;}catch(e){return 1;}return 0;}`,
		`function result():int64{try{throw "bad";}catch(e){return 1;}return 0;}`,
		`function result():int64{try{throw uint64(1);}catch(e){return 1;}return 0;}`,
		`function result():int64{try{throw 1.0;}catch(e){return 1;}return 0;}`,
		`function result():int64{try{throw;}catch(e){return 1;}return 0;}`,
		"function result():int64{try{throw\n1;}catch(e){return 1;}return 0;}",
		`function result():int64{try{return 1;}catch(e:boolean){return 2;}}`,
		`function result():int64{try{return 1;}}`,
		`function result():int64{catch(e){return 1;}}`,
		`function result():int64{try{return 1;}catch(){return 2;}}`,
		`function result():int64{try{return 1;}catch(e){return e;}finally{}}`,
		`function result():int64{try{throw 1;return 2;}catch(e){return e;}}`,
		`function result():int64{try{throw 1;}catch(e){return e;}return 3;}`,
		`function result():int64{try{throw 1;}catch(e){let e=2;return e;}}`,
		`function result():int64{try{throw 1;}catch(e){return e;}return e;}`,
		`function result():int64{try{}catch(e){} }`,
		`function Bad(n:int64):int64{throw n;}function result():int64{return 0;}`,
		`function Bad(n:string):void{throw 1;}function result():int64{return 0;}`,
		`function Bad<T>(n:T):void{throw 1;}function result():int64{return 0;}`,
		`function Bad(n:int64):void{throw n;}function result():int64{const f=Bad;return 0;}`,
		`function Bad(n:int64):void{throw n;}function result():int64{Bad(1);return 0;}`,
		`function Bad(n:int64):void{throw n;}function result():int64{try{Bad(1);}catch(e){throw e;}return 0;}`,
	}
}

func TestCPPFrontendSourceErrorsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range sourceErrorTypeRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
	for i, source := range []string{
		`function result():int64{let p=box(1);try{const moved=p;throw 1;}catch(e){}return boxRead(p);}`,
		`function result():int64{let p=box(1);try{p=box(2);throw 1;}catch(e){}return boxRead(p);}`,
		`function result():int64{let p=box(1);try{throw 1;}catch(e){const moved=p;}return 0;}`,
		`function Work(n:int64):int64{try{throw n;}catch(e){return e;}}function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`,
	} {
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(source))
		want := "outer owner"
		if i == 3 {
			want = "task worker"
		}
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), want) {
			t.Fatal("unsupported exceptional ownership/task boundary accepted")
		}
	}
	for _, source := range []string{
		`export function Bad(n:int64):void{throw n;}`,
		`export c function Bad(n:int64):void{throw n;}`,
	} {
		if out, diag, err := invokeLibrary(t, frontend, source); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("unhandled source error crossed native API", err, diag)
		}
	}
	pure := `function result():int64{try{throw 7;}catch(e){return e;}}`
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(pure)); err == nil || len(out) != 0 {
		t.Fatal("source errors silently allocated in freestanding")
	}
}

func TestCPPFrontendSourceErrorsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{sourceErrorsSource, false}, {`function result():int64{try{throw 0;}catch(e){return e;}}`, false}}
	for _, source := range sourceErrorTypeRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected parser/type/effect cases preserve output and normal rejection", len(cases))
}
