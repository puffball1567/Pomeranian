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

func TestCPPFrontendNativeOwnerResultRejections(t *testing.T) {
	catalog := nativeOwnerResultCatalog(t)
	prefix := `import cpp {Make_int64 as Make,Clone_int64 as Clone,Read_int64 as Read,SetClone_int64 as SetClone,Freeze_int64 as Freeze,SnapshotRead_int64 as SnapshotRead,Thaw_int64 as Thaw} from "results";type Owner=CppObject<"native_owner_results.hpp","native_results::Owner",[int64]>;type Snapshot=CppObject<"native_owner_results.hpp","native_results::Snapshot",[int64]>;function Forward(v:Owner):Snapshot{return Freeze(v,7);}`
	for _, source := range []string{
		`function result():int64{let a=Make(1);const b=Freeze(a,2);return Read(a);}`,
		`function result():int64{let a=Make(1);const b=Forward(a);return Read(a);}`,
		`function result():int64{const a=Make(1);const b=SetClone(a,2);return Read(b);}`,
		`function result():int64{const a=Make(1);const b=Clone(a);const c=b;return Read(b);}`,
		`function result():int64{let a=Make(1);const b=Freeze(a,2);const c=Thaw(b);return SnapshotRead(b);}`,
		`function result():int64{const a=Make(1);const b=Clone(a);const c={owner:b};return 0;}`,
		`function result():int64{const a=Make(1);const b:[1]Owner=[Clone(a)];return 0;}`,
		`function result():int64{const a=Make(1);const f=Clone;return Read(f(a));}`,
	} {
		if out, err := generateCPPImport(t, prefix+source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid native result source", source)
		}
	}
}
func TestCPPFrontendNativeOwnerResultDiscovery(t *testing.T) {
	nativeOwnerResultCatalog(t)
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "packets", Header: "native_owner_results.hpp"}
	for i, s := range []string{"native_results::make_packet", "native_results::Packet::make", "native_results::Packet::clone", "native_results::Packet::read"} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Make", "StaticMake", "Clone", "Read"}[i], Symbol: s, NoEscape: true, TrustReason: "Reviewed independent native value results with no retained caller references."})
	}
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{"testdata"}})
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc":    `import { Run } from "./packets.kirsrc";function result():int64{return int64(Run(uint64(20),uint64(22)));}`,
		"packets.kirsrc": `import cpp {Make,StaticMake,Clone,Read} from "packets";export function Run(first:uint64,second:uint64):uint64{const a=Make(first);const b=StaticMake(second);const c=Clone(a);return Read(c)+Read(b);}`,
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
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}
func TestCPPFrontendNativeOwnerResultSignatureGuards(t *testing.T) {
	catalog := nativeOwnerResultCatalog(t)
	for _, name := range []string{"factory argument specialization", "factory result identity", "borrowed native result"} {
		data, err := os.ReadFile(catalog)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		for _, v := range doc["libraries"].([]any)[0].(map[string]any)["functions"].([]any) {
			f := v.(map[string]any)
			contract := f["contract"].(map[string]any)
			if f["name"] == "Make_int64" {
				if name == "factory argument specialization" {
					contract["templateSpecialization"] = []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI32}}
				}
				if name == "factory result identity" {
					f["result"] = kir.NativeObjectTemplateType("native_owner_results.hpp", "native_results::Snapshot", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}})
				}
			}
			if f["name"] == "Clone_int64" && name == "borrowed native result" {
				contract["symbol"] = "reference"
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
		source := `import cpp {Make_int64 as Make} from "results";function result():int64{const a=Make(1);return 42;}`
		if name == "borrowed native result" {
			source = `import cpp {Make_int64 as Make,Clone_int64 as Clone} from "results";function result():int64{const a=Make(1);const b=Clone(a);return 42;}`
		}
		raw, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err != nil {
			t.Fatal(err)
		}
		unit := filepath.Join(d, "invalid.cpp")
		if err := os.WriteFile(unit, enumMapKeyChecked(raw), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20", "-Itestdata").Output()
		var r struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		if json.Unmarshal(out, &r) != nil || err == nil {
			t.Fatal("wrong native result accepted", name)
		}
		found := false
		for _, f := range r.Findings {
			found = found || f.Code == "PARSE_ERROR"
		}
		if !found {
			t.Fatal("expected native parse rejection", name)
		}
	}
}
