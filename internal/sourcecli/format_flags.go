package sourcecli

import (
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

// KIRLimitFlag selects the source frontend's serialized output budget.
func KIRLimitFlag(f *flag.FlagSet, o *sourcecompiler.Options) {
	f.IntVar(&o.MaxKIRMiB, "max-kir-mib", 0,
		fmt.Sprintf("frontend KIR limit in MiB (1..%d, 0 uses %d)", kir.FrontendKIRMaxMiB, kir.FrontendKIRDefaultMiB))
}

// FormatFlags shares emission profiles with the explicit emit command.
func FormatFlags(f *flag.FlagSet, o *sourcecompiler.Options, formats string) {
	f.StringVar(&o.Emit, "emit", "cpp", "output format: "+formats)
	f.StringVar(&o.Library, "library", "", "public C++ namespace; enables library mode")
	f.BoolVar(&o.Header, "header", false, "emit the library public header")
	f.BoolVar(&o.CABIHeader, "cabi-header", false, "emit only the explicitly selected C ABI header")
	f.BoolVar(&o.Executable, "executable", false, "emit C++ with an executable main")
	f.IntVar(&o.PointerBits, "pointer-bits", 0, "explicit target pointer width: 32 or 64")
	f.StringVar(&o.DataModel, "data-model", "", "explicit C++ data model: ilp32, lp64 or llp64")
	f.StringVar(&o.KoichiroTarget, "target", "", "Clang target triple for source artifact verification")
	f.StringVar(&o.KoichiroSysroot, "sysroot", "", "Clang sysroot for source artifact verification")
	FreestandingFlags(f, o)
}

// FreestandingFlags selects the restricted, nonallocating core profile.
func FreestandingFlags(f *flag.FlagSet, o *sourcecompiler.Options) {
	f.BoolVar(&o.Freestanding, "freestanding", false, "restrict source output to the nonallocating C++ core")
	f.StringVar(&o.MMIOMap, "mmio-map", "", "Koichiro register-map protocol JSON for a freestanding object build")
	f.StringVar(&o.MMIOAssumption, "mmio-assumption", "", "explicitly accept the declared register-map assumption")
	f.Uint64Var(&o.FreestandingMaxArrayElements, "freestanding-max-array-elements", 0, "maximum flattened scalar elements per fixed array; requires -freestanding")
	f.Uint64Var(&o.FreestandingMaxRecordFields, "freestanding-max-record-fields", 0, "maximum flattened scalar fields per record; requires -freestanding")
	f.Uint64Var(&o.FreestandingMaxCallDepth, "freestanding-max-call-depth", 0, "maximum direct source-function call depth; rejects recursion and requires -freestanding")
	f.Uint64Var(&o.FreestandingMaxLoopIterations, "freestanding-max-loop-iterations", 0, "maximum source loop-body entries per activation; traps on excess and requires -freestanding")
}
