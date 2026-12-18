package compiler

import (
	"context"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"github.com/puffball1567/pomeranian/internal/ownership"
	kinir "github.com/puffball1567/pomeranian/kir"
)

// Backend selects a Nim backend or a freestanding IR-driven native path.
type Backend string

const (
	BackendC         Backend = "c"
	BackendCPP       Backend = "cpp"
	BackendDirectC   Backend = "direct-c"
	BackendDirectCPP Backend = "direct-cpp"

	freestandingPanicOverride = `proc rawoutput(message: string) =
  discard

proc panic(message: string) {.noreturn.} =
  while true:
    discard
`
	freestandingMemorySource = `typedef __SIZE_TYPE__ go_nim_size_t;

void *memcpy(void *destination, const void *source, go_nim_size_t count) {
  unsigned char *to = (unsigned char *)destination;
  const unsigned char *from = (const unsigned char *)source;
  for (go_nim_size_t index = 0; index < count; ++index) {
    to[index] = from[index];
  }
  return destination;
}

void *memset(void *destination, int value, go_nim_size_t count) {
  unsigned char *bytes = (unsigned char *)destination;
  for (go_nim_size_t index = 0; index < count; ++index) {
    bytes[index] = (unsigned char)value;
  }
  return destination;
}
`
)

// Artifacts names the files produced by BuildDir.
type Artifacts struct {
	NimSource             string
	ProfileReport         string
	NativeBinary          string
	NativeObject          string
	NativeEntry           string
	PanicOverride         string
	FreestandingSupport   string
	FreestandingABI       string
	FreestandingHeader    string
	FreestandingABIDigest string
	FreestandingIR        string
	FreestandingIRDigest  string
	FreestandingCSource   string
	FreestandingCDigest   string
	KIR                   string
	KIRDigest             string
	FreestandingCPPSource string
	FreestandingCPPDigest string
	FixedArenaSource      string
	ABIManifest           string
	CHeader               string
	GoFacade              string
	TargetProfileDigest   string
}

// BuildOptions selects a Nim native backend or the freestanding direct-C
// backend and an optional strict embedded target profile. Limits are read only
// from TargetProfilePath.
type BuildOptions struct {
	Backend           Backend
	TargetProfilePath string
}

// BuildDir translates an accepted package and builds the selected native artifact.
func BuildDir(ctx context.Context, sourceDir, outputDir string, backend Backend) (Artifacts, []Diagnostic) {
	return BuildDirWithOptions(ctx, sourceDir, outputDir, BuildOptions{Backend: backend})
}

// BuildDirWithOptions builds with an optional versioned target profile.
func BuildDirWithOptions(ctx context.Context, sourceDir, outputDir string, options BuildOptions) (Artifacts, []Diagnostic) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("P0 build target requires linux/amd64, got %s/%s", runtime.GOOS, runtime.GOARCH)}}
	}
	backend := options.Backend
	if backend != BackendC && backend != BackendCPP && backend != BackendDirectC && backend != BackendDirectCPP {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("unknown backend %q; use c, cpp, direct-c, or direct-cpp", backend)}}
	}
	var targetProfile *loadedTargetProfile
	if options.TargetProfilePath != "" {
		loaded, err := loadTargetProfile(options.TargetProfilePath)
		if err != nil {
			return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
		}
		targetProfile = &loaded
	}
	freestanding := targetProfile != nil && targetProfile.Profile.effectiveRuntimeContract().Model == "freestanding"
	directC := backend == BackendDirectC
	directCPP := backend == BackendDirectCPP
	if (directC || directCPP) && !freestanding {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("%s backend requires a freestanding target profile", backend)}}
	}
	if freestanding && backend != BackendC && !directC && !directCPP {
		return Artifacts{}, []Diagnostic{{Reason: "freestanding core requires the Nim C backend"}}
	}
	var compileProfile *TargetProfile
	if targetProfile != nil {
		compileProfile = &targetProfile.Profile
	}
	output := sourceOutputNim
	if directCPP {
		output = sourceOutputKIR
	}
	result, diagnostics := compileDirWithOutput(sourceDir, compileProfile, output)
	if len(diagnostics) != 0 {
		return Artifacts{}, diagnostics
	}
	if directC {
		generated, directErr := emitFreestandingDirectC(result.FreestandingIR)
		if directErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: directErr.Error()}}
		}
		result.FreestandingC = generated
	} else if directCPP {
		if len(result.KIR) == 0 {
			return Artifacts{}, []Diagnostic{{Reason: "direct-C++ backend requires source accepted by the KIR scalar profile"}}
		}
		module, kirErr := kinir.Decode(result.KIR)
		if kirErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: kirErr.Error()}}
		}
		generated, cppErr := kinir.EmitCPP(module)
		if cppErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: cppErr.Error()}}
		}
		result.FreestandingCPP = generated
	} else {
		if _, err := exec.LookPath("nim"); err != nil {
			return Artifacts{}, []Diagnostic{{Reason: "Nim 2.2 compiler was not found"}}
		}
		versionOutput, versionErr := exec.CommandContext(ctx, "nim", "--version").CombinedOutput()
		if versionErr != nil || !strings.Contains(string(versionOutput), "Nim Compiler Version 2.2.") {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("build requires Nim 2.2; version output was %q", versionOutput)}}
		}
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	artifacts := Artifacts{
		NimSource:     filepath.Join(outputDir, "generated.nim"),
		ProfileReport: filepath.Join(outputDir, "profile.json"),
		NativeBinary:  filepath.Join(outputDir, "native"),
	}
	if freestanding {
		artifacts.NativeBinary = ""
		artifacts.NativeObject = filepath.Join(outputDir, "native.o")
		artifacts.PanicOverride = filepath.Join(outputDir, "panicoverride.nim")
		artifacts.FreestandingSupport = filepath.Join(outputDir, "freestanding_memory.c")
		artifacts.FreestandingABI = filepath.Join(outputDir, "freestanding-abi.json")
		artifacts.FreestandingHeader = filepath.Join(outputDir, "freestanding-abi.h")
		artifacts.FreestandingIR = filepath.Join(outputDir, "freestanding-ir.json")
		if len(result.KIR) != 0 {
			artifacts.KIR = filepath.Join(outputDir, "kir.json")
		}
		if directC {
			artifacts.NimSource = ""
			artifacts.PanicOverride = ""
			artifacts.FreestandingSupport = ""
			artifacts.FreestandingCSource = filepath.Join(outputDir, "generated.c")
			sum := sha256.Sum256(result.FreestandingC)
			artifacts.FreestandingCDigest = "sha256:" + hex.EncodeToString(sum[:])
		} else if directCPP {
			artifacts.NimSource = ""
			artifacts.PanicOverride = ""
			artifacts.FreestandingSupport = ""
			artifacts.FreestandingCPPSource = filepath.Join(outputDir, "generated.cpp")
			sum := sha256.Sum256(result.FreestandingCPP)
			artifacts.FreestandingCPPDigest = "sha256:" + hex.EncodeToString(sum[:])
		}
	}
	if len(result.ABIManifest) != 0 {
		artifacts.NativeBinary = filepath.Join(outputDir, "libgenerated.so")
		artifacts.ABIManifest = filepath.Join(outputDir, "abi.json")
		artifacts.CHeader = filepath.Join(outputDir, "generated.h")
		artifacts.GoFacade = filepath.Join(outputDir, "generated.go")
	}
	if targetProfile != nil {
		artifacts.TargetProfileDigest = targetProfile.Digest
		if !freestanding {
			artifacts.FixedArenaSource = filepath.Join(outputDir, "go_target_arena.c")
		}
	}
	if artifacts.NimSource != "" {
		if err := os.WriteFile(artifacts.NimSource, result.NimSource, 0o644); err != nil {
			return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
		}
	}
	var report map[string]any
	if err := json.Unmarshal(result.ProfileJSON, &report); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	var compilerReport Report
	if err := json.Unmarshal(result.ProfileJSON, &compilerReport); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	if compilerReport.KIR != nil {
		artifacts.KIRDigest = compilerReport.KIR.Digest
	}
	report["nativeBackend"] = string(backend)
	if targetProfile != nil {
		report["targetProfile"] = targetProfile.Profile
		report["targetProfileDigest"] = targetProfile.Digest
		report["targetProfileCanonical"] = string(targetProfile.Canonical)
		report["targetRuntimeContract"] = map[string]any{
			"contract":  targetProfile.Profile.effectiveRuntimeContract(),
			"declared":  targetProfile.Profile.Runtime != nil,
			"buildable": true,
		}
		if freestanding {
			phase := "F2a-typed-ir-snapshot"
			enforced := []string{"exact freestanding runtime tuple", "fixed-width scalar and fixed-array source audit", "Go-equivalent fixed-width division and remainder with zero-divisor trap", "Go-equivalent fixed-width shifts with negative-count trap", "backend-neutral typed IR snapshot", "stable scalar C ABI manifest and header", "external startup", "Nim --mm:none", "Nim --os:standalone", "no linked Nim system object", "no undefined native object symbols", "execution.maxLoopIterations", "execution.maxOperationBudget"}
			pending := []string{"IR-driven Nim and structured direct-C emission", "aggregate ABI layout", "MMIO and barrier intrinsics", "target layout and sections", "target linker evidence", "target WCET evidence"}
			if directC {
				phase = "F2b-direct-c-scalar-conditional"
				enforced = []string{"exact freestanding runtime tuple", "bool and fixed-width scalar expression audit", "Go-equivalent signed wrapping arithmetic", "signed and unsigned scalar comparisons", "Go-equivalent fixed-width division and remainder with zero-divisor trap", "Go-equivalent fixed-width shifts with negative-count trap", "serialized-IR-driven direct-C emission", "stable scalar C ABI manifest and header", "external startup", "no Go or Nim runtime", "no undefined native object symbols", "execution.maxLoopIterations", "execution.maxOperationBudget"}
				enforced = append(enforced, "IR-driven local declarations, assignments, and if/else statements")
				pending = []string{"IR-driven loop and switch statements", "aggregate ABI layout", "MMIO and barrier intrinsics", "target layout and sections", "target linker evidence", "target WCET evidence"}
			} else if directCPP {
				phase = "K1-direct-cpp-scalar-conditional"
				enforced = []string{"versioned backend-neutral KIR", "KIR validation before emission", "KIR-driven C++20 emission", "Go-equivalent fixed-width wrapping arithmetic", "Go-equivalent division, remainder, and shifts", "C ABI entry via extern C", "external startup", "no Go or Nim runtime", "no undefined native object symbols", "IR-driven local declarations, assignments, and if/else statements"}
				pending = []string{"KIR loops and switches", "aggregate ABI layout", "source-to-KIR generic lowering", "C++-only intrinsic source lowering", "MMIO and barrier intrinsics", "target layout and sections", "target linker evidence", "target WCET evidence"}
			}
			report["targetProfileEnforcement"] = map[string]any{
				"phase":          phase,
				"boundsEnforced": false,
				"enforced":       enforced,
				"pending":        pending,
			}
		} else {
			report["targetProfileEnforcement"] = map[string]any{
				"phase":          "E4-managed-runtime-bounded-work",
				"boundsEnforced": false,
				"enforced":       []string{"memory.maxSliceBytes", "memory.maxMapEntries", "fixed-capacity byte-slice backing", "fixed-slot bounded-map backing", "memory.maxObjects per WeakID/export-handle metadata arena", "post-init allocation freeze", "memory.arenaBytes for native dynamic allocation", "global memory.maxObjects for native dynamic allocations", "native arena high-water counters", "memory.maxStaticBytes for linked ELF writable segments", "execution.maxLoopIterations for canonical local loops", "execution.maxOperationBudget for direct calls, fixed containers, arena allocation, ownership copies, and WeakID adapters", "C ABI handle-adapter entry operation bounds", "unverified foreign operation rejection", "strict-target recursion rejection", "memory.maxOwnershipDepth for owned destruction cascades", "memory.maxStackBytes for known compiled call paths including public C ABI adapters"},
				"pending":        []string{"foreign function body contract schema", "external callee and target-runtime stack contracts", "target WCET evidence"},
				"arena": map[string]any{
					"dynamicCapacityBytes":     targetProfile.Profile.Memory.ArenaBytes,
					"maxDynamicAllocations":    targetProfile.Profile.Memory.MaxObjects,
					"runtimeHighWaterCounters": true,
					"staticMetadataIncluded":   true,
				},
			}
		}
	}
	profileJSON, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	profileJSON = append(profileJSON, '\n')
	if err := os.WriteFile(artifacts.ProfileReport, profileJSON, 0o644); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	outputs := []struct {
		path    string
		content []byte
	}{
		{artifacts.ABIManifest, result.ABIManifest},
		{artifacts.CHeader, result.CHeader},
		{artifacts.GoFacade, result.GoFacade},
		{artifacts.FixedArenaSource, []byte(ownership.FixedArenaSource())},
		{artifacts.PanicOverride, []byte(freestandingPanicOverride)},
		{artifacts.FreestandingSupport, []byte(freestandingMemorySource)},
		{artifacts.FreestandingIR, result.FreestandingIR},
		{artifacts.KIR, result.KIR},
		{artifacts.FreestandingCSource, result.FreestandingC},
		{artifacts.FreestandingCPPSource, result.FreestandingCPP},
	}
	for _, output := range outputs {
		if output.path != "" {
			if err := os.WriteFile(output.path, output.content, 0o644); err != nil {
				return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
			}
		}
	}
	if directC {
		cc, lookupErr := exec.LookPath("cc")
		if lookupErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: "direct-C backend requires a C compiler"}}
		}
		compile := exec.CommandContext(ctx, cc,
			"-std=c11", "-ffreestanding", "-fno-builtin", "-fno-stack-protector",
			"-Wall", "-Wextra", "-Werror", "-c", artifacts.FreestandingCSource, "-o", artifacts.NativeObject,
		)
		if output, compileErr := compile.CombinedOutput(); compileErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("compile direct C: %v: %s", compileErr, output)}}
		}
		return finishFreestandingBuild(artifacts, report, compilerReport, targetProfile)
	}
	if directCPP {
		cpp, lookupErr := exec.LookPath("c++")
		if lookupErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: "direct-C++ backend requires a C++ compiler"}}
		}
		compile := exec.CommandContext(ctx, cpp,
			"-std=c++20", "-ffreestanding", "-fno-builtin", "-fno-stack-protector", "-fno-exceptions", "-fno-rtti",
			"-Wall", "-Wextra", "-Werror", "-c", artifacts.FreestandingCPPSource, "-o", artifacts.NativeObject,
		)
		if output, compileErr := compile.CombinedOutput(); compileErr != nil {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("compile direct C++: %v: %s", compileErr, output)}}
		}
		return finishFreestandingBuild(artifacts, report, compilerReport, targetProfile)
	}
	command := string(backend)
	var nimOptions []string
	if freestanding {
		nimOptions = []string{command,
			"--noLinking:on",
			"--noMain:on",
			"--mm:none",
			"--os:standalone",
			"--cpu:amd64",
			"--exceptions:goto",
			"--panics:on",
			"--checks:off",
			"--stackTrace:off",
			"--lineTrace:off",
			"--threads:off",
			"--hints:off",
			"--warnings:off",
			"--passC:-ffreestanding",
			"--passC:-fno-builtin",
			"--passC:-fno-stack-protector",
			"--nimcache:" + filepath.Join(outputDir, ".nimcache"),
		}
	} else {
		nimOptions = []string{command,
			"--mm:arc",
			"--hints:off",
			"--nimcache:" + filepath.Join(outputDir, ".nimcache"),
			"--out:" + artifacts.NativeBinary,
		}
	}
	if targetProfile != nil && !freestanding {
		allowAfterInit := "0"
		if targetProfile.Profile.Memory.AllowAllocationAfterInit {
			allowAfterInit = "1"
		}
		nimOptions = append(nimOptions,
			"-d:useMalloc",
			"-d:goTargetBoundedContainers",
			"-d:goTargetFixedArena",
			"-d:goTargetMaxSliceBytes="+strconv.FormatUint(targetProfile.Profile.Memory.MaxSliceBytes, 10),
			"-d:goTargetMaxMapEntries="+strconv.FormatUint(targetProfile.Profile.Memory.MaxMapEntries, 10),
			"-d:goTargetMaxObjects="+strconv.FormatUint(targetProfile.Profile.Memory.MaxObjects, 10),
			"-d:goTargetAllowAllocationAfterInit="+strconv.FormatBool(targetProfile.Profile.Memory.AllowAllocationAfterInit),
			"--passC:-DGO_TARGET_ARENA_BYTES="+strconv.FormatUint(targetProfile.Profile.Memory.ArenaBytes, 10),
			"--passC:-DGO_TARGET_MAX_OBJECTS="+strconv.FormatUint(targetProfile.Profile.Memory.MaxObjects, 10),
			"--passC:-DGO_TARGET_ALLOW_ALLOCATION_AFTER_INIT="+allowAfterInit,
			"--passC:-fstack-usage",
			"--passC:-fcallgraph-info=su",
			"--passL:-Wl,--wrap=malloc",
			"--passL:-Wl,--wrap=calloc",
			"--passL:-Wl,--wrap=realloc",
			"--passL:-Wl,--wrap=free",
		)
	}
	if len(result.ABIManifest) != 0 {
		nimOptions = append(nimOptions, "--app:lib", "--noMain")
	}
	nimOptions = append(nimOptions, artifacts.NimSource)
	cmd := exec.CommandContext(ctx, "nim", nimOptions...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("Nim %s build failed: %v: %s", backend, err, output)}}
	}
	if freestanding {
		objectPath, err := findFreestandingModuleObject(filepath.Join(outputDir, ".nimcache"), filepath.Base(artifacts.NimSource))
		if err != nil {
			return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
		}
		supportObject := filepath.Join(outputDir, ".nimcache", "freestanding_memory.o")
		cc, err := exec.LookPath("cc")
		if err != nil {
			return Artifacts{}, []Diagnostic{{Reason: "freestanding core requires a C compiler"}}
		}
		compileSupport := exec.CommandContext(ctx, cc,
			"-std=c11", "-ffreestanding", "-fno-builtin", "-fno-stack-protector",
			"-Wall", "-Wextra", "-Werror", "-c", artifacts.FreestandingSupport, "-o", supportObject,
		)
		if output, err := compileSupport.CombinedOutput(); err != nil {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("compile freestanding memory support: %v: %s", err, output)}}
		}
		partialLink := exec.CommandContext(ctx, cc, "-r", objectPath, supportObject, "-o", artifacts.NativeObject)
		if output, err := partialLink.CombinedOutput(); err != nil {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("combine freestanding object: %v: %s", err, output)}}
		}
		return finishFreestandingBuild(artifacts, report, compilerReport, targetProfile)
	}
	if targetProfile != nil {
		stackEvidence, err := measureCompiledStack(filepath.Join(outputDir, ".nimcache"), compilerReport.WorkBounds, compilerReport.ABIWorkBounds, targetProfile.Profile.Memory.MaxStackBytes)
		if err != nil {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("measure compiled stack: %v", err)}}
		}
		staticBytes, segments, err := measureELFWritableLoadBytes(artifacts.NativeBinary)
		if err != nil {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("measure native static RAM: %v", err)}}
		}
		withinLimit := staticBytes <= targetProfile.Profile.Memory.MaxStaticBytes
		report["nativeMemoryEvidence"] = map[string]any{
			"format":                   "ELF",
			"writableLoadBytes":        staticBytes,
			"writableLoadSegments":     segments,
			"configuredMaxStaticBytes": targetProfile.Profile.Memory.MaxStaticBytes,
			"withinStaticLimit":        withinLimit,
			"configuredMaxStackBytes":  targetProfile.Profile.Memory.MaxStackBytes,
			"stackBoundEnforced":       false,
		}
		report["nativeStackEvidence"] = stackEvidence
		profileJSON, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
		}
		profileJSON = append(profileJSON, '\n')
		if err := os.WriteFile(artifacts.ProfileReport, profileJSON, 0o644); err != nil {
			return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
		}
		if !withinLimit {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("linked ELF writable load requires %d bytes, exceeding target memory.maxStaticBytes %d", staticBytes, targetProfile.Profile.Memory.MaxStaticBytes)}}
		}
		if !stackEvidence.WithinCompiledStackLimit {
			return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("compiled call paths require %d stack bytes, exceeding target memory.maxStackBytes %d", stackEvidence.MaxCompiledStackBytes, targetProfile.Profile.Memory.MaxStackBytes)}}
		}
	}
	return artifacts, nil
}

func finishFreestandingBuild(artifacts Artifacts, report map[string]any, compilerReport Report, targetProfile *loadedTargetProfile) (Artifacts, []Diagnostic) {
	if targetProfile == nil {
		return Artifacts{}, []Diagnostic{{Reason: "freestanding target profile is missing"}}
	}
	if compilerReport.FreestandingABI == nil {
		return Artifacts{}, []Diagnostic{{Reason: "freestanding ABI entry is missing from compiler report"}}
	}
	if compilerReport.FreestandingIR == nil {
		return Artifacts{}, []Diagnostic{{Reason: "freestanding IR summary is missing from compiler report"}}
	}
	if artifacts.KIR != "" && compilerReport.KIR == nil {
		return Artifacts{}, []Diagnostic{{Reason: "KIR summary is missing from compiler report"}}
	}
	if compilerReport.FreestandingIR.EntrySymbol != compilerReport.FreestandingABI.Symbol {
		return Artifacts{}, []Diagnostic{{Reason: "freestanding IR and ABI entry symbols do not match"}}
	}
	if compilerReport.KIR != nil && compilerReport.KIR.Entry != compilerReport.FreestandingABI.Symbol {
		return Artifacts{}, []Diagnostic{{Reason: "KIR and ABI entry symbols do not match"}}
	}
	artifacts.FreestandingIRDigest = compilerReport.FreestandingIR.Digest
	artifacts.NativeEntry = compilerReport.FreestandingABI.Symbol
	evidence, err := inspectFreestandingObject(artifacts.NativeObject, artifacts.NativeEntry)
	if err != nil {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("inspect freestanding object: %v", err)}}
	}
	abiJSON, abiDigest, err := encodeFreestandingABI(*targetProfile, *compilerReport.FreestandingABI, evidence.Architecture)
	if err != nil {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("encode freestanding ABI: %v", err)}}
	}
	artifacts.FreestandingABIDigest = abiDigest
	if err := os.WriteFile(artifacts.FreestandingABI, abiJSON, 0o644); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("write freestanding ABI: %v", err)}}
	}
	if err := os.WriteFile(artifacts.FreestandingHeader, freestandingCHeader(*compilerReport.FreestandingABI), 0o644); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: fmt.Sprintf("write freestanding ABI header: %v", err)}}
	}
	report["nativeFreestandingEvidence"] = evidence
	report["freestandingABIManifest"] = filepath.Base(artifacts.FreestandingABI)
	report["freestandingABIManifestDigest"] = artifacts.FreestandingABIDigest
	report["freestandingIRArtifact"] = filepath.Base(artifacts.FreestandingIR)
	report["freestandingIRArtifactDigest"] = artifacts.FreestandingIRDigest
	if artifacts.KIR != "" {
		report["kirArtifact"] = filepath.Base(artifacts.KIR)
		report["kirArtifactDigest"] = artifacts.KIRDigest
	}
	if artifacts.FreestandingCSource != "" {
		report["freestandingCArtifact"] = filepath.Base(artifacts.FreestandingCSource)
		report["freestandingCArtifactDigest"] = artifacts.FreestandingCDigest
	}
	if artifacts.FreestandingCPPSource != "" {
		report["freestandingCPPArtifact"] = filepath.Base(artifacts.FreestandingCPPSource)
		report["freestandingCPPArtifactDigest"] = artifacts.FreestandingCPPDigest
	}
	profileJSON, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	profileJSON = append(profileJSON, '\n')
	if err := os.WriteFile(artifacts.ProfileReport, profileJSON, 0o644); err != nil {
		return Artifacts{}, []Diagnostic{{Reason: err.Error()}}
	}
	return artifacts, nil
}

type NativeFreestandingEvidence struct {
	Format           string   `json:"format"`
	Architecture     string   `json:"architecture"`
	EntrySymbol      string   `json:"entrySymbol"`
	UndefinedSymbols []string `json:"undefinedSymbols"`
	TextBytes        uint64   `json:"textBytes"`
	ReadOnlyBytes    uint64   `json:"readOnlyBytes"`
	DataBytes        uint64   `json:"dataBytes"`
	BSSBytes         uint64   `json:"bssBytes"`
	RuntimeFree      bool     `json:"runtimeFree"`
}

func findFreestandingModuleObject(nimCache, sourceBase string) (string, error) {
	entries, err := os.ReadDir(nimCache)
	if err != nil {
		return "", fmt.Errorf("read freestanding Nim cache: %w", err)
	}
	suffix := sourceBase + ".c.o"
	var matches []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), suffix) {
			matches = append(matches, filepath.Join(nimCache, entry.Name()))
		}
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("expected one freestanding module object ending in %q, found %d", suffix, len(matches))
	}
	return matches[0], nil
}

func inspectFreestandingObject(path, entrySymbol string) (NativeFreestandingEvidence, error) {
	file, err := elf.Open(path)
	if err != nil {
		return NativeFreestandingEvidence{}, err
	}
	defer file.Close()
	if file.Type != elf.ET_REL {
		return NativeFreestandingEvidence{}, fmt.Errorf("ELF type is %s, want relocatable object", file.Type)
	}
	if file.Machine != elf.EM_X86_64 {
		return NativeFreestandingEvidence{}, fmt.Errorf("ELF architecture is %s, want AMD x86-64", file.Machine)
	}
	symbols, err := file.Symbols()
	if err != nil {
		return NativeFreestandingEvidence{}, fmt.Errorf("read symbols: %w", err)
	}
	entryDefined := false
	var undefined []string
	for _, symbol := range symbols {
		if symbol.Section == elf.SHN_UNDEF && symbol.Name != "" {
			undefined = append(undefined, symbol.Name)
		}
		if symbol.Name == entrySymbol && symbol.Section != elf.SHN_UNDEF &&
			elf.ST_BIND(symbol.Info) == elf.STB_GLOBAL && elf.ST_TYPE(symbol.Info) == elf.STT_FUNC {
			entryDefined = true
		}
	}
	sort.Strings(undefined)
	if entrySymbol == "" || !entryDefined {
		return NativeFreestandingEvidence{}, fmt.Errorf("freestanding entry symbol %q is not defined", entrySymbol)
	}
	if len(undefined) != 0 {
		return NativeFreestandingEvidence{}, fmt.Errorf("runtime-free object has undefined symbols: %s", strings.Join(undefined, ", "))
	}
	evidence := NativeFreestandingEvidence{
		Format:           "ELF relocatable",
		Architecture:     file.Machine.String(),
		EntrySymbol:      entrySymbol,
		UndefinedSymbols: []string{},
		RuntimeFree:      true,
	}
	for _, section := range file.Sections {
		switch {
		case strings.HasPrefix(section.Name, ".text"):
			evidence.TextBytes += section.Size
		case strings.HasPrefix(section.Name, ".rodata"):
			evidence.ReadOnlyBytes += section.Size
		case strings.HasPrefix(section.Name, ".data"):
			evidence.DataBytes += section.Size
		case strings.HasPrefix(section.Name, ".bss"):
			evidence.BSSBytes += section.Size
		}
	}
	if evidence.DataBytes != 0 || evidence.BSSBytes != 0 {
		return NativeFreestandingEvidence{}, fmt.Errorf("runtime-free object contains mutable static storage: data=%d bss=%d", evidence.DataBytes, evidence.BSSBytes)
	}
	return evidence, nil
}

func measureELFWritableLoadBytes(path string) (uint64, int, error) {
	file, err := elf.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()
	var total uint64
	segments := 0
	for _, program := range file.Progs {
		if program.Type != elf.PT_LOAD || program.Flags&elf.PF_W == 0 {
			continue
		}
		if program.Memsz > ^uint64(0)-total {
			return 0, 0, fmt.Errorf("writable ELF segment size overflow")
		}
		total += program.Memsz
		segments++
	}
	if segments == 0 {
		return 0, 0, fmt.Errorf("ELF has no writable load segment")
	}
	return total, segments, nil
}
