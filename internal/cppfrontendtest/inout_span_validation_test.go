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

func TestCPPFrontendInOutSpansRejections(t *testing.T) {
	catalog := writeOutCatalog(t, inoutSpanBindings())
	for _, call := range []string{`Du8(1)`, `Fu8([uint8(1),uint8(2)])`, `Du8([uint16(1),uint16(2),uint16(3)])`, `DWords(["a","b"])`, `DRows([["a","b"]])`, `DPartial([uint8(1),uint8(2),uint8(3)],uint16(4))`, `FPartialWords(["a","b","c"],true)`, `FPartialRows([["a","b"],["c","d"],["e","f"]],["a"])`, `DEmpty([uint8(1)])`, `Ordered([uint8(1),uint8(2),uint8(3)],[uint8(1)],0)`} {
		_, err := generateCPPImport(t, inoutSpanImports()+`function result():int64{const selected=`+call+`;return 0;}`, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
		if err == nil {
			t.Fatal("accepted invalid mutable span call", call)
		}
	}
}

func TestCPPFrontendInOutSpansSignatures(t *testing.T) {
	for _, shape := range []struct {
		name, arg, element string
		n                  int
	}{
		{"u8", `[uint8(1),uint8(2),uint8(3)]`, "std::uint8_t", 3},
		{"bool", `[true,false,true]`, "bool", 3},
		{"Words", `["a","b","c"]`, "std::string", 3},
		{"Rows", `[["a","b"],["c","d"]]`, "std::array<std::string, 2>", 2},
		{"Empty", `[]`, "std::uint8_t", 0},
		{"EmptyRows", `[]`, "std::array<std::string, 2>", 0},
	} {
		for _, prefix := range []string{"D", "F"} {
			name := prefix + shape.name
			var binding outBinding
			for _, f := range inoutSpanBindings() {
				if f.Name == name {
					binding = f
				}
			}
			cpp, err := generateCPPImport(t, `import cpp {`+name+`} from "output";function result():int64{return len(`+name+`(`+shape.arg+`));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: writeOutCatalog(t, []outBinding{binding})})
			if err != nil {
				t.Fatal(err)
			}
			extent := ""
			if prefix == "F" {
				extent = fmt.Sprintf(", %d", shape.n)
			}
			native := "std::span<" + shape.element + extent + ">"
			wrongExtent := ", 4"
			if prefix == "F" {
				wrongExtent = ""
			}
			declaration := func(result, argument, exception string) string {
				return result + " rotate(" + argument + ")" + exception + ";"
			}
			for _, test := range []nativeStringSignature{
				{"exact", declaration("void", native, " noexcept"), true},
				{"const element", declaration("void", "std::span<const "+shape.element+extent+">", " noexcept"), false},
				{"span reference", declaration("void", native+"&", " noexcept"), false},
				{"different extent", declaration("void", "std::span<"+shape.element+wrongExtent+">", " noexcept"), false},
				{"different element", declaration("void", "std::span<std::uint16_t"+extent+">", " noexcept"), false},
				{"pointer", declaration("void", shape.element+"*", " noexcept"), false},
				{"wrong result", declaration("std::uint64_t", native, " noexcept"), false},
				{"throwing", declaration("void", native, ""), false},
			} {
				t.Run(name+"/"+test.name, func(t *testing.T) {
					dir := t.TempDir()
					header := `#include <span>` + "\n#include <array>\n#include <string>\n#include <cstdint>\nnamespace mutable_span {" + test.declaration + "}\n"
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
						t.Fatalf("signature accepted=%t want %t: %v %s", err == nil, test.accepted, ctx.Err(), out)
					}
				})
			}
		}
	}
}

func TestCPPFrontendInOutSpansLibrary(t *testing.T) {
	checkOutFixtureUnits(t, "testdata/inout.c", "testdata/mutable_span.cpp")
	source := `import cpp {Fu8 as Rotate,DWords as RotateWords,FEmptyRows as Empty} from "output";
export function Bytes(input:[3]uint8):[3]uint8{return Rotate(input);}
export function Words(input:[3]string):[3]string{return RotateWords(input);}
export function NoRows(input:[0][2]string):[0][2]string{return Empty(input);}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", Library: "api", CPPBindings: writeOutCatalog(t, inoutSpanBindings())})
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
	if strings.Contains(string(artifact.Header), "std::span") || strings.Contains(string(artifact.Header), "mutable_span") {
		t.Fatal("native contract leaked to public header")
	}
	dir := t.TempDir()
	for name, content := range map[string][]byte{"library.cpp": artifact.Source, "library.hpp": artifact.Header, "client.cpp": []byte(`#include "library.hpp"
#include "mutable_span.cpp"
#include <iostream>
int main(){std::int64_t x;while(std::cin>>x){const std::array<std::uint8_t,3> bytes{static_cast<std::uint8_t>(x),2,3};auto changed=sample::Bytes(bytes);const auto word=std::to_string(x)+std::string("\0Z",2);const std::array<std::string,3> words{word,"tail",""};auto rotated=sample::Words(words);auto saved=rotated;rotated[0]="changed";std::cout<<unsigned(bytes[0])<<','<<unsigned(changed[0])<<','<<unsigned(changed[1])<<','<<unsigned(changed[2])<<':'<<sample::NoRows({}).size()<<'|';for(const auto& value:saved){std::cout.write(value.data(),static_cast<std::streamsize>(value.size()));std::cout<<'|';}std::cout.write(words[0].data(),static_cast<std::streamsize>(words[0].size()));std::cout<<'\n';}}`)} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"mutable_span.hpp", "mutable_span.cpp"} {
		content, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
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
		fmt.Fprintf(&want, "%d,2,3,%d:0|tail||%s|%s\n", uint8(x), uint8(x), word, word)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Log("203 inputs in the native matrix (see per-mode pass/skip results) match handwritten Go through separately compiled native library/client objects")
}
