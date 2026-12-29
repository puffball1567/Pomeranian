// Package sourcecompiler connects the independent C++ frontend to KIR output.
package sourcecompiler

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"github.com/puffball1567/pomeranian/internal/mmiogate"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"path/filepath"
	"strings"
)

type Options struct {
	BoxSlots                      *uint32
	MaxKIRMiB                     int
	Frontend                      string
	SourceFile                    string
	DebugLocations                bool
	ModuleRoot                    string
	Emit                          string
	Library                       string
	PackageProject                string
	HostedTarget                  string
	Header                        bool
	CABIHeader                    bool
	Executable                    bool
	PointerBits                   int
	DataModel                     string
	CPPBindings                   string
	CPPHeaders                    []cppbindings.AutomaticHeader
	CHeaders                      []cppbindings.CHeader
	CPPClang                      string
	CPPDefines                    []string
	Koichiro                      string
	KoichiroChecks                koichirochecks.Set
	KoichiroReviewLog             io.Writer
	KoichiroIncludeDirs           []string
	KoichiroTarget                string
	KoichiroSysroot               string
	Freestanding                  bool
	MMIOMap                       string
	MMIOAssumption                string
	FreestandingMaxArrayElements  uint64
	FreestandingMaxRecordFields   uint64
	FreestandingMaxCallDepth      uint64
	FreestandingMaxLoopIterations uint64
}

func (o Options) Validate() error {
	if o.DebugLocations && o.SourceFile == "" {
		return fmt.Errorf("-g requires a source filename")
	}
	if !kir.ValidFrontendKIRLimit(o.MaxKIRMiB) {
		return fmt.Errorf("-max-kir-mib must be 0..%d", kir.FrontendKIRMaxMiB)
	}
	if _, err := cppdefine.Parse(o.CPPDefines); err != nil {
		return err
	}
	if o.BoxSlots != nil && (*o.BoxSlots > 4096 || o.Freestanding) {
		return fmt.Errorf("-box-slots requires hosted output and a capacity of 0..4096")
	}
	if o.ModuleRoot != "" && o.SourceFile == "" {
		return fmt.Errorf("-module-root requires a source filename")
	}
	if len(o.CHeaders) != 0 && o.SourceFile == "" {
		return fmt.Errorf("C imports require a source filename")
	}
	if len(o.CPPHeaders) != 0 && o.SourceFile == "" {
		return fmt.Errorf("automatic C++ imports require a source filename")
	}
	bits, err := kir.DataModelPointerBits(o.DataModel)
	if err != nil {
		return err
	}
	if bits != 0 && o.PointerBits != 0 && bits != o.PointerBits {
		return fmt.Errorf("data model and pointer width disagree")
	}
	if o.PointerBits != 0 && o.PointerBits != 32 && o.PointerBits != 64 {
		return fmt.Errorf("-pointer-bits must be 32 or 64 when specified")
	}
	if o.Frontend == "" {
		return fmt.Errorf("-frontend must name an existing checked C++ frontend executable")
	}
	if o.Emit != "cpp" && o.Emit != "kir" {
		return fmt.Errorf("-emit must be cpp or kir")
	}
	if o.Header && (o.Library == "" || o.Emit != "cpp") {
		return fmt.Errorf("-header requires -library and -emit cpp")
	}
	if o.CABIHeader && (o.Library == "" || o.Emit != "cpp" || o.Header) {
		return fmt.Errorf("-cabi-header requires -library and -emit cpp, without -header")
	}
	if o.Executable && (o.Library != "" || o.Emit != "cpp") {
		return fmt.Errorf("-executable requires -emit cpp without -library")
	}
	if o.Freestanding && (o.Library != "" || o.Executable || o.CPPBindings != "" || len(o.CPPHeaders) != 0 || len(o.CHeaders) != 0) {
		return fmt.Errorf("-freestanding requires a standalone core without -library, -executable or -cpp-bindings")
	}
	if (o.MMIOMap != "" || o.MMIOAssumption != "") && (!o.Freestanding || strings.TrimSpace(o.MMIOAssumption) == "" || o.MMIOMap == "") {
		return fmt.Errorf("MMIO requires -freestanding, -mmio-map and -mmio-assumption")
	}
	if o.FreestandingMaxArrayElements != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-array-elements requires -freestanding")
	}
	if o.FreestandingMaxRecordFields != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-record-fields requires -freestanding")
	}
	if o.FreestandingMaxCallDepth != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-call-depth requires -freestanding")
	}
	if o.FreestandingMaxLoopIterations != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-loop-iterations requires -freestanding")
	}
	return nil
}

// CPPDefinitionFlags converts validated definitions into the joined -D form.
func (o Options) CPPDefinitionFlags() []string {
	flags := make([]string, len(o.CPPDefines))
	for i, definition := range o.CPPDefines {
		flags[i] = "-D" + definition
	}
	return flags
}

const SourceLimit = 1024 * 1024

// Generate supports internal consumers that manage native verification
// separately. Explicit source and project obligations are still enforced.
func Generate(ctx context.Context, o Options, input io.Reader) ([]byte, error) {
	module, err := loadModule(ctx, o, input)
	if err != nil {
		return nil, err
	}
	if module.NeedsSourceKoichiro() {
		return emitVerifiedSource(ctx, o, module)
	}
	return Emit(o, module)
}

// GenerateChecked verifies the implementation before returning any public output.
func GenerateChecked(ctx context.Context, o Options, input io.Reader) ([]byte, error) {
	module, err := loadModule(ctx, o, input)
	if err != nil {
		return nil, err
	}
	return emitVerifiedSource(ctx, o, module)
}

type Implementation struct {
	CPP                        []byte
	DebugLocations             bool
	Checks                     koichirochecks.Set
	ReviewNotes                []string
	LockOrders                 []koichirochecks.LockOrder
	LockRequirements           []koichirochecks.LockRequirement
	ReallocCount               int
	UnsafeReviewCount          int
	NativeThreads              bool
	FreestandingAtomics        bool
	FreestandingAggregateAudit string
	MMIO                       *mmiogate.Input
	MoveContracts              int
	OwnsContracts              int
	OverlayContracts           int
	ContractPackages           []koichirochecks.ContractPackage
	BoxCopy                    bool
	BoxMem                     bool
	BoxAllocator               bool
	FreesParameters            int
	BoxAdoptionIDs             []string
	BoxFinallyIDs              []string
	BoxEscapeIDs               []string
	BoxMove                    bool
	BoxRAII                    bool
	CallTargetSets             int
	BackwardLoops              int
	TerminalPaths              int
	VariantPayloads            []string
	ArrayArenas                []koichirochecks.ArenaUse
}

// GenerateForNativeCheck prepares an implementation for the mandatory native
// gate, which verifies all selected axes using the native compiler flags.
func GenerateForNativeCheck(ctx context.Context, o Options) (Implementation, error) {
	if o.Emit != "cpp" || o.Header || o.CABIHeader {
		return Implementation{}, fmt.Errorf("native verification requires C++ implementation output")
	}
	module, err := loadModule(ctx, o, nil)
	if err != nil {
		return Implementation{}, err
	}
	return nativeImplementation(o, module)
}

// LibraryHeaders holds the native interface and any explicitly selected C exports.
type LibraryHeaders struct {
	CPP, C   []byte
	CSymbols []string
}

// GenerateLibraryForNativeCheck derives all interfaces from one resolved module.
// The caller must verify the implementation before building or publishing it.
func GenerateLibraryForNativeCheck(ctx context.Context, o Options) (Implementation, LibraryHeaders, error) {
	if o.Library == "" || o.Emit != "cpp" || o.Header || o.CABIHeader {
		return Implementation{}, LibraryHeaders{}, fmt.Errorf("packaging requires C++ library implementation output")
	}
	module, err := loadModule(ctx, o, nil)
	if err != nil {
		return Implementation{}, LibraryHeaders{}, err
	}
	implementation, err := nativeImplementation(o, module)
	if err != nil {
		return Implementation{}, LibraryHeaders{}, err
	}
	o.Header = true
	var headers LibraryHeaders
	headers.CPP, err = Emit(o, module)
	if err != nil {
		return Implementation{}, LibraryHeaders{}, err
	}
	for _, fn := range module.Functions {
		if fn.ExportC {
			headers.CSymbols = append(headers.CSymbols, fn.ExportSymbol)
		}
	}
	if len(headers.CSymbols) > 0 {
		headers.C, err = kir.EmitCABIHeader(module)
	}
	return implementation, headers, err
}

func nativeImplementation(o Options, module kir.Module) (Implementation, error) {
	checks, err := module.SourceKoichiroChecks()
	if err != nil {
		return Implementation{}, err
	}
	cpp, err := emit(o, module, true)
	if err != nil {
		return Implementation{}, err
	}
	var mmio *mmiogate.Input
	if module.UsesMMIO() {
		mmio, err = loadMMIO(o, module)
		if err != nil {
			return Implementation{}, err
		}
	}
	moves, owns := module.KoichiroOwnershipContractCounts()
	return Implementation{CPP: cpp, DebugLocations: o.DebugLocations, Checks: checks, ReviewNotes: module.KoichiroReviewNotes(), LockOrders: module.KoichiroLockOrders(),
		NativeThreads: module.RequiresNativeThreads(), LockRequirements: module.KoichiroLockRequirements(),
		FreestandingAtomics:        o.Freestanding && module.UsesAtomics(),
		FreestandingAggregateAudit: freestandingAggregateAudit(module, o.Freestanding),
		MMIO:                       mmio,
		ReallocCount:               module.KoichiroReallocCount(),
		UnsafeReviewCount:          module.KoichiroUnsafeReviewCount(),
		MoveContracts:              moves, OwnsContracts: owns, OverlayContracts: module.KoichiroOwnershipOverlayCount(),
		ContractPackages: module.KoichiroContractPackages(), BoxCopy: module.HasKoichiroBoxCopy(),
		BoxMem: module.HasKoichiroBoxMem(), BoxAllocator: module.HasKoichiroBoxAllocator(),
		FreesParameters: module.KoichiroFreesCount(), BoxAdoptionIDs: module.KoichiroBoxAdoptionIDs(),
		BoxFinallyIDs: module.KoichiroBoxFinallyIDs(), BoxEscapeIDs: module.KoichiroBoxEscapeIDs(),
		BoxMove: module.HasKoichiroBoxMove(), BoxRAII: module.HasKoichiroBoxRAII(),
		CallTargetSets: module.KoichiroCallsCount(), BackwardLoops: module.KoichiroBackwardLoopCount(),
		TerminalPaths: module.KoichiroTerminalCount(), VariantPayloads: module.KoichiroVariantPayloads(),
		ArrayArenas: module.KoichiroArrayArenas()}, err
}

func loadModule(ctx context.Context, o Options, input io.Reader) (kir.Module, error) {
	if err := o.Validate(); err != nil {
		return kir.Module{}, err
	}
	catalog, err := loadBindings(ctx, o)
	if err != nil {
		return kir.Module{}, err
	}
	data, err := runFrontend(ctx, o, input, catalog, nil)
	if err != nil {
		return kir.Module{}, err
	}
	// Build-owned metadata must be attached before semantic validation. The
	// checked Emit path rejects conflicting frontend metadata, then validates
	// the complete module; no unvalidated KIR is returned to the caller.
	var module kir.Module
	if err := json.Unmarshal(data, &module); err != nil {
		return kir.Module{}, fmt.Errorf("invalid frontend KIR: %w", err)
	}
	if len(module.NativeAdapters) != 0 {
		return kir.Module{}, fmt.Errorf("frontend KIR cannot supply native adapters")
	}
	module.NativeAdapters = catalog.Adapters()
	module, err = withBoxSlots(module, o.BoxSlots)
	if err != nil {
		return kir.Module{}, err
	}
	root := ""
	if o.CPPBindings != "" {
		root = filepath.Dir(o.CPPBindings)
	}
	module, err = kir.VerifyCPPImports(ctx, module, kir.CPPVerificationOptions{Koichiro: o.Koichiro, IncludeRoot: root})
	if err != nil {
		return kir.Module{}, fmt.Errorf("C++ import verification: %w", err)
	}
	module, err = withKoichiroChecks(module, o.KoichiroChecks)
	if err != nil {
		return kir.Module{}, err
	}
	if err := kir.Validate(module); err != nil {
		return kir.Module{}, fmt.Errorf("invalid frontend KIR: %w", err)
	}
	return module, nil
}

// Emit validates the requested mode even when called without the process driver.
func Emit(o Options, module kir.Module) ([]byte, error) {
	return emit(o, module, false)
}

func emit(o Options, module kir.Module, native bool) ([]byte, error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}
	if module.Library != (o.Library != "") {
		return nil, fmt.Errorf("frontend KIR mode does not match requested library mode")
	}
	bits := o.PointerBits
	if o.DataModel != "" {
		bits, _ = kir.DataModelPointerBits(o.DataModel)
	}
	if module.DataModel != o.DataModel {
		return nil, fmt.Errorf("frontend KIR data model does not match requested target")
	}
	if int(module.PointerBits) != bits {
		return nil, fmt.Errorf("frontend KIR pointer width does not match requested target")
	}
	module, err := withBoxSlots(module, o.BoxSlots)
	if err != nil {
		return nil, err
	}
	module, err = withKoichiroChecks(module, o.KoichiroChecks)
	if err != nil {
		return nil, err
	}
	if err := kir.Validate(module); err != nil {
		return nil, err
	}
	if module.UsesMMIO() && (!native || !o.Freestanding || o.MMIOMap == "" || o.MMIOAssumption == "") {
		return nil, fmt.Errorf("MMIO requires pomec build -c -freestanding with -mmio-map and -mmio-assumption")
	}
	if o.Freestanding {
		if err := validateFreestandingCore(module, freestandingLimits{o.FreestandingMaxArrayElements, o.FreestandingMaxRecordFields}); err != nil {
			return nil, err
		}
		if o.FreestandingMaxCallDepth != 0 {
			if err := validateFreestandingCallDepth(module, o.FreestandingMaxCallDepth); err != nil {
				return nil, err
			}
		}
		if o.FreestandingMaxLoopIterations != 0 {
			module = instrumentFreestandingLoops(module, o.FreestandingMaxLoopIterations)
			if err := kir.Validate(module); err != nil {
				return nil, fmt.Errorf("instrumented freestanding KIR: %w", err)
			}
		}
	}
	if o.Library != "" {
		artifact, err := kir.EmitLibrary(module, kir.BackendCPP, o.Library)
		if err != nil {
			return nil, err
		}
		if o.Emit == "kir" {
			data, _, err := kir.Encode(module)
			return data, err
		}
		if o.Header {
			return artifact.Header, nil
		}
		if o.CABIHeader {
			return kir.EmitCABIHeader(module)
		}
		return artifact.Source, nil
	}
	if o.Emit == "kir" {
		data, _, err := kir.Encode(module)
		return data, err
	}
	if o.Executable {
		return kir.EmitExecutable(module, kir.BackendCPP)
	}
	if o.Freestanding {
		return kir.EmitFreestandingCPP(module)
	}
	return kir.EmitCPP(module)
}
