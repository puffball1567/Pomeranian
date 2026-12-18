package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"slices"
	"strings"
)

func koichiroArrayArenaPayload(s Statement) (Type, bool) {
	if s.Op != "declare" || s.Value == nil || s.Value.Op != "dynamic-new" || s.Type != s.Value.Type ||
		s.KoichiroCopy || s.KoichiroMem || s.KoichiroAllocator || s.KoichiroMove || s.KoichiroAdopts ||
		s.KoichiroGotoFinally || s.KoichiroGotoBackward || s.KoichiroGotoNoreturn || s.KoichiroVariant ||
		s.KoichiroEscapes || len(s.KoichiroCalls) != 0 {
		return "", false
	}
	payload, ok := DynamicArrayInfo(s.Type)
	return payload, ok && payload != TypeBool && managedScalarPayload(payload)
}

// KoichiroArrayArenas reports the concrete arena factories in the generated unit.
func (m Module) KoichiroArrayArenas() []koichirochecks.ArenaUse {
	uses := map[string]koichirochecks.ArenaUse{}
	var visit func([]Statement)
	visit = func(body []Statement) {
		for _, s := range body {
			if s.KoichiroArena || s.KoichiroArenaAlloc {
				if t, ok := koichiroArrayArenaPayload(s); ok {
					name := string(t)
					use := uses[name]
					use.Payload = name
					use.Direct = use.Direct || !s.KoichiroArenaAlloc
					use.Wrapped = use.Wrapped || s.KoichiroArenaAlloc
					uses[name] = use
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
	var result []koichirochecks.ArenaUse
	for _, use := range uses {
		result = append(result, use)
	}
	slices.SortFunc(result, func(a, b koichirochecks.ArenaUse) int { return strings.Compare(a.Payload, b.Payload) })
	return result
}

func cppKoichiroArrayArena(use koichirochecks.ArenaUse) string {
	var code strings.Builder
	typ := cppType(Type(use.Payload))
	fmt.Fprintf(&code, `
struct kir_array_region_header_%[1]s {
  std::vector<%[2]s> values;
};
// @arena kir_array_region_%[1]s { create: kir_create_array_region_%[1]s, alloc: kir_slot_array_region_%[1]s, free: kir_end_array_region_%[1]s }
static kir_array_region_header_%[1]s* kir_create_array_region_%[1]s(void* storage, std::size_t count) noexcept {
  std::vector<%[2]s> prepared;
  prepared.reserve(count);
  // @mem kir_array_placement_%[1]s { free: kir_end_array_region_%[1]s, owner: kir_array_placed_%[1]s }
  auto* kir_array_placed_%[1]s = ::new (storage) kir_array_region_header_%[1]s{std::move(prepared)};
  return kir_array_placed_%[1]s;
}
static %[2]s* kir_slot_array_region_%[1]s(kir_array_region_header_%[1]s* region) noexcept {
  return &region->values.emplace_back();
}
static void kir_end_array_region_%[1]s(kir_array_region_header_%[1]s* region) noexcept {
  region->~kir_array_region_header_%[1]s();
}
// @borrows(region)
static std::vector<%[2]s> kir_take_array_region_%[1]s(kir_array_region_header_%[1]s* region) noexcept {
  return std::move(region->values);
}
`, use.Payload, typ)
	if use.Wrapped {
		fmt.Fprintf(&code, `
// @arena_alloc(region)
static %[2]s* kir_borrow_array_region_%[1]s(kir_array_region_header_%[1]s* region) noexcept {
  return kir_slot_array_region_%[1]s(region);
}
`, use.Payload, typ)
	}
	if use.Direct {
		code.WriteString(cppKoichiroArrayRegionBuilder(use.Payload, typ, false))
	}
	if use.Wrapped {
		code.WriteString(cppKoichiroArrayRegionBuilder(use.Payload, typ, true))
	}
	return code.String()
}

func cppKoichiroArrayRegionName(payload string, wrapped bool) string {
	if wrapped {
		return "kir_build_borrowed_array_region_" + payload
	}
	return "kir_build_array_region_" + payload
}

func cppKoichiroArrayRegionBuilder(payload, typ string, wrapped bool) string {
	allocate := "kir_slot_array_region_"
	if wrapped {
		allocate = "kir_borrow_array_region_"
	}
	// reserve(input.size()) permits one slot per input without moving an
	// existing slot. Only the filled vector leaves the region.
	return fmt.Sprintf(`
static std::vector<%[2]s> %[3]s(std::initializer_list<%[2]s> input) noexcept {
  alignas(kir_array_region_header_%[1]s) unsigned char storage[sizeof(kir_array_region_header_%[1]s)]{};
  kir_array_region_header_%[1]s* region = kir_create_array_region_%[1]s(storage, input.size());
  for (auto value : input) {
    %[2]s* slot = %[4]s%[1]s(region);
    *slot = value;
  }
  auto values = kir_take_array_region_%[1]s(region);
  kir_end_array_region_%[1]s(region);
  return values;
}
`, payload, typ, cppKoichiroArrayRegionName(payload, wrapped), allocate)
}

func emitCPPArrayArena(wrapped bool, expression Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	payload, _ := DynamicArrayInfo(expression.Type)
	var arguments []string
	for _, element := range expression.Arguments {
		value, err := emitCPPExpressionWithEffects(element, bindings, functions, effects)
		if err != nil {
			return "", err
		}
		arguments = append(arguments, "static_cast<"+cppType(payload)+">("+value+")")
	}
	// C++ list initialization evaluates each element exactly once in order.
	return "([&]() noexcept -> " + cppType(expression.Type) + " { return " +
		cppKoichiroArrayRegionName(string(payload), wrapped) + "({" + strings.Join(arguments, ", ") + "}); }())", nil
}
