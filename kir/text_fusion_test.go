package kir

import (
	"strings"
	"testing"
)

func TestTextSplitJoinFusion(t *testing.T) {
	lit := func(hex string) Expression { return Expression{Op: "string-literal", Type: TypeString, Value: hex} }
	list := DynamicArrayType(TypeString)
	src := Expression{Op: "variable", Name: "text", Type: TypeString}
	for _, tc := range []string{"nonempty", "multi", "erase", "nul", "empty", "limit", "runtime", "effect", "read-array", "other", "intervening"} {
		t.Run(tc, func(t *testing.T) {
			split := Expression{Op: "string-split", Type: list, Arguments: []Expression{src, lit("00")}}
			fields := Expression{Op: "variable", Name: "fields", Type: list}
			join := Expression{Op: "string-join", Type: TypeString, Arguments: []Expression{fields, lit("6162")}}
			want := false
			switch tc {
			case "nonempty":
				want = true
			case "multi":
				want = true
				split.Arguments[1] = lit("6161")
			case "erase":
				want = true
				split.Arguments[1] = lit("ff")
				join.Arguments[1] = lit("")
			case "nul":
				want = true
				join.Arguments[1] = lit("610062")
			case "empty":
				split.Arguments[1] = lit("")
			case "limit":
				split.Op = "string-split-n"
				split.Arguments = append(split.Arguments, Expression{Op: "constant", Type: TypeI64, Value: "2"})
			case "runtime":
				split.Arguments[1] = src
			case "effect":
				split.Arguments[0] = Expression{Op: "call", Target: "change", Type: TypeString}
			case "read-array":
				join.Arguments[1] = Expression{Op: "array-index", Type: TypeString, Arguments: []Expression{fields, {Op: "constant", Type: TypeI64, Value: "0"}}}
			case "other":
				join.Arguments[0].Name = "other"
			}
			body := []Statement{{Op: "declare", Name: "fields", Type: list, Value: &split}, ownedReturn(join)}
			if tc == "intervening" {
				body = []Statement{body[0], {Op: "discard", Value: &fields}, body[1]}
			}
			fused := cppFuseTextTail(body, nil)
			if (len(fused) == 1) != want || body[0].Value.Op != split.Op || body[len(body)-1].Value.Op != "string-join" {
				t.Fatal("wrong fusion or source changed", fused)
			}
			if !want {
				return
			}
			nested := join
			nested.Arguments = []Expression{split, join.Arguments[1]}
			op := cppTextExpression(nested, nil)
			if op.Op != "string-replace-all" || fused[0].Value.Op != op.Op || cppEraseByte(op) != (tc == "erase") {
				t.Fatal("unexpected replacement", op)
			}
			code, err := emitCPPExpression(op, map[string]string{"text": "p0"}, nil)
			if err != nil || strings.Contains(code, "kir_text_split") ||
				(tc == "erase" && !strings.Contains(code, `kir_string_erase_byte(p0, '\xff')`)) ||
				(tc == "nul" && !strings.Contains(code, `"\x61\x00\x62"`)) {
				t.Fatal(code, err)
			}
		})
	}
}

func TestTextLibraryEntryGuards(t *testing.T) {
	value := Expression{Op: "variable", Type: TypeString, Name: "arg"}
	f := Function{Result: TypeString, Parameters: []Value{{Name: "arg", Type: TypeString, Ownership: OwnershipValue}},
		Body: []Statement{ownedReturn(Expression{Op: "string-upper-ascii", Type: TypeString, Arguments: []Expression{value}})}}
	if code := cppLibraryTextBody(f, nil); !strings.Contains(code, "kir_text_ascii_inplace(p0, true)") {
		t.Fatal(code)
	}
	for _, change := range []func(*Function){
		func(g *Function) { g.SourceKoichiro = true },
		func(g *Function) { g.MustUseResult = true },
		func(g *Function) { g.Throws = true },
		func(g *Function) { g.Body = append([]Statement{{Op: "defer"}}, g.Body...) },
		func(g *Function) { g.Parameters = []Value{{Name: "arg", Type: TypeString, Ownership: OwnershipBorrow}} },
	} {
		g := f
		change(&g)
		if code := cppLibraryTextBody(g, nil); code != "" {
			t.Fatal("bypassed boundary", code)
		}
	}
}
