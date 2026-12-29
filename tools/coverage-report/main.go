// Command coverage-report measures the handwritten Go workloads used by the
// Go-to-Nim differential suite and separately reports versioned capability
// checklists. It never reinterprets statement coverage as language coverage.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type fixture struct {
	Name     string
	Profile  string
	TestPkg  string
	CoverPkg string
	VetOff   bool
}

var differentialFixtures = []fixture{
	{Name: "p0_core", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_core"},
	{Name: "p0_freestanding_core", Profile: "P0-freestanding", TestPkg: "./internal/compiler/testdata/p0_freestanding_core"},
	{Name: "p0_freestanding_direct_c", Profile: "P0-freestanding-direct-c", TestPkg: "./internal/compiler/testdata/p0_freestanding_direct_c"},
	{Name: "p0_freestanding_direct_c_bool", Profile: "P0-freestanding-direct-c", TestPkg: "./internal/compiler/testdata/p0_freestanding_direct_c_bool"},
	{Name: "p0_freestanding_direct_c_if", Profile: "P0-freestanding-direct-c", TestPkg: "./internal/compiler/testdata/p0_freestanding_direct_c_if"},
	{Name: "p0_freestanding_direct_c_signed", Profile: "P0-freestanding-direct-c", TestPkg: "./internal/compiler/testdata/p0_freestanding_direct_c_signed"},
	{Name: "p0_freestanding_direct_c_locals", Profile: "P0-freestanding-direct-c", TestPkg: "./internal/compiler/testdata/p0_freestanding_direct_c_locals"},
	{Name: "p0_array_range", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_array_range"},
	{Name: "p0_import", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_import", CoverPkg: "./internal/compiler/testdata/p0_import/..."},
	{Name: "p0_integer_string", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_integer_string", VetOff: true},
	{Name: "p0_iota", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_iota"},
	{Name: "p0_labeled_break", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_labeled_break"},
	{Name: "p0_labeled_continue", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_labeled_continue"},
	{Name: "p0_minmax", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_minmax"},
	{Name: "p0_rune_literal", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_rune_literal"},
	{Name: "p0_scalars", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_scalars"},
	{Name: "p0_switch", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_switch"},
	{Name: "p0_string_range", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_string_range"},
	{Name: "p0_string_index", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_string_index"},
	{Name: "p0_string_len", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_string_len"},
	{Name: "p0_string_slice", Profile: "P0", TestPkg: "./internal/compiler/testdata/p0_string_slice"},
	{Name: "p1_abi", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_abi"},
	{Name: "p1_array_conversion", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_array_conversion"},
	{Name: "p1_array_range", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_array_range"},
	{Name: "p1_bytes", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_bytes"},
	{Name: "p1_byte_slice_string", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_byte_slice_string"},
	{Name: "p1_rune_slice_string", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_rune_slice_string"},
	{Name: "p1_handle", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_handle"},
	{Name: "p1_integer_enum", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_integer_enum", CoverPkg: "./internal/compiler/testdata/p1_integer_enum/..."},
	{Name: "p1_map", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_map"},
	{Name: "p1_named_collections", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_named_collections"},
	{Name: "p1_slice_append", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_append"},
	{Name: "p1_slice_append_spread", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_append_spread"},
	{Name: "p1_slice_append_string", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_append_string"},
	{Name: "p1_slice_copy", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_copy"},
	{Name: "p1_slice_full", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_full"},
	{Name: "p1_slice_literal", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_literal"},
	{Name: "p1_slice_range", Profile: "P1", TestPkg: "./internal/compiler/testdata/p1_slice_range"},
	{Name: "p1_tree", Profile: "P1", TestPkg: "./internal/ownership/testdata/tree"},
}

type coverageCount struct {
	Covered uint64  `json:"coveredStatements"`
	Total   uint64  `json:"totalStatements"`
	Percent float64 `json:"percent"`
}

type fixtureCoverage struct {
	Name    string `json:"name"`
	Profile string `json:"profile"`
	Package string `json:"package"`
	coverageCount
}

type coverageReport struct {
	Metric                        string                        `json:"metric"`
	GoVersion                     string                        `json:"goVersion"`
	DeclaredFixtureCount          int                           `json:"declaredFixtureCount"`
	DifferentialEqualityRun       string                        `json:"differentialEqualityRun"`
	Fixtures                      []fixtureCoverage             `json:"fixtures"`
	Aggregate                     coverageCount                 `json:"aggregate"`
	ImplementationScope           string                        `json:"implementationScope,omitempty"`
	Implementation                *coverageCount                `json:"implementation,omitempty"`
	AcceptedFeatureCoverage       featureCoverage               `json:"acceptedFeatureCoverage"`
	GoSyntaxProgress              syntaxProgress                `json:"goSyntaxProgress"`
	BackendProgress               backendProgress               `json:"backendProgress"`
	UpstreamCompatibilityProgress upstreamCompatibilityProgress `json:"upstreamCompatibility"`
}

func main() {
	format := flag.String("format", "markdown", "output format: markdown or json")
	progressOnly := flag.Bool("progress-only", false, "report capability checklists without executing coverage workloads")
	cppSourceOnly := flag.Bool("cpp-source-only", false, "report the independent C++ source frontend checklist")
	surfaceOnly := flag.Bool("surface-only", false, "report separate C++/Pomeranian low-level and managed API mappings")
	milestones := flag.Bool("surface-milestones", false, "report individual C++ and Pomeranian feature milestones")
	implementationProfile := flag.String("implementation-profile", "", "optional merged Go coverprofile for compiler and ownership implementation")
	upstreamRoot := flag.String("upstream-root", "", "optional upstream product checkout used to verify the aligned compatibility registry")
	upstreamLabel := flag.String("upstream-label", defaultUpstreamProductLabel, "display label for the upstream product")
	legacyOnsenTamagoRoot := flag.String("onsentamago-root", "", "deprecated alias for -upstream-root")
	flag.Parse()
	if *upstreamRoot != "" && *legacyOnsenTamagoRoot != "" && *upstreamRoot != *legacyOnsenTamagoRoot {
		fatal(fmt.Errorf("-upstream-root and -onsentamago-root select different checkouts"))
	}
	if *upstreamRoot == "" {
		*upstreamRoot = *legacyOnsenTamagoRoot
	}
	root, err := moduleRoot()
	if err != nil {
		fatal(err)
	}
	if *surfaceOnly || *milestones {
		if *surfaceOnly && *milestones {
			fatal(fmt.Errorf("select either -surface-only or -surface-milestones"))
		}
		if *cppSourceOnly || *progressOnly || *implementationProfile != "" || *upstreamRoot != "" {
			fatal(fmt.Errorf("surface reports cannot be combined with other collection modes"))
		}
		report, err := collectCPPSurface(root)
		if err != nil {
			fatal(err)
		}
		var output []byte
		if *milestones {
			output, err = formatMilestones(*format, report.Milestones)
		} else {
			output, err = formatCPPSurface(*format, report)
		}
		if err != nil {
			fatal(err)
		}
		fmt.Print(string(output))
		return
	}
	if *cppSourceOnly {
		if *progressOnly || *implementationProfile != "" || *upstreamRoot != "" {
			fatal(fmt.Errorf("-cpp-source-only cannot be combined with other collection modes"))
		}
		progress, err := collectCPPSourceProgress(root)
		if err != nil {
			fatal(err)
		}
		output, err := formatCPPSourceProgress(*format, progress)
		if err != nil {
			fatal(err)
		}
		fmt.Print(string(output))
		return
	}
	if *progressOnly {
		if *implementationProfile != "" || *upstreamRoot != "" {
			fatal(fmt.Errorf("-progress-only cannot be combined with implementation-profile or upstream registry verification"))
		}
		backends, err := collectBackendProgress(root)
		if err != nil {
			fatal(err)
		}
		output, err := formatProgress(*format, collectSyntaxProgress(), backends)
		if err != nil {
			fatal(err)
		}
		fmt.Print(string(output))
		return
	}
	report, err := collectCoverage(root)
	if err != nil {
		fatal(err)
	}
	report.UpstreamCompatibilityProgress.Product = *upstreamLabel
	if *upstreamRoot != "" {
		if err := verifyUpstreamCompatibilityRegistry(*upstreamRoot); err != nil {
			fatal(err)
		}
		report.UpstreamCompatibilityProgress.RegistryVerified = true
	}
	if *implementationProfile != "" {
		blocks, err := readCoverageProfile(*implementationProfile)
		if err != nil {
			fatal(fmt.Errorf("read implementation coverage: %w", err))
		}
		count, err := countASTStatementCoverage(root, productionImplementationBlocks(blocks))
		if err != nil {
			fatal(fmt.Errorf("count implementation AST statements: %w", err))
		}
		report.ImplementationScope = "./internal/compiler, ./internal/ownership, ./kir production statements"
		report.Implementation = &count
	}
	switch *format {
	case "json":
		output, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(output))
	case "markdown":
		printMarkdown(report)
	default:
		fatal(fmt.Errorf("unknown format %q", *format))
	}
}

func productionImplementationBlocks(blocks map[string]profileBlock) map[string]profileBlock {
	result := make(map[string]profileBlock)
	for key, block := range blocks {
		name := filepath.ToSlash(block.File)
		compiler := strings.Contains(name, "/internal/compiler/") || strings.HasPrefix(name, "internal/compiler/")
		ownership := strings.Contains(name, "/internal/ownership/") || strings.HasPrefix(name, "internal/ownership/")
		kir := strings.Contains(name, "/kir/") || strings.HasPrefix(name, "kir/")
		if (!compiler && !ownership && !kir) || strings.Contains(name, "/testdata/") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		result[key] = block
	}
	return result
}

func collectCoverage(root string) (coverageReport, error) {
	backends, err := collectBackendProgress(root)
	if err != nil {
		return coverageReport{}, err
	}
	temp, err := os.MkdirTemp("", "go-to-nim-go-coverage-")
	if err != nil {
		return coverageReport{}, err
	}
	defer os.RemoveAll(temp)
	report := coverageReport{
		Metric:                        "Go AST statement coverage of handwritten differential workloads",
		GoVersion:                     runtime.Version(),
		DeclaredFixtureCount:          len(differentialFixtures),
		DifferentialEqualityRun:       "go test -count=1 -timeout 30m ./...",
		GoSyntaxProgress:              collectSyntaxProgress(),
		BackendProgress:               backends,
		UpstreamCompatibilityProgress: collectUpstreamCompatibilityProgress(),
	}
	aggregate := make(map[string]profileBlock)
	for _, item := range differentialFixtures {
		coverPkg := item.CoverPkg
		if coverPkg == "" {
			coverPkg = item.TestPkg
		}
		profilePath := filepath.Join(temp, item.Name+".cover")
		arguments := []string{"test", "-count=1"}
		if item.VetOff {
			arguments = append(arguments, "-vet=off")
		}
		arguments = append(arguments, "-coverpkg="+coverPkg, "-coverprofile="+profilePath, item.TestPkg)
		command := exec.Command("go", arguments...)
		command.Dir = root
		if output, err := command.CombinedOutput(); err != nil {
			return coverageReport{}, fmt.Errorf("Go coverage fixture %s failed: %w: %s", item.Name, err, output)
		}
		blocks, err := readCoverageProfile(profilePath)
		if err != nil {
			return coverageReport{}, fmt.Errorf("read fixture %s coverage: %w", item.Name, err)
		}
		count, err := countASTStatementCoverage(root, blocks)
		if err != nil {
			return coverageReport{}, fmt.Errorf("count fixture %s AST statements: %w", item.Name, err)
		}
		report.Fixtures = append(report.Fixtures, fixtureCoverage{
			Name: item.Name, Profile: item.Profile, Package: item.TestPkg, coverageCount: count,
		})
		for key, block := range blocks {
			aggregate[key] = block
		}
	}
	sort.Slice(report.Fixtures, func(i, j int) bool { return report.Fixtures[i].Name < report.Fixtures[j].Name })
	report.Aggregate, err = countASTStatementCoverage(root, aggregate)
	if err != nil {
		return coverageReport{}, fmt.Errorf("count aggregate AST statements: %w", err)
	}
	report.AcceptedFeatureCoverage, err = collectFeatureCoverage(root)
	if err != nil {
		return coverageReport{}, err
	}
	return report, nil
}

type profileBlock struct {
	File        string
	StartLine   int
	StartColumn int
	EndLine     int
	EndColumn   int
	Statements  uint64
	Covered     bool
}

func readCoverageProfile(path string) (map[string]profileBlock, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	blocks := make(map[string]profileBlock)
	for index, line := range strings.Split(strings.TrimSpace(string(content)), "\n") {
		if index == 0 {
			if !strings.HasPrefix(line, "mode: ") {
				return nil, fmt.Errorf("missing coverage mode header")
			}
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("invalid coverage line %q", line)
		}
		statements, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid statement count in %q", line)
		}
		counter, err := strconv.ParseUint(fields[2], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid execution count in %q", line)
		}
		file, startLine, startColumn, endLine, endColumn, err := parseProfileRange(fields[0])
		if err != nil {
			return nil, err
		}
		block := blocks[fields[0]]
		block.File = file
		block.StartLine = startLine
		block.StartColumn = startColumn
		block.EndLine = endLine
		block.EndColumn = endColumn
		if statements > block.Statements {
			block.Statements = statements
		}
		block.Covered = block.Covered || counter != 0
		blocks[fields[0]] = block
	}
	return blocks, nil
}

func parseProfileRange(value string) (file string, startLine, startColumn, endLine, endColumn int, err error) {
	colon := strings.LastIndex(value, ":")
	if colon < 0 {
		return "", 0, 0, 0, 0, fmt.Errorf("invalid coverage range %q", value)
	}
	file = value[:colon]
	points := strings.Split(value[colon+1:], ",")
	if len(points) != 2 {
		return "", 0, 0, 0, 0, fmt.Errorf("invalid coverage range %q", value)
	}
	parsePoint := func(point string) (int, int, error) {
		parts := strings.Split(point, ".")
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("invalid coverage position %q", point)
		}
		line, lineErr := strconv.Atoi(parts[0])
		column, columnErr := strconv.Atoi(parts[1])
		if lineErr != nil || columnErr != nil {
			return 0, 0, fmt.Errorf("invalid coverage position %q", point)
		}
		return line, column, nil
	}
	startLine, startColumn, err = parsePoint(points[0])
	if err != nil {
		return "", 0, 0, 0, 0, err
	}
	endLine, endColumn, err = parsePoint(points[1])
	return
}

func countBlocks(blocks map[string]profileBlock) coverageCount {
	var result coverageCount
	for _, block := range blocks {
		result.Total += block.Statements
		if block.Covered {
			result.Covered += block.Statements
		}
	}
	if result.Total != 0 {
		result.Percent = float64(result.Covered) * 100 / float64(result.Total)
	}
	return result
}

func printMarkdown(report coverageReport) {
	fmt.Printf("Go version: `%s`\n\n", report.GoVersion)
	upstream := report.UpstreamCompatibilityProgress
	label := upstream.Product
	if label == "" {
		label = "Upstream product"
	}
	fmt.Printf("%s Go-contract alignment: **%d supported + %d partial / %d total = %.1f%% implemented reach**; %d unsupported. Fully supported contracts alone are **%.1f%%**.\n", label, upstream.Supported, upstream.Partial, upstream.Total, upstream.ReachPercent, upstream.Unsupported, upstream.SupportedPercent)
	fmt.Printf("%s Go toolchain matrix: **%s**; active report run: **%s**.\n", label, strings.Join(upstream.GoToolchainFamilies, ", "), upstream.ActiveGoToolchain)
	if upstream.RegistryVerified {
		fmt.Printf("%s compatibility registry snapshot: **verified**.\n", label)
	}
	fmt.Println()
	fmt.Println("| Fixture | Profile | Covered AST statements | Total AST statements | Coverage |")
	fmt.Println("| --- | --- | ---: | ---: | ---: |")
	for _, item := range report.Fixtures {
		fmt.Printf("| `%s` | %s | %d | %d | %.1f%% |\n", item.Name, item.Profile, item.Covered, item.Total, item.Percent)
	}
	fmt.Printf("| **AST-statement aggregate** | P0 + freestanding + P1 | **%d** | **%d** | **%.1f%%** |\n", report.Aggregate.Covered, report.Aggregate.Total, report.Aggregate.Percent)
	fmt.Printf("\nDeclared differential fixture set: **%d**. Generated-Nim equality is verified separately by `%s`.\n", report.DeclaredFixtureCount, report.DifferentialEqualityRun)
	features := report.AcceptedFeatureCoverage
	fmt.Printf("\nObserved accepted-feature catalog: **%d/%d = %.1f%%**. This denominator is the project-declared P0/P1 catalog, not the complete Go language.\n", features.Observed, features.Declared, features.Percent)
	var missing []string
	for _, feature := range features.Features {
		if !feature.Observed {
			missing = append(missing, feature.ID)
		}
	}
	if len(missing) != 0 {
		fmt.Printf("Unobserved accepted features: `%s`.\n", strings.Join(missing, "`, `"))
	}
	syntax := report.GoSyntaxProgress
	fmt.Printf("\nGo 1.23 syntax progress: **%d supported + %d partial / %d total = %.1f%% implemented reach**; %d unsupported. Fully supported families alone are **%.1f%%**.\n", syntax.Supported, syntax.Partial, syntax.Total, syntax.ReachPercent, syntax.Unsupported, syntax.SupportedPercent)
	fmt.Printf("\nKIR planned-capability progress (not Go/C++ whole-language coverage):\n\n%s\nFull checklist: docs/backend-progress.md; evidence references are not a new test-run claim.\n", backendSummaryMarkdown(report.BackendProgress))
	if report.Implementation != nil {
		fmt.Printf("\nImplementation coverage (`%s`): **%d/%d AST statements = %.1f%%**.\n", report.ImplementationScope, report.Implementation.Covered, report.Implementation.Total, report.Implementation.Percent)
	}
}

func moduleRoot() (string, error) {
	current, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for directory := current; ; directory = filepath.Dir(directory) {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", fmt.Errorf("go.mod was not found")
		}
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
