package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var taskDataRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{const t:Task<[2]string>=null;return 0;}`, "Task requires", true},
	{`function result():int64{const t:Task<{value:Box<int64>}>=null;return 0;}`, "Task requires", true},
	{`function result():int64{const t:Task<{value:SharedBox<int64>}>=null;return 0;}`, "shared/weak aggregate", true},
	{`function result():int64{const t:Task<{pipe:Channel<int64>}>=null;return 0;}`, "Channel aggregate", true},
	{`function result():int64{const t:Task<[0]complex64>=null;return 0;}`, "Task requires", true},
	{`function Bad<T>(v:T):T{return v;}function Work(v:[2]int64):[2]int64{let copy=v;copy[0]=Bad(v[0]);return copy;}function result():int64{startTask(Work,[1,2]);return 0;}`, "task worker", false},
	{`function Work(v:[2]int64):[2]int64{const p=box(v[0]);return v;}function result():int64{startTask(Work,[1,2]);return 0;}`, "task worker", false},
	{`function Work(v:{point:[2]float64}):float64{if(false){const hidden:Task<int64>=null;}return v.point[0];}function result():int64{startTask(Work,{point:[1.0,2.0]});return 0;}`, "task worker", false},
	{`function Work(v:[2]int64):[2]int64{const nested=startTask(Work,v);return taskJoin(nested).value;}function result():int64{startTask(Work,[1,2]);return 0;}`, "task worker", false},
	{`function Work(v:[2]int64):[2]int64{return v;}function result():int64{const input:[3]int64=[1,2,3];startTask(Work,input);return 0;}`, "task argument type mismatch", true},
	{`function Work(v:[2]int64):[2]int64{return v;}function result():int64{const t:Task<[3]int64>=startTask(Work,[1,2]);return 0;}`, "contextual Task", true},
	{`function Work(v:[2]int64):[2]int64{const text="hidden";return v;}function result():int64{startTask(Work,[1,2]);return 0;}`, "task worker", false},
	{`function result():int64{const c=new Channel<[2]string>(1);return 0;}`, "Channel requires", true},
	{`function result():int64{const t:Task<{point:[2]int64}>=null;const box={t};return 0;}`, "Task aggregate storage", true},
	{`function Work(v:[2]int64):[2]int64{return v;}function result():int64{const f=Work;startTask(f,[1,2]);return 0;}`, "direct function reference", true},
}

func taskDataCompilerCases(t *testing.T) []standardTextCompilerInput {
	d := writeSourceModules(t, taskDataFiles())
	cases := []standardTextCompilerInput{{d + "/main.kirsrc", false}}
	for _, s := range taskDataPromotions() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", false})
	}
	for _, c := range taskDataRejections {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": c.source})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testTaskDataInputs(t *testing.T) {
	cases := taskDataCompilerCases(t)
	for i, s := range taskDataPromotions() {
		t.Run(fmt.Sprintf("promotion-%d", i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(s))
			if err != nil || len(out) == 0 {
				t.Fatal(err)
			}
		})
	}
	for i, c := range taskDataRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[1+len(taskDataPromotions())+i].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v", c.diagnostic, err)
			}
		})
	}
}
