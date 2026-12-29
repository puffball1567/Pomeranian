package cppbindings

import (
	"cmp"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"github.com/puffball1567/pomeranian/kir"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// cAdapterPrelude includes C library headers before any extern "C" block. Their
// C++ forms may declare templates, which are invalid inside such a block.
const cAdapterPrelude = `#include <array>
#include <cstddef>
#include <cstdint>
#include <limits>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string>
#include <string.h>
#include <time.h>
#include <type_traits>
#include <utility>
`

type cLibrary struct {
	header, text string
	functions    map[string]kir.Function
	enums        map[string]enumBinding
	types        map[string]kir.Type
}

type cGenerator struct {
	config             CHeader
	index              cIndex
	declarationContext context.Context
	declarationOptions DiscoveryOptions
	contracts          cContracts
	// guarded lists imported functions with a pointer contract.
	guarded   []string
	namespace string
	header    string
	handles   map[cType]cHandle
	queues    []*cRetainedQueue
	enums     map[string]kir.Type
	enumText  map[string]string
	// recordReturns holds the native spellings of projected C record results.
	recordReturns []string
	recordLayouts map[string][]string
	// nativeStructs maps C struct tags to their named native types.
	nativeStructs map[string]kir.Type
	layoutChecks  string
	calls         strings.Builder
	result        cLibrary
}

func discoverC(ctx context.Context, config CHeader, names []string, options DiscoveryOptions) (cLibrary, error) {
	index, err := parseCHeader(ctx, config, nil, options)
	if err != nil {
		return cLibrary{}, err
	}
	contracts, err := readCContracts(ctx, config, options)
	if err != nil {
		return cLibrary{}, err
	}
	if err := validateNativeStructNames(config); err != nil {
		return cLibrary{}, err
	}
	if strings.TrimSpace(config.TrustReason) == "" {
		config.TrustReason = "Koichiro verified the memory contracts of the registered C implementation; its other behavior is trusted."
	}
	g := cGenerator{config: config, index: index, declarationContext: ctx, declarationOptions: options,
		contracts: contracts, namespace: "pomec_c_" + config.Name, header: "pomec-c/" + config.Name + ".hpp",
		handles: map[cType]cHandle{}, enums: map[string]kir.Type{}, enumText: map[string]string{}}
	g.result = cLibrary{header: g.header, functions: map[string]kir.Function{}, enums: map[string]enumBinding{}, types: map[string]kir.Type{}}
	if err := g.registerHandles(); err != nil {
		return cLibrary{}, err
	}
	if err := g.registerQueues(); err != nil {
		return cLibrary{}, err
	}
	var constants []string
	for _, name := range names {
		if !cppdefine.IsIdentifier(name) {
			return cLibrary{}, fmt.Errorf("%q is not a C identifier", name)
		}
		known, err := g.declaration(name)
		if err != nil {
			return cLibrary{}, fmt.Errorf("%s: %w", name, err)
		}
		if !known {
			constants = append(constants, name)
		}
	}
	if err := g.constants(ctx, constants, options); err != nil {
		return cLibrary{}, err
	}
	g.layoutChecks, err = g.cRecordLayoutChecks(ctx, options)
	if err != nil {
		return cLibrary{}, err
	}
	if err := verifyCImplementation(ctx, config, g.guarded, options); err != nil {
		return cLibrary{}, err
	}
	g.result.text = g.text()
	return g.result, nil
}

func (g *cGenerator) handle(t cType) (cHandle, kir.Type, bool) {
	t.constant = false
	handle, ok := g.handles[t]
	return handle, kir.NativeObjectType(g.header, g.namespace+"::"+handle.Type), ok
}

func cParameters(function cNode) []cNode {
	var result []cNode
	for _, node := range function.Inner {
		if node.Kind == "ParmVarDecl" {
			result = append(result, node)
		}
	}
	return result
}

func (g *cGenerator) function(name string) (cNode, error) {
	declarations := g.index.functions[name]
	if len(declarations) == 0 {
		return cNode{}, fmt.Errorf("C function is not declared")
	}
	// Prefer a redeclaration that names its parameters, for output selection.
	best, named := cNode{}, -1
	for _, declaration := range declarations {
		// C through C17 distinguishes an unspecified parameter list from
		// a zero-argument prototype. A later declaration can supply the latter.
		if len(cParameters(declaration)) == 0 && !declaration.Variadic {
			if strings.HasSuffix(declaration.Type.Desugared, "(void)") {
				declaration.Type.Qual = declaration.Type.Desugared
			}
			if !strings.HasSuffix(declaration.Type.Qual, "(void)") {
				continue
			}
		}
		count := 0
		for _, parameter := range cParameters(declaration) {
			if parameter.Name != "" {
				count++
			}
		}
		if count > named {
			best, named = declaration, count
		}
	}
	if best.Variadic {
		return cNode{}, fmt.Errorf("variadic C functions are unsupported")
	}
	if named < 0 {
		return cNode{}, fmt.Errorf("C function has no prototype; declare it with (void)")
	}
	minimums, err := g.cParameterMinimums(name, declarations, len(cParameters(best)))
	if err != nil {
		return cNode{}, err
	}
	if slices.ContainsFunc(minimums, func(minimum uint64) bool { return minimum != 0 }) {
		best.Inner = slices.Clone(best.Inner)
		index := 0
		for i := range best.Inner {
			if best.Inner[i].Kind == "ParmVarDecl" {
				best.Inner[i].Minimum = minimums[index]
				index++
			}
		}
	}
	return best, nil
}

func (g *cGenerator) cFunctionWithoutArrayMinimums(name string) (cNode, error) {
	declaration, err := g.function(name)
	if err == nil && slices.ContainsFunc(cParameters(declaration), func(p cNode) bool { return p.Minimum != 0 }) {
		return cNode{}, fmt.Errorf("%s: static C array parameters require checked buffer projections", name)
	}
	return declaration, err
}

// declaration adds one type or function. It reports false for other names.
func (g *cGenerator) declaration(name string) (bool, error) {
	for _, queue := range g.queues {
		if queue.emitOperation(g, name) {
			return true, nil
		}
	}
	if len(g.index.functions[name]) != 0 {
		return true, g.call(name)
	}
	for _, handle := range g.handles {
		typ := kir.NativeObjectType(g.header, g.namespace+"::"+handle.Type)
		if name == handle.Type {
			g.result.types[name] = typ
			return true, nil
		}
		// A C constructor can return null, so every handle has a test for it.
		if name == "has"+handle.Type {
			fmt.Fprintf(&g.calls, "inline bool present_%s(const %s& p0) noexcept { return p0.present(); }\n", handle.Type, handle.Type)
			g.add(name, "present_"+handle.Type, []kir.Type{typ}, []string{"const-ref"}, kir.TypeBool)
			return true, nil
		}
		// An empty owner receives a handle written through T ** by the
		// direct form of an allocator.
		if name == "null"+handle.Type {
			fmt.Fprintf(&g.calls, "inline %s null_%s() noexcept { return %s(nullptr); }\n", handle.Type, handle.Type, handle.Type)
			g.add(name, "null_"+handle.Type, nil, nil, typ)
			return true, nil
		}
	}
	spelling := name
	if _, ok := g.index.typedefs[name]; !ok {
		for _, tag := range []string{"struct ", "enum "} {
			if _, ok := g.index.tags[tag+name]; ok {
				spelling = tag + name
			}
		}
		if spelling == name {
			return false, nil
		}
	}
	resolved, err := g.index.resolve(spelling)
	if err != nil {
		return false, err
	}
	typ, err := g.value(resolved, 0)
	if err != nil {
		if resolved.stars <= 1 && strings.HasPrefix(resolved.base, "struct ") {
			return false, fmt.Errorf("%w; declare its @allocator with alloc and free functions to import an opaque type", err)
		}
		return false, err
	}
	if _, _, _, ok := kir.NativeEnumInfo(typ); ok {
		binding := enumBinding{typ: typ, header: g.header}
		for _, member := range g.index.tags[resolved.base].Inner {
			if member.Kind == "EnumConstantDecl" && validDiscoveryTypeName(member.Name) {
				binding.members = append(binding.members, member.Name)
			}
		}
		g.result.enums[name] = binding
	} else {
		g.result.types[name] = typ
	}
	return true, nil
}

// value maps a complete by-value C type.
func (g *cGenerator) value(t cType, depth int) (kir.Type, error) {
	if t.stars != 0 {
		return "", fmt.Errorf("unsupported C pointer to %s", t.base)
	}
	if typ, ok := cScalarTypes[t.base]; ok {
		return typ, nil
	}
	if strings.HasPrefix(t.base, "enum ") {
		return g.enum(t.base)
	}
	node, ok := g.index.tags[t.base]
	if !ok || !strings.HasPrefix(t.base, "struct ") {
		return "", fmt.Errorf("unsupported C value type %s", t.base)
	}
	if !node.Complete {
		return "", fmt.Errorf("C struct %s is incomplete", strings.TrimPrefix(t.base, "struct "))
	}
	if g.nativeStructSelected(t) {
		return g.nativeStruct(t, node, depth)
	}
	fields, err := g.recordValueFields(node, depth)
	if err != nil {
		return "", fmt.Errorf("C %s: %w", t.base, err)
	}
	typ := kir.RecordType(fields)
	if _, ok := kir.CRecordLeaves(typ); !ok {
		return "", fmt.Errorf("unsupported C struct %s", strings.TrimPrefix(t.base, "struct "))
	}
	if err := g.noteCRecordLayout(t.base, node); err != nil {
		return "", err
	}
	return typ, nil
}

// enum gives a C enum a scoped identity. Assertions check its C representation.
func (g *cGenerator) enum(base string) (kir.Type, error) {
	if typ, ok := g.enums[base]; ok {
		return typ, nil
	}
	name := strings.TrimPrefix(base, "enum ")
	underlying, native := kir.TypeU32, "std::uint32_t"
	var members []string
	for _, member := range g.index.tags[base].Inner {
		if member.Kind != "EnumConstantDecl" {
			continue
		}
		if len(member.Inner) != 0 {
			if value, _ := member.Inner[0].Value.(string); strings.HasPrefix(value, "-") {
				underlying, native = kir.TypeI32, "std::int32_t"
			}
		}
		members = append(members, member.Name)
	}
	if !cppdefine.IsIdentifier(name) || len(members) == 0 {
		return "", fmt.Errorf("unsupported C enum %s", name)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "static_assert(std::is_same_v<std::underlying_type_t<%s>, %s>, \"C enum must use a 32-bit representation\");\n", g.index.spelling[base], native)
	fmt.Fprintf(&out, "enum class %s : %s {\n", name, native)
	for _, member := range members {
		fmt.Fprintf(&out, "  %s = static_cast<%s>(::%s),\n", member, native, member)
	}
	out.WriteString("};\n")
	typ := kir.NativeEnumType(g.header, g.namespace+"::"+name, underlying)
	g.enums[base], g.enumText[base] = typ, out.String()
	return typ, nil
}

func (g *cGenerator) native(typ kir.Type) string {
	if _, symbol, _, ok := kir.NativeStructCInfo(typ); ok {
		return "::" + symbol
	}
	if _, symbol, _, ok := kir.NativeEnumInfo(typ); ok {
		return "::" + symbol
	}
	switch typ {
	case kir.TypeBool:
		return "bool"
	case kir.TypeF32:
		return "float"
	case kir.TypeF64:
		return "double"
	case kir.TypeString:
		return "std::string"
	}
	width := string(typ)[1:]
	if strings.HasPrefix(string(typ), "u") {
		return "std::uint" + width + "_t"
	}
	return "std::int" + width + "_t"
}

func (g *cGenerator) add(name, symbol string, parameters []kir.Type, modes []string, result kir.Type) {
	function := kir.Function{Name: name, Result: result, ForeignCPP: &kir.ForeignCPP{ObjectOperation: kir.CFunctionOperation,
		Header: g.header, Symbol: g.namespace + "::" + symbol, Effects: "stateful", NoThrow: true, NoEscape: true,
		Safety: "trusted", TrustReason: g.config.TrustReason, ParameterPassing: modes}}
	for i, typ := range parameters {
		value := kir.Value{Name: "p" + strconv.Itoa(i), Type: typ}
		if _, _, ok := kir.NativeObjectInfo(typ); ok {
			value.Ownership, _ = kir.NativeObjectArgumentOwnership(modes[i])
		}
		function.Parameters = append(function.Parameters, value)
	}
	g.result.functions[name] = function
}

// cOutput is one value produced by the C call, held in a local of the adapter.
type cOutput struct {
	name, local string
	typ         kir.Type
}

func (g *cGenerator) call(name string) error {
	declaration, err := g.function(name)
	if err != nil {
		return err
	}
	var review CFunction
	for _, candidate := range g.config.Functions {
		if candidate.Name == name {
			review = candidate
		}
	}
	// An owner already carries its release operation, so importing that function
	// means releasing early by consuming the owner.
	released := false
	for _, handle := range g.handles {
		released = released || handle.Release == name
	}
	allocates := g.contracts.allocates(name)
	if released || allocates {
		g.guarded = append(g.guarded, name)
	}
	resultSpelling, _, _ := strings.Cut(declaration.Type.Qual, "(")
	resultType, err := g.index.resolve(strings.TrimSpace(resultSpelling))
	if err != nil {
		return fmt.Errorf("result: %w", err)
	}
	var types []kir.Type
	params := cParameters(declaration)
	checkedBuffer := slices.ContainsFunc(review.Buffers, func(b CBuffer) bool { return b.Layout != nil || b.Writable })
	if checkedBuffer && (released || allocates || len(review.Outputs) != 0) {
		return fmt.Errorf("checked buffer requires a call without allocation, release or output projections")
	}
	projections, secondary, err := g.cProjections(name, review, params, resultType)
	if err != nil {
		return err
	}
	for i, parameter := range params {
		mode := projections[i].mode
		if parameter.Minimum != 0 && mode != kir.CBufferParameter && mode != kir.CWritableBufferParameter &&
			mode != kir.CRowBufferParameter && mode != kir.CWritableRowBufferParameter {
			return fmt.Errorf("parameter %s: static C array requires a checked buffer projection", parameter.Name)
		}
	}
	var modes, signature, before, after []string
	var prefixes strings.Builder
	arguments := make([]string, len(params))
	var outputs []cOutput
	var bufferGuards []cBufferGuard
	var owner kir.Type
	outputHandle := false
	var callNotes []string
	parent := 0
	used := map[string]bool{}
	for i, parameter := range params {
		fail := func(err error) error {
			label := parameter.Name
			if label == "" {
				label = strconv.Itoa(i + 1)
			}
			return fmt.Errorf("parameter %s: %w", label, err)
		}
		used[parameter.Name] = true
		if secondary[i] {
			continue
		}
		p, local := fmt.Sprintf("p%d", len(types)), fmt.Sprintf("v%d", i)
		if projection, ok := projections[i]; ok {
			replace := strings.NewReplacer("$arg", p)
			types = append(types, projection.sourceType)
			modes = append(modes, projection.mode)
			prefixes.WriteString(projection.prefix)
			for _, param := range projection.signature {
				signature = append(signature, replace.Replace(param))
			}
			for _, line := range projection.before {
				before = append(before, replace.Replace(line))
			}
			for _, line := range projection.after {
				after = append(after, replace.Replace(line))
			}
			if guard := projection.guard; guard.layout != nil {
				guard.bytes = replace.Replace(guard.bytes)
				bufferGuards = append(bufferGuards, guard)
			}
			arguments[i] = replace.Replace(projection.argument)
			if projection.pairedAt >= 0 {
				arguments[projection.pairedAt] = replace.Replace(projection.paired)
			}
			// A direct callback passes only a function pointer, which carries
			// no memory contract for Koichiro to verify in the implementation.
			direct := projection.mode == kir.CCallbackParameter && projection.pairedAt < 0
			if !direct && !slices.Contains(g.guarded, name) {
				g.guarded = append(g.guarded, name)
			}
			continue
		}
		typ, err := g.index.resolve(parameter.Type.Qual)
		if err != nil {
			return fail(err)
		}
		pointee := typ
		pointee.stars--
		handle, object, isHandle := g.handle(typ)
		effect := ""
		if typ.stars != 0 {
			if effect, err = g.contracts.parameterEffect(name, i, parameter.Name); err != nil {
				return fail(err)
			}
			if released && isHandle {
				effect = "consume"
			}
		}
		ownsOutput := g.contracts.ownsOutput(name, i, parameter.Name)
		if output, object, ok := g.handle(pointee); ok && (allocates || ownsOutput) && typ.stars == 2 && !typ.constant {
			if owner != "" || outputHandle {
				return fail(fmt.Errorf("a call can return only one owned handle"))
			}
			if !slices.Contains(g.guarded, name) {
				g.guarded = append(g.guarded, name)
			}
			before = append(before, fmt.Sprintf("%s::pointer %s = nullptr;", output.Type, local))
			arguments[i] = "&" + local
			if ownsOutput {
				// Koichiro tracks the pointer written through @owns(*out) as an
				// owned origin released by the handle's release function.
				callNotes = append(callNotes, fmt.Sprintf("/* @mem pomec::%s_output { free: %s, owner: %s } */", output.Type, output.Release, local))
			}
			if review.Adapter == CAdapterHandleResult {
				owner = object
				after = append(after, fmt.Sprintf("return %s(%s);", output.Type, local))
				continue
			}
			// The direct form keeps the C signature: the caller supplies an
			// empty owner, C writes the pointer, and the C result is returned.
			outputHandle = true
			types, modes = append(types, object), append(modes, "ref")
			signature = append(signature, output.Type+"& "+p)
			before = append([]string{fmt.Sprintf("if (%s.present()) kir_trap();", p)}, before...)
			after = append(after, fmt.Sprintf("%s = %s(%s);", p, output.Type, local))
			continue
		}
		if typ.stars != 0 {
			if effect == "" {
				return fail(fmt.Errorf("pointer needs a Koichiro contract such as @borrows, @moves or @frees"))
			}
			if !slices.Contains(g.guarded, name) {
				g.guarded = append(g.guarded, name)
			}
		}
		if parameter.Name != "" && slices.Contains(review.Outputs, parameter.Name) {
			if typ.stars != 1 || typ.constant {
				return fail(fmt.Errorf("an output must be a mutable pointer to one value"))
			}
			value, err := g.value(pointee, 0)
			if err != nil {
				return fail(err)
			}
			before = append(before, fmt.Sprintf("%s %s{};", g.spelling(pointee), local))
			arguments[i] = "&" + local
			outputs = append(outputs, cOutput{parameter.Name, local, value})
			continue
		}
		if isHandle {
			if review.Parent != "" && parameter.Name == review.Parent {
				if !allocates || effect != "borrow" {
					return fail(fmt.Errorf("parent requires a borrowed handle in an @allocator call"))
				}
				parent = len(types) + 1
			}
			types = append(types, object)
			switch {
			case effect == "consume":
				if !released && g.queueFor(handle) != nil {
					return fail(fmt.Errorf("a callback owner can only be consumed by its release function"))
				}
				if checkedBuffer {
					return fail(fmt.Errorf("checked buffer cannot be used when the call consumes a handle"))
				}
				if typ.constant {
					return fail(fmt.Errorf("a const handle cannot be consumed"))
				}
				modes, signature = append(modes, "value"), append(signature, handle.Type+" "+p)
				arguments[i] = p + ".take_handle()"
			case typ.constant:
				modes, signature = append(modes, "const-ref"), append(signature, "const "+handle.Type+"& "+p)
				arguments[i] = p + ".get()"
			default:
				modes, signature = append(modes, "ref"), append(signature, handle.Type+"& "+p)
				arguments[i] = p + ".get()"
			}
			continue
		}
		if effect == "consume" {
			return fail(fmt.Errorf("only a handle with an @allocator can be consumed"))
		}
		if typ.stars == 1 && typ.constant && typ.base == "char" {
			types, modes = append(types, kir.TypeString), append(modes, "c-string")
			signature = append(signature, "const char* "+p)
			arguments[i] = p
			continue
		}
		if typ.stars != 0 {
			return fail(g.pointerHelp(typ))
		}
		value, err := g.value(typ, 0)
		if err != nil {
			return fail(err)
		}
		types = append(types, value)
		leaves, record := kir.CRecordLeaves(value)
		if !record {
			modes, signature = append(modes, "value"), append(signature, g.native(value)+" "+p)
			arguments[i] = g.toC(value, p)
			continue
		}
		modes = append(modes, "record")
		arguments[i] = local
		initialization, fields, err := g.recordArgument(typ, leaves, local, p)
		if err != nil {
			return fail(err)
		}
		before = append(before, initialization)
		signature = append(signature, fields...)
	}
	for _, parameter := range review.Outputs {
		if !used[parameter] {
			return fmt.Errorf("cHeaders names parameter %q, which the declaration does not have", parameter)
		}
	}
	for _, guard := range bufferGuards {
		checks, err := g.cLayoutChecks(guard, params, arguments, projections, secondary)
		if err != nil {
			return err
		}
		before = append(before, checks...)
	}
	invocation := fmt.Sprintf("::%s(%s)", name, strings.Join(arguments, ", "))
	isVoid := resultType.stars == 0 && resultType.base == "void"
	handle, object, isHandle := g.handle(resultType)
	if allocates && owner == "" && !outputHandle && (!isHandle || resultType.constant) {
		return fmt.Errorf("the @allocator entry must return its handle or write it through one pointer")
	}
	if review.Adapter == CAdapterHandleResult && owner == "" {
		return fmt.Errorf("adapter %q requires an @allocator that writes its handle through T **", CAdapterHandleResult)
	}
	if outputHandle && (isHandle || review.Parent != "") {
		return fmt.Errorf("a handle written through T ** cannot be combined with a handle result or parent; select adapter %q for a parent", CAdapterHandleResult)
	}
	if owner != "" && len(outputs) != 0 {
		return fmt.Errorf("an owned handle cannot be combined with other outputs")
	}
	if len(outputs) != 0 && (isHandle || resultType.stars != 0) {
		return fmt.Errorf("a pointer result cannot be combined with outputs")
	}
	var result kir.Type
	native := "void"
	statement := invocation + ";"
	switch {
	case owner != "":
		if !isVoid {
			statement = "static_cast<void>(" + invocation + ");"
		}
		result = owner
		_, symbol, _ := kir.NativeObjectInfo(owner)
		native = "::" + symbol
	case released:
		if !isVoid {
			statement = "static_cast<void>(" + invocation + ");"
		}
		result = kir.TypeVoid
	case isHandle && !allocates:
		return fmt.Errorf("returns a %s pointer without an @allocator alloc entry; borrowed handle results are unsupported", handle.Type)
	case isHandle:
		result, native, statement = object, handle.Type, fmt.Sprintf("return %s(%s);", handle.Type, invocation)
	case resultType.stars == 1 && resultType.constant && resultType.base == "char":
		result = kir.RecordType([]kir.RecordField{{Name: "present", Type: kir.TypeBool}, {Name: "value", Type: kir.TypeString}})
		statement = "const char* const text = " + invocation + ";"
		after = append(after, "if (text != nullptr) { *r0 = true; *r1 = text; }")
		signature = append(signature, "bool* r0", "std::string* r1")
	case resultType.stars != 0:
		return fmt.Errorf("result: %w", g.pointerHelp(resultType))
	default:
		status := cOutput{name: "status", local: "status"}
		if !isVoid {
			if status.typ, err = g.value(resultType, 0); err != nil {
				return fmt.Errorf("result: %w", err)
			}
		}
		_, recordResult := kir.CRecordLeaves(status.typ)
		if recordResult {
			g.recordReturns = append(g.recordReturns, g.spelling(resultType))
		}
		if len(outputs) == 0 && !recordResult {
			if isVoid {
				result = kir.TypeVoid
				break
			}
			result, native = status.typ, g.native(status.typ)
			if len(after) == 0 {
				statement = "return " + g.fromC(result, invocation) + ";"
			} else {
				statement = "const auto status = " + invocation + ";"
				after = append(after, "return "+g.fromC(result, "status")+";")
			}
			break
		}
		if !isVoid {
			statement = "const auto status = " + invocation + ";"
			if len(outputs) != 0 && slices.ContainsFunc(outputs, func(o cOutput) bool { return o.name == "status" }) {
				return fmt.Errorf("an output named status conflicts with the call result")
			}
		}
		if len(outputs) == 1 {
			outputs[0].name = "value"
		}
		if !isVoid {
			outputs = append(outputs, status)
		}
		if result, err = cResultRecord(outputs); err != nil {
			return err
		}
		leaves, _ := kir.CRecordLeaves(result)
		for i, leaf := range leaves {
			signature = append(signature, fmt.Sprintf("%s* r%d", g.native(leaf.Type), i))
			path := leaf.Path
			if len(outputs) == 1 {
				path = append([]string{outputs[0].local}, path...)
			} else {
				for _, output := range outputs {
					if output.name == path[0] {
						path = append([]string{output.local}, path[1:]...)
						break
					}
				}
			}
			after = append(after, fmt.Sprintf("*r%d = %s;", i, g.fromC(leaf.Type, strings.Join(path, "."))))
		}
	}
	if result != kir.TypeVoid && len(outputs) == 1 && native == "void" {
		if _, ok := kir.CRecordLeaves(result); !ok {
			// One scalar output of a void C function becomes the ordinary result.
			native, signature = g.native(result), slices.DeleteFunc(signature, func(s string) bool { return strings.HasSuffix(s, "* r0") })
			after = []string{"return " + g.fromC(result, outputs[0].local) + ";"}
		}
	}
	if review.Parent != "" && parent == 0 {
		return fmt.Errorf("parent %q must name a borrowed C handle", review.Parent)
	}
	g.calls.WriteString(prefixes.String())
	fmt.Fprintf(&g.calls, "inline %s call_%s(%s) noexcept {\n", native, name, strings.Join(signature, ", "))
	for _, line := range slices.Concat(before, callNotes, []string{statement}, after) {
		g.calls.WriteString("  " + line + "\n")
	}
	g.calls.WriteString("}\n")
	g.add(name, "call_"+name, types, modes, result)
	g.result.functions[name].ForeignCPP.CParentParameter = parent
	g.result.functions[name].ForeignCPP.CHandleRelease = released
	for _, h := range g.handles {
		if h.Manual && result == kir.NativeObjectType(g.header, g.namespace+"::"+h.Type) {
			g.result.functions[name].ForeignCPP.CManualRelease = true
		}
	}
	return nil
}

// cResultRecord combines outputs. A single output keeps its own type.
func cResultRecord(outputs []cOutput) (kir.Type, error) {
	if len(outputs) == 1 {
		return outputs[0].typ, nil
	}
	var fields []kir.RecordField
	for _, output := range outputs {
		if !sourceName(output.name) {
			return "", fmt.Errorf("output %q is reserved and cannot be a result field", output.name)
		}
		fields = append(fields, kir.RecordField{Name: output.name, Type: output.typ})
	}
	typ := kir.RecordType(fields)
	if _, ok := kir.CRecordLeaves(typ); !ok {
		return "", fmt.Errorf("unsupported C output combination")
	}
	return typ, nil
}

func (g *cGenerator) pointerHelp(t cType) error {
	spelling := strings.Repeat("*", t.stars)
	if t.constant {
		spelling = "const " + t.base + " " + spelling
	} else {
		spelling = t.base + " " + spelling
	}
	if t.stars == 1 && !t.constant {
		return fmt.Errorf("unsupported C pointer %s; list it under functions outputs if the call writes one value", spelling)
	}
	return fmt.Errorf("unsupported C pointer %s", spelling)
}

func (g *cGenerator) spelling(t cType) string {
	if spelling := g.index.spelling[t.base]; spelling != "" {
		return spelling
	}
	if t.base == "_Bool" {
		return "bool"
	}
	return t.base
}

func (g *cGenerator) toC(typ kir.Type, value string) string {
	for base, enum := range g.enums {
		if enum == typ {
			return fmt.Sprintf("static_cast<%s>(%s)", g.index.spelling[base], value)
		}
	}
	return value
}

func (g *cGenerator) fromC(typ kir.Type, value string) string {
	return fmt.Sprintf("static_cast<%s>(%s)", g.native(typ), value)
}

// constants imports enumerators and object-like macros as pure calls.
func (g *cGenerator) constants(ctx context.Context, names []string, options DiscoveryOptions) error {
	if len(names) == 0 {
		return nil
	}
	index, err := parseCHeader(ctx, g.config, names, options)
	if err != nil {
		return fmt.Errorf("%s: no supported C function, type or constant: %w", strings.Join(names, ", "), err)
	}
	for i, name := range names {
		variable := index.variables[fmt.Sprintf("pomec_constant_%d", i)]
		resolved, err := index.resolve(cmp.Or(variable.Type.Desugared, variable.Type.Qual))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		typ, ok := cScalarTypes[resolved.base]
		if !ok || resolved.stars != 0 {
			return fmt.Errorf("%s: C constants must have a scalar type", name)
		}
		fmt.Fprintf(&g.calls, "inline %s constant_%s() noexcept { return static_cast<%s>(%s); }\n", g.native(typ), name, g.native(typ), name)
		g.result.functions[name] = kir.Function{Name: name, Result: typ, ForeignCPP: &kir.ForeignCPP{Header: g.header,
			Symbol: g.namespace + "::constant_" + name, Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: g.config.TrustReason}}
	}
	return nil
}

func (g *cGenerator) text() string {
	var out strings.Builder
	out.WriteString(cAdapterPrelude)
	if len(g.queues) != 0 {
		out.WriteString("#include <array>\n#include <list>\n")
	}
	g.writeCHeader(&out)
	out.WriteString(g.layoutChecks)
	out.WriteString("static_assert(sizeof(long) == 8 && sizeof(void*) == 8, \"C imports require an LP64 target\");\n")
	fmt.Fprintf(&out, "namespace %s {\n", g.namespace)
	for _, base := range slices.Sorted(maps.Keys(g.enumText)) {
		out.WriteString(g.enumText[base])
	}
	for _, typ := range slices.SortedFunc(maps.Keys(g.handles), func(a, b cType) int { return strings.Compare(a.base, b.base) }) {
		handle := g.handles[typ]
		queue := g.queueFor(handle)
		if queue != nil {
			out.WriteString(queue.definition(g))
		}
		out.WriteString(cOwner(handle, g.spelling(typ), queue))
	}
	out.WriteString(g.calls.String())
	out.WriteString("}\n")
	return out.String()
}

// cOwner is move-only. A null pointer is representable because C constructors
// commonly report failure that way; using one stops before entering C.
// An owned handle is released when its owner is destroyed or replaced, like
// std::unique_ptr with the release function as deleter. A manual handle must
// be released by the program; destroying or replacing a live manual owner
// stops the program.
func cOwner(handle cHandle, spelling string, queue *cRetainedQueue) string {
	var member, move, assign string
	if queue != nil {
		member = "  std::list<" + queue.state + "> subscriptions;\n"
		move = "subscriptions(std::move(other.subscriptions)), "
		assign = "      subscriptions = std::move(other.subscriptions);\n"
	}
	release := "if (value_ != nullptr) static_cast<void>(::" + handle.Release + "(std::exchange(value_, nullptr)));"
	if handle.Manual {
		release = "if (value_ != nullptr) kir_trap();"
	}
	return strings.NewReplacer("$T", handle.Type, "$C", spelling, "$member", member, "$move", move, "$assign", assign,
		"$release", release).Replace(`// @raii
class $T final {
public:
  using pointer = $C*;
  explicit $T(pointer value) noexcept : value_(value) {}
  $T(const $T&) = delete;
  $T& operator=(const $T&) = delete;
  $T($T&& other) noexcept : $movevalue_(std::exchange(other.value_, nullptr)) {}
  $T& operator=($T&& other) noexcept {
    if (this != &other) {
      reset();
$assign      value_ = std::exchange(other.value_, nullptr);
    }
    return *this;
  }
  ~$T() noexcept { reset(); }
  bool present() const noexcept { return value_ != nullptr; }
  pointer get() const noexcept {
    if (value_ == nullptr) kir_trap();
    return value_;
  }
  pointer take_handle() noexcept {
    if (value_ == nullptr) kir_trap();
    return std::exchange(value_, nullptr);
  }
$memberprivate:
  void reset() noexcept {
    $release
  }
  pointer value_;
};
`)
}
