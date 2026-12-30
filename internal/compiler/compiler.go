// Package compiler provides Go-source translation for development and compatibility tests.
package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/puffball1567/pomeranian/internal/ownership"
	kinir "github.com/puffball1567/pomeranian/kir"
)

// Diagnostic is a source error produced before Nim code generation.
type Diagnostic struct {
	Position token.Position `json:"position"`
	Reason   string         `json:"reason"`
}

func (d Diagnostic) Error() string {
	if d.Position.IsValid() {
		return fmt.Sprintf("%s:%d:%d: %s", d.Position.Filename, d.Position.Line, d.Position.Column, d.Reason)
	}
	return d.Reason
}

// Report records the checked profile and target of one translation.
type Report struct {
	Profile           string                 `json:"profile"`
	GoSemantics       string                 `json:"goSemantics"`
	NimTarget         string                 `json:"nimTarget,omitempty"`
	SourcePreparation string                 `json:"sourcePreparation,omitempty"`
	HostTarget        string                 `json:"hostTarget"`
	Package           string                 `json:"package"`
	SourceFiles       []string               `json:"sourceFiles"`
	AcceptedTypes     []string               `json:"acceptedTypes"`
	Imports           []string               `json:"imports,omitempty"`
	Mappings          []string               `json:"acceptedMappings"`
	Rejected          []string               `json:"rejectedFeatures"`
	OwnershipEdges    []string               `json:"ownershipEdges"`
	OwnershipDepth    uint64                 `json:"maxOwnershipDepth,omitempty"`
	ABIExports        []string               `json:"abiExports,omitempty"`
	ABIWorkBounds     []ABIWorkBound         `json:"abiWorkBounds,omitempty"`
	WorkBounds        []FunctionWorkBound    `json:"workBounds,omitempty"`
	FreestandingABI   *FreestandingABIEntry  `json:"freestandingABI,omitempty"`
	FreestandingIR    *FreestandingIRSummary `json:"freestandingIR,omitempty"`
	KIR               *kinir.Summary         `json:"kir,omitempty"`
}

// Result contains generated artifacts that do not require invoking Nim.
type Result struct {
	NimSource       []byte
	ProfileJSON     []byte
	ABIManifest     []byte
	CHeader         []byte
	GoFacade        []byte
	FreestandingIR  []byte
	FreestandingC   []byte
	KIR             []byte
	FreestandingCPP []byte
}

type sourcePackage struct {
	dir   string
	pkg   *types.Package
	files []*ast.File
	info  *types.Info
}

type packageLoader struct {
	fset          *token.FileSet
	moduleRoot    string
	modulePath    string
	goVersion     string
	loaded        map[string]*sourcePackage
	loading       map[string]bool
	order         []*sourcePackage
	diagnostics   []Diagnostic
	rootDir       string
	manifest      *ownership.Manifest
	ownership     ownership.Report
	workBounds    []FunctionWorkBound
	workCosts     map[*types.Func]uint64
	targetProfile *TargetProfile
}

// CompileDir parses, type-checks, audits, and translates one P0 or
// manifest-enabled P1 package and its same-module P0 dependencies.
func CompileDir(dir string) (Result, []Diagnostic) {
	return compileDir(dir, nil)
}

func compileDir(dir string, targetProfile *TargetProfile) (Result, []Diagnostic) {
	return compileDirWithOutput(dir, targetProfile, sourceOutputNim)
}

// Source-output selection occurs after common checking/auditing. The direct
// KIR route must also pass KIR validation; it does not use Nim emission as a
// substitute backend validator. The legacy public CompileDir remains Nim-based.
type sourceOutput uint8

const (
	sourceOutputNim sourceOutput = iota
	sourceOutputKIR
)

func compileDirWithOutput(dir string, targetProfile *TargetProfile, output sourceOutput) (Result, []Diagnostic) {
	if output != sourceOutputNim && output != sourceOutputKIR {
		return Result{}, []Diagnostic{{Reason: "unknown source output"}}
	}
	if output == sourceOutputKIR && (targetProfile == nil || targetProfile.effectiveRuntimeContract().Model != "freestanding") {
		return Result{}, []Diagnostic{{Reason: "direct KIR source preparation requires a freestanding target profile"}}
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return Result{}, []Diagnostic{{Reason: err.Error()}}
	}
	moduleRoot, modulePath, goVersion, err := findModule(absDir)
	if err != nil {
		return Result{}, []Diagnostic{{Reason: err.Error()}}
	}
	var manifest *ownership.Manifest
	manifestPath := filepath.Join(absDir, "ownership.json")
	if _, statErr := os.Stat(manifestPath); statErr == nil {
		loadedManifest, loadErr := ownership.LoadManifest(manifestPath)
		if loadErr != nil {
			return Result{}, []Diagnostic{{Reason: loadErr.Error()}}
		}
		manifest = &loadedManifest
	} else if !os.IsNotExist(statErr) {
		return Result{}, []Diagnostic{{Reason: statErr.Error()}}
	}
	loader := &packageLoader{
		fset:          token.NewFileSet(),
		moduleRoot:    moduleRoot,
		modulePath:    modulePath,
		goVersion:     goVersion,
		loaded:        make(map[string]*sourcePackage),
		loading:       make(map[string]bool),
		workCosts:     make(map[*types.Func]uint64),
		rootDir:       absDir,
		manifest:      manifest,
		targetProfile: targetProfile,
	}
	root, err := loader.loadPackage("", absDir)
	if err != nil || len(loader.diagnostics) != 0 {
		return Result{}, sortDiagnostics(loader.diagnostics)
	}
	freestanding := targetProfile != nil && targetProfile.effectiveRuntimeContract().Model == "freestanding"
	if freestanding {
		freestandingDiagnostics := auditFreestandingCore(loader.fset, loader.order, root.pkg, manifest)
		if len(freestandingDiagnostics) != 0 {
			return Result{}, sortDiagnostics(freestandingDiagnostics)
		}
	}
	var freestandingIR []byte
	var freestandingIRSummary *FreestandingIRSummary
	var encodedKIR []byte
	var kirSummary *kinir.Summary
	if freestanding {
		module, irErr := lowerFreestandingIR(root, root.pkg)
		if irErr != nil {
			return Result{}, []Diagnostic{{Reason: irErr.Error()}}
		}
		encoded, summary, irErr := encodeFreestandingIR(module)
		if irErr != nil {
			return Result{}, []Diagnostic{{Reason: fmt.Sprintf("encode freestanding IR: %v", irErr)}}
		}
		freestandingIR = encoded
		freestandingIRSummary = &summary
		// The KIR path is a scalar executable slice. Existing aggregate-capable Nim
		// builds retain their prior path until the KIR aggregate model lands.
		loweredKIR, kirErr := lowerKIR(module)
		if kirErr != nil && output == sourceOutputKIR {
			return Result{}, []Diagnostic{{Reason: fmt.Sprintf("direct-C++ backend requires source accepted by the KIR scalar profile: %v", kirErr)}}
		}
		if kirErr == nil {
			var summaryValue kinir.Summary
			encodedKIR, summaryValue, kirErr = kinir.Encode(loweredKIR)
			if kirErr != nil {
				return Result{}, []Diagnostic{{Reason: fmt.Sprintf("encode KIR: %v", kirErr)}}
			}
			kirSummary = &summaryValue
		}
	}
	abiWorkBounds, abiWorkDiagnostics := targetABIWorkBounds(root.pkg, manifest, targetProfile, loader.workCosts)
	if len(abiWorkDiagnostics) != 0 {
		return Result{}, sortDiagnostics(abiWorkDiagnostics)
	}

	var nim []byte
	if output == sourceOutputNim {
		var emitDiagnostics []Diagnostic
		nim, emitDiagnostics = emitPackages(loader.fset, loader.order, root.pkg, manifest, targetProfile, goVersion)
		if len(emitDiagnostics) != 0 {
			return Result{}, sortDiagnostics(emitDiagnostics)
		}
	}
	abiManifest, cHeader, goFacade, abiErr := generateABIArtifacts(root.pkg, manifest)
	if abiErr != nil {
		return Result{}, []Diagnostic{{Reason: fmt.Sprintf("generate C ABI artifacts: %v", abiErr)}}
	}
	var sourceFiles []string
	var imports []string
	for _, unit := range loader.order {
		if unit != root {
			imports = append(imports, unit.pkg.Path())
		}
		for _, file := range unit.files {
			path := loader.fset.Position(file.Pos()).Filename
			relative, relErr := filepath.Rel(moduleRoot, path)
			if relErr != nil {
				relative = filepath.Base(path)
			}
			sourceFiles = append(sourceFiles, filepath.ToSlash(relative))
		}
	}
	profile := "P0"
	var ownershipEdges []string
	var abiExports []string
	acceptedTypes := []string{"bool", "fixed-width integers", "float32", "float64", "string", "fixed arrays", "value structs"}
	mappings := []string{"P0 declarations", "P0 value types", "P0 expressions", "P0 structured control flow", "P0 value switches and fallthrough", "P0 labeled break and continue for loops and ranges, plus labeled switch break", "same-module P0 imports", "noncapturing local function literals"}
	rejected := []string{
		"machine-width integers", "pointers", "slices", "maps", "interfaces", "general function values", "capturing closures",
		"variadics", "generics", "nil", "defer", "panic/recover", "goroutines", "channels", "select", "range",
		"type switches", "non-control labels", "goto", "unsafe/reflection/cgo", "build tags", "assembly", "external and standard-library imports",
	}
	if manifest != nil {
		profile = "P1"
		acceptedTypes = append(acceptedTypes, "manifest-owned pointers", "manifest-weak pointers", "policy-annotated byte slices", "policy-annotated maps with scalar or fixed-array keys and scalar values")
		mappings = append(mappings, "P1 new allocation", "P1 owned/weak fields", "P1 borrow/transfer calls", "WeakID adapters", "P1 byte-slice alias/copy and two/three-index slicing adapters", "P1 byte-slice composite literals", "P1 overlap-safe byte-slice built-in copy", "P1 byte-element, overlap-safe slice-spread, and raw-byte string-spread append with bounded growth", "P1 bounded-map alias/copy adapters", "P1 fixed-array, byte-slice, and read-only bounded-map range")
		rejected = []string{
			"machine-width integers", "unannotated pointers", "strong ownership cycles", "address taking", "non-byte slices", "unsupported map key/value types",
			"interfaces", "general function values", "capturing closures", "variadics", "generics", "defer", "panic/recover", "goroutines",
			"channels", "select", "mutating map range", "unsupported range element/index forms", "type switches", "non-control labels", "goto", "unsafe/reflection/cgo", "build tags", "assembly",
			"external and standard-library imports", "managed-reference C ABI exports",
		}
		for _, edge := range loader.ownership.Edges {
			ownershipEdges = append(ownershipEdges, fmt.Sprintf("%s.%s -> %s (%s)", edge.From, edge.Field, edge.To, edge.Policy))
		}
		hasValueExports := false
		for name, rule := range manifest.Functions {
			if rule.Export != nil {
				abiExports = append(abiExports, fmt.Sprintf("%s -> %s", name, rule.Export.Name))
				function := lookupManifestFunction(root.pkg, name)
				signature := function.Type().(*types.Signature)
				hasValueExports = signature.Recv() == nil &&
					(signature.Results().Len() == 0 || pointerNamed(signature.Results().At(0).Type()) == nil) || hasValueExports
			}
		}
		hasOpaqueExports := false
		for name, rule := range manifest.Types {
			if rule.Export != nil {
				hasOpaqueExports = true
				abiExports = append(abiExports, fmt.Sprintf("%s release -> %s", name, rule.Export.Release))
			}
		}
		sort.Strings(abiExports)
		if hasValueExports {
			mappings = append(mappings, "C ABI value-copy exports")
		}
		if hasOpaqueExports {
			mappings = append(mappings, "C ABI generation-checked opaque handles", "C ABI status/out adapters")
		}
	}
	if freestanding {
		profile = "P0-freestanding"
		acceptedTypes = []string{"bool", "fixed-width integers", "fixed arrays", "value structs"}
		mappings = []string{"runtime-free scalar declarations", "runtime-free scalar expressions", "Go-compatible fixed-width division and remainder", "Go-compatible fixed-width shifts", "bounded structured control flow", "fixed-array and value-struct operations", "backend-neutral typed IR snapshot", "external-startup object emission"}
		rejected = []string{"managed ownership", "strings", "floating point", "dynamic array indexes", "package variables", "methods", "multiple results", "init and main", "imports", "function literals", "unsupported runtime failure paths"}
	}
	var freestandingABI *FreestandingABIEntry
	if freestanding {
		entry, abiErr := makeFreestandingABIEntry(root.pkg)
		if abiErr != nil {
			return Result{}, []Diagnostic{{Reason: abiErr.Error()}}
		}
		freestandingABI = &entry
		if freestandingIRSummary == nil || freestandingIRSummary.EntrySymbol != entry.Symbol {
			return Result{}, []Diagnostic{{Reason: "freestanding IR and ABI entry symbols do not match"}}
		}
	}
	sort.Slice(loader.workBounds, func(i, j int) bool {
		return loader.workBounds[i].Function < loader.workBounds[j].Function
	})
	nimTarget := "2.2 --mm:arc"
	hostTarget := "linux/amd64"
	if freestanding {
		nimTarget = "2.2 --mm:none --os:standalone"
		hostTarget = "standalone/amd64"
	}
	report := Report{
		Profile:         profile,
		GoSemantics:     goVersion,
		NimTarget:       nimTarget,
		HostTarget:      hostTarget,
		Package:         root.pkg.Name(),
		SourceFiles:     sourceFiles,
		AcceptedTypes:   acceptedTypes,
		Imports:         imports,
		Mappings:        mappings,
		Rejected:        rejected,
		OwnershipEdges:  ownershipEdges,
		OwnershipDepth:  loader.ownership.MaxOwnedDepth,
		ABIExports:      abiExports,
		ABIWorkBounds:   abiWorkBounds,
		WorkBounds:      loader.workBounds,
		FreestandingABI: freestandingABI,
		FreestandingIR:  freestandingIRSummary,
		KIR:             kirSummary,
	}
	if output == sourceOutputKIR {
		report.NimTarget = ""
		report.SourcePreparation = "checked-go-to-kir"
	}
	profileJSON, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return Result{}, []Diagnostic{{Reason: err.Error()}}
	}
	profileJSON = append(profileJSON, '\n')
	return Result{NimSource: nim, ProfileJSON: profileJSON, ABIManifest: abiManifest, CHeader: cHeader, GoFacade: goFacade, FreestandingIR: freestandingIR, KIR: encodedKIR}, nil
}

func (loader *packageLoader) Import(path string) (*types.Package, error) {
	if loaded := loader.loaded[path]; loaded != nil {
		return loaded.pkg, nil
	}
	if path != loader.modulePath && !strings.HasPrefix(path, loader.modulePath+"/") {
		return nil, fmt.Errorf("import %q is outside the current P0 module", path)
	}
	relative := strings.TrimPrefix(path, loader.modulePath)
	relative = strings.TrimPrefix(relative, "/")
	dir := filepath.Join(loader.moduleRoot, filepath.FromSlash(relative))
	rel, err := filepath.Rel(loader.moduleRoot, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, fmt.Errorf("import %q escapes the current P0 module", path)
	}
	unit, err := loader.loadPackage(path, dir)
	if err != nil {
		return nil, err
	}
	return unit.pkg, nil
}

func (loader *packageLoader) loadPackage(importPath, dir string) (*sourcePackage, error) {
	key := importPath
	if key == "" {
		key = "<root>"
	}
	if unit := loader.loaded[key]; unit != nil {
		return unit, nil
	}
	if loader.loading[key] {
		return nil, fmt.Errorf("P0 import cycle involving %q", importPath)
	}
	loader.loading[key] = true
	defer delete(loader.loading, key)

	entries, err := os.ReadDir(dir)
	if err != nil {
		loader.diagnostics = append(loader.diagnostics, Diagnostic{Reason: err.Error()})
		return nil, err
	}
	var files []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && (strings.HasSuffix(name, ".s") || strings.HasSuffix(name, ".S")) {
			loader.diagnostics = append(loader.diagnostics, Diagnostic{
				Position: token.Position{Filename: filepath.Join(dir, name), Line: 1, Column: 1},
				Reason:   "assembly files are outside P0",
			})
			continue
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, parseErr := parser.ParseFile(loader.fset, filepath.Join(dir, name), nil, parser.AllErrors|parser.ParseComments)
		if parseErr != nil {
			loader.diagnostics = append(loader.diagnostics, parseDiagnostics(parseErr)...)
			continue
		}
		files = append(files, file)
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if strings.HasPrefix(comment.Text, "//go:build") || strings.HasPrefix(comment.Text, "// +build") {
					loader.diagnostics = append(loader.diagnostics, diagnosticAt(loader.fset, comment.Pos(), "build tags are outside P0"))
				}
			}
		}
	}
	if len(files) == 0 {
		if len(loader.diagnostics) == 0 {
			loader.diagnostics = append(loader.diagnostics, Diagnostic{Reason: fmt.Sprintf("no Go source files found in %s", dir)})
		}
		return nil, fmt.Errorf("no Go source files")
	}
	pkgName := files[0].Name.Name
	for _, file := range files[1:] {
		if file.Name.Name != pkgName {
			loader.diagnostics = append(loader.diagnostics, diagnosticAt(loader.fset, file.Name.Pos(), "directory contains multiple Go packages"))
		}
	}
	for _, file := range files {
		for _, spec := range file.Imports {
			path, unquoteErr := strconv.Unquote(spec.Path.Value)
			if unquoteErr != nil {
				loader.diagnostics = append(loader.diagnostics, diagnosticAt(loader.fset, spec.Pos(), "invalid import path"))
				continue
			}
			if spec.Name != nil && (spec.Name.Name == "." || spec.Name.Name == "_") {
				loader.diagnostics = append(loader.diagnostics, diagnosticAt(loader.fset, spec.Pos(), "dot and blank imports are outside P0"))
			}
			if path != loader.modulePath && !strings.HasPrefix(path, loader.modulePath+"/") {
				loader.diagnostics = append(loader.diagnostics, diagnosticAt(loader.fset, spec.Pos(), fmt.Sprintf("import %q is outside the current P0 module", path)))
			}
		}
	}
	if len(loader.diagnostics) != 0 {
		return nil, fmt.Errorf("package audit failed")
	}

	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
	}
	checkPath := importPath
	if checkPath == "" {
		checkPath = pkgName
	}
	conf := types.Config{
		GoVersion: "go" + loader.goVersion,
		Sizes:     types.SizesFor("gc", "amd64"),
		Importer:  loader,
		Error: func(typeErr error) {
			if typed, ok := typeErr.(types.Error); ok {
				loader.diagnostics = append(loader.diagnostics, Diagnostic{Position: loader.fset.Position(typed.Pos), Reason: typed.Msg})
				return
			}
			loader.diagnostics = append(loader.diagnostics, Diagnostic{Reason: typeErr.Error()})
		},
	}
	pkg, checkErr := conf.Check(checkPath, loader.fset, files, info)
	if checkErr != nil || len(loader.diagnostics) != 0 {
		return nil, fmt.Errorf("package type check failed")
	}
	if loader.manifest != nil && filepath.Clean(dir) == filepath.Clean(loader.rootDir) {
		loader.diagnostics = append(loader.diagnostics, auditPackageP1(loader.fset, files, info, loader.targetProfile)...)
		ownershipReport, ownershipDiagnostics := ownership.Validate(loader.fset, pkg, *loader.manifest)
		loader.ownership = ownershipReport
		for _, diagnostic := range ownershipDiagnostics {
			loader.diagnostics = append(loader.diagnostics, Diagnostic{Position: diagnostic.Position, Reason: diagnostic.Reason})
		}
		if loader.targetProfile != nil && ownershipReport.MaxOwnedDepth > loader.targetProfile.Memory.MaxOwnershipDepth {
			loader.diagnostics = append(loader.diagnostics, Diagnostic{Reason: fmt.Sprintf("owned destruction depth %d exceeds target memory.maxOwnershipDepth %d", ownershipReport.MaxOwnedDepth, loader.targetProfile.Memory.MaxOwnershipDepth)})
		}
	} else {
		loader.diagnostics = append(loader.diagnostics, auditPackage(loader.fset, files, info, loader.targetProfile)...)
	}
	if loader.targetProfile != nil {
		var workManifest *ownership.Manifest
		if filepath.Clean(dir) == filepath.Clean(loader.rootDir) {
			workManifest = loader.manifest
		}
		bounds, costs, workDiagnostics := auditTargetWork(loader.fset, files, info, pkg, loader.targetProfile, workManifest, loader.workCosts)
		loader.workBounds = append(loader.workBounds, bounds...)
		for function, cost := range costs {
			loader.workCosts[function] = cost
		}
		loader.diagnostics = append(loader.diagnostics, workDiagnostics...)
	}
	if len(loader.diagnostics) != 0 {
		return nil, fmt.Errorf("package profile audit failed")
	}
	unit := &sourcePackage{dir: dir, pkg: pkg, files: files, info: info}
	loader.loaded[key] = unit
	if importPath != "" {
		loader.loaded[importPath] = unit
	}
	loader.order = append(loader.order, unit)
	return unit, nil
}

func findModule(start string) (root, modulePath, goVersion string, err error) {
	for dir := start; ; dir = filepath.Dir(dir) {
		data, readErr := os.ReadFile(filepath.Join(dir, "go.mod"))
		if readErr == nil {
			var modulePath, goVersion string
			for _, line := range strings.Split(string(data), "\n") {
				fields := strings.Fields(line)
				if len(fields) == 2 && fields[0] == "module" {
					modulePath = fields[1]
				}
				if len(fields) == 2 && fields[0] == "go" {
					goVersion = fields[1]
				}
			}
			if modulePath == "" {
				return "", "", "", fmt.Errorf("go.mod does not declare a module path")
			}
			if err := validateGoVersion(goVersion); err != nil {
				return "", "", "", err
			}
			return dir, modulePath, goVersion, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}
	return "", "", "", fmt.Errorf("no go.mod found for %s", start)
}

func validateGoVersion(version string) error {
	parts := strings.Split(version, ".")
	if len(parts) < 2 || len(parts) > 3 || parts[0] != "1" {
		return fmt.Errorf("go.mod go version %q must have the form 1.N or 1.N.P", version)
	}
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("go.mod go version %q must have the form 1.N or 1.N.P", version)
	}
	if len(parts) == 3 {
		if _, err := strconv.Atoi(parts[2]); err != nil {
			return fmt.Errorf("go.mod go version %q must have the form 1.N or 1.N.P", version)
		}
	}
	if minor < 23 || minor > 27 {
		return fmt.Errorf("go.mod go version %q is outside the supported upstream 1.23 through 1.27 target range", version)
	}
	return nil
}

func parseDiagnostics(err error) []Diagnostic {
	if list, ok := err.(scanner.ErrorList); ok {
		result := make([]Diagnostic, 0, len(list))
		for _, item := range list {
			result = append(result, Diagnostic{Position: item.Pos, Reason: item.Msg})
		}
		return result
	}
	var result []Diagnostic
	for _, line := range strings.Split(err.Error(), "\n") {
		result = append(result, Diagnostic{Reason: line})
	}
	return result
}

func diagnosticAt(fset *token.FileSet, pos token.Pos, reason string) Diagnostic {
	return Diagnostic{Position: fset.Position(pos), Reason: reason}
}

func sortDiagnostics(ds []Diagnostic) []Diagnostic {
	sort.SliceStable(ds, func(i, j int) bool {
		a, b := ds[i].Position, ds[j].Position
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}
		if a.Offset != b.Offset {
			return a.Offset < b.Offset
		}
		return ds[i].Reason < ds[j].Reason
	})
	return ds
}

func formatDiagnostics(ds []Diagnostic) string {
	var out bytes.Buffer
	for _, d := range ds {
		fmt.Fprintln(&out, d.Error())
	}
	return out.String()
}
