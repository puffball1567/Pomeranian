package main

// Headers identify the scope of each probe. Importing one declaration cannot
// establish coverage of an entire header or all of its overloads.
var cppLibraryGaps = []standardFamily{
	{"cpp-library-support", "Library requirements and implementation properties", "version limits source_location", []milestoneSpec{
		openGoal("features", "Compare feature-test macros and hosted or freestanding availability"),
		openGoal("limits", "Check numeric_limits specializations for target-dependent types"),
		openGoal("location", "Preserve caller source_location for imported default arguments")}},
	{"cpp-c-library", "C library facilities in C++", "cassert cctype cerrno cfenv cfloat cinttypes climits clocale cmath csetjmp csignal cstdarg cstddef cstdint cstdio cstdlib cstring ctime cuchar cwchar cwctype", []milestoneSpec{
		openGoal("namespace", "Distinguish std and global lookup for corresponding C and C++ headers"),
		openGoal("overloads", "Resolve C++ overloads of C functions with const and mutable pointer results"),
		openGoal("macros", "Handle macro-only facilities separately from callable standard library declarations")}},
	{"cpp-diagnostics", "Exception objects and error categories", "exception stdexcept system_error", []milestoneSpec{
		openGoal("errors", "Preserve error_code category identity and error_condition comparisons"),
		openGoal("exception-ptr", "Transfer exception_ptr and nested exceptions through checked native calls")}},
	{"cpp-meta", "Type traits and utility operations", "type_traits utility bit bitset", []milestoneSpec{
		openGoal("traits", "Check transformation and invocation traits against native types and qualifiers"),
		openGoal("pair", "Preserve pair piecewise construction and conditional swap behavior"),
		openGoal("bits", "Compare endian queries and bitset proxy writes with native C++")}},
	{"cpp-vocabulary", "Standard value wrappers", "tuple optional variant any", []milestoneSpec{
		openGoal("tuple", "Preserve reference elements through get, tie and apply"),
		openGoal("optional", "Check disengagement and destruction when replacing optional payloads"),
		openGoal("variant", "Dispatch visit across alternatives and handle valueless states"),
		openGoal("any", "Preserve stored type identity and failed any_cast behavior")}},
	{"cpp-call-wrappers", "Standard invocation wrappers", "functional", []milestoneSpec{
		openGoal("invoke", "Invoke native member pointers through reference_wrapper and std::invoke"),
		openGoal("function", "Check std::function target lifetime, copying and empty invocation")}},
	{"cpp-library-memory", "Smart pointers and allocator protocols", "memory memory_resource scoped_allocator", []milestoneSpec{
		openGoal("unique", "Transfer unique_ptr with a custom deleter and preserve array specialization"),
		openGoal("shared", "Track shared_ptr aliasing, weak_ptr expiry and control block identity"),
		openGoal("resources", "Pair polymorphic allocator resources and honor scoped allocator propagation"),
		openGoal("uninitialized", "Check construction and destruction of partial uninitialized ranges")}},
	{"cpp-strings", "Native string and view contracts", "string string_view", []milestoneSpec{
		openGoal("traits", "Preserve custom character traits and allocator state in basic_string"),
		openGoal("views", "Invalidate string_view slices on owner mutation, reallocation and destruction")}},
	{"cpp-sequences", "Sequence containers and adaptors", "array vector deque list forward_list queue stack span", []milestoneSpec{
		openGoal("contiguous", "Check std::array and vector data lifetimes through dynamic and fixed extent spans"),
		openGoal("invalidation", "Compare vector and deque iterator invalidation after insert and erase"),
		openGoal("nodes", "Preserve node identity across list and forward_list splice operations"),
		openGoal("adaptors", "Verify stack, queue and priority_queue ordering and empty access guards")}},
	{"cpp-associative", "Ordered and hashed containers", "map set unordered_map unordered_set", []milestoneSpec{
		openGoal("compare", "Check native comparators, heterogeneous lookups and equivalent keys in multi-containers"),
		openGoal("rehash", "Preserve hash equality and distinguish iterator from reference validity on rehash"),
		openGoal("extract", "Transfer extracted nodes between allocator-compatible containers")}},
	{"cpp-iterators", "Iterators and ranges", "iterator ranges", []milestoneSpec{
		openGoal("sentinel", "Map iterator categories, proxy references and non-common sentinels"),
		openGoal("borrowed", "Reject dangling iterators returned from non-borrowed temporary ranges"),
		openGoal("views", "Preserve lazy evaluation and capture lifetime in composed range adaptors")}},
	{"cpp-algorithms", "Algorithms and execution policies", "algorithm execution numeric", []milestoneSpec{
		openGoal("projection", "Resolve constrained ranges algorithms with custom projections"),
		openGoal("policy", "Preserve sequential and parallel execution policy contracts"),
		openGoal("reduction", "Compare ordered accumulation, scans and permitted reduction results")}},
	{"cpp-numerics", "Numeric types and random engines", "complex valarray numbers random ratio", []milestoneSpec{
		openGoal("complex", "Check complex overload selection and constants at each supported precision"),
		openGoal("slices", "Preserve valarray slice assignment and proxy lifetimes"),
		openGoal("random", "Round-trip deterministic engine state and check distribution bounds"),
		openGoal("ratios", "Compare compile-time ratio normalization and overflow diagnostics")}},
	{"cpp-clock", "Clocks and calendars", "chrono", []milestoneSpec{
		openGoal("duration", "Map time_point and duration conversions across periods and clock types"),
		openGoal("calendar", "Check civil dates and ambiguous local times with a fixed time zone database")}},
	{"cpp-text-library", "Text conversion and regular expressions", "charconv format locale codecvt regex", []milestoneSpec{
		openGoal("chars", "Preserve charconv result pointers and out-of-range errors"),
		openGoal("format", "Resolve custom formatters and check malformed format diagnostics"),
		openGoal("locale", "Track locale facet lifetimes and availability of deprecated conversion facilities"),
		openGoal("regex", "Preserve match subrange lifetimes and regex grammar options")}},
	{"cpp-streams", "Streams, buffers and legacy stream support", "ios iosfwd iostream istream ostream iomanip streambuf fstream sstream strstream syncstream", []milestoneSpec{
		openGoal("state", "Preserve formatted extraction state, flags and exception masks"),
		openGoal("buffers", "Track file and string stream buffer ownership including deprecated frozen buffers"),
		openGoal("sync", "Check synchronized emission and flush boundaries for concurrent writers")}},
	{"cpp-filesystem", "Filesystem operations", "filesystem", []milestoneSpec{
		openGoal("paths", "Preserve native path encodings and distinguish lexical from canonical paths"),
		openGoal("errors", "Compare error_code and throwing overloads during directory traversal")}},
	{"cpp-threads", "Thread ownership and synchronization", "thread stop_token future mutex shared_mutex condition_variable semaphore latch barrier", []milestoneSpec{
		openGoal("stop", "Check jthread joining, stop callbacks and thread lifetime contracts"),
		openGoal("future", "Transfer promise results and exceptions through shared and unique futures"),
		openGoal("locks", "Verify lock ownership around condition variable waits and shared locking"),
		openGoal("coordination", "Preserve semaphore counts, latch completion and barrier phases")}},
	{"cpp-library-atomics", "Atomic specializations and waiting", "atomic", []milestoneSpec{
		testedGoal("ref", "Validate atomic_ref alignment, storage lifetime and exclusive access requirements", "TestCPPFrontendAtomicRefRequirements"),
		openGoal("smart", "Check ownership effects of atomic smart pointer replacements"),
		testedGoal("wait", "Verify wait and notification protocols without depending on scheduling order", "TestCPPFrontendAtomicWaitProtocols")}},
}
