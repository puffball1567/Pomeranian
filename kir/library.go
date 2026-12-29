package kir

import (
	"fmt"
	"go/format"
	"go/token"
	"strings"
)

// LibraryArtifact contains one Go package source or a C++ translation unit and
// its self-contained public header. The caller chooses artifact file paths.
type LibraryArtifact struct {
	Source []byte
	Header []byte
}

func libraryScalar(t Type) bool {
	switch t {
	case TypeBool, TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeF32, TypeF64:
		return true
	}
	return false
}

// Public records are translated field-by-field rather than exposing private
// slots.
func libraryValue(t Type) bool {
	if _, element, ok := ArrayInfo(t); ok {
		return libraryValue(element)
	}
	if parameters, result, ok := FunctionInfo(t); ok {
		if libraryTypeContainsRecord(t) {
			return false
		}
		if result != TypeVoid && !libraryValue(result) {
			return false
		}
		for _, parameter := range parameters {
			if !libraryValue(parameter) {
				return false
			}
		}
		return true
	}
	if fields, ok := RecordInfo(t); ok {
		for _, field := range fields {
			if !portableLibraryName(field.Name) || !libraryValue(field.Type) {
				return false
			}
		}
		return true
	}
	return libraryScalar(t) || t == TypeString
}

func validateLibrary(m Module, functions map[string]Function) error {
	if m.Entry != "" {
		return fmt.Errorf("KIR library must not declare an executable entry")
	}
	if len(m.Exports) == 0 {
		return fmt.Errorf("KIR library requires at least one explicit public function")
	}
	for _, f := range m.Functions {
		if !f.ExportC {
			continue
		}
		if !portableLibraryName(f.ExportSymbol) || f.ExportSymbol == "main" || f.ExportSymbol == "std" || strings.HasPrefix(f.ExportSymbol, "kir_") || strings.HasPrefix(f.ExportSymbol, "source_fn_") {
			return fmt.Errorf("KIR library C ABI exports require an explicit portable non-reserved symbol")
		}
		listed := false
		for _, e := range m.Exports {
			if e.Symbol == f.Symbol && e.Name == f.ExportSymbol {
				listed = true
			}
		}
		if !listed {
			return fmt.Errorf("KIR library C ABI exports require a matching explicit public export")
		}
	}
	names, symbols := map[string]bool{}, map[string]bool{}
	for _, e := range m.Exports {
		// Use one portable spelling contract for both targets. Go capitalizes
		// the first ASCII letter; detect collisions before either backend runs.
		if !portableLibraryName(e.Name) {
			return fmt.Errorf("KIR library public name %q is not a portable identifier", e.Name)
		}
		name := publicGoName(e.Name)
		if names[name] || symbols[e.Symbol] {
			return fmt.Errorf("KIR library duplicate public name or symbol: %s", e.Name)
		}
		names[name], symbols[e.Symbol] = true, true
		f, ok := functions[e.Symbol]
		if !ok || f.Throws || len(f.TypeParameters) != 0 || f.ForeignCPP != nil {
			return fmt.Errorf("KIR library export %s requires a concrete local function", e.Name)
		}
		// The native C++ wrapper of a C ABI struct signature uses the same
		// global declaration as the C header. The private implementation of
		// a C export is validated again after its C linkage is removed.
		cStruct := cABIStruct
		if f.Result != TypeVoid && !libraryValue(f.Result) && !cStruct(f.Result) {
			return fmt.Errorf("KIR library export %s requires a public scalar, string, array, callback, record or void result", e.Name)
		}
		for _, p := range f.Parameters {
			if !libraryValue(p.Type) && !cStruct(p.Type) {
				return fmt.Errorf("KIR library export %s requires public scalar, string, array, callback or record parameters", e.Name)
			}
		}
	}
	if len(libraryRecordTypes(m)) != 0 {
		for _, e := range m.Exports {
			if e.Name == "types" {
				return fmt.Errorf("public record API reserves the types namespace")
			}
		}
	}
	return nil
}

func publicGoName(name string) string { return strings.ToUpper(name[:1]) + name[1:] }

// Restrict generated public identifiers to a portable ASCII subset. Keywords
// include C++20 and Go; reserved implementation names must never be generated.
func portableLibraryName(name string) bool {
	if name == "" || !((name[0] >= 'a' && name[0] <= 'z') || (name[0] >= 'A' && name[0] <= 'Z')) || strings.Contains(name, "__") || token.Lookup(name).IsKeyword() {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	const keywords = " alignas alignof and and_eq asm atomic_cancel atomic_commit atomic_noexcept auto bitand bitor bool break case catch char char8_t char16_t char32_t class compl concept const consteval constexpr constinit const_cast continue co_await co_return co_yield decltype default delete do double dynamic_cast else enum explicit export extern false float for friend goto if inline int long mutable namespace new noexcept not not_eq nullptr operator or or_eq private protected public reflexpr register reinterpret_cast requires return short signed sizeof static static_assert static_cast struct switch synchronized template this thread_local throw true try typedef typeid typename union unsigned using virtual void volatile wchar_t while xor xor_eq "
	return !strings.Contains(keywords, " "+name+" ")
}

// EmitLibrary emits a scalar/string/fixed-array/callback/record API without exposing internal
// helpers. C++ uses native namespace linkage and noexcept, plus selected global
// C ABI entry points. Go uses ordinary exported package functions and rejects C ABI
// selections. No allocator or ownership runtime is added at the boundary.
func EmitLibrary(module Module, backend Backend, name string) (LibraryArtifact, error) {
	if err := Validate(module); err != nil {
		return LibraryArtifact{}, err
	}
	if !module.Library {
		return LibraryArtifact{}, fmt.Errorf("library output requires a library module")
	}
	if !portableLibraryName(name) || name == "main" || name == "std" || strings.HasPrefix(name, "kir_") {
		return LibraryArtifact{}, fmt.Errorf("library package/namespace %q is reserved or invalid", name)
	}
	if backend != BackendGo && backend != BackendCPP {
		return LibraryArtifact{}, fmt.Errorf("library output requires go or cpp")
	}
	if err := validateTarget(module, backend); err != nil {
		return LibraryArtifact{}, err
	}
	if backend == BackendGo && len(libraryRecordTypes(module)) != 0 {
		return LibraryArtifact{}, fmt.Errorf("public record library output requires cpp")
	}
	for _, f := range module.Functions {
		if f.ExportC && backend != BackendCPP {
			return LibraryArtifact{}, fmt.Errorf("C ABI library output requires cpp")
		}
		if f.ExportC && f.ExportSymbol == name {
			return LibraryArtifact{}, fmt.Errorf("C ABI export conflicts with library namespace")
		}
	}
	private := module
	private.Functions = append([]Function(nil), module.Functions...)
	symbols := directLibraryCExports(module)
	for i := range private.Functions {
		f := &private.Functions[i]
		f.Name = fmt.Sprintf("kir_library_callable_%d", i)
		if _, direct := symbols[f.Symbol]; !direct {
			symbols[f.Symbol] = f.Name
		}
	}
	private = renameExecutableSymbols(private, symbols)
	if backend == BackendCPP {
		for i, original := range module.Functions {
			if original.ExportC && cABIUsesRecord(original) {
				private.Functions[i].ExportC = false
				private.Functions[i].ExportSymbol = ""
			}
		}
		private = InferOwnership(private)
	}
	functions := functionMap(private)
	var declarations, wrappers strings.Builder
	for _, e := range private.Exports {
		f := functions[e.Symbol]
		var params, args []string
		for i, p := range f.Parameters {
			arg := fmt.Sprintf("p%d", i)
			if backend == BackendCPP && isNativeStruct(p.Type) {
				args = append(args, cppCABIRecordTransfer(p.Type, arg, false))
			} else if backend == BackendCPP && libraryTypeContainsRecord(p.Type) {
				args = append(args, cppLibraryTransfer(p.Type, arg, "private"))
			} else if backend == BackendCPP && typeUsesStrings(p.Type) {
				// The wrapper owns its by-value parameter. Transfer it to the
				// implementation instead of copying its buffers a second time.
				args = append(args, "::std::move("+arg+")")
			} else {
				args = append(args, arg)
			}
			if backend == BackendGo {
				params = append(params, arg+" "+goType(p.Type))
			} else {
				params = append(params, cppLibraryType(p.Type, name)+" "+arg)
			}
		}
		call := f.Symbol + "(" + strings.Join(args, ", ") + ")"
		if backend == BackendCPP && libraryTypeContainsRecord(f.Result) {
			call = "::kir_library_to_public(" + call + ")"
		}
		if backend == BackendCPP && isNativeStruct(f.Result) {
			call = cppCABIRecordTransfer(f.Result, call, true)
		}
		if f.Result != TypeVoid {
			call = "return " + call
		}
		if backend == BackendGo {
			result := ""
			if f.Result != TypeVoid {
				result = " " + goType(f.Result)
			}
			fmt.Fprintf(&wrappers, "\nfunc %s(%s)%s { %s }\n", publicGoName(e.Name), strings.Join(params, ", "), result, call)
		} else {
			if body := cppLibraryTextBody(f, functions); body != "" {
				call = body
			}
			header := fmt.Sprintf("%s %s(%s) noexcept", cppLibraryType(f.Result, name), e.Name, strings.Join(params, ", "))
			if f.MustUseResult {
				header = "// @must_use\n[[nodiscard]] " + header
			}
			fmt.Fprintf(&declarations, "%s;\n", header)
			fmt.Fprintf(&wrappers, "%s { %s; }\n", header, strings.Replace(call, f.Symbol+"(", "::"+f.Symbol+"(", 1))
		}
	}
	if backend == BackendGo {
		code, err := emitGoModule(private, name)
		if err != nil {
			return LibraryArtifact{}, err
		}
		code, err = format.Source(append(code, wrappers.String()...))
		if err != nil {
			return LibraryArtifact{}, err
		}
		return LibraryArtifact{Source: code}, nil
	}
	code, err := emitOwnedCPPModule(private, false)
	if err != nil {
		return LibraryArtifact{}, err
	}
	// Emit identical declarations into the implementation so compilation checks
	// definitions without depending on a caller-selected header filename.
	types := cppLibraryRecordDeclarations(private, name)
	api := cppCABIStructPrelude(module.Functions) + "namespace " + name + " {\n" + types + declarations.String()
	code = append(code, []byte("\n"+api+"}\n"+cppLibraryRecordAdapters(private, name)+"namespace "+name+" {\n"+wrappers.String()+"}\n")...)
	code = append(code, emitCPPCABIRecords(module, private)...)
	includes := "#include <cstdint>\n#include <array>\n#include <type_traits>\n"
	for _, e := range private.Exports {
		f := functions[e.Symbol]
		usesStrings := typeUsesStrings(f.Result)
		for _, p := range f.Parameters {
			usesStrings = usesStrings || typeUsesStrings(p.Type)
		}
		if usesStrings {
			includes += "#include <string>\n"
			break
		}
	}
	header := "// Code generated from KIR. DO NOT EDIT.\n#pragma once\n" + includes + cppPointerWidthContract(module.PointerBits) + cppDataModelContract(module.DataModel) + api + "}\n"
	code, err = appendSourceKoichiroChecks(private, code)
	return LibraryArtifact{Source: code, Header: []byte(header)}, err
}
