package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A placeholder keeps source templates readable inside Go raw string literals.
func templateSource(source string) string { return strings.ReplaceAll(source, "§", "`") }

const templateLiteralFixture = `function Evaluate(x:int64):string {
 const word=x<0?"日本語":"text";
 const row={value:x,flag:x<0};
 const nested=§(${§${row.value}|${row.flag}§})§;
 const signed=§${int8(x)},${int16(x)},${int32(x)},${x}§;
 const unsigned=§${uint8(x)},${uint16(x)},${uint32(x)},${uint64(x)}§;
 let labels=map([x,x+1],(v:int64):string=>§v=${v}§);
 const saved=labels;labels[0]=§changed=${labels[0]}§;
 const capture=(v:int64):string=>§${word}:${v}§;
 const defaultText=(s:string=§${word}!§):string=>s;
 const escaped=§a\§\${x}\0\xff"'\\§;
 const multiline=§first
second\r\n${word}§;
 const object=§${({value:x}).value}§;
 const arrow=§${((v:int64):int64=>{return v+1;})(x)}§;
 const comments=§${x /* } § ${ ignored */ + 1}|${x // } § ignored
 +2}§;
 const quoted=§${"}"+"§"+"${"}§;
 return §${word};${nested};${signed};${unsigned};${saved[0]};${labels[0]};${saved[1]};${capture(x)};${defaultText()};${escaped};${multiline};${object};${arrow};${comments};${quoted};${true}${false};${§§}§;
}
function result():int64{return len(Evaluate(5));}`

func templateOracle(x int64) string {
	word := "text"
	if x < 0 {
		word = "日本語"
	}
	number := strconv.FormatInt(x, 10)
	signed := fmt.Sprintf("%d,%d,%d,%d", int8(x), int16(x), int32(x), x)
	unsigned := fmt.Sprintf("%d,%d,%d,%d", uint8(x), uint16(x), uint32(x), uint64(x))
	return strings.Join([]string{word, "(" + number + "|" + strconv.FormatBool(x < 0) + ")", signed, unsigned,
		"v=" + number, "changed=v=" + number, "v=" + strconv.FormatInt(x+1, 10), word + ":" + number, word + "!",
		"a`${x}\x00\xff\"'\\", "first\nsecond\r\n" + word, number, strconv.FormatInt(x+1, 10),
		strconv.FormatInt(x+1, 10) + "|" + strconv.FormatInt(x+2, 10), "}`${", "truefalse", ""}, ";")
}

func TestCPPFrontendTemplateLiteralsDifferential(t *testing.T) {
	checkTemplateOutput(t, templateSource(templateLiteralFixture), templateOracle, false)
}

func TestCPPFrontendTemplateLiteralEvaluationOrder(t *testing.T) {
	source := templateSource(`import cpp {Reset,Calls,Add,AppendText} from "demo";
function Evaluate(x:int64):string{
 Reset();return §${Calls()}|${Add(uint64(x),1)}|${Calls()}|${AppendText("a","b")}|${Calls()}|${Add(4,5)>uint64(0)}|${Calls()}|${false?AppendText("bad","bad"):"skip"}|${§${Calls()}-${Add(7,8)}-${Calls()}§}§;
}function result():int64{return len(Evaluate(5));}`)
	checkTemplateOutput(t, source, func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		appendText := func(a, b string) string { count++; return a + b }
		var parts []string
		parts = append(parts, strconv.FormatUint(count, 10))
		first := add(uint64(x), 1)
		parts = append(parts, strconv.FormatUint(first, 10), strconv.FormatUint(count, 10))
		text := appendText("a", "b")
		parts = append(parts, text, strconv.FormatUint(count, 10))
		flag := add(4, 5) > 0
		parts = append(parts, strconv.FormatBool(flag), strconv.FormatUint(count, 10), "skip")
		before := count
		value := add(7, 8)
		parts = append(parts, fmt.Sprintf("%d-%d-%d", before, value, count))
		return strings.Join(parts, "|")
	}, true)
}

func checkTemplateOutput(t *testing.T, source string, oracle func(int64) string, native bool) {
	t.Helper()
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}
	if native {
		checkCPPImportFixture(t)
		options.CPPBindings = cppImportCatalog(t)
	}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if module.Memory != kir.MemoryHosted {
		t.Fatal("owning template strings need hosted memory metadata")
	}
	var symbol string
	for _, function := range module.Functions {
		if function.Name == "Evaluate" {
			symbol = function.Symbol
		}
	}
	if symbol == "" || strings.Contains(string(data), "template-literal") {
		t.Fatal("template did not lower into ordinary typed KIR")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x){const auto text="+symbol+"(x);for(unsigned char c:text)std::cout<<\"0123456789abcdef\"[c>>4]<<\"0123456789abcdef\"[c&15];std::cout<<'\\n';}}\n")...)
	cpp = append([]byte("// @koichiro\n"), cpp...)
	dir := t.TempDir()
	path := filepath.Join(dir, "template.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-Itestdata"}, path)
	values := []int64{-9223372036854775808, 9223372036854775807, -128, 127, -32768, 32767, -2147483648, 2147483647, 255, 65535, 4294967295}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	var input, want strings.Builder
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintf(&want, "%x\n", []byte(oracle(x)))
	}
	for _, mode := range []string{"O0", "O2", "asan", "lsan", "valgrind"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			binary := filepath.Join(dir, mode)
			flags := []string{"-std=c++20", "-fno-pie", "-no-pie", "-gdwarf-4", path, "-o", binary}
			if native {
				flags = append(flags, "-Itestdata", "testdata/cpp_import.cpp")
			}
			switch mode {
			case "O0", "O2":
				flags = append(flags, "-"+mode, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				flags = append(flags, "-O1", "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			case "lsan":
				flags = append(flags, "-O1", "-fsanitize=leak")
			default:
				flags = append(flags, "-O1")
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			if out, err := exec.CommandContext(ctx, "clang++", flags...).CombinedOutput(); err != nil {
				t.Fatalf("template build: %v %s", err, out)
			}
			command := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				command = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			command.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			command.Stdin = strings.NewReader(input.String())
			out, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("template runtime: %v\n%s", err, out)
			}
			actual, expected := string(out), want.String()
			if actual == expected {
				return
			}
			for _, x := range values {
				line, rest, terminated := strings.Cut(actual, "\n")
				wantLine, wantRest, _ := strings.Cut(expected, "\n")
				if !terminated || line != wantLine {
					t.Fatalf("template bytes for input %d: got %q, want %q", x, line, wantLine)
				}
				actual, expected = rest, wantRest
			}
			t.Fatalf("template returned unexpected trailing bytes: %q", actual)
		})
	}
	t.Logf("%d complete byte strings compared with handwritten Go in five modes", len(values))
}
