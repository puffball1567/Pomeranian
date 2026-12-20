package cppbindings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"strings"
)

// GenerateDiscoveredCatalog consumes the AST of discoveryTranslationUnit.
// All selected declarations must resolve; unsupported selections never disappear.
func GenerateDiscoveredCatalog(ast io.Reader, p DiscoveryPlan) ([]byte, error) {
	if err := validateDiscoveryPlan(p); err != nil {
		return nil, err
	}
	index, err := readDiscoveryAST(ast)
	if err != nil {
		return nil, err
	}
	result, err := discoverBindings(index, p, false, false)
	if err != nil {
		return nil, err
	}
	return encodeDiscoveredFunctions(p.Library, result.functions)
}

type discoveredBindings struct {
	functions []definition
	enums     []discoveredEnum
	enumNames map[kir.Type]string
}

// Live discovery verifies provisional computed exception specifications with
// Clang before exposing a binding.
func discoverBindings(x discoveryIndex, p DiscoveryPlan, verifyComputedNoexcept, automatic bool) (discoveredBindings, error) {
	var result discoveredBindings
	x.verifyComputedNoexcept = verifyComputedNoexcept
	types, err := x.scalarTypes()
	if err != nil {
		return result, err
	}
	for _, s := range p.Functions {
		if automatic && s.scalarOnly {
			binding, found, err := x.automaticEnum(p.Header, s.Symbol, types)
			if err != nil {
				return discoveredBindings{}, fmt.Errorf("discover %s (%s): %w", s.Name, s.Symbol, err)
			}
			if found {
				result.enums = append(result.enums, discoveredEnum{s.Name, s.Symbol, binding})
				continue
			}
		}
		f, err := x.selectFunction(p, s, types)
		if err != nil {
			return discoveredBindings{}, fmt.Errorf("discover %s (%s): %w", s.Name, s.Symbol, err)
		}
		result.functions = append(result.functions, f)
	}
	if automatic {
		result.enumNames = x.automaticEnumNames(result)
	}
	return result, nil
}

func encodeDiscoveredFunctions(name string, defs []definition) ([]byte, error) {
	b, err := json.MarshalIndent(document{Version: 1, Libraries: []library{{Name: name, Functions: defs}}}, "", "  ")
	if err != nil {
		return nil, err
	}
	catalog, err := Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if _, err = catalog.Prelude(); err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func (x discoveryIndex) selectFunction(p DiscoveryPlan, s DiscoverySelection, types map[string]kir.Type) (definition, error) {
	if s.Kind == "enum-member" {
		return x.enumMemberDefinition(p, s, types)
	}
	signature := s.Signature
	selectImplicitDefault := x.verifyComputedNoexcept && signature != nil && signature.Parameters != nil &&
		len(signature.Parameters) == 0 && signature.Result == kir.TypeVoid &&
		signature.Receiver == "" && signature.ReceiverQualifier == ""
	candidates, _, err := x.lookupMemberCandidates(s.Symbol, selectImplicitDefault)
	if err != nil {
		return definition{}, err
	}
	if chosen, found := x.usingEnumSelections[s.Name]; found && x.verifyComputedNoexcept {
		candidates = []discoveryFunction{{node: chosen}}
	}
	if len(candidates) == 0 {
		return definition{}, fmt.Errorf("native declaration not found")
	}
	seen := map[string]bool{}
	var unique []discoveryFunction
	for _, c := range candidates {
		if c.node.Kind == "CXXConstructorDecl" && x.specialMemberConstructor(c) {
			continue
		}
		key := c.node.Mangled
		if key == "" {
			key = c.node.Type.Qual + "|" + c.node.Kind
		}
		if !seen[key] {
			unique = append(unique, c)
			seen[key] = true
		}
	}
	if s.Signature == nil && len(unique) != 1 {
		return definition{}, fmt.Errorf("overloaded declaration requires an explicit signature selection")
	}
	var matches []definition
	var failures []string
	for _, c := range unique {
		f, err := x.functionDefinition(p, s, c, types)
		if err != nil {
			failures = append(failures, err.Error())
			continue
		}
		if s.Signature == nil || matchesDiscoverySignature(f, *s.Signature) {
			matches = append(matches, f)
		}
	}
	if len(matches) == 1 {
		borrowed := matches[0].Contract.NoEscape
		if borrowed && !s.NoEscape {
			return definition{}, fmt.Errorf("borrowed/object operations require an explicit noEscape promise")
		}
		if !borrowed && s.NoEscape {
			return definition{}, fmt.Errorf("noEscape selection requires a borrowed parameter")
		}
		return matches[0], nil
	}
	if len(matches) > 1 {
		return definition{}, fmt.Errorf("signature is ambiguous; specify parameterPassing or receiver")
	}
	if len(failures) > 0 {
		return definition{}, fmt.Errorf("no supported matching declaration: %s", strings.Join(failures, "; "))
	}
	return definition{}, fmt.Errorf("no declaration matches the selected signature")
}

func (x discoveryIndex) functionDefinition(p DiscoveryPlan, s DiscoverySelection, c discoveryFunction, types map[string]kir.Type) (definition, error) {
	n := c.node
	if s.scalarOnly && (c.owner != "" || n.Kind != "FunctionDecl") {
		return definition{}, fmt.Errorf("automatic imports require a free function")
	}
	if s.ResultPassing != "" && n.Kind == "CXXConstructorDecl" {
		return definition{}, fmt.Errorf("native reference projections cannot select constructors")
	}
	if n.Deleted || n.Defaulted == "deleted" {
		return definition{}, fmt.Errorf("native declaration is deleted")
	}
	if c.owner != "" {
		if c.access != "public" {
			return definition{}, fmt.Errorf("native member is not public")
		}
		if n.Kind == "CXXConstructorDecl" || n.Storage != "static" {
			return x.objectDefinition(p, s, c, types)
		}
	}
	if c.template {
		return definition{}, fmt.Errorf("function templates require explicit specialization bindings")
	}
	if n.Storage == "static" && c.owner == "" || n.Variadic {
		return definition{}, fmt.Errorf("internal-linkage or variadic native functions are unsupported")
	}
	result, noThrow, err := discoveryFunctionType(n.Type.Qual)
	exactPointer := n.Kind == "FunctionDecl" || n.Kind == "CXXMethodDecl" && n.Storage == "static"
	// Both free-function adapters use an exact noexcept function pointer,
	// including when inputs or results require native ownership or projection.
	if err != nil && x.verifyComputedNoexcept && c.linkage != "c" && exactPointer {
		if spelling, suffix, shapeErr := discoveryFunctionShape(n.Type.Qual); shapeErr == nil && computedNoexceptSuffix(suffix) {
			result, noThrow, err = spelling, true, nil
		}
	}
	if err != nil {
		return definition{}, err
	}
	if c.linkage != "c" && !noThrow {
		return definition{}, fmt.Errorf("C++ declaration must have a resolved nonthrowing exception specification")
	}
	f := definition{Name: s.Name, Parameters: []kir.Value{}, Contract: discoveryContract(p, s)}
	f.Contract.LanguageLinkage = c.linkage
	if c.owner != "" {
		f.Contract.Symbol = discoveryQualified(c.owner, n.Name)
	}
	if s.ResultPassing != "" && !discoveryStringResultMode(s.ResultPassing) {
		projection, _ := kir.NativeReferenceResultProjection(s.ResultPassing)
		if projection.Discard || c.linkage == "c" {
			return f, fmt.Errorf("free reference projections require C++ scalar/enum copies")
		}
		f.Result, err = x.projectedReferenceResult(result, c.scope, "", p.Header, types, s.ResultPassing)
		f.Contract.ResultPassing, f.Contract.ResultLifetime = s.ResultPassing, s.ResultLifetime
	} else {
		err = x.stringResultType(&f, s, result, c.scope, types, p.Header)
	}
	if err != nil {
		return f, err
	}
	if s.scalarOnly && f.Result != kir.TypeVoid && !automaticValue(f.Result, c.linkage) {
		return f, fmt.Errorf("automatic imports require a scalar, scoped enum or void result; use an explicit binding")
	}
	ownerResult := discoveryNativeOwner(f.Result)
	if ownerResult {
		f.Contract.ObjectOperation = "factory"
	}
	borrowed := false
	nativeArguments := false
	for _, child := range n.Inner {
		if child.Kind == "TemplateArgument" {
			return f, fmt.Errorf("template specializations require explicit bindings")
		}
		if child.Kind != "ParmVarDecl" {
			continue
		}
		spelling := discoveryDeclaredType(child.Type)
		typ, mode, err := x.objectArgumentType(spelling, c.scope, types, p.Header)
		if err != nil {
			return f, err
		}
		if s.scalarOnly && (mode != "value" || !automaticValue(typ, c.linkage)) {
			return f, fmt.Errorf("automatic imports require by-value scalar parameters or scoped enums; use an explicit binding")
		}
		f.Parameters = append(f.Parameters, discoveryArgument(fmt.Sprintf("p%d", len(f.Parameters)), typ, mode))
		f.Contract.ParameterPassing = append(f.Contract.ParameterPassing, mode)
		borrowed = borrowed || mode == "const-ref" || mode == "ref" || mode == "rvalue-ref" || mode == "const-rvalue-ref" || typ == kir.TypeString && mode != "string-value"
		nativeArguments = nativeArguments || discoveryNativeOwner(typ)
	}
	if len(f.Parameters) > 64 {
		return f, fmt.Errorf("native declaration exceeds 64 parameters")
	}
	f.Contract.NoEscape = borrowed || ownerResult || nativeArguments
	if nativeArguments && !ownerResult {
		f.Contract.ObjectOperation = "function"
	}
	return f, nil
}

func matchesDiscoverySignature(f definition, s DiscoverySignature) bool {
	if s.ReceiverQualifier != "" && s.ReceiverQualifier != f.Contract.ReceiverQualifier {
		return false
	}
	if s.Receiver != "" {
		if s.Receiver == "const" && f.Contract.ObjectOperation != "const-method" || s.Receiver == "mutable" && f.Contract.ObjectOperation != "method" {
			return false
		}
	}
	parameters, result := f.Parameters, f.Result
	if f.Contract.ObjectOperation == "constructor" {
		result = kir.TypeVoid
	}
	if f.Contract.ObjectOperation == "method" || f.Contract.ObjectOperation == "const-method" {
		parameters = parameters[1:]
	}
	if result != s.Result || len(parameters) != len(s.Parameters) {
		return false
	}
	for i, p := range parameters {
		if p.Type != s.Parameters[i] {
			return false
		}
		if len(s.ParameterPassing) != 0 {
			mode := "value"
			if len(f.Contract.ParameterPassing) != 0 {
				index := i
				if f.Contract.ObjectOperation == "method" || f.Contract.ObjectOperation == "const-method" {
					index++
				}
				mode = f.Contract.ParameterPassing[index]
			}
			if mode != s.ParameterPassing[i] {
				return false
			}
		}
	}
	return true
}
