package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

func interfaceRejections() []struct{ source, diagnostic string } {
	prefix := `interface I{run(x:int64):int64;tag:int64;}function F(x:int64):int64{return x;}function B(x:boolean):int64{return 0;}`
	cases := []struct{ source, diagnostic string }{
		{`interface I{run():int64;run():int64;}function result():int64{return 0;}`, "duplicate interface member"},
		{`interface I{run(x:int64,x:int64):int64;}function result():int64{return 0;}`, "duplicate interface method parameter"},
		{`interface I{run(x:int64=1):int64;}function result():int64{return 0;}`, "expected ')'"},
		{`interface I{run(x?:int64):int64;}function result():int64{return 0;}`, "expected ':'"},
		{`interface I{run<T>(x:T):T;}function result():int64{return 0;}`, "expected ':'"},
		{`interface I<T>{run(x:T):T;}function result():int64{return 0;}`, "generic interfaces"},
		{`type Other=int64;interface I extends Other{}function result():int64{return 0;}`, "record intersections require"},
		{`interface I{readonly tag:int64;}function result():int64{return 0;}`, "readonly interface members"},
		{`interface I{tag?:int64;}function result():int64{return 0;}`, "expected ':'"},
		{`interface I{run():int64{ return 1; }}function result():int64{return 0;}`, "interface member separator"},
		{`interface I{run():void;`, "unterminated interface declaration"},
		{`interface I{}interface I{}function result():int64{return 0;}`, "duplicate module declaration"},
		{`interface I{}type I=int64;function result():int64{return 0;}`, "duplicate module declaration"},
		{`interface I{next:I;}function result():int64{return 0;}`, "cyclic module type/value dependency"},
		{`interface I{run(x:Box<int64>):int64;}function result():int64{return 0;}`, "Box function values"},
		{`interface I{run(x:SharedBox<int64>):int64;}function result():int64{return 0;}`, "shared/weak function values"},
		{`interface I{}class C implements I{}function result():int64{return 0;}`, "expected '{' in class declaration"},
		{`function result():int64{let interface=1;return 0;}`, "reserved identifier"},
	}
	for _, body := range []string{
		`let v:I={tag:1};return 0;`,
		`let v:I={run:B,tag:1};return 0;`,
		`let v:I={run:F,tag:"incompatible"};return 0;`,
		`let v:I={run:F,tag:1,extra:2};return 0;`,
		`const v:I={run:F,tag:1};v.run=F;return 0;`,
		`const v:I={run:F,tag:1};return v.run("incompatible");`,
		`const v:I={run:F,tag:1};return v.run();`,
		`const v:I={run:F,tag:1};return v.missing(1);`,
	} {
		cases = append(cases, struct{ source, diagnostic string }{prefix + `function result():int64{` + body + `}`, ""})
	}
	return cases
}

func TestCPPFrontendInterfaceRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, c := range interfaceRejections() {
		out, diag, err := invoke(t, frontend, c.source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" || !strings.Contains(diag, c.diagnostic) {
			t.Fatalf("case %d accepted, crashed or wrong diagnostic: %v %s; need %q", i, err, diag, c.diagnostic)
		}
	}
	for _, source := range []string{
		`interface I{run(x:int64):int64;}export c function API(v:I):int64{return v.run(1);}`,
		`interface I{run(x:int64):int64;}function F(x:int64):int64{return x;}export c function API():I{return {run:F};}`,
		`interface I{run(x:{value:int64}):int64;}export function API(v:I):int64{return 0;}`,
	} {
		out, diag, err := invokeLibrary(t, frontend, source)
		if err == nil || len(out) != 0 || diag == "" {
			t.Fatalf("unsupported public interface ABI accepted: %v %s", err, diag)
		}
	}
}

func interfaceCapacitySource(declarations, members, parameters int) string {
	var source strings.Builder
	for d := 0; d < declarations; d++ {
		fmt.Fprintf(&source, "interface I%d{", d)
		for m := 0; m < members; m++ {
			fmt.Fprintf(&source, "run%d(", m)
			for p := 0; p < parameters; p++ {
				if p != 0 {
					source.WriteString(",")
				}
				fmt.Fprintf(&source, "p%d:int64", p)
			}
			source.WriteString("):int64;")
		}
		source.WriteString("}")
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

func TestCPPFrontendInterfaceLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct {
		declarations, members, parameters int
		diagnostic                        string
	}{
		{64, 1, 1, ""}, {65, 1, 1, "interface declaration limit"},
		{1, 64, 1, ""}, {1, 65, 1, "interface member limit"},
		{1, 1, 64, ""}, {1, 1, 65, "interface method parameter limit"},
	} {
		out, diag, err := invoke(t, frontend, interfaceCapacitySource(tc.declarations, tc.members, tc.parameters))
		if tc.diagnostic == "" {
			if err != nil || diag != "" || len(out) == 0 {
				t.Fatalf("valid capacity rejected: %+v: %v %s", tc, err, diag)
			}
		} else {
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("invalid capacity not normally rejected: %+v: %v %s", tc, err, diag)
			}
		}
	}
}

func TestCPPFrontendInterfacesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{interfaceSource, false}, {interfaceCapacitySource(1, 64, 1), false}}
	for _, c := range interfaceRejections() {
		cases = append(cases, compilerMemoryCase{c.source, true})
	}
	cases = append(cases, compilerMemoryCase{interfaceCapacitySource(65, 1, 1), true}, compilerMemoryCase{interfaceCapacitySource(1, 65, 1), true}, compilerMemoryCase{interfaceCapacitySource(1, 1, 65), true})
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted and normally rejected cases under compiler memory checks", len(cases))
}
