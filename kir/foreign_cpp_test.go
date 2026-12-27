package kir

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func foreignModule() Module {
	m := Module{Version: Version, Name: "foreign", Entry: "kir_result", Memory: MemoryHosted}
	for _, typ := range ownedTestTypes {
		name := "mix_" + string(typ)
		m.Functions = append(m.Functions, Function{Name: name, Symbol: "kir_" + name, Result: typ,
			Parameters: []Value{{Name: "a", Type: typ}, {Name: "b", Type: typ}},
			ForeignCPP: &ForeignCPP{Header: "foreign_cpp.hpp", Symbol: "foreign_test::mix", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "Handwritten scalar fixture; not koichiro-verified."}})
	}
	m.Functions = append(m.Functions, Function{Name: "seed", Symbol: "kir_seed", Result: TypeU32,
		ForeignCPP: &ForeignCPP{Header: "foreign_cpp.hpp", Symbol: "foreign_test::seed", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "Constant-return fixture."}})
	e := ownedCall("kir_mix_u32", TypeU32, ownedCall("kir_seed", TypeU32), Expression{Op: "constant", Type: TypeU32, Value: "42"})
	m.Functions = append(m.Functions, Function{Name: "Result", Symbol: m.Entry, ExportC: true, Result: TypeU32, Body: []Statement{ownedReturn(e)}})
	return m
}

func TestForeignCPPValidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Module)
	}{
		{"freestanding", func(m *Module) { m.Memory = "" }},
		{"body", func(m *Module) { m.Functions[0].Body = m.Functions[10].Body }},
		{"export", func(m *Module) { m.Functions[0].ExportC = true }},
		{"entry", func(m *Module) { m.Entry = m.Functions[0].Symbol }},
		{"generic", func(m *Module) { m.Functions[0].TypeParameters = []TypeParameter{{Name: "T", Constraint: "any"}} }},
		{"owner result", func(m *Module) { m.Functions[0].Result = OwnedScalarType(TypeU32) }},
		{"owner argument", func(m *Module) { m.Functions[0].Parameters[0].Type = OwnedScalarType(TypeU32) }},
		{"borrow", func(m *Module) { m.Functions[0].Parameters[0].Ownership = OwnershipBorrow }},
		{"constant type", func(m *Module) { m.Functions[0].Result = TypeConstInt }},
		{"unknown effects", func(m *Module) { m.Functions[0].ForeignCPP.Effects = "unknown" }},
		{"throwing C linkage", func(m *Module) {
			m.Functions[0].ForeignCPP.NoThrow = false
			m.Functions[0].ForeignCPP.LanguageLinkage = "c"
		}},
		{"unmarked", func(m *Module) { m.Functions[0].ForeignCPP.Safety = "" }},
		{"fake verified", func(m *Module) { m.Functions[0].ForeignCPP.Safety = "verified" }},
		{"missing reason", func(m *Module) { m.Functions[0].ForeignCPP.TrustReason = " \n" }},
		{"absolute header", func(m *Module) { m.Functions[0].ForeignCPP.Header = "/foreign.hpp" }},
		{"traversal", func(m *Module) { m.Functions[0].ForeignCPP.Header = "../foreign.hpp" }},
		{"header injection", func(m *Module) { m.Functions[0].ForeignCPP.Header = "x\"\n#error injected" }},
		{"empty header", func(m *Module) { m.Functions[0].ForeignCPP.Header = "" }},
		{"empty symbol", func(m *Module) { m.Functions[0].ForeignCPP.Symbol = "" }},
		{"symbol injection", func(m *Module) { m.Functions[0].ForeignCPP.Symbol = "f(); //" }},
		{"symbol separator", func(m *Module) { m.Functions[0].ForeignCPP.Symbol = "x::::f" }},
		{"symbol collision", func(m *Module) { m.Functions[0].ForeignCPP.Symbol = m.Entry }},
		{"bad wrapper", func(m *Module) { m.Functions[0].Symbol = "x::y" }},
		{"wrong call width", func(m *Module) { m.Functions[10].Body[0].Value.Arguments[0].Type = TypeU64 }},
		{"wrong call arity", func(m *Module) { m.Functions[10].Body[0].Value.Arguments = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := foreignModule()
			tc.edit(&m)
			if err := Validate(m); err == nil {
				t.Fatal("invalid foreign declaration accepted")
			}
			if _, _, err := Encode(m); err == nil {
				t.Fatal("encode accepted invalid foreign declaration")
			}
			if _, err := EmitCPP(m); err == nil {
				t.Fatal("C++ accepted invalid foreign declaration")
			}
			if _, err := EmitGo(m, "main"); err == nil {
				t.Fatal("Go accepted foreign declaration")
			}
		})
	}
	m := foreignModule()
	if _, err := EmitGo(m, "main"); err == nil || !strings.Contains(err.Error(), "C ABI") {
		t.Fatalf("missing Go backend boundary: %v", err)
	}
	// Old consumers cannot silently treat a foreign declaration as a normal body.
	m.Functions[0].ForeignCPP = nil
	if err := Validate(m); err == nil {
		t.Fatal("body-less function accepted")
	}
}

func TestForeignCPPRoundtrip(t *testing.T) {
	m := foreignModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if summary.TrustedCPPCount != 10 || summary.StatementCount != 1 {
		t.Fatalf("wrong summary: %+v", summary)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, other, err := Encode(decoded)
	if err != nil || !bytes.Equal(encoded, again) || summary != other {
		t.Fatal("foreign roundtrip changed")
	}
	cpp, err := EmitCPP(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(cpp, []byte("#include \"foreign_cpp.hpp\"")) != 1 {
		t.Fatal("header not deduplicated")
	}
	if bytes.Count(cpp, []byte("not koichiro-verified:")) != 10 {
		t.Fatal("trusted boundary missing")
	}
	m.Functions[0].ForeignCPP.TrustReason = "audit\n#include <injected>\\"
	cpp, err = EmitCPP(m)
	if err != nil || bytes.Contains(cpp, []byte("\n#include <injected>")) {
		t.Fatal("audit text escaped into source")
	}
	_, changed, _ := Encode(m)
	if summary.Digest == changed.Digest {
		t.Fatal("contract was not digest-bound")
	}
}

func foreignRun(t *testing.T, binary, input string, env ...string) ([]byte, []byte, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary)
	if binary == "valgrind" {
		cmd = exec.CommandContext(ctx, binary, "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", env[0])
		env = env[1:]
	}
	cmd.Stdin = strings.NewReader(input)
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

func foreignCompile(t *testing.T, compiler string, code []byte, flags ...string) string {
	t.Helper()
	dir := t.TempDir()
	source, binary := filepath.Join(dir, "generated.cpp"), filepath.Join(dir, "native")
	if err := os.WriteFile(source, code, 0600); err != nil {
		t.Fatal(err)
	}
	checkForeignCPPTestSources(t, source, flags)
	args := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-fno-omit-frame-pointer", source, "-o", binary}
	args = append(args, flags...)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, compiler, args...).CombinedOutput(); err != nil {
		t.Fatalf("C++ build: %v\n%s", err, out)
	}
	return binary
}

func TestForeignCPPDifferential(t *testing.T) {
	m := foreignModule()
	encoded, summary, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(cpp)
	var harness strings.Builder
	harness.WriteString("\n#include <cstdio>\n#include <cstring>\nint main(){std::printf(\"%u\\n\",kir_result());char kind[8];unsigned long long a,b;while(std::scanf(\"%7s %llu %llu\",kind,&a,&b)==3){std::uint64_t result=0;\n")
	for _, typ := range ownedTestTypes {
		a, b := cppCoerce(typ, TypeU64, "std::uint64_t(a)"), cppCoerce(typ, TypeU64, "std::uint64_t(b)")
		if typ == TypeBool {
			a, b = "a != 0", "b != 0" // Test-input decoding, not a language integer-to-bool conversion.
		}
		fmt.Fprintf(&harness, "if(std::strcmp(kind,%q)==0)result=static_cast<std::uint64_t>(kir_mix_%s(%s,%s));\n", typ, typ, a, b)
	}
	harness.WriteString("std::printf(\"%llu\\n\",static_cast<unsigned long long>(result));}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	values := []uint64{0, 1, 2, 7, 127, 128, 255, 256, 32767, 32768, 65535, 65536, 2147483647, 2147483648, 1 << 63, ^uint64(0)}
	rng := rand.New(rand.NewSource(9901))
	for i := 0; i < 64; i++ {
		values = append(values, rng.Uint64())
	}
	var input strings.Builder
	for i, a := range values {
		for _, typ := range ownedTestTypes {
			fmt.Fprintf(&input, "%s %d %d\n", typ, a, values[(i+1)%len(values)])
		}
	}
	dir := t.TempDir()
	oracle := filepath.Join(dir, "oracle")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", oracle, "testdata/foreign_cpp_oracle.go").CombinedOutput(); err != nil {
		t.Fatalf("Go oracle build: %v\n%s", err, out)
	}
	want, stderr, err := foreignRun(t, oracle, input.String())
	if err != nil {
		t.Fatalf("Go oracle: %v %s", err, stderr)
	}
	if bytes.Count(want, []byte("\n")) != 721 {
		t.Fatal("oracle input count mismatch")
	}
	runForeignNativeMatrix(t, cpp, input.String(), want, "testdata/foreign_cpp.cpp")
	t.Logf("720 inputs plus entry probe; 9 scalar overloads + nullary call; KIR %s; C++ sha256:%x; trusted=%d, koichiro not connected", summary.Digest, digest, summary.TrustedCPPCount)
}

func runForeignNativeMatrix(t *testing.T, cpp []byte, input string, want []byte, libraries ...string) {
	t.Helper()
	// The gate precedes sanitizer controls as well as workload compilation,
	// including when a caller selects only one matrix subtest.
	path := filepath.Join(t.TempDir(), "matrix-gate.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	checkForeignCPPTestSources(t, path, append([]string{"-Itestdata"}, libraries...))
	for _, tc := range []struct{ name, compiler, sanitizer string }{
		{"O0", "c++", ""}, {"O2", "c++", ""}, {"ClangO2", "clang++", ""}, {"Valgrind", "c++", ""}, {"ASan", "g++", "address"}, {"UBSan", "clang++", "undefined"}, {"LSan", "clang++", "leak"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "LSan" && os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
				t.Skip("standalone LSan is run separately")
			}
			if _, err := exec.LookPath(tc.compiler); err != nil {
				t.Skipf("%s unavailable", tc.compiler)
			}
			flags := []string{"-O0", "-Itestdata", "-fno-exceptions", "-fno-rtti"}
			flags = append(flags, libraries...)
			if strings.HasSuffix(tc.name, "O2") {
				flags = append(flags, "-O2")
			}
			if tc.sanitizer != "" {
				flags = append(flags, "-fsanitize="+tc.sanitizer, "-fno-sanitize-recover=all")
			}
			if tc.name == "LSan" {
				flags = append(flags, "-fno-pie", "-no-pie")
				checkNativeLSanRuntime(t, tc.compiler)
			}
			binary := foreignCompile(t, tc.compiler, cpp, flags...)
			env := []string{"ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23"}
			if tc.name == "Valgrind" {
				if _, err := exec.LookPath("valgrind"); err != nil {
					t.Skip("Valgrind unavailable")
				}
				env = append([]string{binary}, env...)
				binary = "valgrind"
			}
			got, diagnostic, e := foreignRun(t, binary, input, env...)
			if e != nil || !bytes.Equal(got, want) {
				t.Fatalf("native differential failed: %v\n%s\ngot %s\nwant %s", e, diagnostic, got, want)
			}
		})
	}
}

// Probe runtime availability with a correctly released allocation. Intentional
// leaks are rejected by the same pre-compilation gate as workload sources.
func checkNativeLSanRuntime(t *testing.T, compiler string) {
	t.Helper()
	control := foreignCompile(t, compiler, []byte(`// @koichiro
#include <cstdlib>
int main(){
 // @mem probe { free: free, owner: p }
 void* p=std::malloc(32);std::free(p);
}
`), "-O0", "-fsanitize=leak", "-fno-pie", "-no-pie")
	_, diagnostic, err := foreignRun(t, control, "", "LSAN_OPTIONS=exitcode=23")
	if bytes.Contains(diagnostic, []byte("does not work under ptrace")) {
		t.Skip("LSan runtime blocked by ptrace; no leak-free evidence")
	}
	if err != nil || len(diagnostic) != 0 {
		t.Fatalf("LSan runtime probe failed: %v %s", err, diagnostic)
	}
	t.Log("LSan runtime probe passed with a released allocation")
}

func TestForeignCPPHeaderContract(t *testing.T) {
	for _, compiler := range []string{"c++", "clang++"} {
		if _, err := exec.LookPath(compiler); err != nil {
			t.Logf("%s unavailable", compiler)
			continue
		}
		for _, tc := range []struct {
			name, declaration string
			accepted          bool
		}{
			{"exact", "std::uint32_t seed() noexcept;", true},
			{"overloaded", "std::uint32_t seed() noexcept; std::uint64_t seed(std::uint64_t) noexcept;", true},
			{"return width", "std::uint64_t seed() noexcept;", false},
			{"throwing", "std::uint32_t seed();", false},
			{"argument count", "std::uint32_t seed(std::uint32_t) noexcept;", false},
			{"reference result", "std::uint32_t& seed() noexcept;", false},
			{"variadic", "std::uint32_t seed(...) noexcept;", false},
			{"not a function", "extern std::uint32_t seed;", false},
			{"parse error", "not valid C++;", false},
		} {
			t.Run(compiler+"/"+tc.name, func(t *testing.T) {
				m := foreignModule()
				entry := m.Functions[10]
				entry.Body = []Statement{ownedReturn(ownedCall("kir_seed", TypeU32))}
				m.Functions = []Function{m.Functions[9], entry}
				cpp, err := EmitCPP(m)
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				header := []byte("#include <cstdint>\nnamespace foreign_test {" + tc.declaration + "}\n")
				if err := os.WriteFile(filepath.Join(dir, "foreign_cpp.hpp"), header, 0600); err != nil {
					t.Fatal(err)
				}
				source := filepath.Join(dir, "generated.cpp")
				if err := os.WriteFile(source, cpp, 0600); err != nil {
					t.Fatal(err)
				}
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				out, err := exec.CommandContext(ctx, compiler, "-std=c++20", "-fsyntax-only", source).CombinedOutput()
				if ctx.Err() != nil {
					t.Fatal(ctx.Err())
				}
				if (err == nil) != tc.accepted {
					t.Fatalf("accepted=%v, want %v: %v\n%s", err == nil, tc.accepted, err, out)
				}
			})
		}
	}
}
