package cppbindings

import "testing"

func TestCFixedRowDeclarators(t *testing.T) {
	generator := cGenerator{index: cIndex{typedefs: map[string]cNode{
		"Row": {Type: discoveryType{Qual: "int[3]"}},
	}}}
	for _, test := range []struct {
		name     string
		typ      discoveryType
		row      bool
		rejected bool
	}{
		{"explicit", discoveryType{Qual: "const int (*)[3]"}, true, false},
		{"typedef row", discoveryType{Qual: "const Row *restrict"}, true, false},
		{"typedef pointer", discoveryType{Qual: "const RowPtr", Desugared: "const int (*const)[3]"}, true, false},
		{"decayed vector", discoveryType{Qual: "const int *"}, false, false},
		{"pointer chain", discoveryType{Qual: "const int **"}, false, false},
		{"variable", discoveryType{Qual: "const int (*)[width]"}, true, true},
		{"higher rank", discoveryType{Qual: "const int (*)[3][2]"}, true, true},
		{"pointer-to-array chain", discoveryType{Qual: "const int (**)[3]"}, true, true},
		{"array of pointers", discoveryType{Qual: "const int *(*)[3]"}, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			element, columns, row, err := generator.cRowPointer(test.typ)
			if row != test.row || (err != nil) != test.rejected {
				t.Fatalf("row=%v and err=%v for %+v", row, err, test.typ)
			}
			if row && err == nil && (element != (cType{base: "int", constant: true}) || columns != 3) {
				t.Fatalf("row lost its element type or width: %+v[%d]", element, columns)
			}
		})
	}
}
