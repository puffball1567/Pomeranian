package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCPPFrontendCImportSignatures(t *testing.T) {
	checkCImportFixture(t)
	for _, test := range []struct {
		name, result, parameter, linkage string
		valid                            bool
	}{
		{"exact", "u64", "u64", "c", true},
		{"result signedness", "i64", "u64", "c", false},
		{"result width", "u32", "u64", "c", false},
		{"parameter signedness", "u64", "i64", "c", false},
		{"parameter width", "u64", "u32", "c", false},
		{"cpp still requires noexcept", "u64", "u64", "cpp", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			catalog := filepath.Join(dir, "bindings.json")
			data := fmt.Sprintf(`{"version":1,"libraries":[{"name":"plain","functions":[{"name":"Mix","parameters":[{"name":"a","type":%q},{"name":"b","type":"u64"}],"result":%q,"contract":{"header":"c_import.h","symbol":"c_mix","languageLinkage":%q,"effects":"stateful","noThrow":true,"safety":"trusted","trustReason":"Native signature rejection fixture."}}]}]}`, test.parameter, test.result, test.linkage)
			if err := os.WriteFile(catalog, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			cpp, err := generateCPPImport(t, `import cpp {Mix} from "plain";function result():int64{return int64(Mix(1,2));}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(dir, "program.cpp")
			if err = os.WriteFile(path, cpp, 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Itestdata", "-fsyntax-only", path).CombinedOutput()
			if (err == nil) != test.valid {
				t.Fatalf("native signature acceptance %t: %v %s", test.valid, err, out)
			}
		})
	}
}
