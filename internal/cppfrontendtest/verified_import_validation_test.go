package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendVerifiedImportRejections(t *testing.T) {
	header := string(verifiedHeader(t))
	source := `// @koichiro
import cpp {Sum} from "output";function result():int64{return Sum([1,2,3,4]);}`
	for name, bad := range map[string]string{
		"conditional-header":   "#if 1\n" + header + "\n#endif\n",
		"local-include":        "#include \"other.hpp\"\n" + header,
		"context-dependent":    "// __INCLUDE_LEVEL__ is not supported in the leaf profile\n" + header,
		"unsupported-cpp-cast": strings.Replace(header, "return std::bit_cast<std::int64_t>(total);", "std::free(const_cast<std::int64_t*>(input));return 0;", 1),
		"persistent-storage":   strings.Replace(header, "std::uint64_t total = 0;", "static const std::int64_t* saved; saved=input;std::uint64_t total=0;", 1),
		"unchecked":            strings.Replace(header, "// @koichiro", "", 1),
		"missing-contract":     strings.Replace(header, "// @borrows(input)", "", 1),
		"wrong-parameter":      strings.Replace(header, "// @borrows(input)", "// @borrows(other)", 1),
		"throwing-signature":   strings.Replace(header, "checked_borrow_sum(const std::int64_t* input, std::size_t count) noexcept", "checked_borrow_sum(const std::int64_t* input, std::size_t count)", 1),
		"wrong-count-type":     strings.Replace(header, "const std::int64_t* input, std::size_t count", "const std::int64_t* input, unsigned short count", 1),
		"declared-only": `// @koichiro
#include <cstdint>
#include <cstddef>
// @borrows(input)
std::int64_t checked_borrow_sum(const std::int64_t* input,std::size_t count) noexcept;`,
		"contract-violation": `// @koichiro
#include <cstdint>
#include <cstddef>
#include <cstdlib>
// @borrows(input)
inline std::int64_t checked_borrow_sum(const std::int64_t* input,std::size_t) noexcept{std::free((void*)input);return 0;}`,
	} {
		t.Run(name, func(t *testing.T) {
			catalog := verifiedCatalog(t, []byte(bad), "input")
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog, Koichiro: os.Getenv("KIR_KOICHIRO")})
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "verification") {
				t.Fatal("unchecked native import accepted", err)
			}
			if name == "contract-violation" && !strings.Contains(err.Error(), "BORROW_FREED") {
				t.Fatal("borrow violation did not reach the real checker", err)
			}
		})
	}
	catalog := verifiedCatalog(t, []byte(header), "input")
	for _, options := range []sourcecompiler.Options{
		{Emit: "cpp", CPPBindings: catalog},
		{Emit: "cpp", CPPBindings: catalog, Koichiro: "nonexistent-koichiro"},
		{Emit: "cpp", CPPBindings: verifiedCatalog(t, []byte(header), ""), Koichiro: os.Getenv("KIR_KOICHIRO")},
		{Emit: "cpp", CPPBindings: catalog, Koichiro: os.Getenv("KIR_KOICHIRO"), PointerBits: 64},
	} {
		if out, err := generateCPPImport(t, source, options); err == nil || len(out) != 0 {
			t.Fatal("missing/unsupported verification configuration accepted")
		}
	}
	// A header symlink must not redirect verification outside its catalog root.
	other := filepath.Join(t.TempDir(), "other.hpp")
	if err := os.WriteFile(other, []byte(header), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(filepath.Dir(catalog), "verified_borrow.hpp")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, path); err != nil {
		t.Fatal(err)
	}
	if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog, Koichiro: os.Getenv("KIR_KOICHIRO")}); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "escapes") {
		t.Fatal("header root escape accepted", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if out, err := sourcecompiler.Generate(ctx, sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", CPPBindings: catalog, Koichiro: os.Getenv("KIR_KOICHIRO")}, strings.NewReader(source)); err == nil || len(out) != 0 {
		t.Fatal("cancelled generation accepted")
	}
}
