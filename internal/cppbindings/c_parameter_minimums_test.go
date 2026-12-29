package cppbindings

import (
	"slices"
	"strings"
	"testing"
)

func TestCPrintedArrayMinimums(t *testing.T) {
	const printed = `Printing read_other:
int read_other(int values[static 100]);
Printing read:
int read(const int *items, int (*f)(int [static 9]), int (*row)[12]);
Printing read:
int read(const int data[const static 4], int (*f)(int [static 9]), int (*row)[12]);
Printing read:
__attribute__((diagnose_if(read(1, 2, 3), "example, )", "warning"))) int read(const int values[static 8], int (*f)(int [static 9]), int (*row)[12]);
`
	got, err := cPrintedMinimums("read", printed, map[int]int{3: 3}, 3)
	if err != nil || !slices.Equal(got, []uint64{8, 0, 0}) {
		t.Fatalf("minimums = %v, %v", got, err)
	}
	for _, bound := range []string{"n", "0", "2147483648"} {
		_, err = cPrintedMinimums("read", "Printing read:\nint read(int values[static "+bound+"]);", map[int]int{1: 1}, 1)
		if err == nil || !strings.Contains(err.Error(), "constant minimum extent") {
			t.Errorf("accepted bound %q: %v", bound, err)
		}
	}
	if _, err := cPrintedMinimums("read", printed, map[int]int{3: 4}, 3); err == nil {
		t.Fatal("accepted an incomplete Clang declaration inventory")
	}
}
