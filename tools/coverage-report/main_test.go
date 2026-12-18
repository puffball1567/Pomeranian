package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUpstreamCompatibilityJSONUsesProductNeutralSchema(t *testing.T) {
	report := coverageReport{UpstreamCompatibilityProgress: collectUpstreamCompatibilityProgress()}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	product, err := json.Marshal(defaultUpstreamProductLabel)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(encoded, []byte(`"upstreamCompatibility"`)) ||
		!bytes.Contains(encoded, append([]byte(`"product":`), product...)) ||
		bytes.Contains(encoded, []byte(`"onsenTamagoProgress"`)) {
		t.Fatalf("upstream compatibility JSON is name-coupled: %s", encoded)
	}
}

func TestDeclaredDifferentialGoStatementCoverage(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	report, err := collectCoverage(root)
	if err != nil {
		t.Fatal(err)
	}
	if report.DeclaredFixtureCount != 39 || len(report.Fixtures) != 39 {
		t.Fatalf("differential fixture count = %d/%d, want 39/39", report.DeclaredFixtureCount, len(report.Fixtures))
	}
	if report.Aggregate.Percent < 90 {
		t.Fatalf("weighted Go statement coverage = %.1f%% (%d/%d), want at least 90%%", report.Aggregate.Percent, report.Aggregate.Covered, report.Aggregate.Total)
	}
	if report.Aggregate.Covered != 1535 || report.Aggregate.Total != 1650 {
		t.Fatalf("differential AST coverage = %d/%d, want stable 1535/1650", report.Aggregate.Covered, report.Aggregate.Total)
	}
	features := report.AcceptedFeatureCoverage
	if features.Declared != 86 || len(acceptedFeatureCatalog) != 86 {
		t.Fatalf("accepted feature denominator = %d/catalog %d, want 86", features.Declared, len(acceptedFeatureCatalog))
	}
	if features.Observed != features.Declared || len(features.Features) != features.Declared {
		t.Fatalf("accepted feature coverage = %d/%d with %d evidence rows, want 86/86", features.Observed, features.Declared, len(features.Features))
	}
	syntax := report.GoSyntaxProgress
	if syntax.Total != 87 || len(go123SyntaxCatalog) != 87 || len(syntax.Capabilities) != 87 {
		t.Fatalf("Go syntax denominator = %d/catalog %d/evidence %d, want 87", syntax.Total, len(go123SyntaxCatalog), len(syntax.Capabilities))
	}
	if syntax.Supported+syntax.Partial+syntax.Unsupported != syntax.Total {
		t.Fatalf("Go syntax status totals do not add up: %+v", syntax)
	}
	if syntax.Supported != 29 || syntax.Partial != 38 || syntax.Unsupported != 20 {
		t.Fatalf("Go syntax progress = %d supported/%d partial/%d unsupported, want 29/38/20", syntax.Supported, syntax.Partial, syntax.Unsupported)
	}
	backends := report.BackendProgress
	if backends.CatalogVersion != backendCatalogVersion || len(backends.Targets) != 2 || backends.Targets[0].Total != 44 || backends.Targets[1].Total != 48 {
		t.Fatal("full coverage report lost separate Go/C++ planned capability denominators")
	}
	encoded, err := json.Marshal(report)
	if err != nil || !bytes.Contains(encoded, []byte(`"backendProgress"`)) {
		t.Fatal("full report omitted backend progress JSON")
	}
	categoryTotal := 0
	for _, category := range syntax.Categories {
		if category.Supported+category.Partial+category.Unsupported != category.Total {
			t.Fatalf("Go syntax category totals do not add up: %+v", category)
		}
		categoryTotal += category.Total
	}
	if categoryTotal != syntax.Total {
		t.Fatalf("Go syntax category denominator = %d, want %d", categoryTotal, syntax.Total)
	}
	upstream := report.UpstreamCompatibilityProgress
	if upstream.Total != 82 || len(upstreamAlignmentCatalog) != 82 || len(upstream.Contracts) != 82 {
		t.Fatalf("upstream contract denominator = %d/catalog %d/evidence %d, want 82", upstream.Total, len(upstreamAlignmentCatalog), len(upstream.Contracts))
	}
	if upstream.Supported+upstream.Partial+upstream.Unsupported != upstream.Total {
		t.Fatalf("upstream alignment status totals do not add up: %+v", upstream)
	}
	if upstream.Supported != 6 || upstream.Partial != 27 || upstream.Unsupported != 49 {
		t.Fatalf("upstream alignment = %d supported/%d partial/%d unsupported, want 6/27/49", upstream.Supported, upstream.Partial, upstream.Unsupported)
	}
	if upstream.Product != defaultUpstreamProductLabel || strings.Join(upstream.GoToolchainFamilies, ",") != "1.23,1.26,1.27" || upstream.ActiveGoToolchain == "" {
		t.Fatalf("upstream Go toolchain matrix = %v, active %q, product %q", upstream.GoToolchainFamilies, upstream.ActiveGoToolchain, upstream.Product)
	}
}

func TestFixtureVetOptOutIsLimitedToIntegerStringSemantics(t *testing.T) {
	var optedOut []string
	for _, fixture := range differentialFixtures {
		if fixture.VetOff {
			optedOut = append(optedOut, fixture.Name)
		}
	}
	if strings.Join(optedOut, ",") != "p0_integer_string" {
		t.Fatalf("fixture vet opt-outs = %v, want only p0_integer_string", optedOut)
	}
}

func TestAcceptedFeatureCatalogHasUniqueIDs(t *testing.T) {
	seen := make(map[string]bool)
	for _, feature := range acceptedFeatureCatalog {
		if feature.ID == "" || feature.Profile == "" || feature.Category == "" || seen[feature.ID] {
			t.Fatalf("invalid or duplicate accepted feature: %+v", feature)
		}
		seen[feature.ID] = true
	}
}

func TestGo123SyntaxCatalogIsCompleteAndUnique(t *testing.T) {
	seen := make(map[string]bool)
	for _, capability := range go123SyntaxCatalog {
		if capability.ID == "" || capability.Category == "" || capability.Scope == "" || seen[capability.ID] {
			t.Fatalf("invalid or duplicate Go syntax capability: %+v", capability)
		}
		if capability.Status != syntaxSupported && capability.Status != syntaxPartial && capability.Status != syntaxUnsupported {
			t.Fatalf("invalid Go syntax status: %+v", capability)
		}
		seen[capability.ID] = true
	}
}

func TestUpstreamAlignmentCatalogIsCompleteAndUnique(t *testing.T) {
	seen := make(map[int]bool)
	for _, contract := range upstreamAlignmentCatalog {
		if contract.Index < 0 || contract.CurrentScope == "" || seen[contract.Index] {
			t.Fatalf("invalid or duplicate upstream contract alignment: %+v", contract)
		}
		if contract.Status != syntaxSupported && contract.Status != syntaxPartial && contract.Status != syntaxUnsupported {
			t.Fatalf("invalid upstream alignment status: %+v", contract)
		}
		seen[contract.Index] = true
	}
	for index := 0; index < 82; index++ {
		if !seen[index] {
			t.Fatalf("upstream contract alignment is missing index %d", index)
		}
	}
}

func TestReadCoverageProfileUsesStatementWeights(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixture.cover")
	content := "mode: set\nexample/a.go:1.1,2.2 3 1\nexample/a.go:3.1,4.2 1 0\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	blocks, err := readCoverageProfile(path)
	if err != nil {
		t.Fatal(err)
	}
	count := countBlocks(blocks)
	if count.Covered != 3 || count.Total != 4 || count.Percent != 75 {
		t.Fatalf("coverage = %+v, want 3/4 (75%%)", count)
	}
}

func TestASTStatementCoverageIgnoresToolchainBlockWeights(t *testing.T) {
	root := t.TempDir()
	source := "package sample\n\nfunc value(flag bool) int {\n\tresult := 1\n\tif flag {\n\t\tresult++\n\t} else {\n\t\tresult--\n\t}\n\treturn result\n}\n"
	if err := os.WriteFile(filepath.Join(root, "sample.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, statements := range []uint64{1, 99} {
		blocks := map[string]profileBlock{
			"sample.go:1.1,20.1": {
				File: "sample.go", StartLine: 1, StartColumn: 1, EndLine: 20, EndColumn: 1,
				Statements: statements, Covered: true,
			},
		}
		coverage, err := countASTStatementCoverage(root, blocks)
		if err != nil {
			t.Fatal(err)
		}
		if coverage.Covered != 5 || coverage.Total != 5 || coverage.Percent != 100 {
			t.Fatalf("AST coverage with block weight %d = %+v, want 5/5", statements, coverage)
		}
	}
}

func TestProductionImplementationBlocksExcludeToolsAndTestdata(t *testing.T) {
	blocks := map[string]profileBlock{
		"compiler":  {File: "github.com/puffball1567/pomeranian/internal/compiler/audit.go"},
		"ownership": {File: "internal/ownership/manifest.go"},
		"kir":       {File: "github.com/puffball1567/pomeranian/kir/ir.go"},
		"fixture":   {File: "github.com/puffball1567/pomeranian/internal/compiler/testdata/fixture.go"},
		"tool":      {File: "github.com/puffball1567/pomeranian/tools/coverage-report/main.go"},
		"test":      {File: "github.com/puffball1567/pomeranian/internal/compiler/compiler_test.go"},
	}
	filtered := productionImplementationBlocks(blocks)
	if len(filtered) != 3 || filtered["compiler"].File == "" || filtered["ownership"].File == "" || filtered["kir"].File == "" {
		t.Fatalf("production implementation blocks = %+v, want compiler and ownership only", filtered)
	}
}

func TestASTStatementCoverageExcludesStructuralSwitchClauses(t *testing.T) {
	root := t.TempDir()
	source := "package sample\n\nfunc value(input int) int {\n\tswitch input {\n\tcase 1:\n\t\treturn 10\n\tdefault:\n\t\treturn 20\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(root, "sample.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	blocks := map[string]profileBlock{
		"sample.go:1.1,20.1": {
			File: "sample.go", StartLine: 1, StartColumn: 1, EndLine: 20, EndColumn: 1,
			Statements: 99, Covered: true,
		},
	}
	coverage, err := countASTStatementCoverage(root, blocks)
	if err != nil {
		t.Fatal(err)
	}
	if coverage.Covered != 3 || coverage.Total != 3 || coverage.Percent != 100 {
		t.Fatalf("switch AST coverage = %+v, want 3/3 without structural case clauses", coverage)
	}
}
