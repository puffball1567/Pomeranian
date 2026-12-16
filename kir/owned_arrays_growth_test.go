package kir

import (
	"strings"
	"testing"
)

// Use a bounded buffer with no upstream allocator. Each growth attempt
// predictably exhausts the buffer without exhausting the host process.
func TestOwnedArrayGrowthExhaustion(t *testing.T) {
	box := OwnedScalarType(TypeI64)
	values := ownedVar("values", DynamicArrayType(box))
	source := ownedVar("source", values.Type)
	count := ownedVar("count", TypeU64)
	incoming := ownedVar("incoming", box)
	position := ownedVar("position", TypeU64)
	emit := func(op string, args ...Expression) string {
		names := []string{"values"}
		for _, arg := range args {
			names = append(names, arg.Name)
		}
		return emitCPPOwnedArray(Expression{Op: op, Type: TypeBool, Arguments: append([]Expression{values}, args...)}, names)
	}
	checks := []string{
		emit("dynamic-box-reserve", position),
		emit("dynamic-box-push", incoming),
		emit("dynamic-box-insert", position, incoming),
		emit("dynamic-box-transfer", source, position),
		emit("dynamic-box-transfer-range", source, position, count),
		emit("dynamic-box-transfer-all", source),
	}
	for _, code := range checks {
		if !strings.Contains(code, "catch (const std::bad_alloc&)") {
			t.Fatal("growth must handle allocation failure before running the exhaustion probe")
		}
	}
	runCPPWordChecks(t, `// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <memory>
#include <memory_resource>
#include <type_traits>
`+cppDynamicArrayPrelude+`

int main() {
  using Owner = std::unique_ptr<int>;
  alignas(Owner) std::byte buffer[sizeof(Owner)];
  std::pmr::monotonic_buffer_resource pool(buffer, sizeof buffer, std::pmr::null_memory_resource());
  std::pmr::vector<Owner> values(&pool);
  values.reserve(1);
  values.push_back(std::make_unique<int>(17));
  std::uint64_t position = 2;
  if (`+checks[0]+`) return 1;
  auto incoming = std::make_unique<int>(21);
  if (`+checks[1]+` || incoming) return 2;
  incoming = std::make_unique<int>(42);
  position = 0;
  if (`+checks[2]+` || incoming) return 3;
  std::pmr::vector<Owner> source;
  source.push_back(std::make_unique<int>(33));
  source.push_back(std::make_unique<int>(44));
  const auto count = source.size();
  if (`+checks[3]+`) return 6;
  if (`+checks[4]+`) return 7;
  if (`+checks[5]+`) return 8;
  if (source.size() != 2 || !source[0] || !source[1] || *source[0] != 33 || *source[1] != 44) return 9;
  if (values.size() != 1 || values.capacity() != 1) return 4;
  return values.front() && *values.front() == 17 ? 0 : 5;
}
`)
}
