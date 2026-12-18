package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"path/filepath"
	"testing"
)

const headerDiscoverySource = `import cpp {I8,I16,I32,I64,U8,U16,U32,U64,Boolean,F32,F64,Mix,ChooseInt,ChooseBool,Touch} from "discovered";
import cpp {Double} from "discovered-c";
function Evaluate(x:uint64,y:uint64,a:uint32,b:uint32):[16]uint64 {
 Touch();return [uint64(I8(int8(x))),uint64(I16(int16(x))),uint64(I32(int32(x))),uint64(I64(int64(x))),
 uint64(U8(uint8(x))),uint64(U16(uint16(x))),uint64(U32(uint32(x))),U64(x),Boolean((x&1)!=0)?1:0,
 uint64(bitCast<uint32>(F32(bitCast<float32>(a)))),bitCast<uint64>(F64(bitCast<float64>(y))),
 Mix(x,y),uint64(ChooseInt(int64(x))),ChooseBool((x&1)!=0)?1:0,uint64(Double(a)),uint64(bitCast<uint32>(F32(bitCast<float32>(b))))];
}
function result():int64{return int64(Evaluate(20,13,1,2)[11]);}`

func headerDiscoveryPlan() cppbindings.DiscoveryPlan {
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "discovered", Header: "discovery_api.hpp"}
	for _, s := range []struct{ name, symbol string }{{"I8", "i8"}, {"I16", "i16"}, {"I32", "i32"}, {"I64", "i64"}, {"U8", "u8"}, {"U16", "u16"}, {"U32", "u32"}, {"U64", "u64"}, {"Boolean", "boolean"}, {"F32", "f32"}, {"F64", "f64"}, {"Mix", "mix"}, {"ChooseInt", "choose"}, {"ChooseBool", "choose"}, {"Touch", "touch"}} {
		selection := cppbindings.DiscoverySelection{Name: s.name, Symbol: "discovered::" + s.symbol, TrustReason: "Reviewed fixture uses synchronous scalar values and never retains its read-only reference."}
		switch s.name {
		case "Mix":
			selection.NoEscape = true
		case "ChooseInt":
			selection.Signature = &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeI64}, Result: kir.TypeI64}
		case "ChooseBool":
			selection.Signature = &cppbindings.DiscoverySignature{Parameters: []kir.Type{kir.TypeBool}, Result: kir.TypeBool}
		}
		p.Functions = append(p.Functions, selection)
	}
	return p
}

func discoverHeaderCatalog(t *testing.T) string {
	t.Helper()
	checkDiscoveryHeadersKoichiro(t)
	p := headerDiscoveryPlan()
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	again, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("discovery changed across runs", err)
	}
	cplan := cppbindings.DiscoveryPlan{Version: 1, Library: "discovered-c", Header: "discovery_c.h", Functions: []cppbindings.DiscoverySelection{{Name: "Double", Symbol: "discovery_double", TrustReason: "Reviewed nonthrowing C-linkage fixture with unsigned value arithmetic."}}}
	cb, err := cppbindings.Discover(context.Background(), cplan, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	var doc, cdoc struct {
		Version   int               `json:"version"`
		Libraries []json.RawMessage `json:"libraries"`
	}
	if json.Unmarshal(b, &doc) != nil || json.Unmarshal(cb, &cdoc) != nil {
		t.Fatal("invalid generated catalogs")
	}
	doc.Libraries = append(doc.Libraries, cdoc.Libraries...)
	b, err = json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	c, err := cppbindings.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	f, err := c.Resolve([]cppbindings.Import{{Library: "discovered", Names: []cppbindings.Selection{{Name: "Mix"}, {Name: "ChooseBool"}}}, {Library: "discovered-c", Names: []cppbindings.Selection{{Name: "Double"}}}}, nil)
	if err != nil || len(f) != 3 || f[0].ForeignCPP.ParameterPassing[1] != "const-ref" || f[2].ForeignCPP.LanguageLinkage != "c" {
		t.Fatal("discovery lost native contracts", err)
	}
	path := filepath.Join(t.TempDir(), "discovered.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func headerDiscoveryVectors() (string, string) {
	var input, want bytes.Buffer
	for _, c := range taskDataInputs() {
		fmt.Fprintln(&input, c.x, c.y, c.a, c.b)
		flag, inverted := uint64(0), uint64(1)
		if c.x&1 != 0 {
			flag, inverted = 1, 0
		}
		f32 := func(v float32) float32 { return v }
		f64 := func(v float64) float64 { return v }
		row := []uint64{uint64(int8(c.x)), uint64(int16(c.x)), uint64(int32(c.x)), uint64(int64(c.x)), uint64(uint8(c.x)), uint64(uint16(c.x)), uint64(uint32(c.x)), c.x, flag, uint64(math.Float32bits(f32(math.Float32frombits(c.a)))), math.Float64bits(f64(math.Float64frombits(c.y))), (c.x ^ c.y) + 17, c.x, inverted, uint64(c.a + c.a), uint64(math.Float32bits(f32(math.Float32frombits(c.b))))}
		for _, v := range row {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
