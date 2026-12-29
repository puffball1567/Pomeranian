package main

// Later editions have their own entries so they cannot be mistaken for
// requirements of a C17 or C++20 compilation.
var c23Gaps = []standardFamily{
	{"c23-types", "New type and declaration forms", "", []milestoneSpec{
		openGoal("bitint", "Preserve _BitInt precision and its distinct conversion ranks"),
		openGoal("decimal", "Gate decimal floating types and literals on target support"),
		openGoal("typeof", "Check typeof, typeof_unqual and inferred auto object declarations"),
		openGoal("names", "Distinguish nullptr, bool and fixed underlying enum types in C23 signatures")}},
	{"c23-language", "Translation and initialization changes", "", []milestoneSpec{
		openGoal("preprocessor", "Resolve #embed resources, __has_include and __VA_OPT__ under C23"),
		openGoal("initializers", "Check constexpr objects, empty initializers and storage classes on compound literals"),
		openGoal("declarations", "Preserve standard attributes and reject removed unprototyped definition forms"),
		openGoal("lexical", "Read binary constants, digit separators and updated UTF-8 literals")}},
	{"c23-library", "C23 library additions", "stdbit.h stdckdint.h", []milestoneSpec{
		openGoal("bits", "Compare type-generic C bit utilities including zero inputs"),
		openGoal("checked", "Check C checked arithmetic status and destination writes at signedness boundaries"),
		openGoal("extensions", "Check sized deallocation, explicit memory clearing and new string allocation functions")}},
}

var cpp23Gaps = []standardFamily{
	{"cpp23-language", "Member and expression changes", "", []milestoneSpec{
		openGoal("self", "Resolve explicit object parameters without an implicit receiver"),
		openGoal("operators", "Map multidimensional subscripts and static call operators"),
		openGoal("lifetime", "Compare range-for temporary lifetimes and simplified implicit move"),
		openGoal("constexpr", "Evaluate if consteval and local static constants under C++23 rules"),
		openGoal("declarations", "Preserve size suffixes, alias declarations in initializers and assume attributes")}},
	{"cpp23-utilities", "Additional value and diagnostic facilities", "expected stacktrace stdfloat", []milestoneSpec{
		openGoal("expected", "Transport expected values and errors including void success"),
		openGoal("float", "Resolve optional fixed-width floating types and extended ranks"),
		openGoal("trace", "Check stacktrace availability and capture without assuming symbol text")}},
	{"cpp23-containers", "Container adaptors and multidimensional views", "flat_map flat_set mdspan generator", []milestoneSpec{
		openGoal("flat", "Preserve flat associative container ordering and iterator invalidation"),
		openGoal("mdspan", "Compare multidimensional extents, strides and accessor state"),
		openGoal("generator", "Check generator suspension lifetime, nested yields and early destruction"),
		openGoal("ranges", "Check zip and chunk view lifetimes and ranges::to conversions")}},
	{"cpp23-io", "Library modules, output and span streams", "print spanstream", []milestoneSpec{
		openGoal("print", "Compare formatted output and encoding errors for print and println"),
		openGoal("span", "Check span stream capacity, positions and buffer ownership"),
		openGoal("modules", "Resolve standard module exports through std and std.compat"),
		openGoal("wrappers", "Preserve move_only_function qualification and out_ptr ownership transfer")}},
}
