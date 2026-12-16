package kir

import "fmt"

func validateByteOrder(e Expression) error {
	if len(e.Arguments) != 1 {
		return fmt.Errorf("byte conversion requires one operand")
	}
	source := e.Arguments[0].Type
	if e.Op == "bytes-encode-le" || e.Op == "bytes-encode-be" {
		if !isRuntimeInteger(source) || e.Type != ArrayType(bitCastWidth(source), TypeU8) {
			return fmt.Errorf("byte encoding requires an integer and matching byte array result")
		}
	} else {
		if !isRuntimeInteger(e.Type) || source != ArrayType(bitCastWidth(e.Type), TypeU8) {
			return fmt.Errorf("byte decoding requires an integer target and matching byte array")
		}
	}
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("byte conversion carries unrelated metadata")
	}
	return nil
}

func emitCPPByteOrder(e Expression, arg string) string {
	big := e.Op == "bytes-encode-be" || e.Op == "bytes-decode-be"
	if e.Op == "bytes-encode-le" || e.Op == "bytes-encode-be" {
		return fmt.Sprintf("kir_encode_bytes<%s, %t>(%s)", cppType(e.Arguments[0].Type), big, arg)
	}
	return fmt.Sprintf("kir_decode_bytes<%s, %t>(%s)", cppType(e.Type), big, arg)
}
