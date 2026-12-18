package kirbridge

import (
	"github.com/puffball1567/kinmokusei/internal/ast"
	"github.com/puffball1567/pomeranian/kir"
)

// Source checking owns nominal assignability. This closed-world representation
// is only for concrete scalar values; it does not establish a public named ABI.
func (a *adapter) definedScalar(decl *ast.TypeDecl, active map[identity]bool) (kir.Type, error) {
	if len(decl.TypeParameters) != 0 {
		return "", unsupported(decl, "only transparent value aliases and nongeneric defined scalars are connected")
	}
	typ, err := a.resolveValueType(decl.Underlying, active)
	if err != nil {
		return "", err
	}
	if integerWidths[typ] == 0 && typ != kir.TypeBool {
		return "", unsupported(decl, "defined types require a fixed-width integer or boolean representation")
	}
	return typ, nil
}
