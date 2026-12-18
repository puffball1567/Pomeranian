package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os/exec"
	"strings"
	"testing"
)

func taskTypeRejections() []string {
	prefix := `function Work(n:int64):int64{return n+1;}`
	var sources []string
	for _, body := range []string{
		`startTask();return 0;`, `startTask(Work);return 0;`, `startTask(Work,1,2);return 0;`,
		`startTask(Work,true);return 0;`, `const f=Work;startTask(f,1);return 0;`,
		`taskJoin(1);return 0;`, `taskHas();return 0;`, `taskHas(1);return 0;`,
		`let t:Task<string> = null;return 0;`,
		`let t:Task<Task<int64> > = null;return 0;`,
		`const t=startTask(Work,1);t=null;return 0;`,
		`const t=startTask(Work,1);return t==null?1:0;`,
		`const t=startTask(Work,1);let r:{t:Task<int64>}={t};return 0;`,
		`const t=startTask(Work,1);let a:[1]Task<int64> = [t];return 0;`,
		`const t=startTask(Work,1);const f=():boolean=>taskHas(t);return f()?1:0;`,
	} {
		sources = append(sources, prefix+`function result():int64{`+body+`}`)
	}
	return append(sources,
		`function Work():int64{return 1;}function result():int64{startTask(Work,1);return 0;}`,
		`function Work(n:int64):void{}function result():int64{startTask(Work,1);return 0;}`,
		`function Work(n:Box<int64>):int64{return boxRead(n);}function result():int64{startTask(Work,1);return 0;}`,
		`function Read(t:Task<int64>):int64{return 0;}function result():int64{const f=Read;return 0;}`,
	)
}

func TestCPPFrontendTasksRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range taskTypeRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("type case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
	for _, source := range []string{
		`function Work(n:int64):int64{const p=box(n);return boxRead(p);}function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`,
		`function Hidden(n:int64):int64{const p=sharedBox(n);return sharedRead(p).value;}function Work(n:int64):int64{return Hidden(n);}function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`,
		`function Hidden(n:int64):int64{const unused:Task<int64> = null;return n;}function Work(n:int64):int64{if(n<0){return n;}return Hidden(n);}function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`,
		`function Hidden(n:int64):int64{return n;}function Work(n:int64):int64{const f=Hidden;return f(n);}function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`,
		`function Work(n:int64):int64{const t=startTask(Work,n);return taskJoin(t).value;}function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`,
	} {
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "kir"}, strings.NewReader(source))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "task worker") {
			t.Fatalf("unsafe worker closure accepted or wrong error: %v %s", err, out)
		}
	}
	for _, source := range []string{
		`export function Read(t:Task<int64>):int64{return taskJoin(t).value;}`,
		`function Work(n:int64):int64{return n;}export function Make():Task<int64>{return startTask(Work,1);}`,
	} {
		out, diag, err := invokeLibrary(t, frontend, source)
		if err == nil || len(out) != 0 || diag == "" {
			t.Fatal("public task ABI accepted", err, diag)
		}
	}
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(taskSource)); err == nil || len(out) != 0 {
		t.Fatal("hosted tasks accepted in freestanding profile")
	}
}

func TestCPPFrontendTasksCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{taskSource, false}, {`function result():int64{const t:Task<boolean> = null;return taskJoin(t).ok?1:0;}`, false}}
	for _, source := range taskTypeRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected parser/type cases preserve output and ordinary rejection under compiler memory checks", len(cases))
}
