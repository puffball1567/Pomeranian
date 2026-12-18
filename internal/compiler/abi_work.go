package compiler

import (
	"fmt"
	"go/types"
	"sort"

	"github.com/puffball1567/pomeranian/internal/ownership"
)

// ABIWorkBound records the abstract work from a public C entry symbol through
// its generated adapter and translated Go implementation.
type ABIWorkBound struct {
	Symbol              string `json:"symbol"`
	GoFunction          string `json:"goFunction,omitempty"`
	Kind                string `json:"kind"`
	EntryOperationBound uint64 `json:"entryOperationBound"`
}

const (
	targetExportHandleRegisterOperations uint64 = 9
	targetExportHandleResolveOperations  uint64 = 8
	targetExportHandleReleaseOperations  uint64 = 12
)

func targetABIWorkBounds(pkg *types.Package, manifest *ownership.Manifest, profile *TargetProfile, functionCosts map[*types.Func]uint64) ([]ABIWorkBound, []Diagnostic) {
	if manifest == nil || profile == nil {
		return nil, nil
	}
	var bounds []ABIWorkBound
	var diagnostics []Diagnostic
	for typeName, rule := range manifest.Types {
		if rule.Export == nil {
			continue
		}
		cost := boundedAdd(2, targetExportHandleReleaseOperations)
		// Clearing the final strong handle may synchronously destroy every
		// currently live object; maxObjects bounds that cascade's total work.
		cost = boundedAdd(cost, profile.Memory.MaxObjects)
		bounds = append(bounds, ABIWorkBound{
			Symbol:              rule.Export.Release,
			GoFunction:          typeName,
			Kind:                "handle-release",
			EntryOperationBound: cost,
		})
	}
	for name, rule := range manifest.Functions {
		if rule.Export == nil {
			continue
		}
		function := lookupManifestFunction(pkg, name)
		if function == nil {
			continue
		}
		functionCost, verified := functionCosts[function]
		if !verified {
			diagnostics = append(diagnostics, Diagnostic{Reason: fmt.Sprintf("C ABI entry %s has no translated body or verified operation contract", rule.Export.Name)})
			continue
		}
		signature := function.Type().(*types.Signature)
		kind := "value"
		adapterCost := uint64(1)
		if signature.Recv() != nil {
			kind = "method"
			adapterCost = boundedAdd(targetExportHandleResolveOperations, 4)
			if signature.Results().Len() == 1 {
				adapterCost = boundedAdd(adapterCost, 1) // out-result nil check
			}
		} else if signature.Results().Len() == 1 && pointerNamed(signature.Results().At(0).Type()) != nil {
			kind = "constructor"
			adapterCost = boundedAdd(6, targetExportHandleRegisterOperations)
		}
		cost := boundedAdd(adapterCost, functionCost)
		bounds = append(bounds, ABIWorkBound{
			Symbol:              rule.Export.Name,
			GoFunction:          name,
			Kind:                kind,
			EntryOperationBound: cost,
		})
	}
	sort.Slice(bounds, func(i, j int) bool { return bounds[i].Symbol < bounds[j].Symbol })
	for _, bound := range bounds {
		if bound.EntryOperationBound > profile.Execution.MaxOperationBudget {
			diagnostics = append(diagnostics, Diagnostic{Reason: fmt.Sprintf("C ABI entry %s operation bound %d exceeds target maxOperationBudget %d", bound.Symbol, bound.EntryOperationBound, profile.Execution.MaxOperationBudget)})
		}
	}
	return bounds, diagnostics
}
