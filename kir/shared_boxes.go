package kir

import (
	"fmt"
	"strings"
)

// SharedBoxType owns an immutable scalar through automatic shared lifetime.
// WeakBoxType observes the same allocation without keeping its payload alive.
func SharedBoxType(element Type) Type { return Type("shared:" + string(element)) }
func WeakBoxType(element Type) Type   { return Type("weak:" + string(element)) }

func sharedBoxElement(t Type) (Type, bool) { return sharedElement(t, "shared:") }
func weakBoxElement(t Type) (Type, bool)   { return sharedElement(t, "weak:") }
func sharedElement(t Type, prefix string) (Type, bool) {
	s, ok := strings.CutPrefix(string(t), prefix)
	e := Type(s)
	return e, ok && (managedScalarPayload(e) || isNativeEnum(e))
}
func isSharedBox(t Type) bool    { _, ok := sharedBoxElement(t); return ok }
func isWeakBox(t Type) bool      { _, ok := weakBoxElement(t); return ok }
func isSharedHandle(t Type) bool { return isSharedBox(t) || isWeakBox(t) }

func validateSharedBox(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("shared/weak operation contains unrelated metadata")
	}
	if e.Op == "shared-nil" || e.Op == "weak-nil" {
		valid := isSharedBox(e.Type)
		if e.Op == "weak-nil" {
			valid = isWeakBox(e.Type)
		}
		if !valid || len(e.Arguments) != 0 {
			return fmt.Errorf("shared/weak null requires a matching handle type and no arguments")
		}
		return nil
	}
	count := 1
	if e.Op == "shared-equal" || e.Op == "weak-equal" {
		count = 2
	}
	if len(e.Arguments) != count {
		return fmt.Errorf("shared/weak operation has incorrect argument count")
	}
	a := e.Arguments[0]
	switch e.Op {
	case "shared-new":
		element, ok := sharedBoxElement(e.Type)
		if !ok || a.Type != element {
			return fmt.Errorf("shared-new requires one matching fixed-width scalar")
		}
	case "weak-new":
		element, ok := sharedBoxElement(a.Type)
		if !ok || a.Op != "variable" || e.Type != WeakBoxType(element) {
			return fmt.Errorf("weak-new requires a SharedBox variable and matching WeakBox result")
		}
	case "shared-has":
		if !isSharedBox(a.Type) || e.Type != TypeBool {
			return fmt.Errorf("shared-has requires one SharedBox and a boolean result")
		}
	case "shared-read", "weak-read":
		element, ok := sharedBoxElement(a.Type)
		if e.Op == "weak-read" {
			element, ok = weakBoxElement(a.Type)
		}
		if !ok || !matchesRecordLayout(e.Type, []RecordField{{"ok", TypeBool}, {"value", element}}) {
			return fmt.Errorf("shared/weak read requires a matching checked scalar snapshot")
		}
	case "shared-equal", "weak-equal":
		valid := isSharedBox(a.Type)
		if e.Op == "weak-equal" {
			valid = isWeakBox(a.Type)
		}
		if !valid || e.Arguments[1].Type != a.Type || e.Type != TypeBool {
			return fmt.Errorf("shared/weak equality requires two matching handle types and a boolean result")
		}
	}
	return nil
}

func emitCPPSharedBox(e Expression, args []string) string {
	switch e.Op {
	case "shared-nil", "weak-nil":
		return cppType(e.Type) + "{}"
	case "shared-new":
		element, _ := sharedBoxElement(e.Type)
		return "kir_make_shared<" + cppType(element) + ">(" + args[0] + ")"
	case "weak-new":
		return cppType(e.Type) + "(" + args[0] + ")"
	case "shared-has":
		return "static_cast<bool>(" + args[0] + ")"
	case "shared-read":
		return "kir_shared_read<" + cppType(e.Type) + ">(" + args[0] + ")"
	case "weak-read":
		return "kir_weak_read<" + cppType(e.Type) + ">(" + args[0] + ")"
	case "shared-equal":
		return "kir_shared_equal(" + args[0] + ", " + args[1] + ")"
	default:
		return "kir_weak_equal(" + args[0] + ", " + args[1] + ")"
	}
}

const cppSharedBoxPrelude = `
#include <memory>
#include <new>
template<class T> static std::shared_ptr<const T> kir_make_shared(T value) noexcept {
  try { return std::make_shared<const T>(value); }
  catch (const std::bad_alloc&) { return {}; }
}
// @borrows(owner)
template<class Result, class T> static Result kir_shared_read(const std::shared_ptr<const T>& owner) noexcept {
  if (owner) return {true, *owner};
  return {false, T{}};
}
// @borrows(observer)
template<class Result, class T> static Result kir_weak_read(const std::weak_ptr<const T>& observer) noexcept {
  // One lock pins the payload until its scalar snapshot has been copied.
  const auto pin = observer.lock();
  return kir_shared_read<Result>(pin);
}
// @borrows(a)
// @borrows(b)
template<class T> static bool kir_shared_equal(const std::shared_ptr<const T>& a, const std::shared_ptr<const T>& b) noexcept {
  return a.get() == b.get();
}
// @borrows(a)
// @borrows(b)
template<class T> static bool kir_weak_equal(const std::weak_ptr<const T>& a, const std::weak_ptr<const T>& b) noexcept {
  return !a.owner_before(b) && !b.owner_before(a);
}

`
