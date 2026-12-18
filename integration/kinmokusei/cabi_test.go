package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestBridgeCABISelections(t *testing.T) {
	path := writeModuleSources(t, map[string]string{
		"main.km": `import { visible } from "./dep";
 function add(x:int64):int64{return x+visible();}
 const Card = (x:int64):int64 => x+2;
 export c("api_add", "api_card") {add, Card};
 export {add, Card};
 function result():int64{return add(Card(38));}`,
		"dep.km": `export c("api_visible") function visible():int64{return 2;}`,
	})
	m, err := CheckAndLower([]string{path}, "result")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"api_add": false, "api_card": false, "api_visible": false}
	for _, f := range m.Functions {
		if _, ok := want[f.ExportSymbol]; ok {
			want[f.ExportSymbol] = true
		}
	}
	for name, found := range want {
		if !found {
			t.Fatalf("missing %s", name)
		}
	}
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitGo(decoded, "main"); err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(decoded)
	if err != nil {
		t.Fatal(err)
	}
	for name := range want {
		if !strings.Contains(string(header), name+"(") {
			t.Fatalf("missing header symbol %s", name)
		}
	}
}

func TestBridgeCABIMetadata(t *testing.T) {
	for _, mutation := range []string{"name", "symbol", "span", "parameter", "result", "missing"} {
		t.Run(mutation, func(t *testing.T) {
			path := writeModuleSources(t, map[string]string{"main.km": `export c("api_read") function read(x:int64):int64{return x;}function result():int64{return read(42);}`})
			checked, err := compiler.CheckFiles([]string{path})
			if err != nil || len(checked.Diagnostics) != 0 {
				t.Fatalf("frontend: %v %v", err, checked.Diagnostics)
			}
			e := &checked.Program.CABIExports[0]
			switch mutation {
			case "name":
				e.Name = "result"
			case "symbol":
				e.Symbol = "other_api"
			case "span":
				e.NameSpan.Start.Offset++
			case "parameter":
				e.Parameters = nil
			case "result":
				e.ReturnType.Name = "boolean"
			case "missing":
				checked.Program.CABIExports = nil
			}
			m, err := lower(checked.Program, "result")
			if err == nil || len(m.Functions) != 0 {
				t.Fatalf("accepted inconsistent %s metadata: %v", mutation, err)
			}
		})
	}
}

func TestBridgeCABINative(t *testing.T) {
	checkNativeDifferential(t, "cabi.km", "cabi_oracle.go", "int64", []int64{-9223372036854775808, -100, -1, 0, 1, 42, 9223372036854775807}, 3)
}
