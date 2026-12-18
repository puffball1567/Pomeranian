package kirbridge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/puffball1567/pomeranian/kir"
)

// Both drivers call the public boundary, not generated private function names.
// The Go oracle is handwritten independently of the source adapter/backends.
const libraryGoDriver = `func main(){
 r:=bufio.NewReader(os.Stdin);w:=bufio.NewWriter(os.Stdout);defer w.Flush()
 for { var x int64; var mode int; if _,err:=fmt.Fscan(r,&x,&mode);err!=nil{return}
 switch mode {
 case 0:fmt.Fprintln(w,addI8(int8(x)))
 case 1:fmt.Fprintln(w,addI16(int16(x)))
 case 2:fmt.Fprintln(w,addI32(int32(x)))
 case 3:fmt.Fprintln(w,addI64(x))
 case 4:fmt.Fprintln(w,addU8(uint8(x)))
 case 5:fmt.Fprintln(w,addU16(uint16(x)))
 case 6:fmt.Fprintln(w,addU32(uint32(x)))
 case 7:fmt.Fprintln(w,addU64(uint64(x)))
 case 8:fmt.Fprintln(w,flip(x<0))
 case 9:fmt.Fprintln(w,compute(x))
 case 10:discard(x);fmt.Fprintln(w,0)
 case 11:fmt.Fprintln(w,compute(x^42))
 }}}
`

const libraryCPPDriver = `#include "api.hpp"
#include "api.hpp"
#include <cstdio>
#include <type_traits>
static_assert(std::is_same_v<decltype(sample::flip(false)),bool>);
static_assert(std::is_same_v<decltype(sample::discard(0)),void>);
static_assert(noexcept(sample::compute(0)));
int main(){long long x;unsigned mode;
while(std::scanf("%lld %u",&x,&mode)==2){switch(mode){
case 0:std::printf("%lld\n",static_cast<long long>(sample::addI8(static_cast<std::int8_t>(x))));break;
case 1:std::printf("%lld\n",static_cast<long long>(sample::addI16(static_cast<std::int16_t>(x))));break;
case 2:std::printf("%lld\n",static_cast<long long>(sample::addI32(static_cast<std::int32_t>(x))));break;
case 3:std::printf("%lld\n",static_cast<long long>(sample::addI64(x)));break;
case 4:std::printf("%llu\n",static_cast<unsigned long long>(sample::addU8(static_cast<std::uint8_t>(x))));break;
case 5:std::printf("%llu\n",static_cast<unsigned long long>(sample::addU16(static_cast<std::uint16_t>(x))));break;
case 6:std::printf("%llu\n",static_cast<unsigned long long>(sample::addU32(static_cast<std::uint32_t>(x))));break;
case 7:std::printf("%llu\n",static_cast<unsigned long long>(sample::addU64(static_cast<std::uint64_t>(x))));break;
case 8:std::printf("%s\n",sample::flip(x<0)?"true":"false");break;
case 9:std::printf("%lld\n",static_cast<long long>(sample::compute(x)));break;
case 10:sample::discard(x);std::printf("0\n");break;
case 11:std::printf("%lld\n",static_cast<long long>(sample::compute(x^42)));break;
}}}
`

func TestSourceLibraryDifferential(t *testing.T) {
	m, err := CheckAndLowerLibrary([]string{"testdata/library/api.km"})
	if err != nil {
		t.Fatal(err)
	}
	if !m.Library || m.Entry != "" || len(m.Exports) != 11 {
		t.Fatalf("unexpected library: %+v", m)
	}
	encoded, summary, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	goAPI, err := kir.EmitLibrary(m, kir.BackendGo, "sample")
	if err != nil {
		t.Fatal(err)
	}
	cppAPI, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("library emission mutated KIR")
	}
	dir := t.TempDir()
	write := func(name string, code []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, code, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	command := func(name string, args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", name, err, out)
		}
		return out
	}
	var input strings.Builder
	values := controlBoundaryValues(9833)
	for _, x := range values {
		for mode := 0; mode < 12; mode++ {
			fmt.Fprintf(&input, "%d %d\n", x, mode)
		}
	}
	run := func(t *testing.T, binary string, valgrind bool) []byte {
		t.Helper()
		cmd := exec.CommandContext(ctx, binary)
		if valgrind {
			cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", binary)
		}
		cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23:verbosity=1")
		cmd.Stdin = strings.NewReader(input.String())
		var out, diagnostic bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &diagnostic
		if err := cmd.Run(); err != nil {
			t.Fatalf("library consumer: %v\n%s", err, diagnostic.String())
		}
		return out.Bytes()
	}
	oracle, err := os.ReadFile("testdata/library_oracle.go")
	if err != nil {
		t.Fatal(err)
	}
	oracle = bytes.Replace(oracle, []byte("package main"), []byte("package main\nimport(\"bufio\";\"fmt\";\"os\")"), 1)
	write("oracle.go", append(oracle, libraryGoDriver...))
	oracleBin := filepath.Join(dir, "oracle")
	command("go", "build", "-o", oracleBin, "oracle.go")
	want := run(t, oracleBin, false)
	if bytes.Count(want, []byte("\n")) != len(values)*12 {
		t.Fatal("incomplete oracle")
	}
	write("go.mod", []byte("module example.test/consumer\n\ngo 1.23\n"))
	write("sample/api.go", goAPI.Source)
	driver := libraryGoDriver
	for _, e := range m.Exports {
		driver = strings.ReplaceAll(driver, e.Name+"(", "sample."+strings.ToUpper(e.Name[:1])+e.Name[1:]+"(")
	}
	write("consumer/main.go", []byte("package main\nimport(\"bufio\";\"fmt\";\"os\";\"example.test/consumer/sample\")\n"+driver))
	goBin := filepath.Join(dir, "go-consumer")
	command("go", "build", "-o", goBin, "./consumer")
	if !bytes.Equal(run(t, goBin, false), want) {
		t.Fatal("Go public package differs from handwritten Go")
	}
	write("api.cpp", cppAPI.Source)
	write("api.hpp", cppAPI.Header)
	write("consumer.cpp", []byte(libraryCPPDriver))
	for _, v := range []struct{ name, compiler, opt, sanitizer string }{{"O0", "c++", "-O0", ""}, {"O2", "c++", "-O2", ""}, {"Valgrind", "c++", "-O0", ""}, {"ASan", "g++", "-O1", "address"}, {"UBSan", "clang++", "-O1", "undefined"}, {"LSan", "clang++", "-O0", "leak"}} {
		t.Run(v.name, func(t *testing.T) {
			if v.name == "LSan" && os.Getenv("GO_TO_NIM_SKIP_LSAN") == "1" {
				t.Skip("standalone LSan separated")
			}
			flags := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-fno-exceptions", "-fno-rtti", "-fno-omit-frame-pointer", v.opt}
			if v.sanitizer != "" {
				flags = append(flags, "-fsanitize="+v.sanitizer, "-fno-sanitize-recover=all")
			}
			if v.name == "LSan" {
				checkLSanControl(t, dir, v.compiler, append(append([]string(nil), flags...), "-fno-pie", "-no-pie"))
				flags = append(flags, "-fno-pie")
			}
			command(v.compiler, append(append([]string(nil), flags...), "-c", "api.cpp", "-o", "api.o")...)
			command("ar", "rcs", "libsample.a", "api.o")
			command(v.compiler, append(append([]string(nil), flags...), "-c", "consumer.cpp", "-o", "consumer.o")...)
			binary := filepath.Join(dir, "consumer-"+v.name)
			link := append(append([]string(nil), flags...), "consumer.o", "libsample.a", "-o", binary)
			if v.name == "LSan" {
				link = append(link, "-no-pie")
			}
			command(v.compiler, link...)
			if !bytes.Equal(run(t, binary, v.name == "Valgrind"), want) {
				t.Fatal("C++ public library differs from handwritten Go")
			}
			if v.name == "O0" {
				symbols := string(command("nm", "-g", "--defined-only", "-C", "api.o"))
				for _, private := range []string{"kir_library_callable_", "dependencyOnly(", "twice(", "main(", "init("} {
					if strings.Contains(symbols, private) {
						t.Fatalf("private symbol escaped: %s", symbols)
					}
				}
				for _, e := range m.Exports {
					if !strings.Contains(symbols, "sample::"+e.Name+"(") {
						t.Fatalf("missing public symbol %s", e.Name)
					}
				}
			}
		})
	}
	t.Logf("%d library boundary inputs (11 public functions, 8 integer widths/bool/void): independent Go == separate Go package == separate C++ consumer + static archive; KIR %s; C++ sha256:%x; header sha256:%x", len(values)*12, summary.Digest, sha256.Sum256(cppAPI.Source), sha256.Sum256(cppAPI.Header))
}
