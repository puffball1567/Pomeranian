package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendEnumLifetimes(t *testing.T) {
	nativeEnumCatalog(t)
	for _, capacity := range []uint32{0, 1, 2, 4} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": enumLifetimeSource()}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
			for _, f := range kir.InferOwnership(m).Functions {
				if strings.HasPrefix(f.Name, "Drop") && f.Parameters[0].Ownership != kir.OwnershipConsume {
					t.Fatal("release fixture must transfer ownership", f.Name)
				}
				if strings.HasPrefix(f.Name, "Rebind") && f.Parameters[0].Ownership != kir.OwnershipValue {
					t.Fatal("rebound shared parameter must use an independent copy", f.Name)
				}
			}
			cpp := nativeEnumHarness(t, m)
			// Every evaluation must release the complete shared bounded pool,
			// including slots used by earlier enum representation families.
			cpp = []byte(strings.Replace(string(cpp), "std::cout<<0<<'\\n';", `std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';`, 1))
			var input, want strings.Builder
			for _, row := range enumFlagInputs() {
				fmt.Fprintln(&input, row[0], row[1])
				for i := range enumProfiles {
					shared := enumSharedOracles[i](row[0], row[1])
					bounded := enumBoundedOracles[i](row[0], row[1], capacity)
					if len(shared) != enumSharedObservations || len(bounded) != enumBoundedObservations {
						t.Fatal("oracle observation count")
					}
					for _, values := range [][]uint64{shared, bounded} {
						for _, v := range values {
							fmt.Fprint(&want, v, " ")
						}
					}
				}
				want.WriteString("0\n")
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d cases x 46 values at capacity %d: shared retain/rebind/weak expiration and bounded exhaustion/write/move/reuse match handwritten Go; zero occupied slots after each call", len(enumFlagInputs())*8, capacity)
		})
	}
}
