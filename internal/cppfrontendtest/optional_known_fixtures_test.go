package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func optionalKnownBindings() []outBinding {
	var bindings []outBinding
	for _, f := range collectionFixtures() {
		typ := kir.Type(strings.NewReplacer("boolean", "bool", "float32", "f32", "float64", "f64", "uint", "u", "int", "i").Replace(f.name))
		contract := kir.ForeignCPP{Header: "optional_calls.hpp", Symbol: "optional_test::value", Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous scalar/byte observation to the test stream without retaining input storage.", TemplateArguments: []kir.Type{typ}}
		name := "Trace" + f.name
		if f.name == "float32" || f.name == "float64" {
			name = "Bits" + f.name
			typ = kir.TypeU32
			if f.name == "float64" {
				typ = kir.TypeU64
			}
			contract.TemplateArguments = []kir.Type{typ}
		}
		if f.name == "string" {
			contract.Symbol = "optional_test::text"
			contract.TemplateArguments = nil
			contract.ParameterPassing = []string{"string-view"}
			contract.NoEscape = true
		}
		bindings = append(bindings, outBinding{Name: name, Parameters: []kir.Value{{Name: "input", Type: typ}}, Result: kir.TypeVoid, Contract: contract})
	}
	return bindings
}

func optionalKnownSource() string {
	var source, members, functions strings.Builder
	var imports []string
	for _, f := range collectionFixtures() {
		if f.name == "float32" || f.name == "float64" {
			imports = append(imports, "Bits"+f.name)
			bits := "uint32"
			if f.name == "float64" {
				bits = "uint64"
			}
			fmt.Fprintf(&source, "function Trace%s(value:%s):void{Bits%s(bitCast<%s>(value));}", f.name, f.name, f.name, bits)
		} else {
			imports = append(imports, "Trace"+f.name)
		}
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(replace.Replace(`
function Once(v:$T):void{Trace$T(v);}
function Observe(v:$T,copy:$T=v):void{Trace$T(v);Trace$T(copy);}
function Plain$T(v:$T,copy:$T=v):void{Trace$T(v);Trace$T(copy);}
`))
		members.WriteString(replace.Replace(`static Emit(v:$T,copy:$T=v):void{Trace$T(v);Trace$T(copy);}`))
		functions.WriteString(replace.Replace(`
function Run$T(x:uint64,y:uint64):void{
 type Local=Emitter;const a:$T=$A;const b:$T=$B;
 Once?.(a);Observe?.(a);Observe?.(b,a);
 Local.Emit?.(a);Local["Emit"]?.(b,a);
 const saved:(v:$T,copy:$T)=>void=Local.Emit;saved?.(b);
 const global:(v:$T,copy:$T)=>void=Observe;global?.(a);
 const alias=global;alias?.(b,a);Plain$T?.(a);
 let runtime:(v:$T,copy:$T)=>void=Local.Emit;runtime?.(a,b);
 const missing:(v:$T,copy:$T)=>void=null;missing?.(a,b);
 const lambda=(v:$T,copy:$T=v):void=>{Trace$T(v);Trace$T(copy);};lambda?.(b);
}
`))
	}
	return fmt.Sprintf(`import cpp {%s} from "output";%s class Emitter{%s}%s function result():int64{return 0;}`, strings.Join(imports, ","), source.String(), members.String(), functions.String())
}

func optionalKnownObserved(a, b collectionValue) []collectionValue {
	var result []collectionValue
	trace := func(value collectionValue) { result = append(result, value) }
	once := func(value collectionValue) { trace(value) }
	observe := func(value, copied collectionValue) { trace(value); trace(copied) }
	withDefault := func(value collectionValue) { observe(value, value) }
	once(a)
	withDefault(a)
	observe(b, a)
	emit := observe
	emitDefault := func(value collectionValue) { emit(value, value) }
	emitDefault(a)
	emit(b, a)
	saved := emit
	saved(b, b)
	global := observe
	global(a, a)
	alias := global
	alias(b, a)
	withDefault(a)
	runtime := emit
	runtime(a, b)
	var missing func(collectionValue, collectionValue)
	if missing != nil {
		missing(a, b)
	}
	lambda := func(value collectionValue) { observe(value, value) }
	lambda(b)
	return result
}
