package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCPPSurfaceCorrespondence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != 14 || len(r.Rows) != 121 || len(r.Summary) != 2 || r.Fingerprint != "1befe2297a99a09f8be5d524624d8924dd32af6b3288e94a9089d9a107822916" {
		t.Fatal("review versioned correspondence denominator change", r.Version, len(r.Rows), r.Summary, r.Fingerprint)
	}
	if r.Summary[0] != (cppSurfaceSummary{Layer: "low-level", Supported: 6, Partial: 38, Unsupported: 58}) || r.Summary[1] != (cppSurfaceSummary{Layer: "high-level", Partial: 19}) {
		t.Fatal("review scope/status change", r.Summary)
	}
	if r.SourcePlan != (cppSourcePlanSummary{Inventory: "cpp-source-capability-plan", CatalogVersion: 2, Total: 48, Usable: 48, Supported: 2, Partial: 46}) {
		t.Fatal("source plan must retain its own reach denominator", r.SourcePlan)
	}
	if len(r.Excluded) != 3 || len(r.Unenumerated) != 1 {
		t.Fatal("language/runtime boundary missing")
	}
	previous := r.PreviousCatalog
	if previous == nil || previous.Version != 13 || previous.Total != 56 {
		t.Fatal("missing correspondence comparison baseline", previous)
	}
	if previous.Summary[0] != (cppSurfaceSummary{Layer: "low-level", Supported: 6, Partial: 31}) || cppSurfaceFingerprint(r.Rows[:previous.Total]) != previous.Fingerprint {
		t.Fatal("standards expansion altered version 13 goals")
	}
	v12 := cppSurfaceVersion12Baseline()
	version12Rows := slices.Clone(r.Rows[:v12.Total])
	for i, row := range version12Rows {
		if row.ID == "inheritance" {
			if row.Status != syntaxPartial || len(row.Evidence) < 2 {
				t.Fatal("inheritance requires execution and rejection evidence")
			}
			version12Rows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(version12Rows) != v12.Fingerprint {
		t.Fatal("inheritance syntax changed unrelated version 12 goals")
	}
	version11Rows := slices.Clone(version12Rows)
	for i, row := range version11Rows {
		if row.ID == "destructors" {
			if row.Status != syntaxPartial || len(row.Evidence) < 2 {
				t.Fatal("scoped destructors require execution and rejection evidence")
			}
			version11Rows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(version11Rows) != cppSurfaceVersion11Baseline().Fingerprint {
		t.Fatal("destructor syntax changed unrelated version 11 goals")
	}
	version10Rows := slices.Clone(version11Rows)
	for i, row := range version10Rows {
		if row.ID != "references" && row.ID != "raw-pointers" {
			continue
		}
		if row.Status != syntaxPartial || row.Layer != "low-level" || len(row.Evidence) < 3 {
			t.Fatal("native local aliases require execution, gate and rejection evidence", row.ID)
		}
		version10Rows[i].Source = "Not specified"
		if row.ID == "references" {
			version10Rows[i].Source += "; managed Ref<T> is not general C++ reference syntax"
		}
	}
	if cppSurfaceFingerprint(version10Rows) != cppSurfaceVersion10Baseline().Fingerprint {
		t.Fatal("local alias spellings changed unrelated version 10 goals")
	}
	version9Rows := slices.Clone(version10Rows)
	for i, row := range version9Rows {
		switch row.ID {
		case "native-contracts":
			version9Rows[i].Source = strings.Replace(row.Source, "@koichiro", "@kenbi", 1)
		case "raw-pointers":
			version9Rows[i].Acceptance = strings.Replace(row.Acceptance, "Koichiro", "Kenbi", 1)
		}
	}
	if cppSurfaceFingerprint(version9Rows) != cppSurfaceVersion9Baseline().Fingerprint {
		t.Fatal("checker rename altered the version 9 goal inventory")
	}
	version8Rows := slices.Clone(version9Rows)
	for i := range version8Rows {
		if version8Rows[i].ID == "fixed-arrays" {
			version8Rows[i].Source = "[N]T; literals; checked indexing and value copies"
		}
	}
	if cppSurfaceFingerprint(version8Rows) != cppSurfaceVersion8Baseline().Fingerprint {
		t.Fatal("postfix spelling changed unrelated version 8 goals")
	}
	version7 := cppSurfaceVersion7Baseline()
	priorRows := make([]cppSurfaceRow, 0, version7.Total)
	for _, row := range version8Rows {
		switch row.ID {
		case "tagged-unions":
			if row.Layer != "high-level" || row.Status != syntaxPartial || len(row.Evidence) == 0 {
				t.Fatal("tagged union requires independent high-level evidence", row)
			}
			continue
		case "unions":
			if row.Layer != "low-level" || row.Status != syntaxPartial ||
				!slices.Contains(row.Evidence, backendEvidence{"internal/cppfrontendtest/native_union_members_test.go", "TestCPPFrontendNativeUnionMembers"}) ||
				!slices.Contains(row.Evidence, backendEvidence{"internal/cppfrontendtest/native_union_alignment_test.go", "TestCPPFrontendNativeUnionAlignment"}) {
				t.Fatal("native union requires direct low-level evidence", row)
			}
			row.Source = "Union<A, B>; unionFirst<A, B>(value); unionReadFirst(value)"
		}
		priorRows = append(priorRows, row)
	}
	if cppSurfaceFingerprint(priorRows) != version7.Fingerprint {
		t.Fatal("union reclassification changed unrelated version 7 goals")
	}
	for i := range priorRows {
		if priorRows[i].ID == "unions" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion6Baseline().Fingerprint {
		t.Fatal("union spelling changed unrelated version 6 goals")
	}
	for i := range priorRows {
		if priorRows[i].ID == "mmio" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion5Baseline().Fingerprint {
		t.Fatal("MMIO spelling changed unrelated version 5 goals")
	}
	for i := range priorRows {
		if priorRows[i].ID == "atomics" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion4Baseline().Fingerprint {
		t.Fatal("atomic spelling changed unrelated version 4 goals")
	}
	for i := range priorRows {
		if priorRows[i].ID == "namespaces" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion3Baseline().Fingerprint {
		t.Fatal("namespace spelling changed unrelated version 3 goals")
	}
	for i := range priorRows {
		if priorRows[i].ID == "operator-overloads" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion2Baseline().Fingerprint {
		t.Fatal("historical version 2 denominator changed")
	}
	for i := range priorRows {
		if priorRows[i].ID == "enums" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion1Baseline().Fingerprint {
		t.Fatal("historical version 1 denominator changed")
	}
	if v12.Summary[0] != (cppSurfaceSummary{Layer: "low-level", Supported: 6, Partial: 30, Unsupported: 1}) {
		t.Fatal("incorrect version 12 baseline", v12.Summary)
	}

	for _, scope := range r.Excluded {
		if bytes.Contains([]byte(scope), []byte("C++")) {
			t.Fatal("C++ inventory gap misclassified as an excluded language capability")
		}
	}
	data, err := formatCPPSurface("json", r)
	if err != nil {
		t.Fatal(err)
	}
	var decoded cppSurfaceReport
	if err := json.Unmarshal(data, &decoded); err != nil || cppSurfaceFingerprint(decoded.Rows) != r.Fingerprint || len(decoded.Excluded) != 3 || len(decoded.Unenumerated) != 1 || decoded.SourcePlan != r.SourcePlan || decoded.PreviousCatalog == nil || decoded.PreviousCatalog.Fingerprint != previous.Fingerprint {
		t.Fatal("surface JSON lost semantic goals", err)
	}
	// Progress and evidence can improve without redefining the completed goal.
	changed := append([]cppSurfaceRow(nil), r.Rows...)
	changed[0].Status, changed[0].CurrentScope, changed[0].Evidence = syntaxPartial, "new evidence", nil
	if cppSurfaceFingerprint(changed) != r.Fingerprint {
		t.Fatal("status/evidence changed the denominator")
	}
	changed[0].Acceptance += "changed goal"
	if cppSurfaceFingerprint(changed) == r.Fingerprint {
		t.Fatal("semantic goal change did not alter fingerprint")
	}
	markdown, err := formatCPPSurface("markdown", r)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(root, "docs/cpp-pomeranian-correspondence.md"))
	if err != nil || !bytes.Equal(markdown, saved) {
		t.Fatal("regenerate docs/cpp-pomeranian-correspondence.md using -surface-only", err)
	}
	if bytes.Contains(markdown, []byte("%")) || !bytes.Contains(markdown, []byte("Node.js/npm")) {
		t.Fatal("invented aggregate percentage or missing npm exclusion")
	}
	for _, required := range []string{
		"Original source capability plan", "48 / 48 | 2 | 46 | 0",
		"Selected C/C++ correspondence: low-level", "44 / 102 | 6 | 38 | 58",
		"Selected C/C++ correspondence: high-level", "19 / 19 | 0 | 19 | 0",
		"The two inventories measure different goals",
	} {
		if !bytes.Contains(markdown, []byte(required)) {
			t.Fatal("ambiguous progress inventory", required)
		}
	}
	if _, err := formatCPPSurface("unknown", r); err == nil {
		t.Fatal("unsupported format accepted")
	}
}

func TestCPPSurfaceRejectsUnfoundedMappings(t *testing.T) {
	root, _ := moduleRoot()
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func([]cppSurfaceRow){
		"layer":            func(rows []cppSurfaceRow) { rows[0].Layer = "unknown" },
		"duplicate":        func(rows []cppSurfaceRow) { rows[1].ID = rows[0].ID },
		"target":           func(rows []cppSurfaceRow) { rows[0].Acceptance = "" },
		"source spelling":  func(rows []cppSurfaceRow) { rows[0].Source = "" },
		"missing evidence": func(rows []cppSurfaceRow) { rows[0].Evidence = nil },
		"retained bridge credit": func(rows []cppSurfaceRow) {
			rows[0].Evidence = []backendEvidence{{"integration/kinmokusei/bridge_test.go", "TestSourceBridgeNativeDifferential"}}
		},
		"missing declaration": func(rows []cppSurfaceRow) {
			rows[0].Evidence = []backendEvidence{{"internal/cppfrontendtest/boolean_scope_test.go", "TestMissingDeclaration"}}
		},
		"unsupported complete": func(rows []cppSurfaceRow) { rows[0].Status = syntaxUnsupported },
	} {
		t.Run(name, func(t *testing.T) {
			rows := append([]cppSurfaceRow(nil), r.Rows...)
			change(rows)
			if validateCPPSurface(root, rows) == nil {
				t.Fatal("unfounded mapping accepted")
			}
		})
	}
}
