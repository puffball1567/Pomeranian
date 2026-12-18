package mmiogate

import (
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestMMIOEvidenceRequiresAnExactAccess(t *testing.T) {
	const source, registerMap = "/test/mmio.c", "/test/register-map.json"
	value := uint64(42)
	input := Input{Assumption: "board", Accesses: []kir.MMIOAccess{
		{Symbol: "store", Address: 0x1000, Width: 4, Mode: "write", StoreValue: &value},
	}}
	for _, tc := range []struct {
		name   string
		change func(*report)
	}{
		{"exact", nil},
		{"missing capability", func(r *report) { r.Capabilities = nil }},
		{"no operation", func(r *report) { r.Obligations[0].MMIOAccesses = nil }},
		{"different address", func(r *report) { r.Obligations[0].MMIOAccesses[0].Address++ }},
		{"unknown reserved bits", func(r *report) { r.Obligations[0].MMIOAccesses[0].Value = nil }},
		{"different assumption", func(r *report) { r.Obligations[0].Assumptions[0] = "other-board" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := report{
				SchemaVersion: 1, Kind: "safety-result", Tool: "koichiro", Phase: "source", Status: "conditional",
				Accepted: true, Capabilities: []string{"source-mmio-registers.c.v1"},
				Findings: []struct{ Code, Message string }{},
				Obligations: []obligation{{
					File: source, Function: "store", Profile: "mmio", Status: "conditional", Assumptions: []string{"board"},
					MMIOAccesses: []accessEvidence{{
						File: source, Source: registerMap, Register: "CONTROL", Access: "write", Status: "verified",
						Operation: "=", Address: 0x1000, Width: 4, Value: &value,
					}},
				}},
			}
			if tc.change != nil {
				tc.change(&result)
			}
			if err := checkEvidence(result, input, source, registerMap); (err == nil) != (tc.change == nil) {
				t.Fatalf("unexpected report acceptance: %v", err)
			}
		})
	}
}
