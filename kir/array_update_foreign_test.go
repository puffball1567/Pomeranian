package kir

import "testing"

var arrayUpdateOperators = []string{"+", "-", "*", "/", "%", "&", "|", "^", "&^", "<<", ">>", "+", "-"}

func foreignArrayUpdateModule() Module {
	m := foreignArrayModule()
	m.Name = "array_update_foreign"
	typ := ArrayType(2, TypeU32)
	seed := ownedVar("seed", TypeU32)
	index := ownedCall("switch_probe", TypeU32, effectConstant(3), effectBinary("&", TypeU32, seed, effectConstant(1)))
	for i := range m.Functions {
		f := &m.Functions[i]
		if f.Symbol != "v_evaluate" {
			continue
		}
		f.Body = []Statement{voidDiscard(ownedCall("v_reset", TypeVoid, seed))}
		for mode, operator := range arrayUpdateOperators {
			operand := effectBinary("|", TypeU32, seed, effectConstant(1))
			if operator == "<<" || operator == ">>" {
				// A count not less than 32 is undefined for a uint32_t
				// shift in C++; mask the runtime count into range.
				operand = effectBinary("&", TypeU32, operand, effectConstant(31))
			}
			right := ownedCall("switch_probe", TypeU32, effectConstant(4), operand)
			if mode >= 11 {
				right = effectConstant(1)
			}
			init := Expression{Op: "array-new", Type: typ, Arguments: []Expression{seed, effectBinary("^", TypeU32, seed, effectConstant(85))}}
			array := ownedVar("a", typ)
			first := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{array, effectConstant(0)}}
			last := Expression{Op: "array-index", Type: TypeU32, Arguments: []Expression{array, effectConstant(1)}}
			condition := effectBinary("==", TypeBool, ownedVar("mode", TypeU32), effectConstant(uint32(mode)))
			f.Body = append(f.Body, Statement{Op: "if", Condition: &condition, Then: []Statement{
				ownedDeclare("a", init),
				{Op: "array-update", Name: "a", Type: typ, Operator: operator, Index: &index, Value: &right},
				voidDiscard(ownedCall("v_record", TypeVoid, first, last)),
			}})
		}
		f.Body = append(f.Body, ownedReturn(ownedCall("v_peek", TypeU32)))
	}
	return m
}

func TestArrayUpdateForeignDifferential(t *testing.T) {
	checkArrayForeignDifferential(t, foreignArrayUpdateModule(), "testdata/array_update_foreign_oracle.go", 13, 9906)
}
