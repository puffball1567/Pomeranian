package cppbindings

import "sort"

// Headers returns independent, sorted native header paths from validated
// contracts. The caller decides how those names resolve on the filesystem.
func (c *Catalog) Headers() []string {
	seen := map[string]bool{}
	for _, library := range c.libraries {
		for _, function := range library {
			seen[function.ForeignCPP.Header] = true
		}
	}
	for _, library := range c.enumTypes {
		for _, binding := range library {
			seen[binding.header] = true
		}
	}
	// Generated adapters exist only inside emitted C++. Report their C inputs.
	for generated, adapter := range c.adapters {
		delete(seen, generated)
		for _, source := range adapter.sources {
			seen[source] = true
		}
	}
	var result []string
	for header := range seen {
		result = append(result, header)
	}
	sort.Strings(result)
	return result
}
