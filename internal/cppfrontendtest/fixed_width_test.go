package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixedWidthSource = `function Evaluate(x:int64):int64 {
 let a:int8=-128;let b:uint8=255;let c:int16=-32768;let d:uint16=65535;
 let e:int32=-2147483648;let f:uint32=4294967295;
 let g:int64=-9223372036854775808;let h:uint64=18446744073709551615;
 a++;b++;c--;d--;e+=1;f+=1;g+=1;h+=1;
 return int64(a)+int64(b)+int64(c)+int64(d)+int64(e)+int64(f)+g+int64(h)+x;
}
function result():int64{return Evaluate(5);}`

type fixedInteger interface {
	~int8 | ~uint8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64
}

func widthArithmetic[T fixedInteger](x int64) int64 {
	v := T(x)
	v += 3
	v *= 5
	v -= 7
	v /= 3
	v %= 11
	v ^= 5
	v |= 2
	v &= 31
	v <<= 2
	v >>= 1
	v++
	v--
	return int64(-^(+v))
}

func TestCPPFrontendFixedWidthDifferential(t *testing.T) {
	widths := []struct {
		name             string
		cast, arithmetic func(int64) int64
	}{
		{"int8", func(x int64) int64 { return int64(int8(x)) }, widthArithmetic[int8]},
		{"uint8", func(x int64) int64 { return int64(uint8(x)) }, widthArithmetic[uint8]},
		{"int16", func(x int64) int64 { return int64(int16(x)) }, widthArithmetic[int16]},
		{"uint16", func(x int64) int64 { return int64(uint16(x)) }, widthArithmetic[uint16]},
		{"int32", func(x int64) int64 { return int64(int32(x)) }, widthArithmetic[int32]},
		{"uint32", func(x int64) int64 { return int64(uint32(x)) }, widthArithmetic[uint32]},
		{"int64", func(x int64) int64 { return x }, widthArithmetic[int64]},
		{"uint64", func(x int64) int64 { return int64(uint64(x)) }, widthArithmetic[uint64]},
	}
	var source strings.Builder
	source.WriteString(fixedWidthSource)
	var oracles []func(int64) int64
	var names []string
	for _, from := range widths {
		for _, to := range widths {
			name := fmt.Sprintf("Cast%d", len(names))
			names = append(names, name)
			fmt.Fprintf(&source, "function %s(x:int64):int64{return int64(%s(%s(x)));}\n", name, to.name, from.name)
			a, b := from.cast, to.cast
			oracles = append(oracles, func(x int64) int64 { return b(a(x)) })
		}
		name := fmt.Sprintf("Arithmetic%d", len(names))
		names = append(names, name)
		fmt.Fprintf(&source, `function %s(x:int64):int64{let v:%s=%s(x);v+=3;v*=5;v-=7;v/=3;v%%=11;v^=5;v|=2;v&=31;v<<=2;v>>=1;v++;v--;return int64(-~(+v));}`, name, from.name, from.name)
		oracles = append(oracles, from.arithmetic)
	}
	frontend := buildFrontend(t)
	data, diagnostic, err := invoke(t, frontend, source.String())
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x){")
	for _, name := range names {
		fmt.Fprintf(&harness, "std::cout<<%s(x)<<'\\n';", symbols[name])
	}
	harness.WriteString("}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	values := []int64{-9223372036854775808, 9223372036854775807, -4294967297, -4294967296, -2147483649, -2147483648, -65537, -65536, -32769, -32768, -257, -256, -129, -128, 127, 128, 129, 255, 256, 257, 32767, 32768, 65535, 65536, 2147483647, 2147483648, 4294967295, 4294967296}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	var input, want strings.Builder
	for _, x := range values {
		fmt.Fprintln(&input, x)
		for _, oracle := range oracles {
			fmt.Fprintln(&want, oracle(x))
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "widths.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "widths"+opt)
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", opt, "-fsanitize=undefined", "-fno-sanitize-recover=all", path, "-o", binary).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("compile: %v %s", err, out)
		}
		ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		cmd := exec.CommandContext(ctx, binary)
		cmd.Stdin = strings.NewReader(input.String())
		out, err = cmd.CombinedOutput()
		cancel()
		if err != nil || string(out) != want.String() {
			t.Fatalf("width comparison: %v\n%s", err, out)
		}
	}
	t.Logf("%d inputs x %d conversion/arithmetic cases = %d scalar results match handwritten Go at O0/O2 with UBSan", len(values), len(oracles), len(values)*len(oracles))
}

func TestCPPFrontendFixedWidthRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let x:int8=128;return 0;`, `let x:uint8=-1;return 0;`, `let x:int16=-32769;return 0;`,
		`let x:uint16=65536;return 0;`, `let x:int32=2147483648;return 0;`, `let x:uint32=4294967296;return 0;`,
		`let x:uint64=18446744073709551616;return 0;`, `return int64(true);`, `return int64(uint8());`,
		`return int64(int8(1,2));`, `let a=int8(1);let b=int16(2);return int64(a+b);`,
		`let a:int8=1;let b:int16=a;return 0;`, `return uint8(1);`, `let int32=1;return 0;`,
		`let a:int8=1;return int64(a+128);`, `let a:uint8=1;return int64(a+-1);`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid integer source accepted: %s: %v", body, err)
		}
	}
}
