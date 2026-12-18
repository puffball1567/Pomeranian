package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"slices"
	"strings"
)

// A projected parameter expands one source value into one or two C arguments.
// Arguments retain their declaration order, including counts before pointers.
type cCallProjection struct {
	sourceType kir.Type
	mode       string
	prefix     string
	signature  []string
	before     []string
	argument   string
	paired     string
	pairedAt   int
}

func (g *cGenerator) cProjections(name string, review CFunction, params []cNode) (map[int]cCallProjection, map[int]bool, error) {
	inputs := map[int]cCallProjection{}
	secondaries := map[int]bool{}
	index := func(name string) (int, error) {
		i := slices.IndexFunc(params, func(param cNode) bool { return param.Name == name })
		if i < 0 {
			return -1, fmt.Errorf("cHeaders names parameter %q, which the declaration does not have", name)
		}
		return i, nil
	}
	borrow := func(i int) error {
		effect, err := g.contracts.parameterEffect(name, i, params[i].Name)
		if err != nil {
			return err
		}
		if effect != "borrow" {
			return fmt.Errorf("projected C pointer %q requires a borrowing contract", params[i].Name)
		}
		return nil
	}
	for _, buffer := range review.Buffers {
		i, err := index(buffer.Pointer)
		if err != nil {
			return nil, nil, err
		}
		if err := borrow(i); err != nil {
			return nil, nil, err
		}
		pair := -1
		if buffer.Count != "" {
			if pair, err = index(buffer.Count); err != nil {
				return nil, nil, err
			}
		}
		p, err := g.cBufferProjection(buffer, i, pair, params)
		if err != nil {
			return nil, nil, fmt.Errorf("buffer %s: %w", buffer.Pointer, err)
		}
		inputs[i] = p
		if pair >= 0 {
			secondaries[pair] = true
		}
	}
	for _, callback := range review.Callbacks {
		i, err := index(callback.Pointer)
		if err != nil {
			return nil, nil, err
		}
		context := -1
		if callback.Context != "" {
			if context, err = index(callback.Context); err != nil {
				return nil, nil, err
			}
			if err := borrow(context); err != nil {
				return nil, nil, err
			}
		}
		p, err := g.cCallbackProjection(name, i, context, params)
		if err != nil {
			return nil, nil, fmt.Errorf("callback %s: %w", callback.Pointer, err)
		}
		inputs[i] = p
		if context >= 0 {
			secondaries[context] = true
		}
	}
	return inputs, secondaries, nil
}

func (g *cGenerator) cBufferProjection(buffer CBuffer, pointer, count int, params []cNode) (cCallProjection, error) {
	ptr, err := g.index.resolve(params[pointer].Type.Qual)
	if err != nil || ptr.stars != 1 || !ptr.constant {
		return cCallProjection{}, fmt.Errorf("requires a pointer to const scalar elements")
	}
	element, ok := cScalarTypes[ptr.base]
	if !ok || element == kir.TypeBool || ptr.base == "long long" || ptr.base == "unsigned long long" {
		return cCallProjection{}, fmt.Errorf("unsupported contiguous C buffer element %q", ptr.base)
	}
	projection := cCallProjection{
		sourceType: kir.DynamicArrayType(element),
		mode:       kir.CBufferParameter,
		signature:  []string{"const " + g.native(element) + "* $arg", "std::size_t $arg_count"},
		argument:   "$arg",
		pairedAt:   count,
	}
	if buffer.Extent != nil {
		if *buffer.Extent > math.MaxInt32 {
			return cCallProjection{}, fmt.Errorf("fixed extent exceeds the array type limit")
		}
		projection.sourceType = kir.ArrayType(*buffer.Extent, element)
	}
	if count < 0 {
		projection.before = append(projection.before, "static_cast<void>($arg_count);")
		return projection, nil
	}
	size, err := g.index.resolve(params[count].Type.Qual)
	lengthType := cScalarTypes[size.base]
	if err != nil || size.stars != 0 || !strings.HasPrefix(string(lengthType), "i") && !strings.HasPrefix(string(lengthType), "u") {
		return cCallProjection{}, fmt.Errorf("count must be a scalar C integer")
	}
	sizeC := g.spelling(size)
	projection.before = append(projection.before, "if (!std::in_range<"+sizeC+">($arg_count)) kir_trap();")
	projection.paired = fmt.Sprintf("static_cast<%s>($arg_count)", sizeC)
	return projection, nil
}

func (g *cGenerator) cCallbackProjection(name string, pointer, context int, params []cNode) (cCallProjection, error) {
	signature := params[pointer].Type
	spelling := signature.Desugared
	if spelling == "" {
		spelling = signature.Qual
	}
	result, args, ok := strings.Cut(spelling, "(*)(")
	args, complete := strings.CutSuffix(args, ")")
	if !ok || !complete {
		return cCallProjection{}, fmt.Errorf("requires a nonvariadic C function pointer")
	}
	var raw []string
	if args != "void" && strings.TrimSpace(args) != "" {
		raw = strings.Split(args, ",")
	} else if args != "void" {
		return cCallProjection{}, fmt.Errorf("requires a C prototype")
	}
	if context >= 0 {
		outer, err := g.index.resolve(params[context].Type.Qual)
		if err != nil || outer != (cType{base: "void", stars: 1}) || len(raw) == 0 {
			return cCallProjection{}, fmt.Errorf("context requires void* in the C function and as the callback's last parameter")
		}
		last, err := g.index.resolve(raw[len(raw)-1])
		if err != nil || last != outer {
			return cCallProjection{}, fmt.Errorf("callback context must be its last void* parameter")
		}
		raw = raw[:len(raw)-1]
	}
	scalar := func(s string, allowVoid bool) (kir.Type, string, error) {
		t, err := g.index.resolve(strings.TrimSpace(s))
		if allowVoid && err == nil && t == (cType{base: "void"}) {
			return kir.TypeVoid, "void", nil
		}
		if typ, ok := cScalarTypes[t.base]; err == nil && t.stars == 0 && ok {
			return typ, g.spelling(t), nil
		}
		return "", "", fmt.Errorf("unsupported C callback type %q", s)
	}
	resultType, nativeResult, err := scalar(result, true)
	if err != nil {
		return cCallProjection{}, err
	}
	var nativeParams, pomeParams, declarations, argsForCall []string
	var sourceParams []kir.Type
	for i, param := range raw {
		typ, native, err := scalar(param, false)
		if err != nil {
			return cCallProjection{}, err
		}
		sourceParams = append(sourceParams, typ)
		pomeParams = append(pomeParams, g.native(typ))
		nativeParams = append(nativeParams, native)
		field := fmt.Sprintf("arg%d", i)
		declarations = append(declarations, native+" "+field)
		argsForCall = append(argsForCall, field)
	}
	pomeResult := "void"
	if resultType != kir.TypeVoid {
		pomeResult = g.native(resultType)
	}
	projection := cCallProjection{
		sourceType: kir.FunctionType(sourceParams, resultType),
		mode:       kir.CCallbackParameter,
		signature:  []string{fmt.Sprintf("std::add_pointer_t<%s(%s) noexcept> $arg", pomeResult, strings.Join(pomeParams, ", "))},
		argument:   "$arg",
		pairedAt:   context,
	}
	if context < 0 {
		// A direct callback has no bridge state. Its parameter types must match
		// the native ABI exactly, which the call to the header checks too.
		if nativeResult != "void" && !cDirectCallbackType(resultType, nativeResult) {
			return cCallProjection{}, fmt.Errorf("callback result requires an ABI conversion; declare a context")
		}
		for i, native := range nativeParams {
			if !cDirectCallbackType(sourceParams[i], native) {
				return cCallProjection{}, fmt.Errorf("callback parameter requires an ABI conversion; declare a context")
			}
		}
		return projection, nil
	}
	trampoline := fmt.Sprintf("callback_%s_%d", name, pointer)
	alias := trampoline + "_function"
	call := "(*static_cast<" + alias + "*>(context))(" + strings.Join(argsForCall, ", ") + ");"
	if resultType != kir.TypeVoid {
		call = "return " + call
	}
	declarations = append(declarations, "void* context")
	projection.prefix = fmt.Sprintf("using %s = std::add_pointer_t<%s(%s) noexcept>;\nextern \"C\" {\nstatic %s %s(%s) noexcept {\n  %s\n}\n}\n",
		alias, pomeResult, strings.Join(pomeParams, ", "), nativeResult, trampoline, strings.Join(declarations, ", "), call)
	projection.argument = "&" + trampoline
	projection.paired = "&$arg"
	return projection, nil
}

func cDirectCallbackType(typ kir.Type, spelling string) bool {
	// Fixed-width 64 bit scalars use long on the supported LP64 profile.
	return (typ != kir.TypeI64 || spelling == "long") && (typ != kir.TypeU64 || spelling == "unsigned long")
}
