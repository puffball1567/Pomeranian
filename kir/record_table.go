package kir

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Transport references occupy whole type positions. Table entries contain
// complete types, so resolving repeated values does not expand a graph.
type moduleData Module
type typeWireModule struct {
	moduleData
	RecordTypes []Type `json:"recordTypes,omitempty"`
	Types       []Type `json:"types,omitempty"`
}

func (m *Module) UnmarshalJSON(data []byte) error {
	var wire typeWireModule
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&wire); err != nil {
		return err
	}
	mod := Module(wire.moduleData)
	if len(wire.RecordTypes) > 0 || len(wire.Types) > 0 {
		for i, typ := range wire.RecordTypes {
			if !completeWireType(typ) || !strings.HasPrefix(string(typ), "record:") {
				return fmt.Errorf("invalid KIR record type definition %d", i)
			}
			if _, ok := recordShape(typ); !ok {
				return fmt.Errorf("malformed KIR record type definition %d", i)
			}
		}
		for i, typ := range wire.Types {
			if !completeWireType(typ) {
				return fmt.Errorf("invalid KIR type definition %d", i)
			}
		}
		var failure error
		mod = mapWireTypes(mod, func(t Type) Type {
			id, record := strings.CutPrefix(string(t), "record:#")
			table := wire.RecordTypes
			if !record {
				var ref bool
				id, ref = strings.CutPrefix(string(t), "type:#")
				if !ref {
					return t
				}
				table = wire.Types
			}
			if failure != nil {
				return t
			}
			i, err := strconv.Atoi(id)
			if err != nil || i < 0 || i >= len(table) || strconv.Itoa(i) != id {
				failure = fmt.Errorf("invalid KIR type reference %q", t)
				return t
			}
			return table[i]
		})
		if failure != nil {
			return failure
		}
	}
	*m = mod
	return nil
}

func completeWireType(t Type) bool {
	return len(t) > 0 && len(t) <= 65536 &&
		!strings.HasPrefix(string(t), "record:#") && !strings.HasPrefix(string(t), "type:#")
}

func internWireTypes(m Module) typeWireModule {
	large := func(t Type) bool { return len(t) >= 128 && len(t) <= 65536 }
	if !moduleUsesType(m, large) {
		return typeWireModule{moduleData: moduleData(m)}
	}
	var wire typeWireModule
	ids := map[Type]Type{}
	m = mapWireTypes(m, func(t Type) Type {
		if !large(t) {
			return t
		}
		if ref, ok := ids[t]; ok {
			return ref
		}
		table, prefix := &wire.Types, "type:#"
		if strings.HasPrefix(string(t), "record:") {
			table, prefix = &wire.RecordTypes, "record:#"
		}
		ref := Type(prefix + strconv.Itoa(len(*table)))
		*table = append(*table, t)
		ids[t] = ref
		return ref
	})
	wire.moduleData = moduleData(m)
	return wire
}

// Copy all modified slices and pointers. Encoding must leave callers' KIR
// available for validation and for emission through other backends.
func mapWireTypes(m Module, apply func(Type) Type) Module {
	var expression func(Expression) Expression
	expression = func(e Expression) Expression {
		e.Type = apply(e.Type)
		e.TypeArguments = slices.Clone(e.TypeArguments)
		for i, typ := range e.TypeArguments {
			e.TypeArguments[i] = apply(typ)
		}
		e.Arguments = slices.Clone(e.Arguments)
		for i, arg := range e.Arguments {
			e.Arguments[i] = expression(arg)
		}
		return e
	}
	var statements func([]Statement) []Statement
	statements = func(body []Statement) []Statement {
		body = slices.Clone(body)
		for i := range body {
			s := &body[i]
			*s = mapStatementExpressions(*s, expression)
			s.Type = apply(s.Type)
			s.Then, s.Else = statements(s.Then), statements(s.Else)
			s.Body, s.Post = statements(s.Body), statements(s.Post)
			for j := range s.Cases {
				s.Cases[j].Body = statements(s.Cases[j].Body)
			}
		}
		return body
	}
	m.Functions = slices.Clone(m.Functions)
	for i := range m.Functions {
		f := &m.Functions[i]
		f.Result = apply(f.Result)
		f.Parameters = slices.Clone(f.Parameters)
		for j := range f.Parameters {
			f.Parameters[j].Type = apply(f.Parameters[j].Type)
		}
		f.Body = statements(f.Body)
	}
	return m
}
