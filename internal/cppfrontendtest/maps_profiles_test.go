package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMapsProfiles(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function unused(m:Map<int64,int64>):void{}function result():int64{return 0;}`,
		`function unused(m:[0]Map<int64,string>):void{}function result():int64{return 0;}`,
		`function unused(m:{m:Map<string,float32>}):void{}function result():int64{return 0;}`,
		`function unused(f:(m:Map<string,string>)=>void):void{}function result():int64{return 0;}`,
	} {
		out, diag, err := invoke(t, frontend, source)
		if err != nil || diag != "" {
			t.Fatalf("dead signature: %v %s", err, diag)
		}
		m, err := kir.Decode(out)
		if err != nil {
			t.Fatal(err)
		}
		if m.Memory != kir.MemoryHosted {
			t.Fatal("dead signature lacks hosted metadata")
		}
		if _, err = kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		if _, err = kir.EmitGo(m, "sample"); err == nil {
			t.Fatal("retained Go accepted Map")
		}
		if _, err = sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(source)); err == nil {
			t.Fatal("dead signature silently acquires heap")
		}
	}
}

func TestCPPFrontendMapsTypeMatrix(t *testing.T) {
	type sample struct{ typ, first, second, zero string }
	keys := []sample{
		{"boolean", "false", "true", "false"},
		{"int8", "-128", "127", "0"}, {"int16", "-32768", "32767", "0"},
		{"int32", "-2147483648", "2147483647", "0"}, {"int64", "-9223372036854775808", "9223372036854775807", "0"},
		{"uint8", "0", "255", "0"}, {"uint16", "0", "65535", "0"}, {"uint32", "0", "4294967295", "0"}, {"uint64", "0", "18446744073709551615", "0"},
		{"string", `"a\0b"`, `"a"`, `""`},
	}
	values := append(append([]sample(nil), keys...), sample{"float32", "1.25", "-.5", "0.0"}, sample{"float64", "1.25", "-.5", "0.0"})
	var programs []string
	for _, k := range keys {
		for _, v := range values {
			programs = append(programs, fmt.Sprintf(`function Check%d():int64{let m=new Map<%s,%s>();m=mapSet(m,%s,%s);const old=m;m=mapSet(m,%s,%s);const a=mapGet(old,%s);const b=mapGet(m,%s);const empty=mapGet(old,%s);m=mapDelete(m,%s);const same=len(m);m=mapDelete(m,%s);return a.ok&&b.ok&&!empty.ok&&a.value==%s&&b.value==%s&&empty.value==%s&&same==1&&len(m)==0&&len(old)==1?1:0;}`,
				len(programs), k.typ, v.typ, k.first, v.first, k.first, v.second, k.first, k.first, k.second, k.second, k.first, v.first, v.second, v.zero))
		}
	}
	// Bound individual sanitizer translation units without reducing the matrix.
	// A small batch avoids a single large template/optimizer workload in CI.
	const batchSize = 30
	frontend := buildFrontend(t)
	for first := 0; first < len(programs); first += batchSize {
		t.Run(fmt.Sprintf("batch%d", first/batchSize), func(t *testing.T) {
			end := min(first+batchSize, len(programs))
			source := strings.Join(programs[first:end], "\n") + fmt.Sprintf(`function result():int64{return Check%d();}`, first)
			out, diag, err := invoke(t, frontend, source)
			if err != nil || diag != "" {
				t.Fatalf("type matrix: %v %s", err, diag)
			}
			m, err := kir.Decode(out)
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
			var harness, want strings.Builder
			harness.WriteString("\n#include <iostream>\nint main(){\n")
			for i := first; i < end; i++ {
				fmt.Fprintf(&harness, "std::cout<<%s()<<'\\n';\n", symbols[fmt.Sprintf("Check%d", i)])
				want.WriteString("1\n")
			}
			harness.WriteString("}\n")
			checkMapNativeModes(t, append(cpp, []byte(harness.String())...), "", want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
		})
	}
	t.Logf("%d key/value combinations x six native modes = %d checks of boundary keys, replacement, deep copy, missing default and deletion", len(programs), len(programs)*6)
}
