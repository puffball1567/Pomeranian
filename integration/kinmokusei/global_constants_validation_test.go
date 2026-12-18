package kirbridge

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/kinmokusei/internal/source"
	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeGlobalConstantBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, code, want string }{
		{"mutable", `let x:int64=1;function result():int64{return x;}`, "mutable globals"},
		{"runtime call", `function Read():int64{return 42;}const x:int64=Read();function result():int64{return x;}`, "runtime initialization"},
		{"unused runtime", `function Read():int64{return 42;}const x:int64=Read();function result():int64{return 0;}`, "runtime initialization"},
		{"short circuit call", `function Read():boolean{return true;}const x:boolean=false&&Read();function result():int64{return 0;}`, "runtime initialization"},
		{"array", `const x:[2]int64=[1,2];function result():int64{return x[0];}`, "global constants require"},
		{"record", `const x:{value:int64}={value:1};function result():int64{return x.value;}`, "global constants require"},
		{"string", `const x:string="hello";function result():int64{return 0;}`, "unsupported scalar type"},
		{"float", `const x:float64=1.5;function result():int64{return 0;}`, "unsupported scalar type"},
		{"machine default", `const x=1;function result():int64{return int64(x);}`, "unsupported scalar type"},
		{"function slot", `function Read():int64{return 1;}const x:()=>int64=Read;function result():int64{return x();}`, "global constants require"},
		{"overflow", `const x:uint8=256;function result():int64{return 0;}`, "frontend:"},
		{"intermediate overflow", `const x:int8=(int8(127)+int8(1))-int8(1);function result():int64{return int64(x);}`, "outside i8"},
		{"zero divisor", `const z:int64=0;const x:int64=1/z;function result():int64{return x;}`, "frontend:"},
		{"mutate", `const x:int64=1;function result():int64{x++;return x;}`, "frontend:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "main.km")
			if err := os.WriteFile(path, []byte(tc.code), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no partial module, got %v", tc.want, err)
			}
		})
	}
}

func TestBridgeGlobalConstantIdentity(t *testing.T) {
	checked, err := compiler.CheckFiles([]string{"testdata/global_constants/main.km"})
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
			t.Fatal("constant lowering changed on reuse")
		}
		after, err := json.Marshal(checked.Program)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("constant lowering mutated checked AST")
		}
	}
	files := map[string]string{}
	for _, name := range []string{"main", "settings", "left", "right"} {
		data, err := os.ReadFile("testdata/global_constants/" + name + ".km")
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
		t.Fatal("constant module identity depends on paths/offsets", err)
	}
}

func TestBridgeGlobalConstantResolutionGuards(t *testing.T) {
	for _, count := range []int{maxGlobalConstantDepth, maxGlobalConstantDepth + 1} {
		program := &ast.Program{}
		span := func(i int) source.Span { return source.Span{Path: "constants.km", Start: source.Position{Offset: i}} }
		for i := 0; i < count; i++ {
			var value ast.Expression = &ast.LiteralExpr{Kind: ast.IntegerLiteral, Text: "42"}
			if i+1 < count {
				value = &ast.IdentifierExpr{Name: "next", ResolvedDeclaration: span(i + 1)}
			}
			program.Declarations = append(program.Declarations, &ast.VariableDecl{Constant: true, NameSpan: span(i), ResolvedType: ast.TypeRef{Name: "int64"}, Value: value})
		}
		a := adapter{}
		a.collectGlobalConstants(program)
		value, err := a.globalConstant(key(span(0)))
		if count == maxGlobalConstantDepth {
			if err != nil || value.Type != kir.TypeI64 || value.Value != "42" {
				t.Fatal(value, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "depth exceeds") {
			t.Fatal("missing depth guard", err)
		}
		if len(a.globalActive) != 0 {
			t.Fatal("dependency stack leaked after resolution")
		}
		if _, err := a.globalConstant(identity{path: "missing"}); err == nil {
			t.Fatal("missing declaration accepted")
		}
		first := program.Declarations[0].(*ast.VariableDecl)
		first.Value = &ast.IdentifierExpr{ResolvedDeclaration: span(0)}
		a.collectGlobalConstants(program)
		if _, err := a.globalConstant(key(span(0))); err == nil || !strings.Contains(err.Error(), "cyclic") {
			t.Fatal("cyclic metadata accepted", err)
		}
		if len(a.globalActive) != 0 {
			t.Fatal("cycle left active bindings")
		}
	}
}
