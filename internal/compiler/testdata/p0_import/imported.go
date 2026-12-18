package imported

import value "github.com/puffball1567/pomeranian/internal/compiler/testdata/p0_import/value"
import left "github.com/puffball1567/pomeranian/internal/compiler/testdata/p0_import/collision/left"
import right "github.com/puffball1567/pomeranian/internal/compiler/testdata/p0_import/collision/right"

func Result() int32 {
	var pair value.Pair
	pair.Left = value.Base
	pair.Right = value.Double(int32(4))
	return pair.Sum() + left.Value() + right.Value()
}
