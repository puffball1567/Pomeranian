package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const stringCallbacksSource = `type Transform=(text:string)=>string;
function Decorate(text:string):string{return "["+text+"]";}
const Clean=(text:string):string=>replaceAll(text,"a","!");
function Choose(flag:boolean):Transform{return flag?Decorate:Clean;}
function Forward(f:Transform):Transform{return f;}
function Apply(text:string,f:Transform=Decorate):string{return f(text);}
function Evaluate(x:int64):int64{
 const bytes:[3]uint8=[uint8(x),0,255];const text=stringFromBytes(bytes)+"a";
 const pipeline:[2]Transform=[Choose(x<0),Clean];
 const ops={run:Forward(pipeline[0])};let selected:Transform=null;
 const fallback=selected??ops.run;
 let output=Apply(text)+fallback(text)+pipeline[1](text);
 const suffix="日本語";const append=(s:string):string=>s+suffix;
 const copy=append;output=copy(output);{const suffix="wrong";assert(endsWith(copy(""),"日本語"));}
 selected?.(Decorate(text));selected=Clean;selected?.(text);
 let total=len(output);for(let i=0;i<len(output);i++){total+=int64(output[i]);}return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringCallbacksDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringCallbacksSource, func(x int64) int64 {
		decorate := func(s string) string { return "[" + s + "]" }
		clean := func(s string) string { return strings.ReplaceAll(s, "a", "!") }
		selected := clean
		if x < 0 {
			selected = decorate
		}
		text := string([]byte{byte(x), 0, 255}) + "a"
		output := decorate(text) + selected(text) + clean(text) + "日本語"
		total := int64(len(output))
		for i := 0; i < len(output); i++ {
			total += int64(output[i])
		}
		return total
	})
}

func TestCPPFrontendStringCallbacksPolicy(t *testing.T) {
	const library = `export function Apply(f:(s:string)=>string):string{return f("hi");}`
	raw, diag, err := invokeLibrary(t, buildFrontend(t), library)
	if err != nil || diag != "" {
		t.Fatalf("native string callback: %v %s", err, diag)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kir.EmitLibrary(module, kir.BackendCPP, "sample"); err != nil {
		t.Fatal(err)
	}

	// No actual string value is constructed: the nested signature alone opts in.
	source := `type Transform=(text:string)=>string;function Unused(values:[1]{run:Transform}):int64{return 0;}function result():int64{return 0;}`
	data, d, e := invoke(t, buildFrontend(t), source)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	m, e := kir.Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("nested string signature missed hosted policy")
	}
	if _, e = kir.EmitCPP(m); e != nil {
		t.Fatal(e)
	}
	if _, e = kir.EmitGo(m, "sample"); e == nil {
		t.Fatal("retained Go accepted string callback")
	}
	m.Memory = ""
	if kir.Validate(m) == nil {
		t.Fatal("nested signature escaped policy")
	}
}

func TestCPPFrontendStringCallbacksRejections(t *testing.T) {
	for _, body := range []string{
		`const f=Echo;return len(f(1));`,
		`const f:(x:int64)=>string=Echo;return 0;`,
		`let f:(s:string)=>int64=Echo;return 0;`,
		`const suffix="!";const f=(s:string):string=>s+suffix;const copy=f;return len(copy(1));`,
		`let suffix="!";const f=(s:string):string=>s+suffix;return len(f("a"));`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function Echo(s:string):string{return s;}function result():int64{`+body+`}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
	for _, source := range []string{
		`export function Bad(f:(s:{v:string})=>string):void{}`,
		`export c function Bad(f:(s:string)=>string):void{}`,
	} {
		out, d, e := invokeLibrary(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted public callback: %s", source)
		}
	}
}

func TestCPPFrontendStringCallbacksNilTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function result():int64{const f:(s:string)=>string=null;return len(f("x"));}`)
}
