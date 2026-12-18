package kir

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"reflect"
)

type CPPLockClass struct {
	Mutex string `json:"mutex"`
	Name  string `json:"name"`
}

type CPPGuardedField struct {
	Record string `json:"record"`
	Field  string `json:"field"`
	Mutex  string `json:"mutex"`
}

type CPPLockContract struct {
	Classes []CPPLockClass            `json:"classes,omitempty"`
	Order   *koichirochecks.LockOrder `json:"order,omitempty"`
	Guarded *CPPGuardedField          `json:"guarded,omitempty"`
	Handoff *CPPLockHandoff           `json:"handoff,omitempty"`
}

func (locks CPPLockContract) validate() error {
	if locks.Guarded != nil {
		g := locks.Guarded
		if !isCIdentifier(g.Record) || !isCIdentifier(g.Field) || !isCIdentifier(g.Mutex) || g.Field == g.Mutex {
			return fmt.Errorf("@guarded_by requires a native record field and a distinct sibling mutex")
		}
	}
	if locks.Order == nil {
		if (locks.Guarded == nil && locks.Handoff == nil) || len(locks.Classes) != 0 {
			return fmt.Errorf("@lock_class requires @lock_order")
		}
		return nil
	}
	if len(locks.Classes) != 2 {
		return fmt.Errorf("@lock_order requires two @lock_class annotations")
	}
	a, b := locks.Classes[0], locks.Classes[1]
	if !isCIdentifier(a.Mutex) || !isCIdentifier(b.Mutex) || a.Mutex == b.Mutex ||
		!isCIdentifier(a.Name) || !isCIdentifier(b.Name) || a.Name == b.Name {
		return fmt.Errorf("@lock_class requires two distinct mutexes and class names")
	}
	order := locks.Order
	if (order.First != a.Name || order.Second != b.Name) && (order.First != b.Name || order.Second != a.Name) {
		return fmt.Errorf("@lock_order must name both declared lock classes")
	}
	return nil
}

func validateCPPLockBindings(functions []Function) error {
	type adapter struct{ header, symbol string }
	classes := make(map[string]adapter)
	helpers := make(map[string]adapter)
	requests := make(map[adapter]*CPPLockContract)
	for _, f := range functions {
		if f.CPPLocks == nil {
			continue
		}
		key := adapter{f.ForeignCPP.Header, f.ForeignCPP.Symbol}
		if previous, ok := requests[key]; ok && !reflect.DeepEqual(previous, f.CPPLocks) {
			return fmt.Errorf("annotated imports of %s must agree on Koichiro lock contracts", key.symbol)
		}
		requests[key] = f.CPPLocks
		if h := f.CPPLocks.Handoff; h != nil {
			for _, helper := range h.helpers() {
				if previous, ok := helpers[helper.Helper]; ok && previous != key {
					return fmt.Errorf("Koichiro lock helper %s must belong to one native adapter in this translation unit", helper.Helper)
				}
				helpers[helper.Helper] = key
			}
		}
		for _, class := range f.CPPLocks.Classes {
			if previous, ok := classes[class.Name]; ok && previous != key {
				return fmt.Errorf("Koichiro lock class %s must identify one native mutex in this translation unit", class.Name)
			}
			classes[class.Name] = key
		}
	}
	return nil
}

// KoichiroLockOrders returns each declared order once for a generated unit.
func (m Module) KoichiroLockOrders() []koichirochecks.LockOrder {
	return cppLockOrders(m.Functions)
}

func (m Module) UsesNativeMutexes() bool {
	return hasCPPLocks(m.Functions)
}

func cppLockOrders(functions []Function) []koichirochecks.LockOrder {
	seen := make(map[koichirochecks.LockOrder]bool)
	var orders []koichirochecks.LockOrder
	for _, f := range functions {
		if f.CPPLocks == nil || f.CPPLocks.Order == nil || seen[*f.CPPLocks.Order] {
			continue
		}
		order := *f.CPPLocks.Order
		seen[order] = true
		orders = append(orders, order)
	}
	return orders
}
