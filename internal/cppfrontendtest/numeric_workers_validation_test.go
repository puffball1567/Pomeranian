package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func numericWorkerPromotions() []string {
	return []string{
		`function Work(v:float64):float64{return floor(v);}function result():int64{startTask(Work,1.5);return 0;}`,
		`function Normalize(v:float64):{ok:boolean,value:int8}{return tryInteger<int8>(v);}function Read(r:{ok:boolean,value:int8}):int64{return r.ok?int64(r.value):0;}function Work(v:float64):int64{return Read(Normalize(v));}function result():int64{return taskJoin(startTask(Work,42.5)).value;}`,
		`function Add(a:int64,b:int64):{overflow:boolean,value:int64}{return checkedAdd(a,b);}function Read(r:{overflow:boolean,value:int64}):int64{return r.overflow?0:r.value;}function Work(v:int64):int64{return Read(Add(v,1));}function result():int64{return taskJoin(startTask(Work,41)).value;}`,
	}
}

var numericWorkerRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function Work(v:int64):int64{const r=checkedAdd(v,true);return r.value;}function result():int64{startTask(Work,1);return 0;}`, "same type", true},
	{`function Work(v:float64):int64{return tryInteger<boolean>(v).value;}function result():int64{startTask(Work,1.5);return 0;}`, "integer", true},
	{`function Work(v:int64):int64{return int64(tryAlignUp(v,1).value);}function result():int64{startTask(Work,1);return 0;}`, "unsigned", true},
	{`function Work(v:int64):int64{const r={ok:true,value:"text"};return v;}function result():int64{startTask(Work,1);return 0;}`, "task worker", false},
	{`function Hidden(v:int64):{ok:boolean,value:Box<int64>}{return {ok:true,value:box(v)};}function Work(v:int64):int64{const r=Hidden(v);return v;}function result():int64{startTask(Work,1);return 0;}`, "task worker", false},
	{`function Work(v:int64):int64{const p=box(v);const r={ok:true,value:boxRef(p)};return v;}function result():int64{startTask(Work,1);return 0;}`, "Ref fields", true},
	{`function Checked<T extends integer>(v:T):{ok:boolean,value:T}{return tryDiv(v,v);}function Work(v:int64):int64{return Checked(v).value;}function result():int64{startTask(Work,1);return 0;}`, "task worker", false},
	{`function Work(v:float64):int64{if(false){const h:Task<int64>=null;}return tryInteger<int64>(v).value;}function result():int64{startTask(Work,1.5);return 0;}`, "task worker", false},
}

func numericWorkerCompilerCases(t *testing.T) []standardTextCompilerInput {
	d := writeSourceModules(t, numericWorkerFiles())
	cases := []standardTextCompilerInput{{d + "/main.kirsrc", false}}
	for _, s := range numericWorkerPromotions() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", false})
	}
	for _, c := range numericWorkerRejections {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": c.source})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testNumericWorkerInputs(t *testing.T) {
	cases := numericWorkerCompilerCases(t)
	for i, s := range numericWorkerPromotions() {
		t.Run(fmt.Sprintf("promotion-%d", i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(s))
			if err != nil || len(out) == 0 {
				t.Fatal(err)
			}
		})
	}
	for i, c := range numericWorkerRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[1+len(numericWorkerPromotions())+i].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v", c.diagnostic, err)
			}
		})
	}
}
