package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendLocalReferences(t *testing.T) {
	checkDecisionConditionMatrix(t, "local_references", "clang++", "g++")
}

func TestCPPFrontendLocalPointers(t *testing.T) {
	checkDecisionConditionMatrix(t, "local_pointers", "clang++", "g++")
}

func TestCPPFrontendLocalAliasGate(t *testing.T) {
	for _, fixture := range []string{"local_references", "local_pointers", "alias_parameters", "struct_aliases", "struct_field_aliases", "array_aliases", "rref_parameters", "fixed_array_references", "c_array_references", "indexed_aliases", "indexed_c_array_aliases", "reference_temporaries", "temporary_members", "temporary_index_order", "temporary_arguments", "temporary_array_arguments"} {
		t.Run(fixture, func(t *testing.T) {
			opts := sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join("testdata", fixture, "main.pome"), Emit: "cpp"}
			ctx := context.Background()
			if out, err := sourcecompiler.Generate(ctx, opts, nil); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "requires -koichiro") {
				t.Fatalf("missing checker did not block output: %v", err)
			}
			opts.Koichiro = os.Getenv("KIR_KOICHIRO")
			out, err := sourcecompiler.Generate(ctx, opts, nil)
			if err != nil || !strings.Contains(string(out), "@refcheck file") {
				t.Fatalf("reference gate: %v", err)
			}
		})
	}
}

func TestCPPFrontendLocalAliasRejections(t *testing.T) {
	const setup = `function result():int64{let x=1;const y=2;`
	const ptr = `const p:CppPtr<int64>=addressOf(x);`
	for _, tc := range []struct{ name, body string }{
		{"uninitialized", `let r:CppRef<int64>=r;return r;`},
		{"wrong type", `let r:CppRef<uint64>=x;return x;`},
		{"mutable temporary", `let r:CppRef<int64>=x+1;return r;`},
		{"const root", `let r:CppRef<int64>=y;return r;`},
		{"const ref", `const r:CppRef<int64>=x;r++;return x;`},
		{"lost const", `const r:CppRef<int64>=x;let m:CppRef<int64>=r;return m;`},
		{"missing move", `let r:CppRRef<int64>=x;return r;`},
		{"move const", `let r:CppRRef<int64>=move(y);return r;`},
		{"owner", `let b=box(x);let r:CppRef<Box<int64>>=b;return x;`},
		{"outer scope", `{let r:CppRef<int64>=x;}return r;`},
		{"escaping closure", ptr + `const read=():int64=>p[0];return read();`},
		{"address escape", ptr + `return p;`},
		{"pointer copy", ptr + `const copy=p;return copy;`},
		{"pointer rebind", ptr + `p=x;return x;`},
		{"mutable pointer", `let p:CppPtr<int64>=addressOf(x);return p[0];`},
		{"const pointee", `const p:CppPtr<int64>=addressOf(y);p[0]++;return y;`},
		{"unknown address", `const p:CppPtr<int64>=addressOf(missing);return p[0];`},
		{"nested address", ptr + `const q:CppPtr<int64>=addressOf(p);return q[0];`},
		{"pointer as ref", ptr + `let q:CppRef<int64>=p;return q;`},
		{"negative", ptr + `return p[-1];`},
		{"one past", ptr + `return p[1];`},
		{"dynamic index", ptr + `p[x]=1;return x;`},
		{"multiple indices", ptr + `p[0][0]=1;return x;`},
		{"address arithmetic", ptr + `return p+1;`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, diag, err := invoke(t, buildFrontend(t), setup+tc.body+"}")
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatalf("expected source rejection: %v %s", err, diag)
			}
		})
	}
}
