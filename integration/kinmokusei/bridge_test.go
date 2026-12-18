package kirbridge

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestSourceBridgeNativeDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 127, -128, 32767, -32768, 2147483647, -2147483648}
	rng := rand.New(rand.NewSource(9803))
	for i := 0; i < 64; i++ {
		values = append(values, int64(int32(rng.Uint32())))
	}
	checkNativeDifferential(t, "scalar.km", "oracle.go", "int32", values, 8)
}

func TestSourceBridgeUpdateDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 7, 8, 15, 16, 31, 32, 63, 64, 65, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(9804))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "updates.km", "updates_oracle.go", "int64", values, 104)
}

func TestSourceBridgeConstantDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 7, 8, 15, 16, 31, 32, 63, 64, 65, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(9805))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "constants.km", "constants_oracle.go", "int64", values, 16)
}

func TestSourceBridgeContextDifferential(t *testing.T) {
	values := []int64{0, 1, 2, 7, 8, 15, 16, 31, 32, 63, 64, 65, 127, 128, 255, 256, 257, 65535, 4294967295}
	rng := rand.New(rand.NewSource(9806))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "context.km", "context_oracle.go", "int64", values, 88)
}

func TestSourceBridgeWhileDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(9807))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "while.km", "while_oracle.go", "int64", values, 16)
}

func TestSourceBridgeJumpDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(9808))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "jumps.km", "jumps_oracle.go", "int64", values, 16)
}

func TestSourceBridgeForDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(9809))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "for.km", "for_oracle.go", "int64", values, 27)
}

func TestSourceBridgeCallDifferential(t *testing.T) {
	values := []int64{0, 1, -1, 2, 3, 4, 7, 8, 15, 16, 31, 32, 127, 128, -128, 255, 256, 32767, -32768, 65535, 65536, 2147483647, -2147483648, 4294967295, 4294967296, 9223372036854775807, -9223372036854775808}
	rng := rand.New(rand.NewSource(9810))
	for i := 0; i < 64; i++ {
		values = append(values, int64(rng.Uint64()))
	}
	checkNativeDifferential(t, "calls.km", "calls_oracle.go", "int64", values, 16)
}

func TestBridgeRejectsUnsupportedAndInvalidSource(t *testing.T) {
	for _, tc := range []struct{ name, source, want string }{
		{"type error", "function result(): int32 {return true;}", "frontend:"},
		{"syntax error", "function result( {", "frontend:"},
		{"machine int", "function result(): int {return 1;}", "unsupported scalar type"},
		{"break outside loop", "function result():int32{break;return 0;}", "frontend:"},
		{"continue outside loop", "function result():int32{continue;return 0;}", "frontend:"},
		{"labeled loop", "function result():int32{outer:while(true){break outer;}return 0;}", "statement"},
		{"after break", "function result():int32{let x:int32=0;while(x<3){break;x++;}return x;}", "follows return or loop jump"},
		{"after continue", "function result():int32{let x:int32=0;while(x<3){x++;continue;x++;}return x;}", "follows return or loop jump"},
		{"while local escape", "function result():int32{while(false){let x:int32=1;}return x;}", "frontend:"},
		{"while integer condition", "function result():int32{while(1){return 1;}return 0;}", "frontend:"},
		{"generic entry", "function result<T>(x:T):T{return x;}", "generic entry"},
		{"global", "let x:int32=1;function result():int32{return x;}", "top-level scalar functions"},
		{"import", "import go math from \"math\";function result():int32{return int32(math.Abs(-2));}", "imports"},
		{"default int constant", "function result():int32{const x=1;return int32(x);}", "unsupported scalar type"},
		{"constant update", "function result():int32{const x:int32=1;x+=1;return x;}", "frontend:"},
		{"constant increment", "function result():int32{const x:int32=1;x++;return x;}", "frontend:"},
		{"runtime const assignment", "function Copy(x:int32):int32{return x;}function result():int32{const x=Copy(1);x=2;return x;}", "frontend:"},
		{"boolean const assignment", "function result():int32{const x:boolean=true;x=false;return 0;}", "frontend:"},
		{"constant negation overflow", "function result():int8{const x:int8= -128;return -x;}", "outside"},
		{"constant conversion overflow", "function result():uint8{const x:uint16=256;return uint8(x);}", "constant"},
		{"constant comparison overflow", "function result():boolean{const x:uint8=1;return x<256;}", "outside"},
		{"constant zero divisor", "function result():int32{const x:int32=0;return 1/x;}", "frontend:"},
		{"boolean update", "function result():int32{let x:boolean=true;x+=false;return 0;}", "frontend:"},
		{"boolean increment", "function result():int32{let x:boolean=true;x++;return 0;}", "frontend:"},
		{"mismatched update", "function result():int32{let x:int32=1;let y:int64=2;x+=y;return x;}", "frontend:"},
		{"untyped comparison defaults to int", "function Compare(n:uint32):boolean{return (1<<n)==0;}function result():boolean{return Compare(2);}", "contextual typing"},
		{"untyped shift count defaults to int", "function Shift(n:uint32):uint8{return 1<<(1<<n);}function result():uint8{return Shift(2);}", "contextual typing"},
		{"missing entry", "function other():int32{return 1;}", "entry symbol"},
		{"parameterized entry", "function result(x:int32):int32{return x;}", "must not have parameters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.km")
			if err := os.WriteFile(path, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("got %v, want %s and no partial module", err, tc.want)
			}
		})
	}
}

func TestBridgeIdentityStableUnderOffsetsAndRelocation(t *testing.T) {
	for _, fixture := range []string{"scalar.km", "updates.km", "constants.km", "context.km", "while.km", "jumps.km", "for.km", "calls.km", "switch.km", "range.km", "arrays.km", "array_updates.km", "nested_arrays.km"} {
		t.Run(fixture, func(t *testing.T) { checkRelocatedIdentity(t, fixture) })
	}
}

func TestBridgeRejectsConstantOverflowLikeGo(t *testing.T) {
	for _, tc := range []struct{ typ, maximum string }{
		{"int8", "127"}, {"int16", "32767"}, {"int32", "2147483647"}, {"int64", "9223372036854775807"},
		{"uint8", "255"}, {"uint16", "65535"}, {"uint32", "4294967295"}, {"uint64", "18446744073709551615"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			// The final mathematical result fits, but the typed intermediate
			// overflows. Native Go rejects this instead of wrapping it.
			goSource := fmt.Sprintf("package p;func result()%s{const x %s=%s;return (x+1)-1}", tc.typ, tc.typ, tc.maximum)
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "oracle.go", goSource, 0)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := new(types.Config).Check("oracle", fset, []*ast.File{file}, nil); err == nil || !strings.Contains(err.Error(), "overflows") {
				t.Fatalf("handwritten Go must reject intermediate overflow: %v", err)
			}
			path := filepath.Join(t.TempDir(), "input.km")
			source := fmt.Sprintf("function result():%s{const x:%s=%s;return (x+1)-1;}", tc.typ, tc.typ, tc.maximum)
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), "outside") || len(m.Functions) != 0 {
				t.Fatalf("bridge must reject without a partial module: %v", err)
			}
		})
	}
}

func TestBridgeRejectsContextOverflowLikeGo(t *testing.T) {
	for _, tc := range []struct{ typ, tooLarge string }{
		{"int8", "128"}, {"int16", "32768"}, {"int32", "2147483648"}, {"int64", "9223372036854775808"},
		{"uint8", "256"}, {"uint16", "65536"}, {"uint32", "4294967296"}, {"uint64", "18446744073709551616"},
	} {
		t.Run(tc.typ, func(t *testing.T) {
			// Narrowing must happen before a nonconstant shift, not afterward.
			// Even if n=1 would make the mathematical result fit, Go rejects it.
			goSource := fmt.Sprintf("package p;func shift(n uint32)%s{return %s>>n}", tc.typ, tc.tooLarge)
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "oracle.go", goSource, 0)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := new(types.Config).Check("oracle", fset, []*ast.File{file}, nil); err == nil || !strings.Contains(err.Error(), "overflows") {
				t.Fatalf("Go must reject the shifted operand: %v", err)
			}
			path := filepath.Join(t.TempDir(), "input.km")
			source := fmt.Sprintf("function Shift(n:uint32):%s{return %s>>n;}function result():%s{return Shift(1);}", tc.typ, tc.tooLarge, tc.typ)
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || len(m.Functions) != 0 {
				t.Fatalf("bridge must reject before producing KIR: %v", err)
			}
		})
	}
}

func TestBridgeContextTypes(t *testing.T) {
	m, err := CheckAndLower([]string{"testdata/context.km"}, "result")
	if err != nil {
		t.Fatal(err)
	}
	wideCounts := 0
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op != "constant" && (e.Type == kir.TypeConstInt || e.Type == kir.TypeConstBool) {
			t.Fatalf("untyped runtime node escaped into KIR: %+v", e)
		}
		if e.Op == "binary" && e.Operator == "<<" && e.Arguments[1].Op == "binary" && e.Arguments[1].Operator == "+" {
			wideCounts++
			if e.Arguments[1].Type != kir.TypeU64 {
				t.Fatal("shift count inherited the value width")
			}
		}
		for _, a := range e.Arguments {
			expression(a)
		}
	}
	var statements func([]kir.Statement)
	statements = func(body []kir.Statement) {
		for _, s := range body {
			if s.Value != nil {
				expression(*s.Value)
			}
			if s.Condition != nil {
				expression(*s.Condition)
			}
			statements(s.Body)
			statements(s.Then)
			statements(s.Else)
		}
	}
	for _, f := range m.Functions {
		statements(f.Body)
	}
	if wideCounts != 8 {
		t.Fatalf("expected eight independent wide-count probes, got %d", wideCounts)
	}
}

func TestBridgeConstantStorage(t *testing.T) {
	m, err := CheckAndLower([]string{"testdata/constants.km"}, "result")
	if err != nil {
		t.Fatal(err)
	}
	foundSnapshot, foundI8, foundUnused := false, false, false
	for _, f := range m.Functions {
		if f.Name == "Snapshot" {
			foundSnapshot = true
			if len(f.Body) != 4 || f.Body[0].Op != "declare" || f.Body[0].Value.Op != "call" || f.Body[2].Value.Op != "variable" {
				t.Fatal("runtime const and alias must retain initialization slots")
			}
			calls := 0
			var count func(kir.Expression)
			count = func(e kir.Expression) {
				if e.Op == "call" {
					calls++
				}
				for _, arg := range e.Arguments {
					count(arg)
				}
			}
			for _, s := range f.Body {
				if s.Value != nil {
					count(*s.Value)
				}
			}
			if calls != 1 {
				t.Fatalf("RHS call duplicated: %d", calls)
			}
		}
		if f.Name == "I8" {
			foundI8 = true
			if len(f.Body) != 4 || f.Body[0].Name != "v3" || f.Body[0].Value.Op != "convert" {
				t.Fatal("pure const declarations should fold away, runtime snapshot must remain")
			}
		}
		if f.Name == "Evaluate" {
			foundUnused = true
			n := len(f.Body)
			if n < 3 || f.Body[n-3].Op != "declare" || f.Body[n-3].Value.Op != "call" || f.Body[n-2].Op != "discard" || f.Body[n-2].Value.Name != f.Body[n-3].Name {
				t.Fatal("unused runtime const must still evaluate its initializer")
			}
		}
	}
	if !foundSnapshot || !foundI8 || !foundUnused {
		t.Fatal("storage probes missing")
	}
}

func checkRelocatedIdentity(t *testing.T, fixture string) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("testdata", fixture))
	if err != nil {
		t.Fatal(err)
	}
	a, err := CheckAndLower([]string{filepath.Join("testdata", fixture)}, "result")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "moved.km")
	if err := os.WriteFile(path, append([]byte("\n// relocated\n"), source...), 0600); err != nil {
		t.Fatal(err)
	}
	b, err := CheckAndLower([]string{path}, "result")
	if err != nil {
		t.Fatal(err)
	}
	left, _, err := kir.Encode(a)
	if err != nil {
		t.Fatal(err)
	}
	right, _, err := kir.Encode(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(left, right) {
		t.Fatal("serialized identity depends on paths or offsets")
	}
}
