package kir

import (
	"fmt"
	"slices"
	"strings"
)

type nativeStructPathStep struct {
	field      string
	dimensions []uint64
	indices    []Expression
	valueArray bool
}

// Only a chain of named data members can be repeated without re-evaluating
// a receiver, a checked index or an expression with side effects.
func plainNativeMemberPath(e Expression) bool {
	for e.Op == "native-struct-read" {
		if len(e.Arguments) != 1 {
			return false
		}
		e = e.Arguments[0]
	}
	return e.Op == "variable"
}

func emitCPPNativeStructPath(e Expression, borrow bool, emit func(Expression) (string, error)) (string, error) {
	var path []nativeStructPathStep
	compound := e.Operator != ""
	staged := compound
	var updateType Type
	var extent uint64
	base := e
	for base.Op == "native-struct-read" || nativeStructArrayAccess(base.Op) || base.Op == "native-struct-write" || base.Op == "array-index" {
		receiver := base.Arguments[0]
		if _, bitField := nativeBitField(receiver.Type, base.Name); bitField && borrow {
			return "", fmt.Errorf("a reference cannot bind to C bit-field %s", base.Name)
		}
		step := nativeStructPathStep{field: base.Name}
		if base.Op == "array-index" {
			step.indices = base.Arguments[1:]
			step.valueArray = true
			staged = true
		} else if nativeStructArrayAccess(base.Op) {
			var element Type
			step.dimensions, element, _ = NativeStructArrayShape(nativeStructMember(receiver.Type, base.Name))
			if compound && base.Op == "native-struct-array-write" {
				updateType = element
			}
			step.indices = nativeStructArrayIndices(base)
			if base.Op == "native-struct-array-length" {
				extent = step.dimensions[len(step.indices)]
			}
			for _, index := range step.indices {
				staged = staged || index.Op != "constant"
			}
		} else if compound && base.Op == "native-struct-write" {
			updateType = nativeStructMember(receiver.Type, base.Name)
		}
		path = append(path, step)
		base = receiver
	}
	slices.Reverse(path)
	root, err := emit(base)
	if err != nil {
		return "", err
	}

	write := nativeStructWrite(e.Op)
	rhs := ""
	var right Expression
	resultType := e.Type
	if write {
		right = e.Arguments[len(e.Arguments)-1]
		resultType = right.Type
		rhs, err = emit(right)
		if err != nil {
			return "", err
		}
		rhs = cppCoerce(resultType, right.Type, rhs)
		if _, bitField := nativeBitField(e.Arguments[0].Type, e.Name); bitField && e.Op == "native-struct-write" && !compound {
			// The assignment converts to the declared width under the target
			// compiler's rules. The call keeps a constant operand from being
			// diagnosed as a truncation of the source value.
			rhs = "kir_bit_field_value<" + cppType(resultType) + ">(" + rhs + ")"
		}
		if compound && e.Op == "native-struct-write" && isInteger(updateType) &&
			plainNativeMemberPath(e.Arguments[0]) && (right.Op == "constant" || plainNativeMemberPath(right)) {
			target := "(" + root + ")"
			for _, step := range path {
				target += "." + step.field
			}
			updated, err := emitCPPUpdateOperands(updateType, e.Operator, right, target, rhs)
			if err != nil {
				return "", err
			}
			return target + " = " + updated, nil
		}
	}

	direct := staged && !borrow && base.Op == "variable" && simpleNativeIndices(path) &&
		directNativeScalarAccess(e, right, updateType)
	access := "(" + root + ")"
	var body strings.Builder
	if staged && !direct {
		body.WriteString("([&]() noexcept ")
		if write {
			// C++ assignment evaluates its right operand before the target path.
			fmt.Fprintf(&body, "{ const %s kir_rhs = %s; ", cppType(resultType), rhs)
			rhs = "kir_rhs"
		} else if borrow {
			// Only aliases rooted in live named storage may return an lvalue.
			body.WriteString("-> auto& { ")
		} else {
			fmt.Fprintf(&body, "-> %s { ", cppType(resultType))
		}
		// Keep a returned temporary alive for the entire read and retain
		// aliases to the original array and struct members along the path.
		fmt.Fprintf(&body, "auto&& kir_receiver = %s; ", root)
		access = "kir_receiver"
	}

	next := 0
	for _, step := range path {
		fieldIndex := step.field != "" && len(step.indices) != 0 && step.indices[0].Op != "constant"
		if step.field != "" && !fieldIndex {
			access += "." + step.field
		}
		for i, index := range step.indices {
			code, err := emit(index)
			if err != nil {
				return "", err
			}
			if index.Op == "constant" && (!step.valueArray || direct) {
				access += "[" + code + "]"
				continue
			}
			helper := step.indexHelper(i)
			if direct {
				if !step.valueArray {
					code = "static_cast<std::uint64_t>(" + code + ")"
				}
				access = helper + "(" + access + ", " + code + ")"
				continue
			}
			slot := fmt.Sprintf("kir_index%d", next)
			element := fmt.Sprintf("kir_element%d", next)
			next++
			if step.valueArray {
				fmt.Fprintf(&body, "const auto %s = %s; auto&& %s = kir_array_at(%s, %s); ", slot, code, element, access, slot)
			} else {
				fmt.Fprintf(&body, "const auto %s = static_cast<std::uint64_t>(%s); ", slot, code)
				fmt.Fprintf(&body, "auto&& %s = %s(%s, %s); ", element, helper, access, slot)
			}
			access = element
		}
	}
	if extent != 0 {
		// Observing a dimension still evaluates the receiver and checked indices.
		access = fmt.Sprintf("(static_cast<void>(%s), std::int64_t{%d})", access, extent)
	}
	if direct {
		if write {
			return access + " " + e.Operator + "= " + rhs, nil
		}
		return "static_cast<" + cppType(resultType) + ">(" + access + ")", nil
	}
	if compound {
		updated, err := emitCPPStagedUpdate(updateType, e.Operator, right)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&body, "auto& kir_current = %s; %s; ", access, updated)
		access = ""
	} else if write {
		access += " = " + rhs
	}
	if !staged {
		return access, nil
	}
	if !write {
		body.WriteString("return ")
	}
	if access != "" {
		body.WriteString(access + "; ")
	}
	body.WriteString("}())")
	return body.String(), nil
}
