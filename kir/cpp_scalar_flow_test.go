package kir

import (
	"strings"
	"testing"
)

func scalarPair(body ...Statement) Module {
	m := cppScalarNewModule()
	f := &m.Functions[0]
	second := ownedDeclare("other", ownedVar("alias", TypeU32))
	second.CPPAlias = cppScalarNew
	f.Body = append(f.Body[:2:2], second)
	f.Body = append(f.Body, body...)
	return m
}

func scalarDelete(name string) Statement { return Statement{Op: "cpp-delete", Name: name} }
func scalarBranch(yes, no []Statement) Statement {
	return Statement{Op: "if", Condition: ptrExpression(effectBool(true)), Then: yes, Else: no}
}

func TestCPPScalarFlow(t *testing.T) {
	a, b := scalarDelete("alias"), scalarDelete("other")
	result := ownedReturn(ownedVar("x", TypeU32))
	update := ownedAssign("other", effectConstant(9))
	cases := []struct {
		name  string
		body  []Statement
		order string
	}{
		{"fifo", []Statement{a, update, b, result}, "l1 l2"},
		{"lifo", []Statement{b, a, result}, "l2 l1"},
		{"nested release", []Statement{{Op: "block", Body: []Statement{b}}, a, result}, "l2 l1"},
		{"update both paths", []Statement{scalarBranch([]Statement{update}, []Statement{update}), a, b, result}, "l1 l2"},
		{"different orders", []Statement{scalarBranch([]Statement{a, b}, []Statement{b, a}), result}, "l1 l2 l2 l1"},
		{"partial cleanup", []Statement{scalarBranch([]Statement{a}, []Statement{a}), update, b, result}, "l1 l1 l2"},
		{"early exit", []Statement{scalarBranch([]Statement{b, a, result}, nil), a, b, result}, "l2 l1 l1 l2"},
		{"else exits", []Statement{scalarBranch([]Statement{a}, []Statement{b, a, result}), b, result}, "l1 l2 l1 l2"},
		{"both exit", []Statement{scalarBranch([]Statement{a, b, result}, []Statement{b, a, result})}, "l1 l2 l2 l1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := scalarPair(tc.body...)
			data, _, err := Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			out, err := EmitCPP(decoded)
			if err != nil {
				t.Fatal(err)
			}
			var order []string
			for _, line := range strings.Split(string(out), "\n") {
				if name, ok := strings.CutPrefix(strings.TrimSpace(line), "delete "); ok {
					order = append(order, strings.TrimSuffix(name, ";"))
				}
			}
			if strings.Join(order, " ") != "l1 "+tc.order || !strings.Contains(string(out), "l2 = new std::uint32_t((*l1));") {
				t.Fatalf("unexpected release order %v or second initializer", order)
			}
		})
	}
}

func TestCPPScalarFlowRejections(t *testing.T) {
	a, b := scalarDelete("alias"), scalarDelete("other")
	result := ownedReturn(ownedVar("x", TypeU32))
	use := ownedAssign("x", ownedVar("alias", TypeU32))
	alias := ownedDeclare("view", ownedVar("alias", TypeU32))
	alias.CPPAlias = "lvalue"
	local := ownedDeclare("inner", effectConstant(5))
	local.CPPAlias = cppScalarNew
	for name, body := range map[string][]Statement{
		"missing one":         {b, result},
		"wrong release":       {a, a, b, result},
		"one arm":             {scalarBranch([]Statement{a}, nil), a, b, result},
		"different survivors": {scalarBranch([]Statement{a}, []Statement{b}), result},
		"leak on exit":        {scalarBranch([]Statement{a, result}, nil), b, a, result},
		"read after join":     {scalarBranch([]Statement{a}, []Statement{a}), use, b, result},
		"read after block":    {{Op: "block", Body: []Statement{a}}, use, b, result},
		"escaping local":      {scalarBranch([]Statement{local}, nil), a, b, result},
		"nested alias":        {{Op: "block", Body: []Statement{alias}}, a, b, result},
		"repeated after join": {scalarBranch([]Statement{a}, []Statement{a}), a, b, result},
		"early exit survivor": {scalarBranch([]Statement{a}, []Statement{a, b, result}), use, b, result},
		"after inner delete":  {{Op: "block", Body: []Statement{a, use}}, b, result},
	} {
		t.Run(name, func(t *testing.T) {
			if out, err := EmitCPP(scalarPair(body...)); err == nil || len(out) != 0 {
				t.Fatal("invalid ownership flow emitted")
			}
		})
	}
}

func TestCPPScalarCleanupAfterJoin(t *testing.T) {
	a, b := scalarDelete("alias"), scalarDelete("other")
	c := ownedDeclare("third", effectConstant(17))
	c.CPPAlias = cppScalarNew
	end := ownedReturn(ownedVar("x", TypeU32))
	for _, tc := range []struct {
		name      string
		step      Statement
		want      string
		remaining []Statement
	}{
		{"both live", scalarBranch(nil, nil), "delete l2;\n    delete l1;", []Statement{a, b}},
		{"one left", scalarBranch([]Statement{a}, []Statement{a}), "delete l2;", []Statement{b}},
		{"none left", scalarBranch([]Statement{a, b}, []Statement{b, a}), "", nil},
		{"block", Statement{Op: "block", Body: []Statement{b}}, "delete l1;", []Statement{a}},
		{"early exit", scalarBranch([]Statement{a, b, end}, []Statement{b}), "delete l1;", []Statement{a}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := append([]Statement{tc.step, c, scalarDelete("third")}, tc.remaining...)
			out, err := EmitCPP(scalarPair(append(body, end)...))
			if err != nil {
				t.Fatal(err)
			}
			_, code, ok := strings.Cut(string(out), "// @mem allocation_l3")
			if !ok {
				t.Fatal("missing third allocation")
			}
			if tc.want == "" {
				if strings.Contains(code, "catch (...)") {
					t.Fatal("cleanup retained already released pointers")
				}
				return
			}
			if !strings.Contains(code, "catch (...) {\n    "+tc.want+"\n    goto kir_allocation_failure_l3;") ||
				!strings.Contains(code, "// @goto_noreturn\n    kir_allocation_failure_l3:\n    (std::terminate)();") {
				t.Fatalf("wrong failure cleanup:\n%s", code)
			}
		})
	}
}
