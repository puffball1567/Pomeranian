package cppbindings

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func retainedFixture(t *testing.T) (CHeader, string) {
	t.Helper()
	dir, err := filepath.Abs("../cppfrontendtest/testdata/c_retained")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "pomec.json"))
	if err != nil {
		t.Fatal(err)
	}
	var config struct{ CHeaders []CHeader }
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	if err := ValidateCHeaders(config.CHeaders); err != nil {
		t.Fatal(err)
	}
	return config.CHeaders[0], dir
}

func TestCRetainedQueueConfig(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*CEventQueue)
	}{
		{"missing return", func(q *CEventQueue) { q.ReturnValue = nil }},
		{"excess capacity", func(q *CEventQueue) { q.Capacity = 4097 }},
		{"duplicate field", func(q *CEventQueue) { q.Fields = []string{"kind", "kind"} }},
		{"empty payload", func(q *CEventQueue) { q.Fields = nil }},
		{"ambiguous poll", func(q *CEventQueue) { q.Poll = q.Unregister }},
		{"overlapping context", func(q *CEventQueue) { q.Owner = "data" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header, _ := retainedFixture(t)
			tc.change(header.Functions[0].Callbacks[0].Queue)
			if err := ValidateCHeaders([]CHeader{header}); err == nil {
				t.Fatal("accepted invalid retained callback")
			}
		})
	}
}

func TestCRetainedQueueDiscovery(t *testing.T) {
	checker := os.Getenv("KIR_KOICHIRO")
	if checker == "" {
		t.Skip("set KIR_KOICHIRO to run native contract discovery")
	}
	header, dir := retainedFixture(t)
	discover := func() error {
		result, err := discoverC(context.Background(), header, []string{
			"subscribe", "unsubscribe", "nextEvent", "open_view", "close_view",
		}, DiscoveryOptions{IncludeDirs: []string{dir}, Koichiro: checker})
		if err != nil {
			return err
		}
		if result.functions["open_view"].ForeignCPP.CParentParameter != 1 ||
			!result.functions["close_view"].ForeignCPP.CHandleRelease {
			t.Fatal("missing parent and release metadata")
		}
		poll := result.functions["nextEvent"]
		if len(poll.Parameters) != 2 || poll.Parameters[1].Type != kir.TypeU64 ||
			len(result.functions["subscribe"].Parameters) != 2 {
			t.Fatal("unexpected subscription or poll signature")
		}
		event := kir.RecordType([]kir.RecordField{{Name: "serial", Type: kir.TypeU64}, {Name: "kind", Type: kir.TypeI32}})
		want := kir.RecordType([]kir.RecordField{{Name: "present", Type: kir.TypeBool}, {Name: "overflow", Type: kir.TypeBool}, {Name: "value", Type: event}})
		if poll.Result != want {
			t.Fatalf("unexpected event snapshot: %s", poll.Result)
		}
		return nil
	}
	if err := discover(); err != nil {
		t.Fatal(err)
	}
	header.Functions[1].Parent = "unknown"
	if err := discover(); err == nil || !strings.Contains(err.Error(), "must name a borrowed C handle") {
		t.Fatalf("expected missing parent diagnostic, got %v", err)
	}
}
