package kir

import (
	"fmt"
	"strings"
)

func ownedScalarElement(typ Type) (Type, bool) {
	element, ok := strings.CutPrefix(string(typ), "owned:")
	return Type(element), ok && (managedScalarPayload(Type(element)) || Type(element) == TypeString || isNativeEnum(Type(element)))
}

func isOwnedScalar(typ Type) bool {
	_, ok := ownedScalarElement(typ)
	return ok
}

// Allocating KIR is opt-in build metadata. This check traverses even dead
// functions so a freestanding artifact can never acquire an implicit heap.
func validateMemoryPolicy(module Module) error {
	if moduleUsesSourceErrors(module) && module.Memory != MemoryHosted {
		return fmt.Errorf("source exceptions require hosted memory")
	}
	if module.Memory != MemoryHosted && moduleUsesType(module, isChannel) {
		return fmt.Errorf("channels require hosted memory")
	}
	if module.Memory != MemoryHosted && moduleUsesType(module, isSharedAtomic) {
		return fmt.Errorf("Atomic handles require hosted memory")
	}
	if module.Memory != "" && module.Memory != MemoryHosted {
		return fmt.Errorf("KIR memory policy %q is unsupported", module.Memory)
	}
	check := func(typ Type) error {
		if (typeUsesStrings(typ) || typeUsesDynamicArrays(typ) || typeUsesMaps(typ) || isMoveOnly(typ) || isScalarRef(typ) || typeUses(typ, isTask) || typeUses(typ, isSharedHandle)) && module.Memory != MemoryHosted {
			return fmt.Errorf("KIR allocating value or signature requires memory policy hosted")
		}
		return nil
	}
	var expr func(Expression) error
	expr = func(e Expression) error {
		if consoleOperation(e.Op) && module.Memory != MemoryHosted {
			return fmt.Errorf("console operations require hosted streams")
		}
		if err := check(e.Type); err != nil {
			return err
		}
		for _, typ := range e.TypeArguments {
			if err := check(typ); err != nil {
				return err
			}
		}
		for _, a := range e.Arguments {
			if err := expr(a); err != nil {
				return err
			}
		}
		return nil
	}
	var statements func([]Statement) error
	statements = func(body []Statement) error {
		for _, s := range body {
			if err := check(s.Type); err != nil {
				return err
			}
			for _, e := range []*Expression{s.Value, s.Condition} {
				if e != nil {
					if err := expr(*e); err != nil {
						return err
					}
				}
			}
			for _, index := range statementIndices(s) {
				if err := expr(index); err != nil {
					return err
				}
			}
			for _, c := range s.Cases {
				for _, value := range c.Values {
					if err := expr(value); err != nil {
						return err
					}
				}
			}
			for _, nested := range statementBodies(s) {
				if err := statements(nested); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, f := range module.Functions {
		if err := check(f.Result); err != nil {
			return err
		}
		for _, p := range f.Parameters {
			if err := check(p.Type); err != nil {
				return err
			}
		}
		if err := statements(f.Body); err != nil {
			return err
		}
	}
	return nil
}

// cppOwnedPrelude is emitted only for hosted modules. Storage and release
// stay private; generated code can create, read, update, and transfer the owner.
// Allocation failure traps before returning a null owner.
const cppOwnedPrelude = cppScalarRefPrelude + `
#include <memory>
#include <new>

// Construction creates or transfers a payload without releasing existing storage.
// @contract kir_owned_scalar { invalidates }
template <typename T> class kir_owned_scalar {
  std::unique_ptr<T> storage;
public:
  explicit kir_owned_scalar(T value) noexcept : storage(new (std::nothrow) T(std::move(value))) {
    if (!storage) kir_trap();
  }
  kir_owned_scalar(const kir_owned_scalar&) = delete;
  kir_owned_scalar& operator=(const kir_owned_scalar&) = delete;
  kir_owned_scalar(kir_owned_scalar&&) noexcept = default;
  kir_owned_scalar& operator=(kir_owned_scalar&&) noexcept = default;
  ~kir_owned_scalar() = default;
  void swap(kir_owned_scalar& other) noexcept {
    storage.swap(other.storage);
  }
  T read() const noexcept {
    if (!storage) kir_trap();
    return *storage;
  }
  // Observation stays inside the owner; no payload reference escapes.
  bool value_equal(const T& other) const noexcept {
    return storage && *storage == other;
  }
  bool payload_equal(const kir_owned_scalar& other) const noexcept {
    return storage && other.storage && *storage == *other.storage;
  }
  kir_scalar_ref<T> borrow() const noexcept {
    if (!storage) kir_trap();
    return kir_scalar_ref<T>(storage.get());
  }
  // @preserves(this)
  void write(T value) noexcept {
    if (!storage) kir_trap();
    *storage = std::move(value);
  }
`

const cppKoichiroBoxAdoption = `private:
  struct kir_checked_allocation_tag {};
  kir_owned_scalar(T* owned, kir_checked_allocation_tag) noexcept : storage(owned) {}
`
