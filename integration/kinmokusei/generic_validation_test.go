package kirbridge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/kinmokusei/internal/compiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeGenericBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"entry", `function result<T>(x:T):T{return x;}`, "generic entry"},
		{"machine default", `function Id<T>(x:T):T{return x;}function result():int64{return int64(Id(1));}`, "machine-width defaults"},
		{"string", `function Id<T>(x:T):T{return x;}function result():int64{Id<string>("x");return 0;}`, "unsupported scalar type"},
		{"float", `function Id<T>(x:T):T{return x;}function result():int64{Id<float32>(1);return 0;}`, "unsupported scalar type"},
		{"generic defined type", `type Box<T> = distinct [2]T;function result():int64{return 0;}`, "transparent value aliases"},
		{"captured value", `function Bad<T>(x:T):()=>T{return ():T=>x;}function result():int64{return Bad<int64>(1)();}`, "unresolved value identity"},
		{"variadic", `function First<T>(...values:T[]):T{return values[0];}function result():int64{return First<int64>(1);}`, "variadic"},
		{"overflow", `function Id<T>(x:T):T{return x;}function result():int64{return int64(Id<uint8>(256));}`, "frontend:"},
		{"typed mismatch", `function Id<T>(x:T):T{return x;}function result():int64{return Id<int64>(uint32(1));}`, "frontend:"},
		{"comparable constraint", `function Eq<T extends comparable>(x:T,y:T):boolean{return x===y;}function Id(x:int64):int64{return x;}function result():int64{Eq(Id,Id);return 0;}`, "frontend:"},
		{"numeric constraint", `constraint Number=~int64;function Id<T extends Number>(x:T):T{return x;}function result():int64{Id(true);return 0;}`, "frontend:"},
		{"constraint operation", `function Add<T>(x:T):T{return x+x;}function result():int64{return Add<int64>(1);}`, "frontend:"},
		{"expanding recursion", `function Grow<T>(x:T):int64{const values:[1]T=[x];return Grow(values);}function result():int64{return Grow<int64>(1);}`, "polymorphic recursion"},
		{"generic function reference", `function Id<T>(x:T):T{return x;}function result():int64{const f=Id;return 0;}`, "frontend:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "invalid.km")
			if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("want %q and no partial module, got %v, %d functions", tc.want, err, len(m.Functions))
			}
		})
	}
}

func TestBridgeGenericIdentityAndReuse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "identity.km")
	code := `function Unused<T>(x:T):T{return x;}
function Id<T>(x:T):T{return x;}
function result():int64{if(true===true){return Id<int64>(20)+Id(int64(22));}return 0;}`
	if err := os.WriteFile(path, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	checked, err := compiler.CheckFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if len(checked.Diagnostics) != 0 {
		t.Fatal(checked.Diagnostics)
	}
	before, err := json.Marshal(checked.Program)
	if err != nil {
		t.Fatal(err)
	}
	var previous []byte
	for run := 0; run < 2; run++ {
		m, err := lower(checked.Program, "result")
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Functions) != 2 {
			t.Fatalf("one concrete instance expected, got %d functions", len(m.Functions))
		}
		encoded, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		if run != 0 && !bytes.Equal(previous, encoded) {
			t.Fatal("repeated lowering changed identity")
		}
		previous = encoded
		after, err := json.Marshal(checked.Program)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("specialization mutated checked AST")
		}
		for _, f := range m.Functions {
			if len(f.TypeParameters) != 0 {
				t.Fatal("concrete source specialization retained a template parameter")
			}
		}
	}
}

func TestBridgeGenericExpansionLimit(t *testing.T) {
	for _, count := range []int{maxGenericSpecializations, maxGenericSpecializations + 1} {
		var source strings.Builder
		source.WriteString("function Factory<T>(): (value:T)=>T{return (value:T):T=>value;}function result():int64{")
		for i := 0; i < count; i++ {
			fmt.Fprintf(&source, "Factory<[%d]int64>();", i)
		}
		source.WriteString("return 42;}")
		path := filepath.Join(t.TempDir(), "limit.km")
		if err := os.WriteFile(path, []byte(source.String()), 0600); err != nil {
			t.Fatal(err)
		}
		m, err := CheckAndLower([]string{path}, "result")
		if count == maxGenericSpecializations {
			if err != nil || len(m.Functions) != 1+2*count {
				t.Fatalf("exact limit: %v (%d functions)", err, len(m.Functions))
			}
		} else if err == nil || !strings.Contains(err.Error(), "specialization limit") || len(m.Functions) != 0 {
			t.Fatalf("over limit: %v", err)
		}
	}
	// Nested function signatures grow their canonical encoding faster than
	// the source spelling. Reject oversized arguments before queuing a body.
	typ, spelling := kir.TypeI64, "int64"
	for len(typ) <= maxGenericTypeBytes {
		typ = kir.FunctionType(nil, typ)
		spelling = "() => " + spelling
	}
	path := filepath.Join(t.TempDir(), "type-limit.km")
	source := "function Factory<T>(): (value:T)=>T{return (value:T):T=>value;}function result():int64{Factory<" + spelling + ">();return 42;}"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	m, err := CheckAndLower([]string{path}, "result")
	if err == nil || !strings.Contains(err.Error(), "expansion size limit") || len(m.Functions) != 0 {
		t.Fatalf("oversized concrete type: %v", err)
	}
}
