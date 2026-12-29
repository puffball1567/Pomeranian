package cppbindings

import (
	"fmt"
	"strings"

	"github.com/puffball1567/pomeranian/kir"
)

// The C owner shuts down callbacks before its list of subscriptions is
// destroyed. Moving the list preserves the node addresses handed to C.
func (q *cRetainedQueue) definition(g *cGenerator) string {
	var fields, copyFields strings.Builder
	for _, field := range q.fields {
		fmt.Fprintf(&fields, "    %s field_%s{};\n", g.native(field.Type), field.Name)
		fmt.Fprintf(&copyFields, "  slot.field_%s = event->%s;\n", field.Name, field.Name)
	}
	return fmt.Sprintf(`struct %s {
  struct snapshot {
%s  };
  std::array<snapshot, %d> events{};
  %s token{};
  std::size_t head{}, count{};
  bool overflow{};
};
extern "C" {
static inline std::uint32_t receive_%s(%s*, const %s* event, void* context) noexcept {
  auto& queue = *static_cast<%s*>(context);
  if (event == nullptr || queue.count == queue.events.size()) {
    queue.overflow = true;
    return %dU;
  }
  auto& slot = queue.events[(queue.head + queue.count) %% queue.events.size()];
%s  ++queue.count;
  return %dU;
}
}
`, q.state, fields.String(), q.Capacity, q.tokenC, q.register, q.ownerC, q.eventC, q.state, *q.ReturnValue, copyFields.String(), *q.ReturnValue)
}

func (q *cRetainedQueue) emitOperation(g *cGenerator, name string) bool {
	switch name {
	case q.register:
		params, modes := []kir.Type{q.ownerType}, []string{"ref"}
		signature, extra := "", ""
		if q.named {
			params, modes = append(params, kir.TypeString), append(modes, "c-string")
			signature, extra = ", const char* name", "name, "
		}
		result := kir.RecordType([]kir.RecordField{{Name: "status", Type: q.status}, {Name: "value", Type: q.token}})
		g.add(name, "call_"+name, params, modes, result)
		g.guarded = append(g.guarded, name)
		fmt.Fprintf(&g.calls, `inline void call_%s(%s& owner%s, %s* status, %s* token) noexcept {
  auto& state = owner.subscriptions.emplace_back();
  *status = ::%s(owner.get(), %s&receive_%s, &state, &state.token);
  *token = state.token;
  if (*status != 0) owner.subscriptions.pop_back();
}
`, name, q.owner.Type, signature, q.statusC, g.native(q.token), name, extra, name)
	case q.Unregister:
		g.add(name, "call_"+name, []kir.Type{q.ownerType, q.token}, []string{"ref", "value"}, q.status)
		g.guarded = append(g.guarded, name)
		fmt.Fprintf(&g.calls, `inline %s call_%s(%s& owner, %s token) noexcept {
  const auto status = ::%s(owner.get(), token);
  if (status == 0) {
    owner.subscriptions.remove_if([token](const %s& item) { return item.token == token; });
  }
  return status;
}
`, q.statusC, name, q.owner.Type, g.native(q.token), name, q.state)
	case q.Poll:
		q.emitPoll(g)
	default:
		return false
	}
	return true
}

func (q *cRetainedQueue) emitPoll(g *cGenerator) {
	result := kir.RecordType([]kir.RecordField{
		{Name: "present", Type: kir.TypeBool}, {Name: "overflow", Type: kir.TypeBool},
		{Name: "value", Type: kir.RecordType(q.fields)},
	})
	g.add(q.Poll, "call_"+q.Poll, []kir.Type{q.ownerType, q.token}, []string{"ref", "value"}, result)
	var signature, copyFields strings.Builder
	leaves, _ := kir.CRecordLeaves(result)
	for _, leaf := range leaves {
		name := strings.Join(leaf.Path, "_")
		fmt.Fprintf(&signature, ", %s* %s", g.native(leaf.Type), name)
		if len(leaf.Path) == 2 {
			fmt.Fprintf(&copyFields, "    *%s = event.field_%s;\n", name, leaf.Path[1])
		}
	}
	fmt.Fprintf(&g.calls, `inline void call_%s(%s& owner, %s token%s) noexcept {
  for (auto& queue : owner.subscriptions) {
    if (queue.token != token) continue;
    *overflow = std::exchange(queue.overflow, false);
    if (queue.count == 0) return;
    const auto& event = queue.events[queue.head];
%s    queue.head = (queue.head + 1) %% queue.events.size();
    --queue.count;
    *present = true;
    return;
  }
}
`, q.Poll, q.owner.Type, g.native(q.token), signature.String(), copyFields.String())
}
