package kirbridge

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeMethodBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		{"method value", `type C=distinct int64;function add(this:C,x:C):C{return this+x;}function result():int64{const fn=C(1).add;return int64(fn(2));}`, "bound method values"},
		{"enum method value", `enum E:int8{A} function read(this:E):E{return this;}function result():int64{const fn=E.A.read;return int64(fn());}`, "bound method values"},
		{"pointer method", `type C=distinct int64;function add(this:*C,x:C):void{*this+=x;}function result():int64{return 0;}`, "value-receiver methods"},
		{"captured receiver", `type C=distinct int64;function read(this:C):()=>C{return ():C=>this;}function result():int64{return int64(C(1).read()());}`, "unresolved value identity"},
		{"variadic method", `type C=distinct int64;function add(this:C,...xs:C[]):C{return this;}function result():int64{return 0;}`, "variadic"},
		{"wrong nominal argument", `type A=distinct int64;type B=distinct int64;function add(this:A,v:A):A{return this+v;}function result():int64{return int64(A(1).add(B(2)));}`, "frontend:"},
		{"underlying argument", `type C=distinct int64;function add(this:C,v:C):C{return this+v;}function result():int64{return int64(C(1).add(int64(2)));}`, "frontend:"},
		{"alias receiver", `alias C=int64;function read(this:C):C{return this;}function result():int64{return 0;}`, "frontend:"},
		{"unknown method", `type C=distinct int64;function result():int64{return int64(C(1).missing());}`, "frontend:"},
		{"no inherited method", `type A=distinct int64;type B=distinct A;function read(this:A):A{return this;}function result():int64{return int64(B(1).read());}`, "frontend:"},
		{"duplicate method", `type C=distinct int64;function read(this:C):C{return this;}function read(this:C):C{return this;}function result():int64{return 0;}`, "frontend:"},
		{"machine integer", `type C=distinct int;function result():int64{return 0;}`, "unsupported scalar type int"},
		{"floating point", `type C=distinct float64;function result():int64{return 0;}`, "unsupported scalar type float64"},
		{"defined array", `type C=distinct [2]int64;function result():int64{return 0;}`, "defined types require"},
		{"defined record", `type C=distinct {value:int64};function result():int64{return 0;}`, "defined types require"},
		{"generic defined type", `type C<T>=distinct [2]T;function result():int64{return 0;}`, "transparent value aliases"},
		{"defined overflow", `type C=distinct int8;const Max:C=127;const Bad:C=(Max+C(1))-C(1);function result():int64{return int64(Bad);}`, "outside i8"},
		{"nullable defined integer", `type C=distinct int64;function read(v:C|null):int64{return 0;}function result():int64{return 0;}`, "cannot be nullable"},
		{"null callback", `type C=distinct int64;function apply(this:C,f:(x:C)=>C):C{return f(this);}function result():int64{return int64(C(1).apply(null));}`, "frontend:"},
		{"implicit defined boolean", `type F=distinct boolean;function result():int64{if(F(true)){return 1;}return 0;}`, "frontend:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeModuleSources(t, map[string]string{"main.km": tc.code})
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no partial module, got %v", tc.want, err)
			}
		})
	}
	path := writeModuleSources(t, map[string]string{
		"main.km": `import { C } from "./dep";function result():int64{return int64(C(1).hidden());}`,
		"dep.km":  `type C=distinct int64;private function hidden(this:C):C{return this;}`,
	})
	if _, err := CheckAndLower([]string{path}, "result"); err == nil || !strings.Contains(err.Error(), "private") {
		t.Fatal("private method crossed module boundary", err)
	}
}

func TestBridgeMethodIdentity(t *testing.T) {
	checked, err := compiler.CheckFiles([]string{"testdata/methods/main.km"})
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("frontend: %v %+v", err, checked.Diagnostics)
	}
	before, err := json.Marshal(checked.Program)
	if err != nil {
		t.Fatal(err)
	}
	var want []byte
	for i := 0; i < 2; i++ {
		m, err := lower(checked.Program, "result")
		if err != nil {
			t.Fatal(err)
		}
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			want = data
		} else if !bytes.Equal(want, data) {
			t.Fatal("method lowering changed on reuse")
		}
		after, err := json.Marshal(checked.Program)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("method lowering mutated checked AST")
		}
	}
	files := map[string]string{}
	for _, name := range []string{"main", "widths", "domain", "left", "right"} {
		data, err := os.ReadFile("testdata/methods/" + name + ".km")
		if err != nil {
			t.Fatal(err)
		}
		files[name+".km"] = "\n// relocation probe\n" + string(data)
	}
	path := writeModuleSources(t, files)
	m, err := CheckAndLower([]string{path}, "result")
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(want, got) {
		t.Fatal("method KIR depends on paths/offsets", err)
	}
}

func TestBridgeMethodMetadata(t *testing.T) {
	path := writeModuleSources(t, map[string]string{"main.km": `type C=distinct int64;function read(this:C):C{return this;}function kir_method_2():int64{return 0;}function result():int64{return int64(C(42).read());}`})
	checked, err := compiler.CheckFiles([]string{path})
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("frontend: %v %+v", err, checked.Diagnostics)
	}
	m, err := lower(checked.Program, "result")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Functions) != 3 || m.Functions[2].Name == "kir_method_2" {
		t.Fatal("method collided with source helper")
	}
	if _, err := CheckAndLower([]string{path}, "read"); err == nil || !strings.Contains(err.Error(), "entry symbol") {
		t.Fatal("method accepted as ordinary entry", err)
	}
	var method *ast.MethodDecl
	for _, raw := range checked.Program.Declarations {
		if v, ok := raw.(*ast.MethodDecl); ok {
			method = v
		}
	}
	if method == nil {
		t.Fatal("method declaration missing")
	}
	method.ReceiverType.ResolvedDeclaration.Path = "missing"
	if _, err := lower(checked.Program, "result"); err == nil || !strings.Contains(err.Error(), "checked enum or distinct scalar") {
		t.Fatal("missing receiver identity accepted", err)
	}
}
