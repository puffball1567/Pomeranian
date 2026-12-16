package kir

import (
	"strings"
	"testing"
)

func scalarLoop(body ...Statement) Statement {
	return Statement{Op: "while", Condition: ptrExpression(effectBool(false)), Body: body}
}

func iterationOwner() Statement {
	s := ownedDeclare("item", ownedVar("alias", TypeU32))
	s.CPPAlias = cppScalarNew
	return s
}

func TestCPPScalarLoopOwnership(t *testing.T) {
	release := scalarDelete("item")
	again, stop := Statement{Op: "continue"}, Statement{Op: "break"}
	write := ownedAssign("alias", ownedVar("other", TypeU32))
	post := scalarLoop(again)
	post.Op, post.Post = "for", []Statement{write}
	for name, loop := range map[string]Statement{
		"iteration": scalarLoop(iterationOwner(), write, release),
		"split":     scalarLoop(iterationOwner(), scalarBranch([]Statement{release, again}, nil), write, release, stop),
		"both jump": scalarLoop(iterationOwner(), scalarBranch([]Statement{release, again}, []Statement{release, stop})),
		"nested":    scalarLoop(iterationOwner(), scalarLoop(ownedAssign("item", effectConstant(8)), again), release, stop),
		"post":      post,
	} {
		t.Run(name, func(t *testing.T) {
			m := scalarPair(loop, write, scalarDelete("other"), scalarDelete("alias"), ownedReturn(ownedVar("x", TypeU32)))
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
			code := string(out)
			if !strings.Contains(code, "(*l1) = (*l2);\n  delete l2;\n  delete l1;") {
				t.Fatalf("lost owners after loop:\n%s", code)
			}
			if name != "post" && !strings.Contains(code, "delete l2;\n      delete l1;\n      goto kir_allocation_failure_l3;") {
				t.Fatalf("wrong iteration allocation cleanup:\n%s", code)
			}
		})
	}
}

func TestCPPScalarLoopRejections(t *testing.T) {
	release := scalarDelete("item")
	again, stop := Statement{Op: "continue"}, Statement{Op: "break"}
	escape := ownedDeclare("ref", ownedVar("alias", TypeU32))
	escape.CPPAlias = "lvalue"
	post := scalarLoop(again)
	post.Op, post.Post = "for", []Statement{{Op: "block", Body: []Statement{escape}}}
	for name, tc := range map[string]struct {
		loop Statement
		want string
	}{
		"delete borrowed": {scalarLoop(scalarDelete("other"), stop), "must remain live before break"},
		"nested delete":   {scalarLoop(iterationOwner(), scalarLoop(release), release), "must remain live for the next iteration"},
		"fallthrough":     {scalarLoop(iterationOwner()), "missing delete"},
		"break":           {scalarLoop(iterationOwner(), scalarBranch([]Statement{stop}, nil), release), "before break"},
		"continue":        {scalarLoop(iterationOwner(), Statement{Op: "block", Body: []Statement{again}}), "before continue"},
		"return":          {scalarLoop(ownedReturn(ownedVar("x", TypeU32))), "release all live"},
		"body alias":      {scalarLoop(escape), "without local aliases"},
		"post alias":      {post, "without local aliases"},
		"nested jump":     {scalarLoop(iterationOwner(), scalarLoop(stop), again), "before continue"},
	} {
		t.Run(name, func(t *testing.T) {
			m := scalarPair(tc.loop, scalarDelete("other"), scalarDelete("alias"), ownedReturn(ownedVar("x", TypeU32)))
			if out, err := EmitCPP(m); len(out) != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q and no output, got %v (%d bytes)", tc.want, err, len(out))
			}
		})
	}
}
