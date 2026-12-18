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
	"testing"
)

func TestCPPFrontendNativeObjectArgumentRejections(t *testing.T) {
	catalog := nativeObjectArgumentCatalog(t)
	prefix := `import cpp {Make_int64 as Make,Read_int64 as Read,Write_int64 as Write,Copy_int64 as Copy,Merge_int64 as Merge,Assign_int64 as Assign,Clone_int64 as Clone} from "args";type Cell=CppObject<"native_object_arguments.hpp","native_args::Cell",[int64]>;function Forward(dst:Cell,src:Cell):void{Copy(dst,src);}function Take(v:Cell):Cell{return v;}`
	for _, source := range []string{
		`function result():int64{const a=Make(1);Write(a,2);return Read(a);}`,
		`function result():int64{const a=Make(1);let b=Make(2);Merge(a,b);return 0;}`,
		`function result():int64{const a=Make(1);const b=Make(2);Assign(a,b);return 0;}`,
		`function result():int64{let a=Make(1);Copy(a,a);return 0;}`,
		`function result():int64{let a=Make(1);Merge(a,a);return 0;}`,
		`function result():int64{const a=Make(1);let b=Make(2);Forward(a,b);return 0;}`,
		`function result():int64{let a=Make(1);const b=Take(a);return Read(a);}`,
		`function result():int64{let a=Make(1);const b=Take(a);Write(a,2);return Read(b);}`,
		`function result():int64{let a=Make(1);Copy(a,Clone(a));return 0;}`,
		`function result():int64{let a=Make(1);const f=Copy;f(a,a);return 0;}`,
	} {
		if out, err := generateCPPImport(t, prefix+source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid native borrow source", source)
		}
	}
}
func TestCPPFrontendNativeObjectArgumentDiscovery(t *testing.T) {
	nativeObjectArgumentCatalog(t)
	const header = "../../examples/native-object-arguments/cells.hpp"
	h, err := os.ReadFile(header)
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	probe := filepath.Join(d, "header.cpp")
	if err := os.WriteFile(probe, h[len("#pragma once\n"):], 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, probe)
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "cells", Header: "cells.hpp"}
	symbols := []string{"example::make", "example::read", "example::copy", "example::same", "example::Cell::merge", "example::Mirror::Mirror", "example::Mirror::restore"}
	for i, s := range symbols {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Make", "Read", "Copy", "Same", "Merge", "Snapshot", "Restore"}[i], Symbol: s, NoEscape: true, TrustReason: "Reviewed native references remain within each synchronous call."})
	}
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"../../examples/native-object-arguments"}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc":  `import { Run } from "./cells.kirsrc";function result():int64{return int64(Run());}`,
		"cells.kirsrc": `import cpp {Make,Read,Copy,Same,Merge,Snapshot,Restore} from "cells";type Cell=CppObject<"cells.hpp","example::Cell">;function Forward(dst:Cell,src:Cell):void{Copy(dst,src);}export function Run():uint64{let a=Make(uint64(42));let b=Make(uint64(1));Forward(b,a);const snapshot=Snapshot(b);Merge(a,b);Restore(snapshot,a);return Same(a,a)&&!Same(a,b)?Read(a):uint64(0);}`,
	})
	raw, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{SourceFile: filepath.Join(dir, "main.kirsrc"), Frontend: buildFrontend(t), CPPBindings: path, Emit: "kir"}, nil)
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
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I../../examples/native-object-arguments")
}
func TestCPPFrontendNativeObjectArgumentSignatureGuards(t *testing.T) {
	catalog := nativeObjectArgumentCatalog(t)
	for _, which := range []string{"free constness", "member constness", "argument identity"} {
		raw, err := os.ReadFile(catalog)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		for _, v := range doc["libraries"].([]any)[0].(map[string]any)["functions"].([]any) {
			f := v.(map[string]any)
			c := f["contract"].(map[string]any)
			if which == "free constness" && f["name"] == "Read_int64" {
				c["parameterPassing"] = []string{"ref"}
			}
			if which == "member constness" && f["name"] == "Merge_int64" {
				c["parameterPassing"] = []string{"receiver", "ref"}
			}
			if which == "argument identity" && f["name"] == "Read_int64" {
				f["parameters"] = []kir.Value{{Name: "value", Type: kir.NativeObjectTemplateType("native_object_arguments.hpp", "native_args::Snapshot", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}})}}
			}
		}
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		d := t.TempDir()
		p := filepath.Join(d, "bindings.json")
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
		src := `import cpp {Make_int64 as Make,Read_int64 as Read} from "args";function result():int64{let a=Make(42);return Read(a);}`
		if which == "member constness" {
			src = `import cpp {Make_int64 as Make,Merge_int64 as Merge} from "args";function result():int64{let a=Make(1);let b=Make(42);Merge(a,b);return 42;}`
		}
		if which == "argument identity" {
			src = `import cpp {Make_int64 as Make,Read_int64 as Read,Snapshot_int64 as Snapshot} from "args";function result():int64{const a=Snapshot(Make(42));return Read(a);}`
		}
		cpp, err := generateCPPImport(t, src, sourcecompiler.Options{Emit: "cpp", CPPBindings: p})
		if err != nil {
			t.Fatal(err)
		}
		unit := filepath.Join(d, "invalid.cpp")
		if err := os.WriteFile(unit, enumMapKeyChecked(cpp), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20", "-Itestdata").Output()
		var r struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		if json.Unmarshal(out, &r) != nil || err == nil {
			t.Fatal("wrong native reference signature accepted", which)
		}
		found := false
		for _, f := range r.Findings {
			found = found || f.Code == "PARSE_ERROR"
		}
		if !found {
			t.Fatal("expected native signature rejection", which)
		}
	}
}
