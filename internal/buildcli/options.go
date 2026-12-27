package buildcli

import (
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/internal/nativebuild"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"os"
	"time"
)

// Options shares source selection and project settings across commands.
type Options struct {
	workflow
	Project projectconfig.Config
	Targets []Selection

	Native       nativebuild.Options
	BuildTimeout time.Duration
	RunTimeout   time.Duration
	ProgramArgs  []string
	TestSources  []string
	Package      nativebuild.PackageTools
}

func Parse(command string, args []string, diagnostics io.Writer) (Options, error) {
	var o Options
	switch command {
	case "build", "run", "check", "emit", "test", "deps", "doctor", "package":
	default:
		return o, fmt.Errorf("unknown command %q", command)
	}
	f := flag.NewFlagSet("pomec "+command, flag.ContinueOnError)
	f.SetOutput(diagnostics)
	f.Usage = func() {
		suffix := ""
		if command == "run" {
			suffix = " [-- program-arguments...]"
		}
		source := " source.pome"
		if command == "test" {
			source = " [test.pome ...]"
		}
		if command == "doctor" {
			source = ""
		}
		fmt.Fprintf(diagnostics, "Usage: pomec %s [options]%s%s\n", command, source, suffix)
		f.PrintDefaults()
	}
	n := &o.Native
	if command == "build" || command == "run" || command == "test" || command == "package" {
		f.IntVar(&n.Jobs, "jobs", 0, "maximum concurrent native compilation jobs")
		f.IntVar(&n.Jobs, "j", 0, "alias for --jobs")
	}
	if command == "build" || command == "emit" || command == "package" {
		label := "output executable or object"
		if command == "emit" {
			label = "output artifact; defaults to stdout"
		}
		if command == "package" {
			label = "new CMake install prefix"
		}
		f.StringVar(&n.Output, "o", "", label)
	}
	if command == "run" {
		f.DurationVar(&o.RunTimeout, "run-timeout", 0, "program execution deadline; 0 means no limit")
	}
	if command == "test" {
		f.DurationVar(&o.RunTimeout, "run-timeout", 30*time.Second, "deadline per test execution; 0 means no limit")
	}
	if command == "emit" {
		sourcecli.FormatFlags(f, &n.Source, "cpp, kir or asm")
	}
	if command == "build" {
		f.BoolVar(&n.Object, "c", false, "compile a relocatable object without linking; requires explicit -o")
		f.StringVar(&n.Source.Library, "library", "", "public C++ namespace for a library object; requires -c")
		sourcecli.FreestandingFlags(f, &n.Source)
	}
	if command == "check" {
		f.StringVar(&n.Source.Library, "library", "", "check an exported library in this C++ namespace")
	}
	if command == "package" {
		packageFlags(f, &o)
	}
	f.StringVar(&n.Source.Frontend, "frontend", "", "checked frontend; defaults to the sibling pomeranian-frontend")
	f.StringVar(&n.Source.CPPBindings, "cpp-bindings", "", "reviewed native binding catalog JSON")
	f.StringVar(&n.Source.ModuleRoot, "module-root", "", "allowed source module root")
	f.StringVar(&n.Koichiro, "koichiro", os.Getenv("KIR_KOICHIRO"), "Koichiro release executable (defaults to the installed selection or koichiro on PATH)")
	if command != "deps" {
		f.StringVar(&n.CXX, "cxx", "", "host C++20 compiler (defaults to the installed selection or clang++)")
	}
	if command != "deps" && command != "doctor" {
		f.IntVar(&n.Optimize, "O", 2, "optimization level: 0, 1, 2 or 3")
	}
	boxSlots := -1
	if command != "doctor" && command != "deps" {
		f.BoolVar(&n.Source.DebugLocations, "g", false, "include source locations and native debug information")
		sourcecli.KIRLimitFlag(f, &n.Source)
		sourcecli.KoichiroChecksFlag(f, &n.Source)
		sourcecli.CPPDefinesFlag(f, &n.Source)
		f.IntVar(&boxSlots, "box-slots", -1, "optional scalar-owner pool capacity: 0..4096")
	}
	f.DurationVar(&o.BuildTimeout, "timeout", 2*time.Minute, "complete generation/check/build deadline")
	var includes, directories, libraries paths
	f.Var(&includes, "I", "native include directory (repeatable)")
	if command == "build" || command == "run" || command == "test" {
		f.Var(&directories, "L", "native library search directory (repeatable)")
		f.Var(&libraries, "l", "native library name (repeatable)")
	}
	o.flags(f, command)
	project := f.String("project", "", "version-1 project JSON (defaults to ./pomec.json without a source)")
	sources, program, err := parseList(f, args, command == "run")
	if err != nil {
		return o, err
	}
	if command == "doctor" && len(sources) != 0 {
		return o, fmt.Errorf("doctor accepts no source filenames")
	}
	if command != "test" && len(sources) > 1 {
		return o, fmt.Errorf("accepts one source filename")
	}
	selected := map[string]bool{}
	f.Visit(func(entry *flag.Flag) { selected[entry.Name] = true })
	if selected["jobs"] && selected["j"] || (selected["jobs"] || selected["j"]) && n.Jobs < 1 {
		return o, fmt.Errorf("use either --jobs or -j with a positive integer")
	}
	if selected["project"] && *project == "" {
		return o, fmt.Errorf("-project requires a nonempty configuration path")
	}
	if len(sources) > 0 {
		n.Source.SourceFile = sources[0]
	}
	n.IncludeDirs, n.LibraryDirs, n.Libraries = includes, directories, libraries
	o.ProgramArgs = program
	if err := o.resolve(command, *project, sources, selected); err != nil {
		return o, err
	}
	if !kir.ValidFrontendKIRLimit(n.Source.MaxKIRMiB) {
		return o, fmt.Errorf("-max-kir-mib must be 0..%d", kir.FrontendKIRMaxMiB)
	}
	if _, err := cppdefine.Parse(n.Source.CPPDefines); err != nil {
		return o, err
	}
	if command != "doctor" && n.Source.SourceFile == "" {
		return o, fmt.Errorf("accepts one source filename, from the CLI or project entry")
	}
	if command == "package" && (n.Source.Library == "" || n.Output == "" || n.Output == "-") {
		return o, fmt.Errorf("package requires a library name and output directory from -project or -library and -o")
	}
	if n.Object && (!selected["o"] || n.Output == "" || n.Output == "-") {
		return o, fmt.Errorf("build -c requires an explicit output path with -o")
	}
	if n.Object && (selected["L"] || selected["l"]) {
		return o, fmt.Errorf("build -c does not accept linker flags")
	}
	if command == "emit" && n.Source.Emit != "asm" && (selected["O"] || selected["cxx"]) {
		return o, fmt.Errorf("-O and -cxx require -emit asm")
	}
	if command == "emit" && n.Source.Emit == "asm" && (selected["target"] || selected["sysroot"]) {
		return o, fmt.Errorf("assembly emission currently requires the host target")
	}
	if o.BuildTimeout <= 0 || o.RunTimeout < 0 {
		return o, fmt.Errorf("-timeout must be positive and -run-timeout must be nonnegative")
	}
	if selected["box-slots"] {
		if boxSlots < 0 || boxSlots > 4096 {
			return o, fmt.Errorf("-box-slots must be 0..4096")
		}
		capacity := uint32(boxSlots)
		n.Source.BoxSlots = &capacity
	}
	if n.Source.Frontend == "" {
		n.Source.Frontend = sourcecli.DefaultFrontend()
	}
	var koichiroDefault, cxxDefault *string
	if command != "deps" && !selected["koichiro"] && n.Koichiro == "" {
		koichiroDefault = &n.Koichiro
	}
	if command != "deps" && !selected["cxx"] && n.CXX == "" {
		cxxDefault = &n.CXX
	}
	toolConfig, err := projectconfig.FillToolDefaults(koichiroDefault, cxxDefault)
	if err != nil {
		return o, err
	}
	if toolConfig != "" {
		n.ProtectedInputs = append(n.ProtectedInputs, toolConfig)
	}
	n.Source.Koichiro = n.Koichiro
	n.Source.CPPClang = n.CXX
	n.Source.KoichiroIncludeDirs = n.IncludeDirs
	return o, nil
}
