package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

func dynamicArrayRejections() []string {
	var sources []string
	for _, body := range []string{
		`let xs:Array<void> = [];return 0;`, `let xs:Array<Missing> = [];return 0;`,
		`let xs:Array<[2]Array<Box<int64>>> = [];return 0;`, `let xs:Array<{v:Box<int64>}> = [];return 0;`,
		`let xs:Array<(v:Channel<int64>)=>int64> = [];return 0;`,
		`let xs:Array<int8> = [128];return 0;`, `let xs:Array<uint8> = [-1];return 0;`,
		`let xs:Array<float32> = [float64(1)];return 0;`, `let xs:Array<int64> = ["incompatible"];return 0;`,
		`const flags:boolean[2]=[true,false]; let xs:Array<int64> = [...flags];return 0;`, `let xs:Array<int64> = [1];return xs[0];`,
		`let xs:Array<int64> = [1];xs[0]=2;return 0;`, `let xs:Array<int64> = [1];xs[0]++;return 0;`,
		`let xs:Array<int64> = [1];return arrayRead(xs,true).value;`,
		`let xs:Array<int64> = [1];return arrayRead(xs,1.0).value;`,
		`let xs:Array<int64> = [1];arrayRead(xs);return 0;`,
		`let xs:Array<int64> = [1];arrayWrite(xs,0);return 0;`,
		`let xs:Array<int64> = [1];arrayWrite(xs,0,true);return 0;`,
		`let xs:Array<int64> = [1];arrayWrite(xs,0,1,2);return 0;`,
		`let xs:Array<int64> = [1];append(xs);return 0;`,
		`let xs:Array<int64> = [1];append(xs,true);return 0;`,
		`let xs:Array<int64> = [1];const a=xs==xs;return 0;`,
		`const xs:Array<int64> = [1];xs=append(xs,2);return 0;`,
		`let xs:Array<int64>;return len(xs);`,
		`const xs:[1]int64=[1];arrayRead(xs,true);return 0;`,
		`let xs:Array<int64> = [1];concat(xs,1);return 0;`,
		`let xs:Array<int64> = [1];slice(xs,true,1);return 0;`,
		`let xs:Array<int64> = [1];let [a]=xs;return a;`,
		`let xs:Array<int64> = [1];return sizeOf<Array<int64>>();`,
	} {
		sources = append(sources, `function result():int64{`+body+`}`)
	}
	sources = append(sources,
		`const XS:Array<int64> = [1];function result():int64{return len(XS);}`,
		`function result():Array<int64>{return [1];}`,
		`type Bad=Array<Array<Box<int64>>>;function result():int64{return 0;}`,
		`type Bad=Array<`+strings.Repeat("[1]", 40)+`int64>;function result():int64{return 0;}`,
		`function result():int64{let xs:Array<int64> = [1];append(xs,`+strings.TrimSuffix(strings.Repeat("1,", 65), ",")+`);return 0;}`)
	return sources
}

func TestCPPFrontendDynamicArraysRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range dynamicArrayRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
}

func TestCPPFrontendDynamicArraysCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{dynamicArraySource, false}, {`function unused(xs:Array<string>):void{}function result():int64{return 0;}`, false}}
	for _, source := range dynamicArrayRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d valid/rejected sources x three memory modes; bounds errors are normal values and compilation errors exit 1 without KIR", len(cases))
}

func TestCPPFrontendDynamicArraysProfiles(t *testing.T) {
	frontend := buildFrontend(t)
	for _, typ := range []string{"boolean", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "string"} {
		source := fmt.Sprintf(`type Items=Array<Element>;type Element=%s;function make():Items{return [];}function result():int64{return len(make());}`, typ)
		out, diag, err := invoke(t, frontend, source)
		if err != nil || diag != "" {
			t.Fatalf("element %s: %v %s", typ, err, diag)
		}
		m, err := kir.Decode(out)
		if err != nil {
			t.Fatal(err)
		}
		if m.Memory != kir.MemoryHosted {
			t.Fatal("missing hosted metadata", typ)
		}
		if _, err := kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		if _, err := kir.EmitGo(m, "sample"); err == nil {
			t.Fatal("unimplemented Go output accepted", typ)
		}
		if _, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(source)); err == nil {
			t.Fatal("freestanding accepted allocating values", typ)
		}
	}
	for _, source := range []string{
		`function unused(xs:Array<int64>):void{}function result():int64{return 0;}`,
		`function unused(xs:[0]Array<int64>):void{}function result():int64{return 0;}`,
		`function unused(xs:{values:Array<string>}):void{}function result():int64{return 0;}`,
		`function unused(f:(xs:Array<float64>)=>void):void{}function result():int64{return 0;}`,
	} {
		out, diag, err := invoke(t, frontend, source)
		if err != nil || diag != "" {
			t.Fatalf("dead signature: %v %s", err, diag)
		}
		m, err := kir.Decode(out)
		if err != nil {
			t.Fatal(err)
		}
		if m.Memory != kir.MemoryHosted {
			t.Fatal("dead allocating signature lacks policy")
		}
		if _, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(source)); err == nil {
			t.Fatal("dead signature silently adds a heap")
		}
	}
}
