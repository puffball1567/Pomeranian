package koichirogate

import "github.com/puffball1567/pomeranian/internal/koichirochecks"

const primaryControl = `// @koichiro
#include <cstdlib>
#include <cstdint>
void broken() {
 // @mem probe { free: free, owner: p }
 char* p = (char*)malloc(8);
 free(p);
 free(p);
}
void brokenBounds(int index) {
 char buffer[4]{};
 buffer[index] = 'x';
}
int brokenInitialisation(bool flag) {
 int value;
 if (flag) value = 7;
 return value;
}
// @must_use
[[nodiscard]] static std::int64_t gateStatus(std::int64_t p0) noexcept { return p0; }
// @invariant(p0 >= 2)
static std::int64_t gateMinimum(std::int64_t p0) noexcept { return p0; }
// @invariant(p0 <= p1)
static std::int64_t gateOrder(std::int64_t p0, std::int64_t p1) noexcept { return p1 - p0; }
// @invariant(p0 < p1)
static std::int64_t gateStrictOrder(std::int64_t p0, std::int64_t p1) noexcept { return p1 - p0; }
// @invariant(gateMaintained >= 2)
std::int64_t brokenMaintenance(std::int64_t gateMaintained) noexcept {
 gateMaintained = 1; // @maintains
 return gateMaintained;
}
// @invariant(gateRelationStart < end)
std::int64_t brokenRelationMaintenance(std::int64_t gateRelationStart, std::int64_t end) noexcept {
 gateRelationStart = end; // @maintains
 return gateRelationStart;
}
template<typename T> static constexpr T kir_cast(T value) noexcept { return value; }
// @invariant(value >= 8)
static std::int64_t gateFreshMinimum(std::int64_t value) noexcept { return value; }
// @invariant(value >= 0)
std::int64_t brokenStaleSnapshot(std::int64_t value) noexcept {
 if (value >= 8) {
  value = 0; // @maintains
  const std::int64_t snapshot = kir_cast<std::int64_t>(value);
  return gateFreshMinimum(snapshot);
 }
 return value;
}
// @invariant(value >= -2)
static std::int8_t gateNarrowMinimum(std::int8_t value) noexcept { return value; }
std::int8_t brokenNarrowSnapshot(std::int8_t value) noexcept {
 if (value >= -2) {
  value = -3;
  const std::int8_t snapshot = kir_cast<std::int8_t>(value);
  return gateNarrowMinimum(snapshot);
 }
 return value;
}
// @invariant(value >= 4294967294)
static std::uint32_t gateWideUnsigned(std::uint32_t value) noexcept { return value; }
std::uint32_t brokenUnsignedMinimum() noexcept {
 return gateWideUnsigned(static_cast<std::uint32_t>(2147483648LL));
}
// @invariant(left <= right)
// @invariant(right <= left)
static std::int32_t gateEqualLeft(std::int32_t left, std::int32_t right) noexcept { return left - right; }
// @invariant(left <= right)
// @invariant(right <= left)
static std::int32_t gateEqualRight(std::int32_t left, std::int32_t right) noexcept { return left - right; }
std::int32_t brokenEqualities() noexcept { return gateEqualLeft(3, 2) + gateEqualRight(2, 3); }
// @invariant(value >= 2)
static std::int64_t gateDefaultMinimum(std::int64_t value) noexcept { return value; }
std::int64_t brokenDefaultAdapter() noexcept {
 const std::int64_t value = 1;
 return gateDefaultMinimum(value);
}
std::int64_t brokenContracts() {
 gateStatus(1);
 return gateMinimum(1) + gateOrder(2, 1) + gateStrictOrder(2, 2);
}
// @spatial
// @initcheck
// @koichiro
`

// The control types match operations supported by the checker. They are
// only analyzed and never passed to the native compiler.
const lockControl = `
struct GateMutex {};
int pthread_mutex_lock(GateMutex*);
void brokenLock(GateMutex* lock) { pthread_mutex_lock(lock); }
`

const unionControl = `
struct GateVariant {
 int tag;
 union { int number; char marker; } payload;
};
// @variant(value->payload.number: value->tag == 0)
int brokenVariant(GateVariant* value) { return value->payload.number; }
`

const referenceControl = `
#include <vector>
int brokenReference() {
 std::vector<int> values{42};
 const int* ref = values.data();
 values.push_back(43);
 return *ref;
}
// @preserves(gatePreserved)
void brokenPreservation(std::vector<int>& gatePreserved) {
 gatePreserved.push_back(43);
}
struct GateStorage {
 std::vector<int> elements;
 // @preserves(this)
 void gateBrokenMethod() { elements.push_back(43); }
};
// @invalidates(values)
void gateReallocate(std::vector<int>& values) {
 values.push_back(43);
}
int brokenReferenceAfterCall() {
 std::vector<int> values{42};
 const int* referenceAfterContract = values.data();
 gateReallocate(values);
 return *referenceAfterContract;
}
`

type staticControl struct {
	code   string
	symbol string
}

func positiveControls(checks koichirochecks.Set) ([]byte, []staticControl) {
	source := []byte(primaryControl)
	required := []staticControl{
		{code: "DOUBLE_FREE"}, {code: "UNVALIDATED_INDEX"}, {code: "USE_OF_UNINITIALIZED"},
		{code: "UNUSED_MUST_USE"}, {code: "INVARIANT_NOT_MAINTAINED", symbol: "gateMinimum"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateOrder"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateStrictOrder"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateMaintained"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateRelationStart"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateFreshMinimum"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateNarrowMinimum"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateWideUnsigned"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateEqualLeft"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateEqualRight"},
		{code: "INVARIANT_NOT_MAINTAINED", symbol: "gateDefaultMinimum"},
	}
	if checks&koichirochecks.Locks != 0 {
		source = append(source, lockControl...)
		required = append(required, staticControl{code: "LOCK_LEAKED"})
	}
	if checks&koichirochecks.TaggedUnions != 0 {
		source = append(source, unionControl...)
		required = append(required, staticControl{code: "TYPE_CONFUSION"})
	}
	if checks&koichirochecks.References != 0 {
		source = append(source, referenceControl...)
		required = append(required,
			staticControl{code: "REF_INVALIDATED", symbol: "ref"},
			staticControl{code: "REF_NOT_PRESERVED", symbol: "gatePreserved"},
			staticControl{code: "REF_NOT_PRESERVED", symbol: "this"},
			staticControl{code: "REF_INVALIDATED", symbol: "referenceAfterContract"})
	}
	if checks != 0 {
		source = append(source, ImplementationOptIns...)
		source = (checks &^ koichirochecks.Mandatory).Annotate(source)
	}
	return source, required
}
