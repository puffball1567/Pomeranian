package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"go/types"
	"sort"
	"strings"

	"github.com/puffball1567/pomeranian/internal/ownership"
)

type abiManifest struct {
	Version   int           `json:"version"`
	ABI       string        `json:"abi"`
	Package   string        `json:"package"`
	Handles   []abiHandle   `json:"handles,omitempty"`
	Functions []abiFunction `json:"functions"`
}

type abiHandle struct {
	GoType  string `json:"goType"`
	GoName  string `json:"goName"`
	C       string `json:"cType"`
	Release string `json:"release"`
}

type abiFunction struct {
	GoName    string     `json:"goName"`
	Symbol    string     `json:"symbol"`
	Ownership string     `json:"ownership"`
	Params    []abiParam `json:"params"`
	Result    *abiType   `json:"result,omitempty"`
	Kind      string     `json:"kind,omitempty"`
	Receiver  string     `json:"receiver,omitempty"`
	Handle    string     `json:"handleResult,omitempty"`
}

type abiParam struct {
	Name string `json:"name"`
	abiType
}

type abiType struct {
	Go  string `json:"goType"`
	C   string `json:"cType"`
	Nim string `json:"nimType"`
}

func generateABIArtifacts(pkg *types.Package, manifest *ownership.Manifest) (manifestJSON, header, facade []byte, err error) {
	if manifest == nil {
		return nil, nil, nil, nil
	}
	var names []string
	for name, rule := range manifest.Functions {
		if rule.Export != nil {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil, nil, nil, nil
	}
	sort.Strings(names)
	document := abiManifest{Version: 1, ABI: "C", Package: pkg.Name()}
	var typeNames []string
	for name, rule := range manifest.Types {
		if rule.Export != nil {
			typeNames = append(typeNames, name)
		}
	}
	sort.Strings(typeNames)
	for _, name := range typeNames {
		document.Handles = append(document.Handles, abiHandle{GoType: name, GoName: name + "Handle", C: "uint64_t", Release: manifest.Types[name].Export.Release})
	}
	for _, name := range names {
		function := lookupManifestFunction(pkg, name)
		signature := function.Type().(*types.Signature)
		entry := abiFunction{GoName: name, Symbol: manifest.Functions[name].Export.Name, Ownership: "value-copy", Params: []abiParam{}}
		for i := 0; i < signature.Params().Len(); i++ {
			param := signature.Params().At(i)
			entry.Params = append(entry.Params, abiParam{Name: abiParameterKey(param, i), abiType: abiScalarType(param.Type())})
		}
		if signature.Results().Len() == 1 {
			if target := pointerNamed(signature.Results().At(0).Type()); target != nil {
				entry.Kind = "constructor"
				entry.Ownership = "owned-handle"
				entry.Handle = target.Obj().Name()
			} else {
				result := abiScalarType(signature.Results().At(0).Type())
				entry.Result = &result
			}
		}
		if receiver := signature.Recv(); receiver != nil {
			entry.Kind = "method"
			entry.Ownership = "borrowed-handle"
			entry.Receiver = pointerNamed(receiver.Type()).Obj().Name()
			entry.GoName = function.Name()
		}
		document.Functions = append(document.Functions, entry)
	}
	manifestJSON, err = json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, nil, nil, err
	}
	manifestJSON = append(manifestJSON, '\n')
	header = generateCHeader(document)
	facade, err = generateGoFacade(document)
	if err != nil {
		return nil, nil, nil, err
	}
	return manifestJSON, header, facade, nil
}

func abiScalarType(t types.Type) abiType {
	basic := types.Unalias(t).(*types.Basic)
	switch basic.Kind() {
	case types.Bool:
		return abiType{Go: "bool", C: "uint8_t", Nim: "uint8"}
	case types.Int8:
		return abiType{Go: "int8", C: "int8_t", Nim: "int8"}
	case types.Int16:
		return abiType{Go: "int16", C: "int16_t", Nim: "int16"}
	case types.Int32:
		return abiType{Go: "int32", C: "int32_t", Nim: "int32"}
	case types.Int64:
		return abiType{Go: "int64", C: "int64_t", Nim: "int64"}
	case types.Uint8:
		return abiType{Go: "uint8", C: "uint8_t", Nim: "uint8"}
	case types.Uint16:
		return abiType{Go: "uint16", C: "uint16_t", Nim: "uint16"}
	case types.Uint32:
		return abiType{Go: "uint32", C: "uint32_t", Nim: "uint32"}
	case types.Uint64:
		return abiType{Go: "uint64", C: "uint64_t", Nim: "uint64"}
	case types.Float32:
		return abiType{Go: "float32", C: "float", Nim: "float32"}
	case types.Float64:
		return abiType{Go: "float64", C: "double", Nim: "float64"}
	default:
		panic("validated C ABI scalar has no mapping")
	}
}

func generateCHeader(document abiManifest) []byte {
	var output strings.Builder
	output.WriteString("#ifndef GO_TO_NIM_GENERATED_H\n#define GO_TO_NIM_GENERATED_H\n\n")
	output.WriteString("#include <stdint.h>\n\n")
	output.WriteString("#ifdef __cplusplus\nextern \"C\" {\n#endif\n\n")
	for _, function := range document.Functions {
		if function.Kind == "constructor" || function.Kind == "method" {
			var params []string
			if function.Kind == "method" {
				params = append(params, "uint64_t handle")
			}
			for index, param := range function.Params {
				params = append(params, fmt.Sprintf("%s arg%d", param.C, index))
			}
			if function.Kind == "constructor" {
				params = append(params, "uint64_t *out_handle")
			} else if function.Result != nil {
				params = append(params, function.Result.C+" *out_result")
			}
			fmt.Fprintf(&output, "uint8_t %s(%s);\n", function.Symbol, strings.Join(params, ", "))
			continue
		}
		result := "void"
		if function.Result != nil {
			result = function.Result.C
		}
		var params []string
		for index, param := range function.Params {
			params = append(params, fmt.Sprintf("%s arg%d", param.C, index))
		}
		if len(params) == 0 {
			params = append(params, "void")
		}
		fmt.Fprintf(&output, "%s %s(%s);\n", result, function.Symbol, strings.Join(params, ", "))
	}
	for _, handle := range document.Handles {
		fmt.Fprintf(&output, "uint8_t %s(uint64_t handle);\n", handle.Release)
	}
	output.WriteString("\n#ifdef __cplusplus\n}\n#endif\n\n#endif\n")
	return []byte(output.String())
}

func generateGoFacade(document abiManifest) ([]byte, error) {
	var output bytes.Buffer
	output.WriteString("// Code generated by go-to-nim. DO NOT EDIT.\n")
	output.WriteString("// Scalar values cross this boundary by value; no Go or Nim managed reference is shared.\n")
	output.WriteString("package generatedabi\n\n")
	output.WriteString("/*\n#cgo LDFLAGS: -L${SRCDIR} -Wl,-rpath,${SRCDIR} -lgenerated\n#include \"generated.h\"\n*/\n")
	output.WriteString("import \"C\"\n\n")
	for _, handle := range document.Handles {
		fmt.Fprintf(&output, "type %s struct { value C.uint64_t }\n\n", handle.GoName)
		fmt.Fprintf(&output, "func (handle *%s) Close() bool {\n", handle.GoName)
		output.WriteString("\tif handle == nil || handle.value == 0 { return true }\n")
		fmt.Fprintf(&output, "\tif C.%s(handle.value) == 0 { return false }\n", handle.Release)
		output.WriteString("\thandle.value = 0\n\treturn true\n}\n\n")
		fmt.Fprintf(&output, "func (handle *%s) IsClosed() bool {\n", handle.GoName)
		output.WriteString("\treturn handle == nil || handle.value == 0\n}\n\n")
	}
	for _, function := range document.Functions {
		var params []string
		var args []string
		for index, param := range function.Params {
			name := fmt.Sprintf("arg%d", index)
			params = append(params, name+" "+param.Go)
			args = append(args, goToCExpression(name, param))
		}
		result := ""
		if function.Result != nil {
			result = " " + function.Result.Go
		}
		if function.Kind == "constructor" {
			fmt.Fprintf(&output, "func %s(%s) (*%sHandle, bool) {\n", function.GoName, strings.Join(params, ", "), function.Handle)
			writeBoolWireDecls(&output, function.Params)
			output.WriteString("\tvar out C.uint64_t\n")
			args = append(args, "&out")
			fmt.Fprintf(&output, "\tif C.%s(%s) == 0 { return nil, false }\n", function.Symbol, strings.Join(args, ", "))
			fmt.Fprintf(&output, "\treturn &%sHandle{value: out}, true\n}\n\n", function.Handle)
			continue
		}
		if function.Kind == "method" {
			fmt.Fprintf(&output, "func (handle *%sHandle) %s(%s)", function.Receiver, function.GoName, strings.Join(params, ", "))
			if function.Result == nil {
				output.WriteString(" bool {\n")
			} else {
				fmt.Fprintf(&output, " (%s, bool) {\n", function.Result.Go)
			}
			if function.Result == nil {
				output.WriteString("\tif handle == nil || handle.value == 0 { return false }\n")
			} else {
				output.WriteString("\tif handle == nil || handle.value == 0 { return 0, false }\n")
			}
			writeBoolWireDecls(&output, function.Params)
			callArgs := append([]string{"handle.value"}, args...)
			if function.Result != nil {
				fmt.Fprintf(&output, "\tvar out C.%s\n", cgoTypeName(function.Result.C))
				callArgs = append(callArgs, "&out")
			}
			if function.Result == nil {
				fmt.Fprintf(&output, "\treturn C.%s(%s) != 0\n}\n\n", function.Symbol, strings.Join(callArgs, ", "))
			} else if function.Result.Go == "bool" {
				fmt.Fprintf(&output, "\tif C.%s(%s) == 0 { return false, false }\n\treturn out != 0, true\n}\n\n", function.Symbol, strings.Join(callArgs, ", "))
			} else {
				fmt.Fprintf(&output, "\tif C.%s(%s) == 0 { return 0, false }\n\treturn %s(out), true\n}\n\n", function.Symbol, strings.Join(callArgs, ", "), function.Result.Go)
			}
			continue
		}
		fmt.Fprintf(&output, "func %s(%s)%s {\n", function.GoName, strings.Join(params, ", "), result)
		writeBoolWireDecls(&output, function.Params)
		call := fmt.Sprintf("C.%s(%s)", function.Symbol, strings.Join(args, ", "))
		if function.Result == nil {
			fmt.Fprintf(&output, "\t%s\n", call)
		} else if function.Result.Go == "bool" {
			fmt.Fprintf(&output, "\treturn %s != 0\n", call)
		} else {
			fmt.Fprintf(&output, "\treturn %s(%s)\n", function.Result.Go, call)
		}
		output.WriteString("}\n\n")
	}
	return format.Source(output.Bytes())
}

func writeBoolWireDecls(output *bytes.Buffer, params []abiParam) {
	for index, param := range params {
		if param.Go == "bool" {
			fmt.Fprintf(output, "\tvar wire%d C.uint8_t\n\tif arg%d { wire%d = 1 }\n", index, index, index)
		}
	}
}

func cgoTypeName(cType string) string {
	return map[string]string{
		"int8_t": "int8_t", "int16_t": "int16_t", "int32_t": "int32_t", "int64_t": "int64_t",
		"uint8_t": "uint8_t", "uint16_t": "uint16_t", "uint32_t": "uint32_t", "uint64_t": "uint64_t",
		"float": "float", "double": "double",
	}[cType]
}

func lookupManifestFunction(pkg *types.Package, name string) *types.Func {
	if typeName, methodName, ok := strings.Cut(name, "."); ok {
		object, _ := pkg.Scope().Lookup(typeName).(*types.TypeName)
		if object == nil {
			return nil
		}
		named, _ := types.Unalias(object.Type()).(*types.Named)
		if named == nil {
			return nil
		}
		for index := 0; index < named.NumMethods(); index++ {
			if method := named.Method(index); method.Name() == methodName {
				return method
			}
		}
		return nil
	}
	function, _ := pkg.Scope().Lookup(name).(*types.Func)
	return function
}

func abiParameterKey(param *types.Var, index int) string {
	if param.Name() != "" {
		return param.Name()
	}
	return fmt.Sprintf("arg%d", index)
}

func goToCExpression(name string, typ abiParam) string {
	if typ.Go == "bool" {
		return strings.Replace(name, "arg", "wire", 1)
	}
	cgoType := cgoTypeName(typ.C)
	return fmt.Sprintf("C.%s(%s)", cgoType, name)
}
