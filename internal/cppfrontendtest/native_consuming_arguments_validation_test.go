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

func TestCPPFrontendNativeConsumingArgumentRejections(t *testing.T) {
	catalog := nativeConsumingCatalog(t)
	prefix := `import cpp {Make_int64 as Make,Read_int64 as Read,Value_int64 as Value,Rvalue_int64 as Rvalue,ConstRvalue_int64 as ConstRvalue,RelayValue_int64 as Relay,Slot_int64 as Slot,SlotValue_int64 as SlotValue} from "consume";type Owner=CppObject<"native_consuming_arguments.hpp","native_consume::Owner",[int64]>;function Forward(v:Owner):int64{return Rvalue(v);}function Twice(x:Owner,y:Owner):int64{return Value(x)+Rvalue(y);}function Mixed(x:Owner,y:Owner):int64{return Read(x)+Value(y);}`
	for _, source := range []string{
		`function result():int64{const a=Make(42);Value(a);return Read(a);}`,
		`function result():int64{const a=Make(42);Rvalue(a);return Rvalue(a);}`,
		`function result():int64{const a=Make(42);ConstRvalue(a);return Read(a);}`,
		`function result():int64{const a=Make(42);Forward(a);return Read(a);}`,
		`function result():int64{const a=Make(42);const slot=Slot(a);return Read(a);}`,
		`function result():int64{const a=Make(42);return Twice(a,a);}`,
		`function result():int64{const a=Make(42);return Mixed(a,a);}`,
		`function result():int64{const a=Make(42);const moved=Relay(a);return Value(a);}`,
		`function result():int64{const a=Make(42);if(true){Value(a);}return Read(a);}`,
		`function result():int64{const slot=Slot(Make(1));const a=Make(42);return SlotValue(slot,a);}`,
	} {
		if out, err := generateCPPImport(t, prefix+source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid consuming source", source)
		}
	}
}
func TestCPPFrontendNativeConsumingArgumentDiscovery(t *testing.T) {
	const dir = "../../examples/native-consuming-arguments"
	h, err := os.ReadFile(dir + "/parcel.hpp")
	if err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	unit := filepath.Join(d, "header.cpp")
	if err := os.WriteFile(unit, h[len("#pragma once\n"):], 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, unit)
	p := cppbindings.DiscoveryPlan{Version: 1, Library: "parcel", Header: "parcel.hpp"}
	for i, s := range []string{"example::make", "example::take_value", "example::take_rvalue", "example::take_const"} {
		p.Functions = append(p.Functions, cppbindings.DiscoverySelection{Name: []string{"Make", "Take", "TakeRvalue", "TakeConst"}[i], Symbol: s, NoEscape: true, TrustReason: "Reviewed owned native parameters and synchronous non-retaining rvalue references."})
	}
	b, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(d, "bindings.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	modules := writeSourceModules(t, map[string]string{
		"main.kirsrc":   `import { Run } from "./parcel.kirsrc";function result():int64{return int64(Run());}`,
		"parcel.kirsrc": `import cpp {Make,Take,TakeRvalue,TakeConst} from "parcel";type Parcel=CppObject<"parcel.hpp","example::Parcel">;function Forward(v:Parcel):uint64{return TakeRvalue(v);}export function Run():uint64{const a=Make(uint64(20));const b=Make(uint64(21));const c=Make(uint64(1));return Take(a)+Forward(b)+TakeConst(c);}`,
	})
	raw, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{SourceFile: filepath.Join(modules, "main.kirsrc"), Frontend: buildFrontend(t), CPPBindings: path, Emit: "kir"}, nil)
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
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+dir)
}
func TestCPPFrontendNativeConsumingArgumentSignatureGuards(t *testing.T) {
	t.Run("moved-constructor-parameter", func(t *testing.T) {
		header, err := os.ReadFile("testdata/native_consuming_arguments.hpp")
		if err != nil {
			t.Fatal(err)
		}
		const initializer = "value(std::move(input)) // @move\n {}"
		source := strings.TrimPrefix(string(header), "#pragma once\n")
		if !strings.Contains(source, initializer) {
			t.Fatal("missing Slot ownership transfer")
		}
		source = strings.Replace(source, initializer, "value(std::move(input)) // @move\n { (void)input.read(); }", 1)
		unit := filepath.Join(t.TempDir(), "use_after_move.cpp")
		if err := os.WriteFile(unit, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20").Output()
		var report struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		exit, rejected := err.(*exec.ExitError)
		if !rejected || exit.ExitCode() != 1 || json.Unmarshal(out, &report) != nil ||
			len(report.Findings) != 1 || report.Findings[0].Code != "USE_AFTER_MOVE" {
			t.Fatalf("expected the checker to reject reading the moved parameter: %v %s", err, out)
		}
	})

	catalog := nativeConsumingCatalog(t)
	for _, test := range []struct{ name, from, to string }{{"value", "Value_int64", "rvalue-ref"}, {"rvalue", "Rvalue_int64", "value"}, {"const", "ConstRvalue_int64", "rvalue-ref"}} {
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
			if f["name"] == test.from {
				f["contract"].(map[string]any)["parameterPassing"] = []string{test.to}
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
		src := `import cpp {Make_int64 as Make,` + test.from + ` as Take} from "consume";function result():int64{return Take(Make(42));}`
		cpp, err := generateCPPImport(t, src, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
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
			t.Fatal("wrong consuming signature accepted", test.name)
		}
		found := false
		for _, f := range r.Findings {
			found = found || f.Code == "PARSE_ERROR"
		}
		if !found {
			t.Fatal("expected native signature rejection", test.name)
		}
	}
}
