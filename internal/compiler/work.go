package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
	"math/big"
	"sort"
	"unicode/utf8"

	"github.com/puffball1567/pomeranian/internal/ownership"
)

// FunctionWorkBound records both the work performed directly by one translated
// function and the work after expanding every statically resolved call.
type FunctionWorkBound struct {
	Function                string `json:"function"`
	NativeSymbol            string `json:"nativeSymbol"`
	MaxSingleLoopIterations uint64 `json:"maxSingleLoopIterations"`
	LocalOperationBound     uint64 `json:"localOperationBound"`
	EntryOperationBound     uint64 `json:"entryOperationBound"`
}

type targetWorkAuditor struct {
	fset              *token.FileSet
	info              *types.Info
	profile           *TargetProfile
	pkg               *types.Package
	manifest          *ownership.Manifest
	fieldPolicy       map[*types.Var]ownership.Policy
	weakTargets       map[*types.Named]bool
	functionRule      map[*types.Func]ownership.FunctionRule
	verifiedFunctions map[*types.Func]bool
	ds                []Diagnostic
	maxLoop           uint64
}

func auditTargetWork(fset *token.FileSet, files []*ast.File, info *types.Info, pkg *types.Package, profile *TargetProfile, manifest *ownership.Manifest, importedCosts map[*types.Func]uint64) ([]FunctionWorkBound, map[*types.Func]uint64, []Diagnostic) {
	if profile == nil {
		return nil, nil, nil
	}
	a := &targetWorkAuditor{fset: fset, info: info, profile: profile, pkg: pkg, manifest: manifest}
	a.initializeOwnershipCosts()
	var bounds []FunctionWorkBound
	var functions []*ast.FuncDecl
	for _, file := range files {
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Body == nil {
				continue
			}
			functions = append(functions, function)
		}
	}
	declarations, graph := a.callGraph(functions)
	a.verifiedFunctions = make(map[*types.Func]bool)
	for function := range declarations {
		a.verifiedFunctions[function] = true
	}
	for function := range importedCosts {
		a.verifiedFunctions[function] = true
	}
	a.rejectRecursion(declarations, graph)
	localCosts := make(map[*types.Func]uint64)
	loopBounds := make(map[*types.Func]uint64)
	for function, declaration := range declarations {
		a.maxLoop = 0
		localCosts[function] = a.blockCost(declaration.Body, nil, true)
		loopBounds[function] = a.maxLoop
	}
	entryCosts := make(map[*types.Func]uint64)
	state := make(map[*types.Func]uint8)
	var entryCost func(*types.Func) uint64
	entryCost = func(function *types.Func) uint64 {
		if state[function] == 2 {
			return entryCosts[function]
		}
		if state[function] == 1 {
			return math.MaxUint64
		}
		state[function] = 1
		resolver := func(target *types.Func) uint64 {
			if declarations[target] != nil {
				return entryCost(target)
			}
			return importedCosts[target]
		}
		entryCosts[function] = a.blockCost(declarations[function].Body, resolver, false)
		state[function] = 2
		return entryCosts[function]
	}
	for function, declaration := range declarations {
		cost := entryCost(function)
		name := targetWorkFunctionName(pkg, info, declaration)
		if cost > profile.Execution.MaxOperationBudget {
			a.reject(declaration.Name.Pos(), "function %s entry operation bound %d exceeds target maxOperationBudget %d", name, cost, profile.Execution.MaxOperationBudget)
		}
		bounds = append(bounds, FunctionWorkBound{
			Function:                name,
			NativeSymbol:            callableName(function),
			MaxSingleLoopIterations: loopBounds[function],
			LocalOperationBound:     localCosts[function],
			EntryOperationBound:     cost,
		})
	}
	sort.Slice(bounds, func(i, j int) bool { return bounds[i].Function < bounds[j].Function })
	return bounds, entryCosts, a.ds
}

func targetWorkFunctionName(pkg *types.Package, info *types.Info, declaration *ast.FuncDecl) string {
	function, _ := info.Defs[declaration.Name].(*types.Func)
	if function == nil {
		return pkg.Path() + "." + declaration.Name.Name
	}
	if signature, _ := function.Type().(*types.Signature); signature != nil && signature.Recv() != nil {
		return pkg.Path() + "." + types.TypeString(signature.Recv().Type(), func(other *types.Package) string {
			if other == pkg {
				return ""
			}
			return other.Name()
		}) + "." + function.Name()
	}
	return pkg.Path() + "." + function.Name()
}

func (a *targetWorkAuditor) reject(pos token.Pos, format string, args ...any) {
	a.ds = append(a.ds, diagnosticAt(a.fset, pos, fmt.Sprintf(format, args...)))
}

type targetWorkCostResolver func(*types.Func) uint64

const (
	// These constants count the longest fixed-control-flow path in the generated
	// WeakID adapters. Slot access is indexed and does not scale with maxObjects.
	targetWeakStoreOperations    uint64 = 2
	targetWeakResolveOperations  uint64 = 5
	targetWeakRegisterOperations uint64 = 12
)

func (a *targetWorkAuditor) initializeOwnershipCosts() {
	if a.manifest == nil {
		return
	}
	a.fieldPolicy = make(map[*types.Var]ownership.Policy)
	a.weakTargets = make(map[*types.Named]bool)
	a.functionRule = make(map[*types.Func]ownership.FunctionRule)
	for name, rule := range a.manifest.Types {
		object, _ := a.pkg.Scope().Lookup(name).(*types.TypeName)
		if object == nil {
			continue
		}
		named, _ := types.Unalias(object.Type()).(*types.Named)
		if named == nil {
			continue
		}
		structure, _ := named.Underlying().(*types.Struct)
		if structure == nil {
			continue
		}
		for index := 0; index < structure.NumFields(); index++ {
			field := structure.Field(index)
			policy := rule.Fields[field.Name()]
			if policy == "" {
				continue
			}
			a.fieldPolicy[field] = policy
			if policy == ownership.Weak {
				if target := pointerNamed(field.Type()); target != nil {
					a.weakTargets[target] = true
				}
			}
		}
	}
	for name, rule := range a.manifest.Functions {
		if function := lookupManifestFunction(a.pkg, name); function != nil {
			a.functionRule[function] = rule
		}
	}
}

func (a *targetWorkAuditor) blockCost(block *ast.BlockStmt, resolve targetWorkCostResolver, recordLoops bool) uint64 {
	var total uint64
	for _, statement := range block.List {
		total = boundedAdd(total, a.statementCost(statement, resolve, recordLoops))
	}
	return total
}

func (a *targetWorkAuditor) statementCost(statement ast.Stmt, resolve targetWorkCostResolver, recordLoops bool) uint64 {
	switch node := statement.(type) {
	case *ast.BlockStmt:
		return a.blockCost(node, resolve, recordLoops)
	case *ast.IfStmt:
		cost := boundedAdd(1, a.expressionExtra(node.Cond, resolve))
		if node.Init != nil {
			cost = boundedAdd(cost, a.statementCost(node.Init, resolve, recordLoops))
		}
		body := a.blockCost(node.Body, resolve, recordLoops)
		var alternative uint64
		if node.Else != nil {
			alternative = a.statementCost(node.Else, resolve, recordLoops)
		}
		if alternative > body {
			body = alternative
		}
		return boundedAdd(cost, body)
	case *ast.ForStmt:
		iterations, ok := a.forIterations(node)
		if !ok {
			a.reject(node.For, "strict target for-loop requires a canonical statically bounded induction variable")
			return math.MaxUint64
		}
		if recordLoops {
			a.recordLoop(node.For, iterations)
		}
		init := a.statementCost(node.Init, resolve, recordLoops)
		condition := boundedAdd(1, a.expressionExtra(node.Cond, resolve))
		post := a.statementCost(node.Post, resolve, recordLoops)
		body := a.blockCost(node.Body, resolve, recordLoops)
		perIteration := boundedAdd(body, boundedAdd(condition, post))
		return boundedAdd(boundedAdd(init, condition), boundedMultiply(iterations, perIteration))
	case *ast.RangeStmt:
		iterations := a.profile.Memory.MaxMapEntries
		if isStringType(a.info.TypeOf(node.X)) {
			value := a.info.Types[node.X].Value
			if value == nil || value.Kind() != constant.String {
				a.reject(node.For, "strict target string range requires a constant string until a maximum UTF-8 byte length is configured")
				return math.MaxUint64
			}
			iterations = uint64(utf8.RuneCountInString(constant.StringVal(value)))
		} else if array, ok := underlyingArray(a.info.TypeOf(node.X)); ok {
			iterations = uint64(array.Len())
		} else if array, ok := underlyingArrayPointer(a.info.TypeOf(node.X)); ok {
			iterations = uint64(array.Len())
		} else if _, ok := underlyingType(a.info.TypeOf(node.X)).(*types.Slice); ok {
			iterations = a.profile.Memory.MaxSliceBytes
		}
		if recordLoops {
			a.recordLoop(node.For, iterations)
		}
		body := a.blockCost(node.Body, resolve, recordLoops)
		setup := boundedAdd(1, a.expressionExtra(node.X, resolve))
		return boundedAdd(setup, boundedMultiply(iterations, boundedAdd(body, 1)))
	case *ast.SwitchStmt:
		// Charge every case comparison and every clause body. A real execution
		// stops after the first match except for an explicit fallthrough chain,
		// so summing all clauses is a conservative finite upper bound.
		cost := uint64(1)
		if node.Init != nil {
			cost = boundedAdd(cost, a.statementCost(node.Init, resolve, recordLoops))
		}
		cost = boundedAdd(cost, a.expressionExtra(node.Tag, resolve))
		for _, raw := range node.Body.List {
			clause := raw.(*ast.CaseClause)
			for _, condition := range clause.List {
				cost = boundedAdd(cost, boundedAdd(1, a.expressionExtra(condition, resolve)))
			}
			for _, statement := range clause.Body {
				if branch, ok := statement.(*ast.BranchStmt); ok && branch.Tok == token.FALLTHROUGH {
					cost = boundedAdd(cost, 1)
					continue
				}
				cost = boundedAdd(cost, a.statementCost(statement, resolve, recordLoops))
			}
		}
		return cost
	case *ast.LabeledStmt:
		return a.statementCost(node.Stmt, resolve, recordLoops)
	default:
		return boundedAdd(1, a.expressionExtra(statement, resolve))
	}
}

// expressionExtra charges work whose cost is larger than the statement unit.
// Fixed map operations use a bounded linear probe; fixed byte-slice creation,
// append, and copy may touch the entire configured backing capacity.
func (a *targetWorkAuditor) expressionExtra(node ast.Node, resolve targetWorkCostResolver) uint64 {
	if node == nil {
		return 0
	}
	var total uint64
	ast.Inspect(node, func(current ast.Node) bool {
		switch typed := current.(type) {
		case *ast.AssignStmt:
			for _, lhs := range typed.Lhs {
				if selector, ok := lhs.(*ast.SelectorExpr); ok {
					field, _ := a.info.ObjectOf(selector.Sel).(*types.Var)
					switch a.fieldPolicy[field] {
					case ownership.Weak:
						total = boundedAdd(total, targetWeakStoreOperations)
					case ownership.Owned:
						if pointerNamed(field.Type()) != nil {
							// Replacing an owned edge may synchronously release every
							// currently live object, bounded globally by maxObjects.
							total = boundedAdd(total, a.profile.Memory.MaxObjects)
						}
					}
				}
				if index, ok := lhs.(*ast.IndexExpr); ok {
					if _, ok := underlyingType(a.info.TypeOf(index.X)).(*types.Map); ok {
						// Insertion may scan once for an existing key and once for
						// a free fixed slot. The IndexExpr case charges the first scan.
						total = boundedAdd(total, a.profile.Memory.MaxMapEntries)
					}
				}
			}
		case *ast.IndexExpr:
			if isStringType(a.info.TypeOf(typed.X)) {
				// Fixed conversion, two bounds checks, and one raw-byte read.
				total = boundedAdd(total, 4)
			} else if _, ok := underlyingType(a.info.TypeOf(typed.X)).(*types.Map); ok {
				total = boundedAdd(total, a.profile.Memory.MaxMapEntries)
			}
		case *ast.CompositeLit:
			if _, ok := underlyingType(a.info.TypeOf(typed)).(*types.Slice); ok {
				length, valid := compositeLiteralLength(a.info, typed)
				if !valid {
					total = math.MaxUint64
					break
				}
				// A byte-slice literal allocates one backing, zero-initializes its
				// statically known length, then assigns explicit values in source order.
				total = boundedAdd(total, a.profile.Memory.MaxObjects)
				total = boundedAdd(total, length)
				total = boundedAdd(total, uint64(len(typed.Elts)))
			}
		case *ast.SelectorExpr:
			if field, ok := a.info.ObjectOf(typed.Sel).(*types.Var); ok && a.fieldPolicy[field] == ownership.Weak {
				// This is conservative for a selector used only as an lvalue;
				// targetWeakStoreOperations is added separately in that case.
				total = boundedAdd(total, targetWeakResolveOperations)
			}
		case *ast.CallExpr:
			if target, ok := sliceToArrayCopy(a.info, typed); ok {
				// One length check plus the bounded loop condition, read, write,
				// and increment for every copied element.
				total = boundedAdd(total, boundedAdd(1, boundedMultiply(4, uint64(target.Len()))))
				break
			}
			if _, ok := sliceToArrayView(a.info, typed); ok {
				// A view retains the existing backing descriptor and performs one
				// static-length check without copying or allocating.
				total = boundedAdd(total, 1)
				break
			}
			if target := a.calledFunction(typed); target != nil {
				if resolve != nil {
					if !a.verifiedFunctions[target] {
						a.reject(typed.Pos(), "strict target direct call %s has no translated body or verified operation contract", target.FullName())
						total = math.MaxUint64
					} else {
						total = boundedAdd(total, resolve(target))
					}
				}
				total = boundedAdd(total, a.callOwnershipAdapterCost(target))
				break
			}
			id, ok := typed.Fun.(*ast.Ident)
			if !ok {
				break
			}
			builtin, ok := a.info.Uses[id].(*types.Builtin)
			if !ok {
				break
			}
			switch builtin.Name() {
			case "min", "max":
				if len(typed.Args) > 1 {
					perArgument := uint64(1)
					if basic, ok := a.info.TypeOf(typed).Underlying().(*types.Basic); ok && basic.Info()&types.IsFloat != 0 {
						perArgument = 6
					}
					total = boundedAdd(total, boundedMultiply(uint64(len(typed.Args)-1), perArgument))
				}
			case "len":
				if len(typed.Args) == 1 && isStringType(a.info.TypeOf(typed.Args[0])) {
					// Reading the stored byte length is constant time and allocation free.
					total = boundedAdd(total, 1)
				}
			case "delete", "clear":
				if len(typed.Args) != 0 {
					switch underlyingType(a.info.TypeOf(typed.Args[0])).(type) {
					case *types.Map:
						total = boundedAdd(total, a.profile.Memory.MaxMapEntries)
					case *types.Slice:
						total = boundedAdd(total, a.profile.Memory.MaxSliceBytes)
					}
				}
			case "make":
				switch underlyingType(a.info.TypeOf(typed)).(type) {
				case *types.Map:
					total = boundedAdd(total, a.profile.Memory.MaxMapEntries)
					total = boundedAdd(total, a.profile.Memory.MaxObjects)
				case *types.Slice:
					total = boundedAdd(total, a.profile.Memory.MaxSliceBytes)
					total = boundedAdd(total, a.profile.Memory.MaxObjects)
				}
			case "new":
				total = boundedAdd(total, a.profile.Memory.MaxObjects)
				if target := pointerNamed(a.info.TypeOf(typed)); target != nil && a.weakTargets[target] {
					total = boundedAdd(total, targetWeakRegisterOperations)
				}
			case "append":
				// Growth performs fixed checks, may allocate through every arena
				// block, and copies at most maxSliceBytes visible elements.
				perByte := uint64(4)
				fixed := uint64(5)
				if typed.Ellipsis.IsValid() {
					// Spread append additionally copies or overlap-moves a source
					// descriptor whose length is independently maxSliceBytes-bounded.
					perByte = 8
					fixed = 6
				}
				total = boundedAdd(total, boundedAdd(fixed, boundedAdd(a.profile.Memory.MaxObjects, boundedMultiply(perByte, a.profile.Memory.MaxSliceBytes))))
			case "copy":
				// The generated overlap-safe copy performs a fixed set of length,
				// nil/identity, and direction checks, then at most one bounded
				// condition/read/write/increment step per byte.
				total = boundedAdd(total, boundedAdd(4, boundedMultiply(4, a.profile.Memory.MaxSliceBytes)))
			}
		}
		return true
	})
	return total
}

func (a *targetWorkAuditor) callOwnershipAdapterCost(function *types.Func) uint64 {
	rule, ok := a.functionRule[function]
	if !ok {
		return 0
	}
	signature, _ := function.Type().(*types.Signature)
	if signature == nil {
		return 0
	}
	var total uint64
	for index := 0; index < signature.Params().Len(); index++ {
		parameter := signature.Params().At(index)
		key := parameter.Name()
		if key == "" {
			key = fmt.Sprintf("%d", index)
		}
		if rule.Params[key] != ownership.Copy {
			continue
		}
		switch underlyingType(parameter.Type()).(type) {
		case *types.Slice:
			// cloneGoSlice allocates once and copies at most maxSliceBytes.
			total = boundedAdd(total, a.profile.Memory.MaxObjects)
			total = boundedAdd(total, boundedMultiply(4, a.profile.Memory.MaxSliceBytes))
		case *types.Map:
			// cloneGoMap allocates once, scans the fixed table, and each
			// yielded entry may perform two complete map scans on insertion.
			total = boundedAdd(total, a.profile.Memory.MaxObjects)
			perEntry := boundedAdd(1, boundedMultiply(2, a.profile.Memory.MaxMapEntries))
			total = boundedAdd(total, boundedMultiply(a.profile.Memory.MaxMapEntries, perEntry))
		}
	}
	return total
}

func (a *targetWorkAuditor) calledFunction(call *ast.CallExpr) *types.Func {
	switch callee := call.Fun.(type) {
	case *ast.Ident:
		function, _ := a.info.Uses[callee].(*types.Func)
		return function
	case *ast.SelectorExpr:
		function, _ := a.info.ObjectOf(callee.Sel).(*types.Func)
		return function
	default:
		return nil
	}
}

func (a *targetWorkAuditor) recordLoop(pos token.Pos, iterations uint64) {
	if iterations > a.maxLoop {
		a.maxLoop = iterations
	}
	if iterations > a.profile.Execution.MaxLoopIterations {
		a.reject(pos, "loop bound %d exceeds target maxLoopIterations %d", iterations, a.profile.Execution.MaxLoopIterations)
	}
}

func (a *targetWorkAuditor) forIterations(loop *ast.ForStmt) (uint64, bool) {
	variable, start, ok := a.inductionStart(loop.Init)
	if !ok || loop.Cond == nil || loop.Post == nil || a.bodyAssigns(loop.Body, variable) {
		return 0, false
	}
	condition, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok {
		return 0, false
	}
	left, ok := condition.X.(*ast.Ident)
	if !ok || a.info.ObjectOf(left) != variable {
		return 0, false
	}
	limit, dynamic, ok := a.loopLimit(condition.Y)
	if !ok {
		return 0, false
	}
	step, ok := a.inductionStep(loop.Post, variable)
	if !ok || step.Sign() == 0 {
		return 0, false
	}
	if dynamic && step.Sign() < 0 {
		return 0, false
	}
	iterations, next, ok := calculateIterations(start, limit, step, condition.Op)
	if !ok || !a.inductionValueRepresentable(variable.Type(), next) {
		return 0, false
	}
	if !iterations.IsUint64() {
		return math.MaxUint64, true
	}
	return iterations.Uint64(), true
}

func (a *targetWorkAuditor) inductionStart(statement ast.Stmt) (types.Object, *big.Int, bool) {
	assignment, ok := statement.(*ast.AssignStmt)
	if !ok || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 ||
		(assignment.Tok != token.DEFINE && assignment.Tok != token.ASSIGN) {
		return nil, nil, false
	}
	id, ok := assignment.Lhs[0].(*ast.Ident)
	if !ok {
		return nil, nil, false
	}
	object := a.info.ObjectOf(id)
	if object == nil {
		return nil, nil, false
	}
	value, ok := a.constantInteger(assignment.Rhs[0])
	return object, value, ok
}

func (a *targetWorkAuditor) inductionStep(statement ast.Stmt, variable types.Object) (*big.Int, bool) {
	assignment, ok := statement.(*ast.AssignStmt)
	if !ok || assignment.Tok != token.ASSIGN || len(assignment.Lhs) != 1 || len(assignment.Rhs) != 1 {
		return nil, false
	}
	id, ok := assignment.Lhs[0].(*ast.Ident)
	if !ok || a.info.ObjectOf(id) != variable {
		return nil, false
	}
	binary, ok := assignment.Rhs[0].(*ast.BinaryExpr)
	if !ok || (binary.Op != token.ADD && binary.Op != token.SUB) {
		return nil, false
	}
	base, ok := binary.X.(*ast.Ident)
	if !ok || a.info.ObjectOf(base) != variable {
		return nil, false
	}
	step, ok := a.constantInteger(binary.Y)
	if !ok || step.Sign() <= 0 {
		return nil, false
	}
	if binary.Op == token.SUB {
		step.Neg(step)
	}
	return step, true
}

func (a *targetWorkAuditor) loopLimit(expression ast.Expr) (*big.Int, bool, bool) {
	for {
		call, ok := expression.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			break
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok {
			break
		}
		if _, conversion := a.info.Uses[id].(*types.TypeName); !conversion {
			break
		}
		expression = call.Args[0]
	}
	if value, ok := a.constantInteger(expression); ok {
		return value, false, true
	}
	call, ok := expression.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false, false
	}
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return nil, false, false
	}
	builtin, ok := a.info.Uses[id].(*types.Builtin)
	if !ok || (builtin.Name() != "len" && builtin.Name() != "cap") {
		return nil, false, false
	}
	switch underlyingType(a.info.TypeOf(call.Args[0])).(type) {
	case *types.Slice:
		return new(big.Int).SetUint64(a.profile.Memory.MaxSliceBytes), true, true
	case *types.Map:
		return new(big.Int).SetUint64(a.profile.Memory.MaxMapEntries), true, true
	}
	return nil, false, false
}

func (a *targetWorkAuditor) constantInteger(expression ast.Expr) (*big.Int, bool) {
	value := a.info.Types[expression].Value
	if value == nil || value.Kind() != constant.Int {
		return nil, false
	}
	result, ok := new(big.Int).SetString(value.ExactString(), 10)
	return result, ok
}

func (a *targetWorkAuditor) bodyAssigns(body *ast.BlockStmt, variable types.Object) bool {
	mutates := false
	ast.Inspect(body, func(node ast.Node) bool {
		if mutates {
			return false
		}
		switch typed := node.(type) {
		case *ast.AssignStmt:
			for _, expression := range typed.Lhs {
				if id, ok := expression.(*ast.Ident); ok && a.info.ObjectOf(id) == variable {
					mutates = true
					return false
				}
			}
		case *ast.IncDecStmt:
			if id, ok := typed.X.(*ast.Ident); ok && a.info.ObjectOf(id) == variable {
				mutates = true
				return false
			}
		}
		return true
	})
	return mutates
}

func (a *targetWorkAuditor) inductionValueRepresentable(valueType types.Type, value *big.Int) bool {
	if value == nil {
		return false
	}
	for {
		named, ok := types.Unalias(valueType).(*types.Named)
		if !ok {
			break
		}
		valueType = named.Underlying()
	}
	basic, ok := types.Unalias(valueType).(*types.Basic)
	if !ok {
		return false
	}
	var bits uint
	var signed bool
	switch basic.Kind() {
	case types.Int8:
		bits, signed = 8, true
	case types.Int16:
		bits, signed = 16, true
	case types.Int32:
		bits, signed = 32, true
	case types.Int64:
		bits, signed = 64, true
	case types.Uint8:
		bits = 8
	case types.Uint16:
		bits = 16
	case types.Uint32:
		bits = 32
	case types.Uint64:
		bits = 64
	default:
		return false
	}
	if !signed {
		return value.Sign() >= 0 && value.BitLen() <= int(bits)
	}
	limit := new(big.Int).Lsh(big.NewInt(1), bits-1)
	minimum := new(big.Int).Neg(new(big.Int).Set(limit))
	maximum := new(big.Int).Sub(limit, big.NewInt(1))
	return value.Cmp(minimum) >= 0 && value.Cmp(maximum) <= 0
}

func calculateIterations(start, limit, step *big.Int, operator token.Token) (*big.Int, *big.Int, bool) {
	if start == nil || limit == nil || step == nil || step.Sign() == 0 {
		return nil, nil, false
	}
	ascending := step.Sign() > 0
	if ascending && operator != token.LSS && operator != token.LEQ ||
		!ascending && operator != token.GTR && operator != token.GEQ {
		return nil, nil, false
	}
	distance := new(big.Int)
	if ascending {
		distance.Sub(limit, start)
	} else {
		distance.Sub(start, limit)
	}
	inclusive := operator == token.LEQ || operator == token.GEQ
	if distance.Sign() < 0 || distance.Sign() == 0 && !inclusive {
		return big.NewInt(0), new(big.Int).Set(start), true
	}
	absStep := new(big.Int).Abs(new(big.Int).Set(step))
	iterations := new(big.Int)
	if inclusive {
		iterations.Quo(distance, absStep)
		iterations.Add(iterations, big.NewInt(1))
	} else {
		iterations.Add(distance, new(big.Int).Sub(absStep, big.NewInt(1)))
		iterations.Quo(iterations, absStep)
	}
	next := new(big.Int).Mul(iterations, step)
	next.Add(next, start)
	return iterations, next, true
}

type targetWorkEdge struct {
	to  *types.Func
	pos token.Pos
}

func (a *targetWorkAuditor) callGraph(functions []*ast.FuncDecl) (map[*types.Func]*ast.FuncDecl, map[*types.Func][]targetWorkEdge) {
	declarations := make(map[*types.Func]*ast.FuncDecl)
	graph := make(map[*types.Func][]targetWorkEdge)
	for _, declaration := range functions {
		function, _ := a.info.Defs[declaration.Name].(*types.Func)
		if function != nil {
			declarations[function] = declaration
		}
	}
	for function, declaration := range declarations {
		ast.Inspect(declaration.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			target := a.calledFunction(call)
			if declarations[target] != nil {
				graph[function] = append(graph[function], targetWorkEdge{to: target, pos: call.Pos()})
			}
			return true
		})
	}
	return declarations, graph
}

func (a *targetWorkAuditor) rejectRecursion(declarations map[*types.Func]*ast.FuncDecl, graph map[*types.Func][]targetWorkEdge) {
	state := make(map[*types.Func]uint8)
	var visit func(*types.Func)
	visit = func(function *types.Func) {
		state[function] = 1
		for _, dependency := range graph[function] {
			if state[dependency.to] == 1 {
				a.reject(dependency.pos, "strict target recursion is not supported without an explicit verified depth bound")
				continue
			}
			if state[dependency.to] == 0 {
				visit(dependency.to)
			}
		}
		state[function] = 2
	}
	for function := range declarations {
		if state[function] == 0 {
			visit(function)
		}
	}
}

func boundedAdd(left, right uint64) uint64 {
	if right > math.MaxUint64-left {
		return math.MaxUint64
	}
	return left + right
}

func boundedMultiply(left, right uint64) uint64 {
	if left != 0 && right > math.MaxUint64/left {
		return math.MaxUint64
	}
	return left * right
}
