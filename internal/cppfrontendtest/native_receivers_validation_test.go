package cppfrontendtest

import (
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeReceiverRejections(t *testing.T) {
	catalog := nativeReceiverCatalog(t)
	prefix := `import cpp {Create_int64,Read_int64,Replace_int64,Finish_int64,FinishConst_int64,TagR_int64} from "receivers";type Owner=CppObject<"native_receivers.hpp","native_receivers::Owner",[int64]>;function FinishThrough(v:Owner):int64{return Finish_int64(v);}function ReadThrough(v:Owner):int64{return Read_int64(v);}`
	for _, body := range []string{
		`let a=Create_int64(1);Finish_int64(a);return Read_int64(a);`,
		`const a=Create_int64(1);FinishConst_int64(a);return FinishConst_int64(a);`,
		`let a=Create_int64(1);FinishThrough(a);return Read_int64(a);`,
		`let a=Create_int64(1);const moved=a;Finish_int64(a);return Read_int64(moved);`,
		`const a=Create_int64(1);Replace_int64(a,2);return 0;`,
		`let a=Create_int64(1);Replace_int64(a,Finish_int64(a));return 0;`,
		`let a=Create_int64(1);const f=Finish_int64;return f(a);`,
		`let a=Create_int64(1);if(true){Finish_int64(a);}return ReadThrough(a);`,
	} {
		if out, err := generateCPPImport(t, prefix+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid native receiver program", body, err)
		}
	}
}

func TestCPPFrontendNativeReceiverDiscovery(t *testing.T) {
	// Check the header before discovery asks Clang to syntax-check adapters.
	h, err := os.ReadFile("testdata/native_receivers.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	probe := filepath.Join(d, "header.cpp")
	if err := os.WriteFile(probe, []byte(strings.TrimPrefix(string(h), "#pragma once\n")), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, probe)
	p := cppbindings.DiscoveryPlan{Version: 1, Header: "native_receivers.hpp", Library: "counter", Functions: []cppbindings.DiscoverySelection{{Name: "Create", Symbol: "native_receivers::Counter::Counter", NoEscape: true, TrustReason: "Reviewed inline scalar owner."}}}
	for i, s := range []struct{ q, receiver string }{{"&", "const"}, {"&", "mutable"}, {"&&", "mutable"}, {"&&", "const"}} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Read", "Change", "Finish", "FinishConst"}[i], Symbol: "native_receivers::Counter::select", NoEscape: true, TrustReason: "Reviewed synchronous scalar result and no retention.", Signature: &cppbindings.DiscoverySignature{Result: kir.TypeU64, Receiver: s.receiver, ReceiverQualifier: s.q}})
	}
	data, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(catalog, data, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import { Use } from "./use.kirsrc";function result():int64{return int64(Use(uint64(8)));}`
	module := `import cpp {Create,Read,Change,Finish,FinishConst} from "counter";type Counter=CppObject<"native_receivers.hpp","native_receivers::Counter">;function Forward(c:Counter):uint64{return Finish(c);}export function Use(seed:uint64):uint64{let a=Create(seed);const r=Read(a);const m=Change(a);const done=Forward(a);const b=Create(seed);return r+m+done+FinishConst(b);}`
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": source, "use.kirsrc": module})
	raw, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir", CPPBindings: catalog, Frontend: buildFrontend(t)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}

func TestCPPFrontendNativeReceiverSignatureGuards(t *testing.T) {
	catalog := nativeReceiverCatalog(t)
	for _, pair := range []struct{ actual, wrong string }{{"&", ""}, {"&", "&&"}, {"&&", "&"}} {
		bytes, err := os.ReadFile(catalog)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(bytes, &doc); err != nil {
			t.Fatal(err)
		}
		entries := doc["libraries"].([]any)[0].(map[string]any)["functions"].([]any)
		name := "Read_int64"
		if pair.actual == "&&" {
			name = "Finish_int64"
		}
		for _, v := range entries {
			f := v.(map[string]any)
			if f["name"] == name {
				f["contract"].(map[string]any)["receiverQualifier"] = pair.wrong
			}
		}
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		d := t.TempDir()
		path := filepath.Join(d, "bindings.json")
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		data, err := generateCPPImport(t, `import cpp {`+name+`,Create_int64} from "receivers";function result():int64{let a=Create_int64(42);return `+name+`(a);}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err != nil {
			t.Fatal(err)
		}
		unit := filepath.Join(d, "invalid.cpp")
		if err := os.WriteFile(unit, enumMapKeyChecked(data), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20", "-Itestdata").Output()
		var report struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		if json.Unmarshal(out, &report) != nil || err == nil {
			t.Fatal("wrong native qualifier accepted", pair, err)
		}
		parse := false
		for _, f := range report.Findings {
			parse = parse || f.Code == "PARSE_ERROR"
		}
		if !parse {
			t.Fatal("expected native signature parse rejection", pair)
		}
	}
}
