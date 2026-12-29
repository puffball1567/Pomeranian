package kir

import (
	"fmt"
	"strings"
)

func validateNativeObjectBinding(function Function) error {
	f := function.ForeignCPP
	if f.ObjectOperation == CFunctionOperation {
		return validateCFunction(function)
	}
	if err := validateNativeScalarConversion(function); err != nil {
		return err
	}
	if err := validateNativeStringResult(function); err != nil {
		return err
	}
	if err := validateNativeReferenceResult(function); err != nil {
		return err
	}
	if (f.LanguageLinkage != "" && f.LanguageLinkage != "cpp") ||
		len(f.OutputFields) != 0 || len(f.OutputPassing) != 0 || len(f.NativeArgumentOrder) != 0 {
		return fmt.Errorf("native object operations require C++ linkage without output-parameter marshalling")
	}
	if err := validateNativeObjectTemplates(f); err != nil {
		return err
	}
	if err := validateNativeMemberTypeUse(function); err != nil {
		return err
	}
	if f.Effects != "stateful" || !f.NoEscape || f.Safety != "trusted" || strings.TrimSpace(f.TrustReason) == "" {
		return fmt.Errorf("native object operations require trusted stateful, nonescaping contracts")
	}
	if err := validateForeignExceptionContract(function); err != nil {
		return err
	}
	if !validForeignHeader(f.Header) || !isCIdentifier(function.Symbol) {
		return fmt.Errorf("invalid native object header or wrapper symbol")
	}
	start := 0
	var object Type
	switch f.ObjectOperation {
	case "constructor":
		object = function.Result
		_, symbol, ok := NativeObjectInfo(object)
		if !ok || symbol != f.Symbol {
			return fmt.Errorf("constructor must return its declared native owner")
		}
	case "factory":
		object = function.Result
		if !isNativeObject(object) || !validNativeFreeSymbol(f.Symbol) {
			return fmt.Errorf("native factory requires an owner result and qualified function symbol")
		}
	case "function":
		if !validNativeFreeSymbol(f.Symbol) || function.Result != TypeVoid && !NativeSnapshotType(function.Result) && function.Result != TypeString {
			return fmt.Errorf("native reference function requires a qualified symbol and scalar, enum, fixed value array, string or void result")
		}
	case "const-method", "method":
		if len(function.Parameters) == 0 {
			return fmt.Errorf("native method requires an owner receiver")
		}
		object = function.Parameters[0].Type
		mode := nativeReceiverOwnership(f)
		if !isNativeObject(object) || function.Parameters[0].Ownership != mode || !validNativeMethodName(f.Symbol) {
			return fmt.Errorf("native method requires matching receiver ownership and an unqualified method name")
		}
		if function.Result != TypeVoid && !NativeSnapshotType(function.Result) && function.Result != TypeString && !isNativeObject(function.Result) {
			return fmt.Errorf("native methods return a concrete scalar, native enum, fixed value array, string, owner or void")
		}
		start = 1
	default:
		return fmt.Errorf("unknown native object operation %q", f.ObjectOperation)
	}
	if f.ObjectOperation != "function" {
		header, _, ok := NativeObjectInfo(object)
		if !ok || header != f.Header {
			return fmt.Errorf("native object header does not match its type")
		}
	}
	nativeArguments := 0
	for i := start; i < len(function.Parameters); i++ {
		p := function.Parameters[i]
		if isNativeObject(p.Type) {
			nativeArguments++
			if p.Ownership != nativeArgumentOwnership(function, i) {
				return fmt.Errorf("native owner argument ownership must match its reference mode")
			}
			continue
		}
		if p.Ownership != OwnershipValue || !NativeSnapshotType(p.Type) && p.Type != TypeString {
			return fmt.Errorf("native object arguments require concrete scalar, native enum or fixed value array or explicit string values")
		}
	}
	if f.ObjectOperation == "function" && nativeArguments == 0 {
		return fmt.Errorf("native reference function requires a native owner argument")
	}
	if nativeFreeOperation(f.ObjectOperation) && NativeFreeOperatorSymbol(f.Symbol) && nativeArguments == 0 {
		return fmt.Errorf("native free operator requires a native owner operand")
	}
	return validateNativeObjectPassing(function)
}
