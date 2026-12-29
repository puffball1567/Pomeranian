package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendNestedRecordStorage(t *testing.T) {
	frontend := buildFrontend(t)
	for _, pair := range [][2]int{{6, 1}, {7, 1}, {6, 400}, {6, 450}} {
		depth, count := pair[0], pair[1]
		t.Run(fmt.Sprintf("T%d-%d", depth, count), func(t *testing.T) {
			var src strings.Builder
			src.WriteString("type T0 = { x: int32_t };\n")
			for i := 1; i <= depth; i++ {
				fmt.Fprintf(&src, "type T%d = {a:T%d; b:T%d};\n", i, i-1, i-1)
			}
			fmt.Fprintf(&src, "function sum(v:T%d):int32_t { let total:int32_t = 0;\n", depth)
			src.WriteString(strings.Repeat("total += v"+strings.Repeat(".a", depth)+".x;\n", count))
			src.WriteString("return total; } function result():int64_t{return 0;}")
			raw, diag, err := invoke(t, frontend, src.String())
			if err != nil {
				t.Fatal(diag, err)
			}
			m, err := kir.Decode(raw)
			if err != nil {
				t.Fatal(err)
			}
			encoded, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(raw, []byte(`"recordTypes"`)) || len(raw) > 100000+count*1024 || len(encoded) > 100000+count*3072 {
				t.Fatalf("record expansion: frontend=%d KIR=%d", len(raw), len(encoded))
			}
			back, err := kir.Decode(encoded)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(back)
			if err != nil || !bytes.Equal(encoded, again) {
				t.Fatal("unstable record references", err)
			}
			if _, err := kir.EmitCPP(back); err != nil {
				t.Fatal(err)
			}
			t.Logf("frontend=%d KIR=%d", len(raw), len(encoded))
		})
	}
}

func TestCPPFrontendNestedContainerRecordStorage(t *testing.T) {
	var source strings.Builder
	source.WriteString("type T0 = { x: int32_t };\n")
	for i := 1; i <= 6; i++ {
		fmt.Fprintf(&source, "type T%d = {a:T%d; b:T%d};\n", i, i-1, i-1)
	}
	source.WriteString("function keep(v:T6[2]):T6[2] { return v; }\n")
	source.WriteString("function sum(v:T6[2]):int32_t { let total:int32_t = 0;\n")
	source.WriteString(strings.Repeat("total += v[0].a.a.a.a.a.a.x;\n", 450))
	source.WriteString("return total; } function result():int64_t {return 42;}\n")
	raw, diag, err := invoke(t, buildFrontend(t), source.String())
	if err != nil {
		t.Fatal(diag, err)
	}
	if bytes.Count(raw, []byte(`"array:2:record:!`)) != 1 ||
		bytes.Count(raw, []byte(`"type:#0"`)) < 450 || len(raw) > 550000 {
		t.Fatalf("repeated array expanded in the frontend: %d bytes", len(raw))
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Count(encoded, []byte(`"array:2:record:!`)) != 1 || len(encoded) > 1500000 {
		t.Fatalf("repeated array expanded in emitted KIR: %d bytes", len(encoded))
	}
	back, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	want, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := kir.EmitCPP(back)
	if err != nil || !bytes.Equal(want, got) {
		t.Fatalf("type sharing changed C++ emission: %v", err)
	}
	t.Logf("frontend=%d KIR=%d", len(raw), len(encoded))
}

func TestCPPFrontendRecordArrayEdits(t *testing.T) {
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: "testdata/record_array_edits/main.pome", Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for pattern, count := range map[string]int{
		".push_back(kir_append_":       5,
		"const auto kir_write_index =": 4,
		"auto kir_dynamic_arg0 =":      1, // Copy when assigning a different field.
		"kir_merge_":                   0,
	} {
		if got := bytes.Count(cpp, []byte(pattern)); got != count {
			t.Fatalf("%s: got %d want %d", pattern, got, count)
		}
	}
	if !bytes.Contains(cpp, []byte("(const kir_records::")) {
		t.Fatal("missing const reference")
	}
	checkScalarParity(t, "record_array_edits")
}
