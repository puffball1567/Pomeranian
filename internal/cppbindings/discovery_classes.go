package cppbindings

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
)

func (x discoveryIndex) indexClass(n discoveryNode, scope, visibility string, depth int, nodes *int) error {
	owner := discoveryQualified(scope, n.Name)
	class := discoveryClass{access: visibility, bases: n.Bases, names: make(map[string]bool)}
	// The class's copy assignment operator hides base assignment operators
	// even when Clang has not materialized its implicit declaration.
	class.names["operator="] = true
	if n.Definition != nil {
		class.needsImplicitDefault = n.Definition.DefaultConstructor.NeedsImplicit
	}
	access := "private"
	if n.Tag == "struct" {
		access = "public"
	}
	var activeUsing *discoveryClassUsing
	for _, member := range n.Inner {
		*nodes = *nodes + 1
		if *nodes > 250000 || depth+1 > 256 {
			return fmt.Errorf("Clang declaration inventory exceeds limits")
		}
		if member.Name != "" && (!member.Implicit || member.Kind == "IndirectFieldDecl" || member.Kind == "CXXRecordDecl") {
			class.names[discoveryShortName(member.Name)] = true
		}
		if member.Kind != "UsingShadowDecl" && member.Kind != "ConstructorUsingShadowDecl" {
			activeUsing = nil
		}
		switch member.Kind {
		case "UsingDecl":
			base, name, qualified := discoveryMemberParts(member.Name)
			if !qualified || !validDiscoveryTypeName(name) && !kir.NativeOperatorName(name) && !strings.HasPrefix(name, "operator ") {
				continue
			}
			class.names[name] = true
			if class.usings == nil {
				class.usings = make(map[string][]discoveryClassUsing)
			}
			usings := append(class.usings[name], discoveryClassUsing{base: base, access: discoveryMemberAccess(visibility, access)})
			class.usings[name] = usings
			activeUsing = &usings[len(usings)-1]
		case "UsingShadowDecl":
			if activeUsing != nil && member.Target != nil {
				activeUsing.targets = append(activeUsing.targets, *member.Target)
			}
		case "ConstructorUsingShadowDecl":
			if activeUsing != nil && member.Target != nil {
				activeUsing.constructors = append(activeUsing.constructors, *member.Target)
			}
		case "AccessSpecDecl":
			access = member.Access
		case "TypedefDecl", "TypeAliasDecl":
			t := discoveryDeclaredType(member.Type)
			x.aliases[discoveryQualified(owner, member.Name)] = discoveryAlias{spelling: t, scope: owner, access: discoveryMemberAccess(visibility, access)}
		case "CXXRecordDecl":
			if member.Complete && !member.Implicit && member.Name != "" && (member.Tag == "class" || member.Tag == "struct") {
				if err := x.indexClass(member, owner, discoveryMemberAccess(visibility, access), depth+1, nodes); err != nil {
					return err
				}
			}
		case "EnumDecl":
			if err := x.indexEnum(member, owner, discoveryMemberAccess(visibility, access), depth+1, nodes); err != nil {
				return err
			}
			if member.EnumTag == "" {
				for _, constant := range member.Inner {
					if constant.Kind == "EnumConstantDecl" {
						class.names[constant.Name] = true
					}
				}
			}
		case "CXXConstructorDecl", "CXXMethodDecl", "CXXConversionDecl", "FunctionTemplateDecl":
			candidate := discoveryFunction{node: member, scope: owner, owner: owner, access: discoveryMemberAccess(visibility, access), template: member.Kind == "FunctionTemplateDecl"}
			// Using shadows can refer to implicit assignment declarations.
			// Retain them for lookup so a re-export can match the full AST.
			if member.Implicit && (member.Kind != "CXXMethodDecl" || member.Name != "operator=") {
				if member.Kind == "CXXConstructorDecl" && member.Name == n.Name {
					class.implicitConstructors = append(class.implicitConstructors, candidate)
				}
				continue
			}
			key := discoveryQualified(owner, member.Name)
			x.functions[key] = append(x.functions[key], candidate)
			if member.Kind == "CXXConversionDecl" {
				class.names[member.Name] = true
				class.conversions = append(class.conversions, candidate)
			}
		}
	}
	x.classes[owner] = class
	return nil
}

// Copy/move special members belong to automatic ownership, not source imports.
// Their availability/nonthrowing behavior is checked by native C++ type traits.
func (x discoveryIndex) specialMemberConstructor(c discoveryFunction) bool {
	var params []discoveryNode
	for _, n := range c.node.Inner {
		if n.Kind == "ParmVarDecl" {
			params = append(params, n)
		}
	}
	if len(params) != 1 {
		return false
	}
	t := params[0].Type.Desugared
	if t == "" {
		t = params[0].Type.Qual
	}
	if !strings.HasSuffix(strings.TrimSpace(t), "&") {
		return false
	}
	t = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(t), "&"))
	t = strings.TrimSpace(strings.TrimPrefix(t, "const "))
	t, err := x.canonical(t, c.scope)
	return err == nil && strings.TrimPrefix(t, "::") == c.scope
}

func (x discoveryIndex) objectDefinition(p DiscoveryPlan, s DiscoverySelection, c discoveryFunction, types map[string]kir.Type) (definition, error) {
	if c.template {
		return definition{}, fmt.Errorf("member templates require explicit specialization bindings")
	}
	if c.node.Variadic {
		return definition{}, fmt.Errorf("variadic native members are unsupported")
	}
	result, noThrow, readonly, qualifier, err := discoveryMemberType(c.node.Type.Qual)
	if err != nil {
		return definition{}, err
	}
	// Clang can leave computed and defaulted specifications unresolved in its
	// AST dump. Live discovery checks the actual adapter, including inherited
	// construction and the derived object's other members.
	deferredDefault := c.node.Kind == "CXXConstructorDecl" && c.node.Type.Qual == "void ()" &&
		c.node.Defaulted == "default" && !hasDiscoveryConstructorParameters(c.node)
	computed := discoveryComputedNoexcept(c.node.Type.Qual)
	if computed && !x.verifyComputedNoexcept {
		return definition{}, fmt.Errorf("unsupported exception specification without live Clang verification (%s)", c.node.Type.Qual)
	}
	if !noThrow && !(x.verifyComputedNoexcept && (computed || deferredDefault)) {
		return definition{}, fmt.Errorf("native object operation requires noexcept (%s)", c.node.Type.Qual)
	}
	f := definition{Name: s.Name, Parameters: []kir.Value{}, Contract: discoveryContract(p, s)}
	f.Contract.ReceiverQualifier = qualifier
	f.Contract.DeclaringClass = c.declaringClass
	if f.Contract.Effects != "stateful" {
		return f, fmt.Errorf("native object operations require stateful contracts")
	}
	object := kir.NativeObjectType(p.Header, c.owner)
	if c.node.Kind == "CXXConstructorDecl" {
		if result != "void" || readonly {
			return f, fmt.Errorf("invalid native constructor type")
		}
		f.Result = object
		f.Contract.ObjectOperation = "constructor"
		f.Contract.Symbol = c.owner
	} else {
		f.Contract.ObjectOperation = "method"
		mode := kir.OwnershipBorrowMut
		if readonly {
			f.Contract.ObjectOperation = "const-method"
			mode = kir.OwnershipBorrow
		}
		if qualifier == "&&" {
			mode = kir.OwnershipConsume
		}
		f.Contract.Symbol = c.node.Name
		f.Parameters = append(f.Parameters, kir.Value{Name: "self", Type: object, Ownership: mode})
		if s.ResultPassing != "" && !discoveryStringResultMode(s.ResultPassing) {
			f.Result, err = x.projectedReferenceResult(result, c.scope, c.owner, p.Header, types, s.ResultPassing)
			f.Contract.ResultPassing, f.Contract.ResultLifetime = s.ResultPassing, s.ResultLifetime
		} else {
			err = x.stringResultType(&f, s, result, c.scope, types, p.Header)
		}
		if err != nil {
			return f, err
		}
		if !kir.NativeSnapshotType(f.Result) && f.Result != kir.TypeString && f.Result != kir.TypeVoid && !discoveryNativeOwner(f.Result) {
			return f, fmt.Errorf("native object results require concrete scalar/enum/array values, owners or void")
		}
	}
	modes := []string{}
	if c.node.Kind != "CXXConstructorDecl" {
		modes = append(modes, "receiver")
	}
	needsModes := false
	for _, child := range c.node.Inner {
		if child.Kind == "TemplateArgument" {
			return f, fmt.Errorf("member specializations require explicit bindings")
		}
		if child.Kind != "ParmVarDecl" {
			continue
		}
		t := discoveryDeclaredType(child.Type)
		typ, mode, err := x.objectArgumentType(t, c.scope, types, p.Header)
		if err != nil {
			return f, err
		}
		if !kir.NativeSnapshotType(typ) && typ != kir.TypeString && !discoveryNativeOwner(typ) {
			return f, fmt.Errorf("native object arguments require concrete scalar/enum/array values")
		}
		modes = append(modes, mode)
		needsModes = needsModes || typ == kir.TypeString || mode != "value" || discoveryNativeOwner(typ)
		f.Parameters = append(f.Parameters, discoveryArgument(fmt.Sprintf("p%d", len(f.Parameters)), typ, mode))
	}
	if needsModes {
		f.Contract.ParameterPassing = modes
	}
	f.Contract.NoEscape = true
	return f, nil
}
