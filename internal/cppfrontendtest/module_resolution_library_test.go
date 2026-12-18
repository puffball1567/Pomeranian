package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCPPFrontendModuleResolutionLibrary(t *testing.T) {
	const source = `type Packet={name:string;values:int64[WIDTH]};
const DEFAULT:Packet={name:"\0\xff",values:[-7,9]};
const WIDTH:uint8=uint8(len(SEED));const SEED:boolean[2]=[true,false];
export function Read():Packet{return DEFAULT;}
export function Update(x:int64,p:Packet=DEFAULT):Packet{p.values[0]+=x;p.name+=formatInteger(x);return p;}
export function Default(x:int64):Packet{return Update(x);}`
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
	const client = `#include "library.hpp"
#include <iostream>
#include <tuple>
static_assert(std::tuple_size_v<decltype(sample::Read().values)> == 2);
static void Print(const sample::types::functions::Read::Result& p){constexpr char h[]="0123456789abcdef";for(unsigned char c:p.name)std::cout<<h[c>>4]<<h[c&15];std::cout<<' '<<p.values[0]<<' '<<p.values[1]<<' ';}
int main(){std::int64_t x;while(std::cin>>x){auto p=sample::Read();auto saved=p;p.name="changed";p.values[0]=x;Print(saved);Print(sample::Default(x));Print(sample::Read());std::cout<<'\n';}}`
	dir := t.TempDir()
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
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintf(&want, "00ff -7 9 %x %d 9 00ff -7 9 \n", []byte("\x00\xff"+strconv.FormatInt(x, 10)), x-7)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}

func TestCPPFrontendModuleResolutionTargetWidths(t *testing.T) {
	for _, profile := range []struct {
		bits  int
		model string
	}{{32, "ilp32"}, {64, "lp64"}, {64, "llp64"}} {
		const source = `type Count=usize;type Word=c_long;type Buffer=Word[WIDTH];
const WIDTH:Count=Count(len(SEED));const SEED:boolean[2]=[true,false];const DATA:Buffer=[3,7];
const ANSWER:int64=int64(DATA[1]);function result():int64{return ANSWER;}`
		data, d, err := invoke(t, buildFrontend(t), source, "--pointer-bits", strconv.Itoa(profile.bits), "--data-model", profile.model)
		if err != nil {
			t.Fatalf("target %s: %v %s", profile.model, err, d)
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if m.PointerBits != uint16(profile.bits) || m.Functions[0].Body[0].Value.Value != "7" {
			t.Fatal("target-specific constants differ")
		}
	}
}
