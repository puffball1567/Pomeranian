package kir

import (
	"fmt"
	"slices"
	"strings"
)

func koichiroVariantPayload(s Statement) (Type, bool) {
	if s.Op != "declare" || s.Value == nil || s.Value.Op != "dynamic-read" || len(s.Value.Arguments) != 2 ||
		s.KoichiroCopy || s.KoichiroMem || s.KoichiroAllocator || s.KoichiroMove || s.KoichiroAdopts ||
		s.KoichiroGotoFinally || s.KoichiroGotoBackward || s.KoichiroGotoNoreturn || len(s.KoichiroCalls) != 0 {
		return "", false
	}
	payload, ok := DynamicArrayInfo(s.Value.Arguments[0].Type)
	return payload, ok && managedScalarPayload(payload)
}

// KoichiroVariantPayloads lists the concrete projections checked by the gate.
func (m Module) KoichiroVariantPayloads() []string {
	types := m.koichiroArrayVariantPayloads()
	for _, p := range m.taggedUnionProjections() {
		types = append(types, p.id())
	}
	return types
}

func (m Module) koichiroArrayVariantPayloads() []string {
	var types []string
	var visit func([]Statement)
	visit = func(body []Statement) {
		for _, s := range body {
			if s.KoichiroVariant {
				if payload, ok := koichiroVariantPayload(s); ok {
					types = append(types, string(payload))
				}
			}
			for _, nested := range statementBodies(s) {
				visit(nested)
			}
		}
	}
	for _, f := range m.Functions {
		visit(f.Body)
	}
	slices.Sort(types)
	return slices.Compact(types)
}

const cppVariantCarrier = `
template<class T> struct kir_variant_read_value {
  unsigned char tag;
  union { T value; unsigned char empty; } payload;
};
`

// Keep this projection concrete so Koichiro binds the native member and tag.
func cppVariantProjection(payload Type) string {
	return fmt.Sprintf(`
// @variant(item->payload.value: item->tag == 1)
static %[2]s kir_variant_project_%[1]s(const kir_variant_read_value<%[3]s>* item) noexcept {
  if (item->tag == 1) {
    const auto value = item->payload.value;
    return %[2]s{true, value};
  }
  return %[2]s{};
}
`, payload, cppType(dynamicArrayResult(payload)), cppType(payload))
}

func emitCPPKoichiroVariantRead(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	var arguments []string
	for _, a := range e.Arguments {
		value, err := emitCPPExpressionWithEffects(a, bindings, functions, effects)
		if err != nil {
			return "", err
		}
		arguments = append(arguments, value)
	}
	payload, _ := DynamicArrayInfo(e.Arguments[0].Type)
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	writeCPPDynamicArrayOperands(&out, e, arguments)
	fmt.Fprintf(&out, `using kir_variant_state = kir_variant_read_value<%[1]s>;
    const auto kir_variant_item = kir_dynamic_in_range(kir_dynamic_arg0, kir_dynamic_arg1)
        ? kir_variant_state{1, {.value = static_cast<%[1]s>(kir_dynamic_arg0.at(static_cast<std::size_t>(kir_dynamic_arg1)))}}
        : kir_variant_state{0, {.empty = 0}};
    return kir_variant_project_%[2]s(&kir_variant_item); }())`, cppType(payload), payload)
	return out.String(), nil
}
