package cppbindings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func sample() document {
	fn := definition{
		Name:       "Change",
		Parameters: []kir.Value{{Name: "values", Type: kir.ArrayType(4, kir.TypeU32)}, {Name: "bias", Type: kir.TypeU32}},
		Result:     kir.ArrayType(4, kir.TypeU32),
		Contract: &kir.ForeignCPP{
			Header: "matrix/api.hpp", Symbol: "matrix::change", Effects: "stateful",
			NoThrow: true, Safety: "trusted", TrustReason: "Reviewed synchronous read-only arguments.",
			ParameterPassing: []string{"const-ref", "value"}, NoEscape: true,
		},
	}
	return document{Version: 1, Libraries: []library{{Name: "matrix", Functions: []definition{fn}}}}
}
func decodeDoc(t *testing.T, d document) (*Catalog, error) {
	t.Helper()
	data, e := json.Marshal(d)
	if e != nil {
		t.Fatal(e)
	}
	return Decode(bytes.NewReader(data))
}

func TestCatalogResolution(t *testing.T) {
	c, e := decodeDoc(t, sample())
	if e != nil {
		t.Fatal(e)
	}
	imports := []Import{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "Update"}, {Name: "Change", Alias: "Again"}}}}
	functions, e := c.Resolve(imports, []string{"result"})
	if e != nil {
		t.Fatal(e)
	}
	if len(functions) != 2 || functions[0].Name != "Update" || functions[1].Symbol != "cpp_import_1" || functions[0].ForeignCPP.Symbol != "matrix::change" {
		t.Fatalf("resolution: %+v", functions)
	}
	if e = validateFunctions(functions); e != nil {
		t.Fatal(e)
	}
	functions[0].ForeignCPP.ParameterPassing[0] = "bad"
	functions[0].Parameters[0].Type = kir.TypeString
	if functions[1].ForeignCPP.ParameterPassing[0] != "const-ref" {
		t.Fatal("aliases share mutable contract")
	}
	again, e := c.Resolve(imports, nil)
	if e != nil || again[0].Parameters[0].Type != kir.ArrayType(4, kir.TypeU32) || again[0].ForeignCPP.ParameterPassing[0] != "const-ref" {
		t.Fatal("resolution mutated catalog")
	}
}
func TestCatalogRecordsPotentiallyThrowingContracts(t *testing.T) {
	d := sample()
	d.Libraries[0].Functions[0].Contract.NoThrow = false
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]Import{{Library: "matrix", Names: []Selection{{Name: "Change"}}}}, nil)
	if err != nil || len(f) != 1 || f[0].ForeignCPP.NoThrow {
		t.Fatalf("potentially throwing contract was not preserved: %v %v", f, err)
	}
}

func TestCatalogRejectsInvalidContracts(t *testing.T) {
	edits := map[string]func(*document){
		"version":           func(d *document) { d.Version = 2 },
		"empty":             func(d *document) { d.Libraries = nil },
		"duplicate library": func(d *document) { d.Libraries = append(d.Libraries, d.Libraries[0]) },
		"traversal library": func(d *document) { d.Libraries[0].Name = "../matrix" },
		"empty library":     func(d *document) { d.Libraries[0].Functions = nil },
		"duplicate function": func(d *document) {
			d.Libraries[0].Functions = append(d.Libraries[0].Functions, d.Libraries[0].Functions[0])
		},
		"reserved name":       func(d *document) { d.Libraries[0].Functions[0].Name = "function" },
		"missing contract":    func(d *document) { d.Libraries[0].Functions[0].Contract = nil },
		"no reason":           func(d *document) { d.Libraries[0].Functions[0].Contract.TrustReason = "" },
		"no escape":           func(d *document) { d.Libraries[0].Functions[0].Contract.NoEscape = false },
		"mutable reference":   func(d *document) { d.Libraries[0].Functions[0].Contract.ParameterPassing[0] = "ref" },
		"fake verified":       func(d *document) { d.Libraries[0].Functions[0].Contract.Safety = "verified" },
		"bad header":          func(d *document) { d.Libraries[0].Functions[0].Contract.Header = "../x.hpp" },
		"symbol injection":    func(d *document) { d.Libraries[0].Functions[0].Contract.Symbol = "x();" },
		"unsupported string":  func(d *document) { d.Libraries[0].Functions[0].Parameters[0].Type = kir.TypeString },
		"duplicate parameter": func(d *document) { d.Libraries[0].Functions[0].Parameters[1].Name = "values" },
		"borrow ownership":    func(d *document) { d.Libraries[0].Functions[0].Parameters[0].Ownership = kir.OwnershipBorrow },
	}
	for name, edit := range edits {
		t.Run(name, func(t *testing.T) {
			d := sample()
			edit(&d)
			if _, e := decodeDoc(t, d); e == nil {
				t.Fatal("invalid catalog accepted")
			}
		})
	}
}
func TestResolutionFailures(t *testing.T) {
	c, e := decodeDoc(t, sample())
	if e != nil {
		t.Fatal(e)
	}
	for _, imports := range [][]Import{
		{{Library: "missing", Names: []Selection{{Name: "Change"}}}},
		{{Library: "matrix"}},
		{{Library: "matrix", Names: []Selection{{Name: "Missing"}}}},
		{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "function"}}}},
		{{Library: "matrix", Names: []Selection{{Name: "Change"}, {Name: "Change"}}}},
		{{Library: "matrix", Names: []Selection{{Name: "Change", Alias: "result"}}}},
	} {
		if _, e = c.Resolve(imports, []string{"result"}); e == nil {
			t.Fatalf("invalid imports accepted: %+v", imports)
		}
	}
	var missing *Catalog
	if _, e = missing.Resolve(nil, nil); e == nil {
		t.Fatal("nil catalog accepted")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("read failure") }
func TestCatalogInputBoundary(t *testing.T) {
	for _, source := range []string{"null", "{}", "{} {}", strings.Repeat(" ", MaxBytes+1), `{"version":1,"libraries":[],"unknown":true}`, `{"version":1,"libraries":[{"name":"x","functions":[{"name":"f","surprise":true}]}]}`} {
		if _, e := Decode(strings.NewReader(source)); e == nil {
			t.Fatal("bad JSON boundary accepted")
		}
	}
	if _, e := Decode(failingReader{}); e == nil {
		t.Fatal("reader failure ignored")
	}
}

func TestCatalogDuplicateJSONKeys(t *testing.T) {
	data, err := json.Marshal(sample())
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{
		strings.Replace(string(data), `"version":1`, `"version":2,"version":1`, 1),
		strings.Replace(string(data), `"noEscape":true`, `"noEscape":false,"noEscape":true`, 1),
		strings.Replace(string(data), `"safety":"trusted"`, `"safety":"verified","safety":"trusted"`, 1),
	} {
		if _, err = Decode(strings.NewReader(source)); err == nil {
			t.Fatal("duplicate JSON keys accepted")
		}
	}
}

func TestCatalogCapacity(t *testing.T) {
	d := sample()
	base := d.Libraries[0].Functions[0]
	d.Libraries[0].Functions = nil
	for i := 0; i < MaxFunctions; i++ {
		f := base
		f.Name = fmt.Sprintf("Function%d", i)
		d.Libraries[0].Functions = append(d.Libraries[0].Functions, f)
	}
	c, err := decodeDoc(t, d)
	if err != nil {
		t.Fatal(err)
	}
	var selections []Selection
	for i := 0; i < MaxFunctions; i++ {
		selections = append(selections, Selection{Name: fmt.Sprintf("Function%d", i)})
	}
	if _, err = c.Resolve([]Import{{Library: "matrix", Names: selections}}, nil); err != nil {
		t.Fatal(err)
	}
	selections = append(selections, Selection{Name: "Function0", Alias: "Extra"})
	if _, err = c.Resolve([]Import{{Library: "matrix", Names: selections}}, nil); err == nil {
		t.Fatal("import limit ignored")
	}
	base.Name = "Extra"
	d.Libraries[0].Functions = append(d.Libraries[0].Functions, base)
	if _, err = decodeDoc(t, d); err == nil {
		t.Fatal("definition limit ignored")
	}
}
