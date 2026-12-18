package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var floatingConcurrencyRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function Work(v:float32):float32{return v;}function result():int64{startTask(Work,float64(1));return 0;}`, "task argument type mismatch", true},
	{`function Work(v:float64):float64{return v;}function result():int64{const t:Task<float32>=startTask(Work,1.5);return 0;}`, "contextual Task type", true},
	{`function result():int64{const c=new Channel<float32>(1);channelSend(c,float64(1));return 0;}`, "channel payload type mismatch", true},
	{`function result():int64{const t:Task<complex64>=null;return 0;}`, "fixed-width integer or boolean", true},
	{`function result():int64{const c:Channel<complex64>=null;return 0;}`, "Channel requires", true},
	{`function Work(v:float64):float64{const p=box(v);return boxRead(p);}function result():int64{startTask(Work,1.5);return 0;}`, "task worker", false},
	{`function Hidden(v:float32):float32{const p=sharedBox(v);return sharedRead(p).value;}function Work(v:float32):float32{return Hidden(v);}function result():int64{startTask(Work,float32(1));return 0;}`, "task worker", false},
	{`function Work(v:float64):float64{if(false){const hidden:Task<float64>=null;}return v;}function result():int64{startTask(Work,1.5);return 0;}`, "task worker", false},
	{`function Work(v:float64):float64{const job=startTask(Work,v);return taskJoin(job).value;}function result():int64{startTask(Work,1.5);return 0;}`, "task worker", false},
	{`function Id<T>(v:T):T{return v;}function Work(v:float64):float64{return Id(v);}function result():int64{startTask(Work,1.5);return 0;}`, "task worker", false},
	{`function Id(v:float32):float32{return v;}function Work(v:float32):float32{const f=Id;return f(v);}function result():int64{startTask(Work,float32(1));return 0;}`, "task worker", false},
	{`function result():int64{const c=new Channel<float64>(1);const values=[c];return 0;}`, "array requires", true},
	{`function result():int64{const t:Task<float64>=null;const f=():boolean=>taskHas(t);return 0;}`, "captures", true},
}

func floatingConcurrencyPromotions() []string {
	return []string{
		`function result():int64{let t:Task<float64>=null;return taskJoin(t).ok?1:0;}`,
		`function result():int64{const c:Channel<float64>=null;return channelReceive(c).ok?1:0;}`,
	}
}
func floatingConcurrencyCompilerCases(t *testing.T) []standardTextCompilerInput {
	d := writeSourceModules(t, floatingConcurrencyFiles())
	cases := []standardTextCompilerInput{{d + "/main.kirsrc", false}}
	for _, s := range floatingConcurrencyPromotions() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", false})
	}
	for _, c := range floatingConcurrencyRejections {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": c.source})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", c.frontend})
	}
	return cases
}
func testFloatingConcurrencyInputs(t *testing.T) {
	cases := floatingConcurrencyCompilerCases(t)
	for i, s := range floatingConcurrencyPromotions() {
		t.Run(fmt.Sprintf("promotion-%d", i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(s))
			if err != nil || len(out) == 0 {
				t.Fatal(err)
			}
		})
	}
	for i, c := range floatingConcurrencyRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: cases[1+len(floatingConcurrencyPromotions())+i].path, Emit: "cpp"}, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v", c.diagnostic, err)
			}
		})
	}
}
