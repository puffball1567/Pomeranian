package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendInOutStatusRejections(t *testing.T) {
	catalog := writeOutCatalog(t, inoutStatusBindings())
	for _, call := range []string{`Pu8(uint16(1),uint8(2),int32(0),int32(0))`, `Bu8([uint8(1)],uint8(2),int32(0),int32(0))`, `Ru8(uint8(1),true,int32(0),int32(0))`, `RWord("x","y",true,int32(0))`, `DOwned1([true,false,true],false,int64(0),int32(0))`, `FOwned2([["a","b"],["c","d"],["e","f"]],["x"],int32(0),int32(0))`, `Codeu64(uint8(1),uint8(2),int64(0),int32(0))`, `cBu8([uint8(1),uint8(2),uint8(3)],uint8(4),int32(0))`, `FSize0([uint8(1)],uint8(2),int32(0),int32(0))`, `Ordered([uint8(1),uint8(2),uint8(3)],[uint8(1)],7)`} {
		if _, err := generateCPPImport(t, inoutStatusImports()+`function result():int64{const r=`+call+`;return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog}); err == nil {
			t.Fatal("invalid status call accepted", call)
		}
	}
	for _, body := range []string{`const r=Pu8(uint8(1),uint8(2),int32(0),int32(0));return int64(r.code);`, `const r=Pu8(uint8(1),uint8(2),int32(0),int32(0));const scalar:uint8=r;return int64(scalar);`} {
		if _, err := generateCPPImport(t, inoutStatusImports()+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog}); err == nil {
			t.Fatal("invalid status result use accepted")
		}
	}
}

func TestCPPFrontendInOutStatusSignatures(t *testing.T) {
	for _, shape := range inoutStatusShapes {
		prefixes := []string{shape.prefix}
		if shape.prefix == "P" || shape.prefix == "B" || shape.prefix == "U" {
			prefixes = append(prefixes, "c"+shape.prefix)
		}
		for _, prefix := range prefixes {
			name := prefix + "u8"
			var binding outBinding
			for _, b := range inoutStatusBindings() {
				if b.Name == name {
					binding = b
				}
			}
			argument := `uint8(1)`
			if shape.array {
				argument = `[uint8(1),uint8(2),uint8(3)]`
			}
			cpp, err := generateCPPImport(t, `import cpp {`+name+`} from "output";function result():int64{return int64(`+name+`(`+argument+`,uint8(9),int32(-17),int32(2)).status);}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{binding})})
			if err != nil {
				t.Fatal(err)
			}
			c := binding.Contract.LanguageLinkage == "c"
			leaf := "std::uint8_t"
			codeType := "std::int32_t"
			exception := " noexcept"
			if c {
				leaf = "uint8_t"
				codeType = "int32_t"
				exception = ""
			}
			first, wrong, constFirst := leaf+"*", leaf+"**", "const "+leaf+"*"
			switch shape.prefix {
			case "R":
				first, wrong, constFirst = leaf+"&", leaf+"*", "const "+leaf+"&"
			case "A":
				first, wrong, constFirst = "std::array<"+leaf+", 3>&", "std::array<"+leaf+", 4>&", "const std::array<"+leaf+", 3>&"
			case "D":
				first, wrong, constFirst = "std::span<"+leaf+">", "std::span<"+leaf+", 3>", "std::span<const "+leaf+">"
			case "F":
				first, wrong, constFirst = "std::span<"+leaf+", 3>", "std::span<"+leaf+">", "std::span<const "+leaf+", 3>"
			}
			replacement := "const " + leaf + "&"
			if c {
				replacement = leaf
			}
			declaration := func(result, arg, second, capacity, ex string) string {
				args := arg + ", "
				if shape.prefix == "B" {
					args += capacity + ", "
				}
				args += second + ", " + codeType + ", " + codeType
				symbol := binding.Contract.Symbol
				if !c {
					symbol = strings.TrimPrefix(symbol, "inout_status::")
				}
				return result + " " + symbol + "(" + args + ")" + ex + ";"
			}
			exact := declaration(codeType, first, replacement, "size_t", exception)
			tests := []nativeStringSignature{
				{"exact", exact, true}, {"void result", declaration("void", first, replacement, "size_t", exception), false},
				{"different width", declaration("int16_t", first, replacement, "size_t", exception), false},
				{"unsigned status", declaration("uint32_t", first, replacement, "size_t", exception), false},
				{"const first", declaration(codeType, constFirst, replacement, "size_t", exception), false},
				{"different shape", declaration(codeType, wrong, replacement, "size_t", exception), false},
				{"different replacement", declaration(codeType, first, "uint16_t", "size_t", exception), false},
			}
			if !c {
				tests = append(tests, nativeStringSignature{"throwing", declaration(codeType, first, replacement, "size_t", ""), false}, nativeStringSignature{"exact overload selection", exact + declaration("int16_t", first, "uint16_t", "size_t", exception), true})
			}
			if shape.prefix == "B" {
				tests = append(tests, nativeStringSignature{"different capacity", declaration(codeType, first, replacement, "uint32_t", exception), false})
			}
			for _, test := range tests {
				t.Run(name+"/"+test.name, func(t *testing.T) {
					dir := t.TempDir()
					header := "#include <stdint.h>\n#include <stddef.h>\n" + test.declaration
					if !c {
						header = "#include <cstdint>\n#include <cstddef>\n#include <array>\n#include <span>\nnamespace inout_status {" + test.declaration + "}\n"
					}
					if err := os.WriteFile(filepath.Join(dir, binding.Contract.Header), []byte(header), 0600); err != nil {
						t.Fatal(err)
					}
					path := filepath.Join(dir, "program.cpp")
					if err := os.WriteFile(path, cpp, 0600); err != nil {
						t.Fatal(err)
					}
					ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
					defer cancel()
					out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-fsyntax-only", path).CombinedOutput()
					if ctx.Err() != nil || (err == nil) != test.accepted {
						t.Fatalf("accepted=%t want=%t: %v %s", err == nil, test.accepted, ctx.Err(), out)
					}
				})
			}
		}
	}
}

func TestCPPFrontendInOutStatusLibrary(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/inout_status.c", "testdata/inout_status.cpp")
	source := `import cpp {Fu8 as Change,RWord as Replace} from "output";
export function Bytes(input:[3]uint8,replacement:uint8,code:int32,mode:int32):{status:int32;value:[3]uint8}{return Change(input,replacement,code,mode);}
export function Word(input:string,replacement:string,code:int32,mode:int32):{status:int32;value:string}{return Replace(input,replacement,code,mode);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "api", CPPBindings: writeOutCatalog(t, inoutStatusBindings())})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "std::span") || strings.Contains(string(artifact.Header), "inout_status") {
		t.Fatal("native detail leaked to public header")
	}
	dir := t.TempDir()
	client := `#include "library.hpp"
#include "inout_status.cpp"
#include <iostream>
int main() {
  std::int64_t x;
  while (std::cin >> x) {
    const std::array<std::uint8_t, 3> original{static_cast<std::uint8_t>(x), 2, 3};
    const auto word = std::to_string(x) + std::string("\0Z", 2);
    // Unsigned arithmetic preserves byte wrapping without signed host overflow.
    const auto replacement = static_cast<std::uint8_t>(static_cast<std::uint64_t>(x) + 7);
    for (std::int32_t mode = 0; mode < 3; ++mode) {
      const std::int32_t code = mode == 0 ? 0 : (mode == 1 ? -17 : 29);
      auto result = sample::Bytes(original, replacement, code, mode);
      const auto saved = result;
      result.status = 99;
      result.value[0] = 0;
      const auto text = sample::Word(word, word + "!", code, mode);
      std::cout << saved.status << ':' << unsigned(saved.value[0]) << ','
                << unsigned(saved.value[1]) << ',' << unsigned(saved.value[2])
                << '|' << text.status << ':';
      std::cout.write(text.value.data(), static_cast<std::streamsize>(text.value.size()));
      std::cout << '|';
    }
    std::cout << unsigned(original[0]) << '|';
    std::cout.write(word.data(), static_cast<std::streamsize>(word.size()));
    std::cout << '\n';
  }
}`
	for name, data := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"inout_status.hpp", "inout_status.cpp"} {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-1 << 63, 1<<63 - 1}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		word := fmt.Sprint(x) + "\x00Z"
		for mode := 0; mode < 3; mode++ {
			code := []int32{0, -17, 29}[mode]
			a := [3]uint8{uint8(x), 2, 3}
			text := word
			if mode != 1 {
				a[0] = uint8(x + 7)
				text += "!"
			}
			if mode == 0 {
				a[1], a[2] = a[0], a[0]
			}
			fmt.Fprintf(&want, "%d:%d,%d,%d|%d:%s|", code, a[0], a[1], a[2], code, text)
		}
		fmt.Fprintf(&want, "%d|%s\n", uint8(x), word)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	if t.Failed() {
		return
	}
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results) match handwritten Go through separately compiled public library/client objects")
}
