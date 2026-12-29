package main

var cppCoreGaps = []standardFamily{
	{"cpp-translation", "Translation and preprocessing [lex, cpp]", "", []milestoneSpec{
		openGoal("tokens", "Map raw strings, encoding prefixes and user-defined literal tokens in headers"),
		openGoal("preprocess", "Track conditional includes, feature tests and __VA_OPT__ expansion with the selected compiler"),
		openGoal("diagnostics", "Preserve include provenance and source locations in diagnostics for expanded declarations")}},
	{"cpp-program", "Program and linkage [basic.link, basic.def.odr, dcl.link]", "", []milestoneSpec{
		openGoal("odr", "Check one-definition requirements for inline variables and functions across native units"),
		openGoal("linkage", "Distinguish language linkage of function names from linkage of function types"),
		openGoal("startup", "Compare static and thread-local dynamic initialization, local guards and termination order")}},
	{"cpp-objects", "Object model [intro.object, basic.life, basic.memobj]", "", []milestoneSpec{
		openGoal("subobjects", "Respect potentially overlapping subobjects and no_unique_address storage"),
		openGoal("replacement", "Track transparent replacement, implicit lifetime creation and destruction before reuse"),
		openGoal("representation", "Compare object and value representations without reading indeterminate bytes")}},
	{"cpp-lookup", "Lookup and visibility [basic.lookup, namespace.def]", "", []milestoneSpec{
		openGoal("adl", "Select hidden friends using argument-dependent lookup"),
		openGoal("inline", "Resolve inline namespaces and internal declarations in unnamed namespaces"),
		openGoal("hiding", "Diagnose member hiding and ambiguous lookup in virtual base hierarchies")}},
	{"cpp-conversions", "Standard conversions [conv, expr.cast]", "", []milestoneSpec{
		openGoal("qualification", "Check multilevel qualification conversions and null pointer conversions"),
		openGoal("categories", "Distinguish static_cast, const_cast and reinterpret_cast for qualified object pointers"),
		openGoal("explicit", "Respect conditional explicit constructors and conversion operators in copy initialization")}},
	{"cpp-rtti", "Run-time type information [expr.dynamic.cast, expr.typeid]", "typeinfo typeindex", []milestoneSpec{
		openGoal("downcast", "Map checked downcasts and cross-casts including null results"),
		openGoal("identity", "Compare dynamic type identity, type_index and failed reference cast exceptions")}},
	{"cpp-allocation", "Allocation and deallocation expressions [expr.new, expr.delete]", "new", []milestoneSpec{
		openGoal("forms", "Resolve class-specific, placement, nothrow and aligned allocation overloads"),
		openGoal("deallocation", "Select matching array, sized, aligned and destroying delete forms"),
		openGoal("rollback", "Check deallocation and partial array cleanup after constructor failure")}},
	{"cpp-declarations", "Declarations and deduction [dcl.dcl, dcl.spec, dcl.attr]", "", []milestoneSpec{
		openGoal("deduction", "Preserve decltype(auto) and cv-ref deduction for parenthesized expressions"),
		openGoal("bindings", "Decompose native arrays, tuple-like values and class members with structured bindings"),
		openGoal("attributes", "Carry standard diagnostics, fallthrough and optimization attributes through declarations"),
		openGoal("storage", "Distinguish constinit, constexpr and inline variable storage")}},
	{"cpp-inline-assembly", "Inline assembly [dcl.asm] and the GNU extended form", "", []milestoneSpec{
		openGoal("declaration", "Emit an asm() statement with its template string unchanged"),
		openGoal("operands", "Bind outputs, inputs and clobbers to source values with unchanged constraint strings"),
		openGoal("goto", "Branch from asm goto to source labels"),
		openGoal("effects", "Check declared operand and memory effects of asm statements at the Koichiro boundary"),
		openGoal("targets", "Select asm statements by target CPU and operating system")}},
	{"cpp-initialization", "Initialization and materialization [dcl.init, class.copy.elision]", "initializer_list", []milestoneSpec{
		openGoal("lists", "Compare initializer_list overload priority and narrowing diagnostics"),
		openGoal("aggregates", "Check parenthesized and designated aggregate initialization with default member values"),
		openGoal("elision", "Construct prvalues with deleted copy and move operations under guaranteed elision")}},
	{"cpp-arrays", "Built-in arrays [dcl.array, conv.array]", "", []milestoneSpec{
		openGoal("extent", "Preserve unknown-bound native arrays and multidimensional declarators"),
		openGoal("binding", "Distinguish binding an array reference from array-to-pointer conversion in overloads"),
		openGoal("iteration", "Lower range-for over native arrays with correct bound and element identity")}},
	{"cpp-members", "Class members [class.mem, class.friend, expr.mptr.oper]", "", []milestoneSpec{
		openGoal("member-pointers", "Represent data and function member pointers and invoke them on compatible receivers"),
		openGoal("qualifiers", "Resolve const, volatile and ref-qualified member overloads with noexcept types"),
		openGoal("friends", "Resolve friend access, nested types and injected class names"),
		openGoal("special", "Determine implicit deletion and triviality of defaulted special members"),
		openGoal("fields", "Preserve mutable members and C++ bit-field width and binding restrictions")}},
	{"cpp-comparisons", "Rewritten candidates [over.match.oper, class.compare]", "compare", []milestoneSpec{
		openGoal("spaceship", "Preserve strong, weak and partial ordering including unordered results"),
		openGoal("rewrite", "Resolve reversed comparison candidates and defaulted comparisons on base subobjects")}},
	{"cpp-template-lookup", "Template name resolution [temp.res, temp.dep]", "", []milestoneSpec{
		openGoal("phases", "Separate definition-time lookup from instantiation-time lookup for dependent names"),
		openGoal("sfinae", "Distinguish substitution failure from a hard error in an instantiated body"),
		openGoal("ordering", "Apply partial ordering to function templates and partial specializations")}},
	{"cpp-template-forms", "Template declarations and deduction [temp.param, temp.deduct]", "", []milestoneSpec{
		openGoal("guides", "Select class template deduction guides including aggregate candidates"),
		openGoal("parameters", "Accept structural non-type arguments and template-template parameters"),
		openGoal("expansion", "Expand packs in fold expressions and using declarations"),
		openGoal("instantiation", "Preserve explicit instantiation and extern template across native units")}},
	{"cpp-concepts", "Constraints [temp.constr, expr.prim.req]", "concepts", []milestoneSpec{
		openGoal("requirements", "Evaluate type, compound, simple and nested requirements in a requires-expression"),
		openGoal("subsumption", "Normalize constraints and resolve subsumption between viable overloads")}},
	{"cpp-constant-evaluation", "Immediate evaluation [expr.const, dcl.constexpr]", "", []milestoneSpec{
		openGoal("consteval", "Reject nonconstant immediate invocations while preserving permitted constexpr paths"),
		openGoal("discard", "Avoid instantiating discarded if constexpr branches"),
		openGoal("allocation", "Check temporary dynamic storage and lifetime bounds during constant evaluation")}},
	{"cpp-exception-contracts", "Exception specifications [except.spec, except.ctor]", "", []milestoneSpec{
		openGoal("specification", "Preserve conditional noexcept in function types and overriding members"),
		openGoal("handlers", "Compare handler matching, rethrows and function try blocks during construction")}},
	{"cpp-modules", "C++ module units [module]", "", []milestoneSpec{
		openGoal("interfaces", "Import exported declarations across C++ interface units and partitions"),
		openGoal("headers", "Resolve header units and global module fragments with the correct macro visibility"),
		openGoal("reachability", "Distinguish module ownership, reachability and private fragments")}},
	{"cpp-coroutines", "Coroutine lowering [dcl.fct.def.coroutine, expr.await]", "coroutine", []milestoneSpec{
		openGoal("promise", "Resolve promise and awaiter protocols for co_await, co_return and co_yield"),
		openGoal("frame", "Check suspended frame borrows, resumption and destruction on early exit")}},
	{"cpp-memory-model", "Concurrency semantics [intro.races, intro.progress]", "", []milestoneSpec{
		openGoal("ordering", "Check synchronization and happens-before edges for shared native objects"),
		testedGoal("race", "Diagnose conflicting unordered accesses without executing a data race", "TestCPPFrontendMemoryModelRaces"),
		openGoal("progress", "Track forward progress guarantees for native thread and parallel algorithm execution")}},
}
