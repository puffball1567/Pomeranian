package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeMemberTemplateRejections(t *testing.T) {
	catalog := nativeMemberTemplateCatalog(t)
	prefix := `import cpp {Create_int64 as Create,Read_int64 as Read,Write_int64 as Write,Clone_int64 as Clone,ConsumeClone_int64 as ConsumeClone,Copy_int64 as Copy,ConsumeArgument_int64 as ConsumeArgument,Tag_int64 as Tag,Create_uint64 as Other} from "members";`
	for _, s := range []string{
		`function result():int64{const a=Create(1);Write(a,2);return 42;}`,
		`function result():int64{const a=Create(1);const b=ConsumeClone(a);return Read(a);}`,
		`function result():int64{const a=Create(1);Tag(a);return Read(a);}`,
		`function result():int64{let a=Create(1);Copy(a,a);return 42;}`,
		`function result():int64{let a=Create(1);return ConsumeArgument(a,a);}`,
		`function result():int64{const a=Create(1);if(true){ConsumeClone(a);}return Read(a);}`,
		`function result():int64{return Read(Other(uint64(1)));}`,
		`function result():int64{const a=Create(1);const f=Read;return f(a);}`,
	} {
		if out, err := generateCPPImport(t, prefix+s, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid template-owner source accepted", s)
		}
	}
}
func TestCPPFrontendNativeMemberTemplateSignatureGuards(t *testing.T) {
	catalog := nativeMemberTemplateCatalog(t)
	for _, test := range []struct{ name, symbol, typ string }{{"wrong-type", "read", "u64"}, {"throwing", "throwing", "i64"}, {"constraint", "constrained", "u64"}, {"deleted", "unavailable", "i64"}} {
		raw, err := os.ReadFile(catalog)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		for _, entry := range doc["libraries"].([]any)[0].(map[string]any)["functions"].([]any) {
			f := entry.(map[string]any)
			if f["name"] == "Read_int64" {
				c := f["contract"].(map[string]any)
				c["symbol"] = test.symbol
				c["templateArguments"] = []string{test.typ}
				if test.name == "constraint" {
					f["result"] = test.typ
				}
			}
		}
		raw, err = json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		d := t.TempDir()
		path := filepath.Join(d, "bindings.json")
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		source := `import cpp {Create_int64 as Create,Read_int64 as Read} from "members";function result():int64{return int64(Read(Create(42)));}`
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err != nil {
			t.Fatal(err)
		}
		unit := filepath.Join(d, "invalid.cpp")
		if err := os.WriteFile(unit, enumMapKeyChecked(cpp), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20", "-Itestdata").Output()
		var report struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		if err == nil || json.Unmarshal(out, &report) != nil {
			t.Fatal("invalid template signature accepted", test.name)
		}
		found := false
		for _, f := range report.Findings {
			found = found || f.Code == "PARSE_ERROR"
		}
		if !found {
			t.Fatal("wrong native signature failed without a parse rejection", test.name)
		}
	}
}
