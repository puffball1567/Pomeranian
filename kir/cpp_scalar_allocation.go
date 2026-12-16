package kir

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The local ordinal records acquisition order, even with intervening scalar
// declarations. Only pointers still owned on this path participate in cleanup.
type cppAllocation struct {
	name    string
	ordinal int
}

type cppAllocations map[string]cppAllocation

// Only a continuing arm contributes to the next allocation's failure
// cleanup. A jump can retain owners that the continuing arm has released.
func (live cppAllocations) merge(branch Statement, left, right cppAllocations) {
	if len(live) == 0 {
		return
	}
	next := left
	if blockExits(branch.Then)&exitNext == 0 {
		next = right
	}
	for key := range live {
		if _, ok := next[key]; !ok {
			delete(live, key)
		}
	}
}

func (live cppAllocations) writeNew(out *strings.Builder, padding, typ, name, initial string) {
	fmt.Fprintf(out, "%s// @mem allocation_%s { free: delete, owner: %s }\n", padding, name, name)
	if len(live) == 0 {
		fmt.Fprintf(out, "%s%s* const %s = new %s(%s);\n", padding, typ, name, typ, initial)
		return
	}
	// Keep ordinary throwing new. On failure, dispose of prior scalars before
	// honoring the enclosing noexcept contract. A no-exceptions target has no
	// unwinding edge and can use the same assignment directly.
	fmt.Fprintf(out, "%s%s* %s = nullptr;\n", padding, typ, name)
	out.WriteString("#if defined(__cpp_exceptions)\n" + padding + "try {\n#endif\n")
	fmt.Fprintf(out, "%s  %s = new %s(%s);\n", padding, name, typ, initial)
	out.WriteString("#if defined(__cpp_exceptions)\n" + padding + "} catch (...) {\n")
	owners := slices.SortedFunc(maps.Values(live), func(a, b cppAllocation) int { return cmp.Compare(b.ordinal, a.ordinal) })
	for _, owner := range owners {
		fmt.Fprintf(out, "%s  delete %s;\n", padding, owner.name)
	}
	// Koichiro models a labeled terminal as a non-returning edge.
	label := "kir_allocation_failure_" + name
	fmt.Fprintf(out, "%[1]s  goto %[2]s;\n%[1]s  // @goto_noreturn\n%[1]s  %[2]s:\n%[1]s  (std::terminate)();\n%[1]s}\n#endif\n", padding, label)
}
