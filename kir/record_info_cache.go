package kir

import (
	"strings"
	"sync"
)

const recordInfoCacheBudget = 8 << 20

var parsedRecords recordInfoCache

type recordInfoEntry struct {
	key                Type
	fields             []RecordField
	valueFieldsChecked bool
}

// Record types contain their nested type encodings. Share the canonical shape
// with storage walks without skipping their context-specific field checks.
// Bound retained data even across unrelated compilations.
type recordInfoCache struct {
	mu     sync.RWMutex
	fields map[Type]recordInfoEntry
	weight int
}

func (c *recordInfoCache) lookup(typ Type) (recordInfoEntry, bool) {
	c.mu.RLock()
	fields, ok := c.fields[typ]
	c.mu.RUnlock()
	return fields, ok
}

func (c *recordInfoCache) remember(typ Type, fields []RecordField) {
	// Include encoded and decoded strings, field headers and map metadata.
	weight := 2*len(typ) + 64*len(fields) + 64
	if weight > recordInfoCacheBudget/8 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.fields[typ]; ok {
		return
	}
	if c.fields == nil || c.weight+weight > recordInfoCacheBudget {
		c.fields = make(map[Type]recordInfoEntry)
		c.weight = 0
	}
	// An embedded type can be a substring of a much larger encoding.
	key := Type(strings.Clone(string(typ)))
	c.fields[key] = recordInfoEntry{key: key, fields: fields}
	c.weight += weight
}

func (c *recordInfoCache) markValueFieldsChecked(typ Type) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if entry, ok := c.fields[typ]; ok && !entry.valueFieldsChecked {
		entry.valueFieldsChecked = true
		c.fields[entry.key] = entry
	}
}
