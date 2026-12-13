package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPSourceProgress(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	p, err := collectCPPSourceProgress(root)
	if err != nil {
		t.Fatal(err)
	}
	if p.Total != 48 || p.Supported != 2 || p.Partial != 46 || p.Unsupported != 0 {
		t.Fatalf("review catalog/count change: %+v", p)
	}
	if p.SupportedPercent != percent(2, 48) || p.ReachPercent != percent(48, 48) {
		t.Fatal("incorrect rates")
	}
	base := backendCatalog("cpp")
	for i, row := range p.Capabilities {
		if row.ID != base[i].ID || row.Goal != base[i].Goal {
			t.Fatal("source/backend denominator drift")
		}
		if row.SourceStatus != row.Status {
			t.Fatal("source connection inconsistent")
		}
		for _, path := range row.Implementation {
			enumDiscoveryDriver := row.ID == "cpp-foreign-functions" &&
				(path == "internal/cppbindings/discovery_enums.go" || path == "internal/cppbindings/automatic_enums.go" ||
					path == "internal/cppbindings/discovery_using_enums.go" || path == "internal/cppbindings/discovery_using_enum_aliases.go" ||
					path == "internal/cppbindings/automatic_enum_identity.go" || path == "internal/cppbindings/discovery_class_signature_types.go" ||
					path == "internal/cppbindings/discovery_using_enum_signatures.go" || path == "internal/cppbindings/discovery_using_enum_overloads.go")
			classDiscoveryDriver := (row.ID == "cpp-foreign-objects" || row.ID == "cpp-foreign-functions") && (path == "internal/cppbindings/discovery_classes.go" || path == "internal/cppbindings/discovery_queries.go" || path == "internal/cppbindings/discovery_query_linkage.go")
			nativeScalarDriver := (row.ID == "cpp-foreign-objects" || row.ID == "cpp-foreign-functions" || row.ID == "floating-point") && (path == "internal/cppbindings/discovery_classes.go" || path == "internal/cppbindings/discovery_generate.go")
			headerDiscoveryDriver := row.ID == "cpp-foreign-functions" && (path == "internal/cppbindings/prelude.go" || path == "internal/cppbindings/discovery_clang.go" || path == "internal/cppbindings/discovery_generate.go" || path == "internal/bindingcli/cli.go" || path == "tools/pomeranian-bindings/main.go") || row.ID == "floating-point" && path == "internal/cppbindings/prelude.go"
			headerDiscoveryDriver = headerDiscoveryDriver || row.ID == "cpp-foreign-functions" &&
				(path == "internal/cppbindings/discovery_using_functions.go" || path == "internal/cppbindings/discovery_using_function_ast.go" ||
					path == "internal/cppbindings/automatic.go")
			scalarConversionDriver := (row.ID == "cpp-foreign-objects" || row.ID == "cpp-foreign-functions") && (path == "internal/cppbindings/discovery_scalar_conversions.go" || path == "internal/cppbindings/discovery_member_lookup.go" || path == "internal/cppbindings/discovery_query_aliases.go" || path == "internal/cppbindings/discovery_reference_results.go")
			nativeStringDriver := (row.ID == "strings" || row.ID == "cpp-foreign-functions" || row.ID == "cpp-foreign-objects") && (path == "internal/cppbindings/discovery_strings.go" || path == "internal/cppbindings/discovery_string_view_references.go")
			nativeArrayDriver := (row.ID == "arrays" || row.ID == "cpp-foreign-functions" || row.ID == "cpp-foreign-objects") && path == "internal/cppbindings/discovery_value_arrays.go"
			nativeSnapshotDriver := (row.ID == "arrays" || row.ID == "floating-point" || row.ID == "cpp-foreign-functions" || row.ID == "cpp-foreign-objects") && path == "internal/cppbindings/discovery_snapshot_arguments.go"
			verifiedImportDriver := row.ID == "cpp-verified-contracts" && (path == "internal/sourcecompiler/driver.go" || path == "internal/sourcecli/cli.go")
			boundedPoolDriver := row.ID == "cpp-bounded-memory" && (path == "internal/sourcecompiler/bounded_boxes.go" || path == "internal/sourcecompiler/driver.go" || path == "internal/sourcecli/cli.go")
			freestandingDriver := (row.ID == "cpp-freestanding" || row.ID == "cpp-bounded-work") &&
				(path == "internal/sourcecompiler/freestanding.go" || path == "internal/sourcecompiler/freestanding_calls.go" || path == "internal/sourcecompiler/freestanding_loops.go" || path == "internal/sourcecompiler/driver.go" || path == "tools/kir-source/main.go")
			freestandingAudit := (row.ID == "cpp-freestanding" || row.ID == "cpp-bounded-work") &&
				(path == "internal/freestandingaudit/audit.go" || path == "internal/freestandingaudit/stack.go" || path == "tools/kir-audit/main.go")
			if !bytes.HasPrefix([]byte(path), []byte("frontend/cpp/")) && !freestandingDriver && !freestandingAudit && !boundedPoolDriver && !verifiedImportDriver && !headerDiscoveryDriver && !classDiscoveryDriver && !nativeScalarDriver && !scalarConversionDriver && !enumDiscoveryDriver && !nativeArrayDriver && !nativeStringDriver && !nativeSnapshotDriver {
				t.Fatal("backend-only implementation credit")
			}
		}
	}
	data, err := formatCPPSourceProgress("json", p)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Version  int                   `json:"catalogVersion"`
		Progress backendTargetProgress `json:"progress"`
	}
	if err = json.Unmarshal(data, &decoded); err != nil || decoded.Version != backendCatalogVersion || decoded.Progress.Total != 48 {
		t.Fatalf("invalid JSON: %v", err)
	}
	markdown, err := formatCPPSourceProgress("markdown", p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(markdown, []byte(cppSourceInventoryNotice)) {
		t.Fatal("source reach must not imply native correspondence reach")
	}
	saved, err := os.ReadFile(filepath.Join(root, "docs/cpp-source-progress.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(markdown, saved) {
		t.Fatal("regenerate docs/cpp-source-progress.md using -cpp-source-only")
	}
	if _, err = formatCPPSourceProgress("unsupported", p); err == nil {
		t.Fatal("accepted invalid format")
	}
}

func TestCPPSourceProgressRejectsBrokenEvidence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	for _, broken := range []string{"path", "test", "duplicate", "remaining"} {
		t.Run(broken, func(t *testing.T) {
			rows := cppSourceCatalog()
			for i := range rows {
				rows[i].SourceStatus = syntaxUnsupported
			}
			switch broken {
			case "path":
				rows[0].Implementation = []string{"../outside.cpp"}
			case "test":
				rows[0].Evidence = []backendEvidence{{"internal/cppfrontendtest/boolean_scope_test.go", "TestMissingEvidence"}}
			case "duplicate":
				rows[1].ID = rows[0].ID
			case "remaining":
				rows[0].Remaining = "not complete"
			}
			if err := validateBackendCatalog(root, rows); err == nil {
				t.Fatal("invalid catalog accepted")
			}
		})
	}
}
