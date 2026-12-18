package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendVerifiedImportScalarArgumentsRejections(t *testing.T) {
	for name, change := range map[string]func(*testing.T, string){
		"scalar-width": func(t *testing.T, catalog string) {
			path := filepath.Join(filepath.Dir(catalog), "verified_scalar_borrow.hpp")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(strings.Replace(string(data), "std::int64_t scale", "std::int32_t scale", 1)), 0600); err != nil {
				t.Fatal(err)
			}
		},
		"native-order": func(t *testing.T, catalog string) {
			mutateVerifiedScalarCatalog(t, catalog, func(f *outBinding) { f.Contract.NativeArgumentOrder = []int{0, 1, 2, 3, 4} })
		},
		"duplicate-order": func(t *testing.T, catalog string) {
			mutateVerifiedScalarCatalog(t, catalog, func(f *outBinding) { f.Contract.NativeArgumentOrder = []int{0, 0, 2, 3, 4} })
		},
		"unverified-parameter": func(t *testing.T, catalog string) {
			mutateVerifiedScalarCatalog(t, catalog, func(f *outBinding) { f.Contract.BorrowParameter = "scale" })
		},
		"scalar-reference": func(t *testing.T, catalog string) {
			mutateVerifiedScalarCatalog(t, catalog, func(f *outBinding) { f.Contract.ParameterPassing[1] = "const-ref" })
		},
	} {
		t.Run(name, func(t *testing.T) {
			catalog := verifiedScalarCatalog(t)
			change(t, catalog)
			// Unused annotated imports retain their verification obligations.
			source := `// @koichiro
import cpp {Weighted} from "output";function result():int64{return 0;}`
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog, Koichiro: os.Getenv("KIR_KOICHIRO")})
			if err == nil || len(out) != 0 {
				t.Fatal("invalid scalar borrow import emitted an artifact", err)
			}
		})
	}
}

func mutateVerifiedScalarCatalog(t *testing.T, path string, change func(*outBinding)) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var catalog struct {
		Version   int `json:"version"`
		Libraries []struct {
			Name      string       `json:"name"`
			Functions []outBinding `json:"functions"`
		} `json:"libraries"`
	}
	if err := json.Unmarshal(data, &catalog); err != nil {
		t.Fatal(err)
	}
	change(&catalog.Libraries[0].Functions[0])
	data, err = json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}
