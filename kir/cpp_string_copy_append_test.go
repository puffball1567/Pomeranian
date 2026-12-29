package kir

import "testing"

func TestCPPStringCopyAppend(t *testing.T) {
	text := ownedVar("source", TypeString)
	local := Statement{Op: "declare", Type: TypeString, Name: "text", Value: &text}
	literal := Expression{Op: "string-literal", Type: TypeString, Value: "0061"}
	appendText := appendStringStatement(literal)
	rec := RecordType([]RecordField{{"name", TypeString}, {"count", TypeI64}})
	original := ownedVar("item", rec)
	copyRecord := Statement{Op: "declare", Type: rec, Name: "copy", Value: &original}
	addField := Statement{Op: "value-update", Operator: "+", Name: "copy", Type: rec, Path: []ValueStep{{Field: "name"}}, Value: &literal}
	body := []Statement{local, appendText, copyRecord, addField, ownedReturn(text)}
	got := cppFoldStringCopyAppend(body)
	if len(got) != 3 || got[0].Value.Op != "string-concat" || got[1].Value.Op != "record-new" || got[2].Op != "return" {
		t.Fatal("adjacent local and field updates were not combined")
	}
	for i, e := range got[1].Value.Arguments {
		if got[1].Value.Fields[i] == "name" {
			if e.Op != "string-concat" || e.Arguments[0].Name != "name" {
				t.Fatal("wrong append destination")
			}
		} else if e.Op != "record-field" || e.Name != "count" {
			t.Fatal("unrelated field was not copied")
		}
	}
	if body[0].Value.Op != "variable" || body[2].Value.Op != "variable" {
		t.Fatal("mutated source declarations")
	}

	alias := local
	alias.CPPAlias = "ref"
	annotated := appendText
	annotated.MaintainsInvariant = true
	indexed := addField
	indexed.Path = []ValueStep{{Field: "rows"}, {Index: &Expression{Op: "constant", Type: TypeI64, Value: "0"}}}
	for _, stmts := range [][]Statement{
		{local, appendStringStatement(ownedVar("text", TypeString))},
		{local, appendStringStatement(Expression{Op: "call", Target: "effect", Type: TypeString})},
		{local, Statement{Op: "block"}, appendText},
		{local, annotated},
		{alias, appendText},
		{copyRecord, indexed},
	} {
		if len(cppFoldStringCopyAppend(stmts)) != len(stmts) {
			t.Fatalf("unsafe fold: %v", stmts)
		}
	}
}
