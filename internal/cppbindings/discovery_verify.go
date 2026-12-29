package cppbindings

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
)

// Let the same C++ compiler check the actual generated exact-signature adapters.
// This catches deleted/immediate/unavailable declarations without recreating
// C++ function-address, overload or calling-convention rules in the importer.
func verifyDiscoveredBindings(ctx context.Context, data []byte, found discoveredBindings, p DiscoveryPlan, o DiscoveryOptions, args []string, cancel context.CancelFunc) error {
	var source strings.Builder
	if len(found.functions) != 0 {
		functions, err := discoveredFunctionProbe(data, p.Library, found.functions)
		if err != nil {
			return err
		}
		source.Write(functions)
	} else {
		fmt.Fprintf(&source, "#include <cstdint>\n#include %q\n", p.Header)
	}
	if len(found.enums) != 0 {
		source.WriteString("#include <type_traits>\n")
		for _, e := range found.enums {
			_, canonical, _, _ := kir.NativeEnumInfo(e.typ)
			fmt.Fprintf(&source, "static_assert(std::is_same_v< ::%s, ::%s >, \"native enum import identity mismatch\");\n", e.symbol, canonical)
		}
	}
	return checkDiscoverySource(ctx, source.String(), o, args, cancel)
}

func checkDiscoverySource(ctx context.Context, source string, o DiscoveryOptions, args []string, cancel context.CancelFunc) error {
	// Omit only the two AST-dump switches; retain the exact target/include flags.
	checking := append(append([]string(nil), args[:4]...), args[6:]...)
	command := exec.CommandContext(ctx, o.Clang, checking...)
	command.Stdin = strings.NewReader(source)
	diagnostic := discoveryBuffer{limit: 64 << 10}
	output := discoveryBuffer{limit: 64 << 10, cancel: cancel}
	command.Stderr = &diagnostic
	command.Stdout = &output
	if err := command.Run(); err != nil {
		return fmt.Errorf("Clang binding signature validation failed: %w: %s", err, diagnostic.String())
	}
	if output.exceeded {
		return fmt.Errorf("Clang signature query output exceeds limit")
	}
	return nil
}

func discoveredFunctionProbe(data []byte, library string, definitions []definition) ([]byte, error) {
	c, err := Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	selections := make([]Selection, len(definitions))
	for i, s := range definitions {
		selections[i] = Selection{Name: s.Name}
	}
	functions, err := c.Resolve([]Import{{Library: library, Names: selections}}, nil)
	if err != nil {
		return nil, err
	}
	value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"}
	probe := kir.Function{Name: "DiscoveryProbe", Symbol: "cpp_discovery_probe", Result: kir.TypeI64, ExportC: true, Body: []kir.Statement{{Op: "return", Value: &value}}}
	functions = append(functions, probe)
	return kir.EmitCPP(kir.Module{Version: kir.Version, Name: "cpp_discovery", Memory: kir.MemoryHosted, Entry: probe.Symbol, Functions: functions})
}
