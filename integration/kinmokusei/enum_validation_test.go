package kirbridge

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/kinmokusei/internal/source"
	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeEnumBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		{"default int", `enum E{A} function result():int64{return int64(E.A);}`, "unsupported scalar type int"},
		{"machine uint", `enum E:uint{A} function result():int64{return 0;}`, "unsupported scalar type uint"},
		{"noninteger defined base", `type Base=distinct float32; enum E:Base{A} function result():int64{return 0;}`, "frontend:"},
		{"pointer method", `enum E:int8{A} public function value(this:*E):int8{return int8(*this);} function result():int64{return 0;}`, "KIR frontend bridge:"},
		{"pointer", `enum E:int8{A} function Read(v:*E):int8{return int8(*v);} function result():int64{return 0;}`, "KIR frontend bridge:"},
		{"empty", `enum E:uint8{} function result():int64{return 0;}`, "frontend:"},
		{"duplicate member", `enum E:uint8{A,A} function result():int64{return 0;}`, "frontend:"},
		{"unknown member", `enum E:uint8{A} function result():int64{return int64(E.B);}`, "frontend:"},
		{"member overflow", `enum E:uint8{A=256} function result():int64{return 0;}`, "frontend:"},
		{"implicit overflow", `enum E:uint8{A=255,B} function result():int64{return 0;}`, "frontend:"},
		{"negative unsigned", `enum E:uint8{A=-1} function result():int64{return 0;}`, "frontend:"},
		{"wrong enum", `enum A:uint8{X} enum B:uint8{X} function Use(v:A):A{return v;} function result():int64{return int64(Use(B.X));}`, "frontend:"},
		{"runtime underlying", `enum E:uint8{A} function Use(v:uint8):E{return v;} function result():int64{return 0;}`, "frontend:"},
		{"wrong callback", `enum A:uint8{X} enum B:uint8{X} function Pass(v:A):A{return v;} function result():int64{const f:(v:B)=>B=Pass;return int64(f(B.X));}`, "frontend:"},
		{"constant conversion overflow", `enum E:uint8{A} function result():int64{return int64(E(256));}`, "frontend:"},
		{"typed intermediate overflow", `enum E:int8{A=127} const x:E=(E.A+E(1))-E(1); function result():int64{return int64(x);}`, "outside i8"},
		{"typed underlying initializer", `enum E:int8{A=(int8(127)+int8(1))-int8(1)} function result():int64{return int64(E.A);}`, "cannot use int8 as E"},
		{"duplicate case values", `enum E:uint8{A=1,B=1} function result():int64{switch(E.A){case E.A{return 1;} case E.B{return 2;}}return 0;}`, "duplicate switch constant 1"},
		{"assign member", `enum E:uint8{A} function result():int64{E.A=1;return 0;}`, "frontend:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := writeModuleSources(t, map[string]string{"main.km": tc.code})
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no partial module, got %v", tc.want, err)
			}
		})
	}
}

func TestBridgeEnumIdentity(t *testing.T) {
	checked, err := compiler.CheckFiles([]string{"testdata/enums/main.km"})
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
		encoded, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			want = encoded
		} else if !bytes.Equal(want, encoded) {
			t.Fatal("enum lowering changed on reuse")
		}
		after, err := json.Marshal(checked.Program)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("enum lowering mutated checked AST")
		}
	}
	files := map[string]string{}
	for _, name := range []string{"main", "codes", "left", "right"} {
		data, err := os.ReadFile("testdata/enums/" + name + ".km")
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
		t.Fatal("enum module identity depends on paths/offsets", err)
	}
}

func TestBridgeEnumMetadata(t *testing.T) {
	path := writeModuleSources(t, map[string]string{"main.km": `enum E:int8{A=-1,B=42} enum F:int8{A=9} function result():int64{return int64(E.B);}`})
	checked, err := compiler.CheckFiles([]string{path})
	if err != nil || len(checked.Diagnostics) != 0 {
		t.Fatalf("frontend: %v %+v", err, checked.Diagnostics)
	}
	e := checked.Program.Declarations[0].(*ast.EnumDecl)
	f := checked.Program.Declarations[1].(*ast.EnumDecl)
	a := adapter{}
	if err := a.collectEnums(checked.Program); err != nil {
		t.Fatal(err)
	}
	node := &ast.MemberExpr{Object: &ast.IdentifierExpr{Name: "different spelling", ResolvedDeclaration: e.NameSpan}, Name: "different spelling", Static: true, Constant: true, ResolvedDeclaration: e.Members[1].NameSpan}
	value, err := a.enumMember(node)
	if err != nil || value.Type != kir.TypeI8 || value.Value != "42" {
		t.Fatal("checked identity was ignored", value, err)
	}
	for _, span := range []source.Span{f.Members[0].NameSpan, {Path: "missing"}} {
		copy := *node
		copy.ResolvedDeclaration = span
		if _, err := a.enumMember(&copy); err == nil {
			t.Fatal("unrelated member identity accepted")
		}
	}
	copy := *node
	copy.Object = &ast.IdentifierExpr{Name: e.Name}
	if _, err := a.enumMember(&copy); err == nil {
		t.Fatal("enum name replaced missing identity")
	}
	e.Members[1].ResolvedValue = "41"
	if err := a.collectEnums(checked.Program); err != nil {
		t.Fatal(err)
	}
	if err := a.checkEnumInitializers(checked.Program); err == nil {
		t.Fatal("resolved enum value mismatch accepted")
	}
	for _, value := range []string{"", "true", "128"} {
		e.Members[1].ResolvedValue = value
		if err := a.collectEnums(checked.Program); err == nil {
			t.Fatal("invalid checked enum value accepted", value)
		}
	}
	e.Members[1].ResolvedValue = "42"
	e.Underlying = ast.TypeRef{NativeNamed: true, Name: e.Name, ResolvedDeclaration: e.NameSpan}
	if err := a.collectEnums(checked.Program); err == nil {
		t.Fatal("cyclic enum representation accepted")
	}
}
