package kir

import (
	"fmt"
	"strings"
)

// BoundedBoxType is an optional move-only scalar owner backed by a build-sized
// pool. Exhaustion is an ordinary absent value, not a process failure.
func BoundedBoxType(element Type) Type { return Type("bounded:" + string(element)) }
func boundedBoxElement(typ Type) (Type, bool) {
	e, ok := strings.CutPrefix(string(typ), "bounded:")
	return Type(e), ok && (managedScalarPayload(Type(e)) || isNativeEnum(Type(e)))
}
func isBoundedBox(typ Type) bool { _, ok := boundedBoxElement(typ); return ok }
func boundedBoxScalarArgument(e Expression) bool {
	return e.Op == "bounded-has" || e.Op == "bounded-read" || e.Op == "bounded-write"
}

func validateBoundedBoxExpression(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("bounded Box operation contains unrelated metadata")
	}
	if e.Op == "bounded-new" {
		element, ok := boundedBoxElement(e.Type)
		if !ok || len(e.Arguments) != 1 || e.Arguments[0].Type != element {
			return fmt.Errorf("bounded-new requires one matching fixed-width scalar")
		}
		return nil
	}
	count := 1
	if e.Op == "bounded-write" {
		count = 2
	}
	if len(e.Arguments) != count {
		return fmt.Errorf("bounded Box operation has invalid argument count")
	}
	owner := e.Arguments[0]
	element, ok := boundedBoxElement(owner.Type)
	if !ok {
		return fmt.Errorf("bounded Box observation or update requires a BoundedBox value")
	}
	if e.Op == "bounded-write" && owner.Op != "variable" {
		return fmt.Errorf("bounded Box update requires a variable")
	}
	if e.Op != "bounded-write" && !ownerSelectionBranch(owner) {
		return fmt.Errorf("bounded Box observation requires a whole variable, constructor, factory or selection")
	}
	want := TypeBool
	if e.Op == "bounded-read" {
		want = RecordType([]RecordField{{"ok", TypeBool}, {"value", element}})
	}
	if e.Type != want || e.Op == "bounded-write" && e.Arguments[1].Type != element {
		return fmt.Errorf("bounded Box result or payload type mismatch")
	}
	return nil
}

func moduleUsesBoundedBoxes(m Module) bool {
	found := false
	check := func(typ Type) { found = found || isBoundedBox(typ) }
	var body func([]Statement)
	body = func(statements []Statement) {
		for _, s := range statements {
			check(s.Type)
			for _, nested := range statementBodies(s) {
				body(nested)
			}
		}
	}
	for _, f := range m.Functions {
		check(f.Result)
		for _, p := range f.Parameters {
			check(p.Type)
		}
		body(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) { check(e.Type) })
	}
	return found
}

func validateBoundedBoxes(m Module) error {
	if m.BoxSlots != nil && *m.BoxSlots > 4096 {
		return fmt.Errorf("boxSlots must be 0..4096")
	}
	if moduleUsesBoundedBoxes(m) && m.BoxSlots == nil {
		return fmt.Errorf("bounded Box requires build-configured boxSlots (use -box-slots)")
	}
	return nil
}

func cppBoundedBoxOperation(e Expression, args []string) string {
	switch e.Op {
	case "bounded-new":
		return cppType(e.Type) + "(" + args[0] + ")"
	case "bounded-has":
		return "(" + args[0] + ").has()"
	case "bounded-read":
		return "(" + args[0] + ").template read<" + cppType(e.Type) + ">()"
	default:
		return args[0] + ".write(" + args[1] + ")"
	}
}

func cppBoundedBoxPrelude(slots uint32) string {
	return fmt.Sprintf(`
#include <array>
#include <atomic>
#include <bit>
#include <cstddef>
#include <utility>
namespace {
constexpr std::size_t kir_box_capacity = %d;
using kir_box_payload = std::array<unsigned char, sizeof(std::uint64_t)>;
struct kir_box_slot {
  std::atomic<bool> occupied{false};
  kir_box_payload payload{};
};
static_assert(std::atomic<bool>::is_always_lock_free);
std::array<kir_box_slot, kir_box_capacity> kir_box_slots{};
// @valid_after_move
template<class T> class kir_bounded_box {
  static_assert(sizeof(T) <= sizeof(std::uint64_t));
  using representation = std::array<unsigned char, sizeof(T)>;
  template<std::size_t... I>
  static kir_box_payload pack(T value, std::index_sequence<I...>) noexcept {
    const auto bytes = std::bit_cast<representation>(value);
    return {std::get<I>(bytes)...};
  }
  template<std::size_t... I>
  static T unpack(const kir_box_payload& bytes, std::index_sequence<I...>) noexcept {
    return std::bit_cast<T>(representation{std::get<I>(bytes)...});
  }
  using payload_indices = std::make_index_sequence<sizeof(T)>;
  std::size_t slot = kir_box_capacity;
  void release() noexcept {
    if constexpr (kir_box_capacity != 0) {
      if (has()) kir_box_slots[slot].occupied.store(false, std::memory_order_release);
    }
    slot = kir_box_capacity;
  }
public:
  explicit kir_bounded_box(T value) noexcept {
    for (std::size_t i = 0; i != kir_box_capacity; ++i) {
      bool free = false;
      if (kir_box_slots[i].occupied.compare_exchange_strong(free, true, std::memory_order_acquire, std::memory_order_relaxed)) {
        slot = i; kir_box_slots[slot].payload = pack(value, payload_indices{}); return;
      }
    }
  }
  kir_bounded_box(const kir_bounded_box&) = delete;
  kir_bounded_box& operator=(const kir_bounded_box&) = delete;
  kir_bounded_box(kir_bounded_box&& other) noexcept : slot(std::exchange(other.slot, kir_box_capacity)) {}
  kir_bounded_box& operator=(kir_bounded_box&& other) noexcept {
    if (&slot != &other.slot) { release(); slot = std::exchange(other.slot, kir_box_capacity); }
    return *this;
  }
  ~kir_bounded_box() noexcept { release(); }
  // @invalidates()
  bool has() const noexcept {
    if constexpr (kir_box_capacity == 0) return false;
    else return slot != kir_box_capacity;
  }
  template<class Result> Result read() const noexcept {
    T value{};
    if constexpr (kir_box_capacity != 0) {
      if (has()) value = unpack(kir_box_slots[slot].payload, payload_indices{});
    }
    return Result{has(), value};
  }
  bool write(T value) noexcept {
    if constexpr (kir_box_capacity == 0) { static_cast<void>(value); return false; }
    else {
      if (!has()) return false;
      kir_box_slots[slot].payload = pack(value, payload_indices{}); return true;
    }
  }
};
}
`, slots)
}
