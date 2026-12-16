package main

const cppEnumBitScope = " Thirteen bit APIs accept concrete scoped native enums across all eight fixed integer representations: popcount, countLeadingZeros, countTrailingZeros, countLeadingOnes, countTrailingOnes, bitWidth, bitFloor, hasSingleBit, rotateLeft, rotateRight, reverseBits, reverseBytes and tryBitCeil. They operate on unsigned representation bits; value transforms and checked ceiling retain exact nominal enum types. Signed/unsigned counts normalize at the operand width, including integer extrema. Overflowing checked ceiling returns an absent typed zero; unchecked enum bitCeil and enum alignment remain rejected. Reused unsigned kernels add no enum allocation runtime."

func cppEnumBitEvidence() []backendEvidence {
	return []backendEvidence{
		{"internal/cppfrontendtest/enum_bits_test.go", "TestCPPFrontendEnumBits"},
		{"internal/cppfrontendtest/enum_bits_validation_test.go", "TestCPPFrontendEnumBitsShapes"},
		{"internal/cppfrontendtest/enum_bits_validation_test.go", "TestCPPFrontendEnumBitsRejections"},
		{"internal/cppfrontendtest/enum_bits_validation_test.go", "TestCPPFrontendEnumBitsCompilerMemory"},
		{"internal/cppfrontendtest/enum_bits_allocations_test.go", "TestCPPFrontendEnumBitsAllocations"},
	}
}

func connectCPPSourceEnumBits(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "numeric-operators", "named-types", "standard-library", "source-module-imports":
		default:
			continue
		}
		rows[i].Scope += cppEnumBitScope
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/bit_operations.cpp", "frontend/cpp/integer_alignment.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, cppEnumBitEvidence()...)
	}
}
