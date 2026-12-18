package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const stringConstantsComposition = `type Text=string;
type Buffer=[SIZE]uint8;
const WORD:Text=TAIL+"hi";
const SIZE:int64=len(WORD);
const BYTE:uint8=WORD[1];
const PAD:string=replaceAll(WORD,"","!");
const CHECK:boolean=includes(PAD,"hi")||endsWith(WORD,"hi");
const TAIL:Text="\0\xff";
function Default(s:Text=WORD):Text{return s;}
function Evaluate(x:int64):string{
 let text:Text=WORD;text+=formatInteger(x);
 const old=WORD;const append=(v:string):string=>WORD+v;
 const bytes:Buffer=stringToBytes<SIZE>(WORD);assert(bytes[1]==BYTE);
 {const WORD="local";return §${text}|${old}|${append("!")}|${Default()}|${WORD}|${SIZE}|${BYTE}|${PAD}|${CHECK}§;}
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendConstantStringsComposition(t *testing.T) {
	word := "\x00\xffhi"
	// Byte-boundary replacement is explicit; Go's empty-pattern replacement uses
	// UTF-8 boundaries, which is a different contract for invalid byte sequences.
	pad := "!"
	for i := range []byte(word) {
		pad += word[i:i+1] + "!"
	}
	checkTemplateOutput(t, templateSource(stringConstantsComposition), func(x int64) string {
		return strings.Join([]string{word + strconv.FormatInt(x, 10), word, word + "!", word, "local", "4", "255", pad, "true"}, "|")
	}, false)
}

func TestCPPFrontendConstantStringsFreestanding(t *testing.T) {
	const source = `const TEXT:string="\0\xffabc";
const WIDTH:int64=len(TEXT);
const BYTE:uint8=TEXT[1];
const READY:boolean=startsWith(TEXT,"\0");
type Bytes=[WIDTH]uint8;
function Evaluate(x:int64):int64{staticAssert(WIDTH==5&&READY);let data:Bytes=[1,2,3,4,5];return x+WIDTH+int64(BYTE)+int64(data[4]);}
function result():int64{return Evaluate(5);}`
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxArrayElements: 5}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory == kir.MemoryHosted || len(m.Functions) != 2 {
		t.Fatal("compile-time strings introduced hosted memory or runtime declarations")
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 { return x + 265 })
	// A live string value still needs hosted storage; only folded scalar uses
	// disappear from the freestanding artifact.
	_, err = sourcecompiler.Generate(context.Background(), options, strings.NewReader(`const S:string="x";function result():int64{let text=S;return len(text);}`))
	if err == nil {
		t.Fatal("live string escaped freestanding profile")
	}
}

func TestCPPFrontendConstantStringsLibrary(t *testing.T) {
	const source = `const TEXT:string=replaceAll("a\0a","a","\xff");
export function Read():string{return TEXT;}
export function Update(s:string=TEXT):string{s+="!";return s;}
export function Default():string{return Update();}`
	data, d, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	const client = `#include "library.hpp"
#include <iostream>
static void Print(const std::string& s){constexpr char h[]="0123456789abcdef";for(unsigned char c:s)std::cout<<h[c>>4]<<h[c&15];std::cout<<' ';}
int main(){std::int64_t x;while(std::cin>>x){auto original=sample::Read();auto copy=original;copy+="changed";Print(original);Print(sample::Update(std::to_string(x)));Print(sample::Default());Print(sample::Read());std::cout<<'\n';}}`
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	text := strings.ReplaceAll("a\x00a", "a", "\xff")
	for _, x := range values {
		fmt.Fprintln(&input, x)
		for _, s := range []string{text, strconv.FormatInt(x, 10) + "!", text + "!", text} {
			fmt.Fprintf(&want, "%x ", []byte(s))
		}
		fmt.Fprintln(&want)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
