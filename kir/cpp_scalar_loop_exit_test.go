package kir

import (
	"strings"
	"testing"
)

func TestCPPScalarLoopReturn(t *testing.T) {
	a, b, item := scalarDelete("alias"), scalarDelete("other"), scalarDelete("item")
	result := ownedReturn(ownedVar("x", TypeU32))
	finish := []Statement{a, b, result}
	for name, loop := range map[string]Statement{
		"direct":         scalarLoop(finish...),
		"both arms":      scalarLoop(scalarBranch(finish, []Statement{b, a, result})),
		"one arm":        scalarLoop(scalarBranch(finish, nil), ownedAssign("other", effectConstant(9))),
		"nested block":   scalarLoop(Statement{Op: "block", Body: []Statement{a}}, b, result),
		"nested loop":    scalarLoop(iterationOwner(), scalarLoop(item, a, b, result), item),
		"both release":   scalarLoop(scalarBranch([]Statement{b}, []Statement{b}), a, result),
		"jump or return": scalarLoop(scalarBranch([]Statement{{Op: "break"}}, finish)),
	} {
		t.Run(name, func(t *testing.T) {
			m := scalarPair(loop, ownedAssign("alias", effectConstant(8)), b, a, result)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			out, err := EmitCPP(got)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(out), "\n  delete l2;\n  delete l1;\n  return l0;") {
				t.Fatalf("zero-iteration path lost its releases:\n%s", out)
			}
		})
	}
}

// A jump keeps both loop owners. A subsequent allocation on the other
// path must clean up only the one that has not yet been deleted.
func TestCPPScalarLoopCleanupAfterJump(t *testing.T) {
	a, b := scalarDelete("alias"), scalarDelete("other")
	result := ownedReturn(ownedVar("x", TypeU32))
	for _, jump := range []string{"break", "continue"} {
		for _, side := range []string{"then", "else"} {
			t.Run(jump+"-"+side, func(t *testing.T) {
				left, right := []Statement{{Op: jump}}, []Statement{b}
				if side == "else" {
					left, right = right, left
				}
				loop := scalarLoop(scalarBranch(left, right), iterationOwner(), scalarDelete("item"), a, result)
				out, err := EmitCPP(scalarPair(loop, b, a, result))
				if err != nil {
					t.Fatal(err)
				}
				_, tail, ok := strings.Cut(string(out), "// @mem allocation_l3")
				if !ok || !strings.Contains(tail, "catch (...) {\n      delete l1;\n      goto kir_allocation_failure_l3;") {
					t.Fatalf("wrong cleanup after %s:\n%s", jump, out)
				}
			})
		}
	}
}

func TestCPPScalarLoopExitRejections(t *testing.T) {
	a, b := scalarDelete("alias"), scalarDelete("other")
	result := ownedReturn(ownedVar("x", TypeU32))
	again, stop := Statement{Op: "continue"}, Statement{Op: "break"}
	throughSwitch := Statement{
		Op: "switch", Value: ptrExpression(ownedVar("x", TypeU32)),
		Cases: []SwitchCase{{Default: true, Body: []Statement{again}}},
	}
	throughTry := Statement{
		Op: "try", Name: "error", Type: TypeI64,
		Body: []Statement{stop}, Else: []Statement{result},
	}
	for name, tc := range map[string]struct {
		loop Statement
		want string
	}{
		"continue through switch": {scalarLoop(a, b, throughSwitch, result), "cannot enter switch"},
		"break through try":       {scalarLoop(a, b, throughTry), "cannot enter try"},
		"all gone on break":       {scalarLoop(a, b, stop), "before break"},
		"all gone on continue":    {scalarLoop(b, a, again), "before continue"},
		"all gone on fallthrough": {scalarLoop(a, b), "next iteration"},
		"nested release":          {scalarLoop(Statement{Op: "block", Body: []Statement{a, b}}, again), "before continue"},
		"both arms release":       {scalarLoop(scalarBranch([]Statement{a}, []Statement{a}), b), "next iteration"},
		"mixed exits":             {scalarLoop(a, b, scalarBranch([]Statement{result}, []Statement{stop})), "before break"},
		"new loop after release":  {scalarLoop(a, b, scalarLoop(stop), again), "before continue"},
		"shadow after release":    {scalarLoop(a, Statement{Op: "block", Body: []Statement{ownedDeclare("alias", effectConstant(4))}}, b, result), "redeclares"},
		"return with local":       {scalarLoop(iterationOwner(), a, b, result), "release all live"},
		"second release":          {scalarLoop(a, b, a, result), "live local scalar"},
		"return freed":            {scalarLoop(a, b, ownedReturn(ownedVar("alias", TypeU32))), "not in scope"},
	} {
		t.Run(name, func(t *testing.T) {
			m := scalarPair(tc.loop, b, a, result)
			m.Memory = MemoryHosted
			out, err := EmitCPP(m)
			if len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output, got %v (%d bytes)", tc.want, err, len(out))
			}
		})
	}
}
