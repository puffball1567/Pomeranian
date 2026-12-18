package cppbindings

import "github.com/puffball1567/pomeranian/kir"

func explicitEnumTypes(c *Catalog) map[kir.Type]bool {
	if c == nil {
		return nil
	}
	result := make(map[kir.Type]bool)
	var collect func(kir.Type)
	collect = func(t kir.Type) {
		if _, _, _, ok := kir.NativeEnumInfo(t); ok {
			result[t] = true
		} else if _, element, ok := kir.ArrayInfo(t); ok {
			collect(element)
		} else if fields, ok := kir.RecordInfo(t); ok {
			for _, field := range fields {
				collect(field.Type)
			}
		} else if arguments, ok := kir.NativeObjectTemplateInfo(t); ok {
			for _, argument := range arguments {
				collect(argument.Type)
			}
		}
	}
	for _, library := range c.libraries {
		for _, function := range library {
			collect(function.Result)
			for _, parameter := range function.Parameters {
				collect(parameter.Type)
			}
		}
	}
	return result
}
