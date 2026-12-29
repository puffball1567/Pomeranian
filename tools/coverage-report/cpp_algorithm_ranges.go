package main

const cppAlgorithmRangesScope = " Owning-array map, reduce/reduceRight, every/some, findIndex/findLastIndex, countIf and forEach traverse their private input snapshot through const forward/reverse iterators. A separate position counter exists only for callback indices or index results; reverse positions decrement before visiting the element. Typed element materialization preserves vector<bool> values. Snapshot/callback/capture/seed order, short circuiting, empty defaults, independent result storage and linear traversal remain unchanged without unchecked generic-buffer indexing or new unsafe annotations."

func connectCPPAlgorithmRanges(rows []backendCapability, source bool) {
	for i := range rows {
		if rows[i].ID != "slices" {
			continue
		}
		rows[i].Scope += cppAlgorithmRangesScope
		if !source {
			rows[i].Implementation = append(rows[i].Implementation, "kir/dynamic_algorithms_emit.go")
			rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"kir/dynamic_algorithms_test.go", "TestDynamicAlgorithmsValidationAndEmission"})
		}
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/dynamic_algorithms_test.go", "TestCPPFrontendDynamicAlgorithms"})
	}
}
