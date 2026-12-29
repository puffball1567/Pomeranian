package kir

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var ownedTestTypes = []Type{TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64}

func ownedVar(name string, typ Type) Expression {
	return Expression{Op: "variable", Name: name, Type: typ}
}
func ownedCall(name string, typ Type, args ...Expression) Expression {
	return Expression{Op: "call", Target: name, Type: typ, Arguments: args}
}
func ownedNew(value Expression) Expression {
	return Expression{Op: "owned-new", Type: OwnedScalarType(value.Type), Arguments: []Expression{value}}
}
func ownedRead(value Expression) Expression {
	element, _ := ownedScalarElement(value.Type)
	return Expression{Op: "owned-read", Type: element, Arguments: []Expression{value}}
}
func ownedDeclare(name string, value Expression) Statement {
	return Statement{Op: "declare", Name: name, Type: value.Type, Value: &value}
}
func ownedAssign(name string, value Expression) Statement {
	return Statement{Op: "assign", Name: name, Type: value.Type, Value: &value}
}
func ownedReturn(value Expression) Statement { return Statement{Op: "return", Value: &value} }

// One structural program is instantiated for every supported scalar payload;
// no emitter behavior or expected result is selected by fixture name.
func ownedScenarioModule() Module {
	m := Module{Version: Version, Name: "owned_scalars", Memory: MemoryHosted, Entry: "kir_result"}
	for _, typ := range ownedTestTypes {
		owner := OwnedScalarType(typ)
		suffix := string(typ)
		create, read, pass := "create_"+suffix, "read_"+suffix, "pass_"+suffix
		m.Functions = append(m.Functions,
			Function{Name: create, Symbol: create, Result: owner, Parameters: []Value{{Name: "input", Type: typ}},
				Body: []Statement{ownedReturn(ownedNew(ownedVar("input", typ)))}},
			Function{Name: read, Symbol: read, Result: typ, Parameters: []Value{{Name: "owner", Type: owner}},
				Body: []Statement{ownedReturn(ownedRead(ownedVar("owner", owner)))}},
			Function{Name: pass, Symbol: pass, Result: owner, Parameters: []Value{{Name: "owner", Type: owner}},
				Body: []Statement{ownedReturn(ownedVar("owner", owner))}},
		)
		makeCall := func(value Expression) Expression { return ownedCall(create, owner, value) }
		readCall := func(name string) Expression { return ownedCall(read, typ, ownedVar(name, owner)) }
		// Exclusive or combines every observed value without the signed
		// overflow that a native C++ addition would leave undefined.
		op := "^"
		if typ == TypeBool {
			op = "!="
		}
		sum := ownedVar("first", typ)
		for _, value := range []Expression{ownedVar("second", typ), ownedVar("transferred", typ), readCall("last"), readCall("x")} {
			sum = Expression{Op: "binary", Type: typ, Operator: op, Arguments: []Expression{sum, value}}
		}
		branch := ownedVar("branch", TypeBool)
		m.Functions = append(m.Functions, Function{Name: "scenario_" + suffix, Symbol: "scenario_" + suffix, Result: typ,
			Parameters: []Value{{Name: "input", Type: typ}, {Name: "other", Type: typ}, {Name: "branch", Type: TypeBool}},
			Body: []Statement{
				ownedDeclare("x", makeCall(ownedVar("input", typ))),
				ownedDeclare("first", readCall("x")), ownedDeclare("second", readCall("x")),
				ownedAssign("x", makeCall(ownedVar("other", typ))),
				ownedDeclare("y", ownedCall(pass, owner, ownedVar("x", owner))),
				ownedDeclare("transferred", readCall("y")),
				ownedAssign("x", makeCall(ownedVar("input", typ))),
				{Op: "if", Condition: &branch,
					Then: []Statement{ownedDeclare("scratch", makeCall(ownedVar("first", typ))), ownedAssign("y", ownedVar("scratch", owner))},
					Else: []Statement{ownedDeclare("scratch", makeCall(ownedVar("other", typ))), ownedAssign("y", ownedVar("scratch", owner))}},
				ownedDeclare("last", ownedVar("y", owner)), ownedReturn(sum),
			},
		})
	}
	m.Functions = append(m.Functions, Function{Name: "Result", Symbol: "kir_result", Result: TypeU32, ExportC: true,
		Body: []Statement{ownedReturn(Expression{Op: "constant", Type: TypeU32, Value: "0"})}})
	return m
}

func ownedInputs() string {
	var data strings.Builder
	rng := rand.New(rand.NewSource(872304))
	for _, typ := range ownedTestTypes {
		values := []uint64{0, 1, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 1<<31 - 1, 1 << 31, 1<<32 - 1, 1 << 32, 1<<63 - 1, 1 << 63, ^uint64(0)}
		for i := 0; i < 32; i++ {
			values = append(values, rng.Uint64())
		}
		if typ == TypeBool {
			values = []uint64{0, 1}
		}
		for i, v := range values {
			for branch := 0; branch < 2; branch++ {
				fmt.Fprintf(&data, "%s %d %d %d\n", typ, v, values[(i+1)%len(values)], branch)
			}
		}
	}
	return data.String()
}

// stdin keeps the test data out of compiled programs. The Go oracle is an
// independent, handwritten implementation in testdata, not a KIR evaluator.
func TestOwnedScalarDifferentialAndNativeSafety(t *testing.T) {
	runOwnedDifferentialAndNativeSafety(t, ownedScenarioModule(), "./testdata/owned_scalar_oracle.go", ownedCPPHarness())
}

func runOwnedDifferentialAndNativeSafety(t *testing.T, m Module, oraclePath, cppHarness string) {
	t.Helper()
	encoded, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatalf("unstable ownership encoding: %v", err)
	}
	for _, f := range decoded.Functions {
		if strings.HasPrefix(f.Name, "read_") && f.Parameters[0].Ownership != OwnershipBorrow {
			t.Fatalf("read not inferred borrow: %s", f.Name)
		}
		if strings.HasPrefix(f.Name, "pass_") && f.Parameters[0].Ownership != OwnershipConsume {
			t.Fatalf("return not inferred consume: %s", f.Name)
		}
	}
	input := ownedInputs()
	dir := t.TempDir()
	goEnv := os.Environ()
	// Reuse an explicitly supplied batch cache, whose lifetime the caller
	// controls. Otherwise keep this test's cache disposable as before.
	if os.Getenv("GOCACHE") == "" {
		goEnv = append(goEnv, "GOCACHE="+filepath.Join(dir, "gocache"))
	}
	oracleCmd := exec.Command("go", "run", oraclePath)
	oracleCmd.Env, oracleCmd.Stdin = goEnv, strings.NewReader(input)
	want, err := oracleCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("handwritten oracle: %v\n%s", err, want)
	}
	goCode, err := EmitGo(m, "main")
	if err != nil {
		t.Fatal(err)
	}
	goPath := filepath.Join(dir, "generated.go")
	// Imports must appear before generated functions.
	content := bytes.Replace(goCode, []byte("package main\n"), []byte("package main\nimport (\"fmt\"; \"os\"; \"bufio\")\n"), 1)
	content = append(content, []byte(ownedGoHarness())...)
	if err := os.WriteFile(goPath, content, 0600); err != nil {
		t.Fatal(err)
	}
	goCmd := exec.Command("go", "run", goPath)
	goCmd.Env, goCmd.Stdin = goEnv, strings.NewReader(input)
	got, err := goCmd.CombinedOutput()
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("generated Go differs: %v\ngot %s\nwant %s", err, got, want)
	}
	cppCode, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cppCode = append(cppCode, []byte(cppHarness)...)
	for _, run := range []struct{ name, compiler, sanitizer string }{
		{"plain", "c++", ""}, {"Valgrind", "c++", ""}, {"ASan", "g++", "address"},
		{"LSan", "clang++", "leak"}, {"UBSan", "clang++", "undefined"},
	} {
		t.Run(run.name, func(t *testing.T) {
			if run.name == "LSan" && os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
				t.Skip("LSan separated from coverage")
			}
			cpp, err := exec.LookPath(run.compiler)
			if err != nil {
				t.Skipf("%s unavailable", run.compiler)
			}
			flags := []string{"-fno-exceptions", "-fno-rtti", "-fno-omit-frame-pointer"}
			// Memcheck and sanitizer runtimes replace operator new themselves.
			// Exact allocation counts are checked by the plain executable; each
			// instrumented executable checks the unmodified default allocator.
			if run.name != "plain" {
				flags = append(flags, "-DKIR_TEST_NO_ALLOC_COUNTERS")
			}
			if run.sanitizer != "" {
				flags = append(flags, "-fsanitize="+run.sanitizer, "-fno-sanitize-recover=all")
			}
			if run.name == "LSan" {
				checkNativeLSanRuntime(t, cpp)
				flags = append(flags, "-fno-pie", "-no-pie")
			}
			binary := buildStandaloneCPP(t, cppCode, cpp, flags)
			command := exec.Command(binary)
			if run.name == "Valgrind" {
				if _, err := exec.LookPath("valgrind"); err != nil {
					t.Skip("Valgrind unavailable")
				}
				command = exec.Command("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "LSAN_OPTIONS=exitcode=23:verbosity=1", "UBSAN_OPTIONS=halt_on_error=1")
			command.Stdin = strings.NewReader(input)
			var stdout, stderr bytes.Buffer
			command.Stdout, command.Stderr = &stdout, &stderr
			err = command.Run()
			if run.name == "LSan" && err != nil && strings.Contains(stderr.String(), "LeakSanitizer does not work under ptrace") {
				t.Skip("LSan blocked by ptrace; no leak-free claim")
			}
			if err != nil || !bytes.Equal(stdout.Bytes(), want) {
				t.Fatalf("native mismatch: %v\n%s\ngot %d bytes, want %d bytes", err, stderr.String(), stdout.Len(), len(want))
			}
		})
	}
	t.Logf("%d runtime-input cases, nine payload types, both branches", strings.Count(input, "\n"))
}

func ownedGoHarness() string {
	var b strings.Builder
	b.WriteString("\nfunc main(){ in:=bufio.NewReader(os.Stdin); for { var kind string; var a,b,c uint64; if _,err:=fmt.Fscan(in,&kind,&a,&b,&c);err!=nil{return}; var result uint64; switch kind {\n")
	for _, typ := range ownedTestTypes {
		if typ == TypeBool {
			b.WriteString("case \"bool\": if scenario_bool(a!=0,b!=0,c!=0){result=1}\n")
			continue
		}
		fmt.Fprintf(&b, "case %q: result=uint64(scenario_%s(%s(a),%s(b),c!=0))\n", typ, typ, goType(typ), goType(typ))
	}
	b.WriteString("}; fmt.Println(result) } }\n")
	return b.String()
}

func ownedCPPHarness() string {
	return ownedCPPHarnessWithCounts(func(Type) string { return "4" })
}

func ownedCPPHarnessWithCounts(expected func(Type) string) string {
	var b strings.Builder
	b.WriteString(`
#include <cstdio>
#include <cstdlib>
#include <cstring>
#ifndef KIR_TEST_NO_ALLOC_COUNTERS
static unsigned live_allocations = 0;
static unsigned total_allocations = 0;
void* operator new(std::size_t n) {
  void* p = std::malloc(n);
  if (!p) { std::fputs("test allocator exhausted\n", stderr); std::_Exit(87); }
  ++live_allocations; ++total_allocations;
#ifdef KIR_TEST_MAX_LIVE_ALLOCATIONS
  if (live_allocations > KIR_TEST_MAX_LIVE_ALLOCATIONS) {
    std::fputs("test live-allocation limit exceeded\n", stderr); std::_Exit(87);
  }
#endif
  return p;
}
void* operator new(std::size_t n, const std::nothrow_t&) noexcept { return ::operator new(n); }
void operator delete(void* p) noexcept { if (p) { --live_allocations; std::free(p); } }
void operator delete(void* p, std::size_t) noexcept { ::operator delete(p); }
void operator delete(void* p, const std::nothrow_t&) noexcept { ::operator delete(p); }
#endif
static_assert(!std::is_copy_constructible_v<kir_owned_scalar<std::uint32_t>>);
static_assert(std::is_nothrow_move_constructible_v<kir_owned_scalar<std::uint32_t>>);
int main() {
  char kind[16]; unsigned long long a,b,c;
  while (std::scanf("%15s %llu %llu %llu",kind,&a,&b,&c)==4) {
#ifndef KIR_TEST_NO_ALLOC_COUNTERS
    const unsigned previous = total_allocations;
    unsigned expected_allocations = 0;
#endif
    std::uint64_t result = 0;
`)
	for _, typ := range ownedTestTypes {
		fmt.Fprintf(&b, "if (std::strcmp(kind,%q)==0) {\n#ifndef KIR_TEST_NO_ALLOC_COUNTERS\nexpected_allocations = %s;\n#endif\n", typ, expected(typ))
		if typ == TypeBool {
			b.WriteString("result=scenario_bool(a!=0,b!=0,c!=0);\n}\n")
			continue
		}
		fmt.Fprintf(&b, "result=static_cast<std::uint64_t>(scenario_%s(kir_cast<%s>(a),kir_cast<%s>(b),c!=0));\n}\n", typ, cppType(typ), cppType(typ))
	}
	b.WriteString(`
#ifndef KIR_TEST_NO_ALLOC_COUNTERS
    if (live_allocations != 0 || total_allocations-previous != expected_allocations) {
      std::fprintf(stderr,"allocation counts: live=%u created=%u\n",live_allocations,total_allocations-previous);
      return 23;
    }
#endif
    std::printf("%llu\n",static_cast<unsigned long long>(result));
  }
  return 0;
}
`)
	return b.String()
}
