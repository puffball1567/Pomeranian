package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMilestoneInventory(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	surface, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	r := surface.Milestones
	if r.Version != 3 || r.Fingerprint != "9c2741e3237e2c1dd122cbe69f73454bde6cd2f9af87fd7545c459f983f9f6a6" {
		t.Fatal("goal changes require a new inventory version", r.Fingerprint)
	}
	if fmt.Sprintf("%x", sha256.Sum256([]byte(milestoneBaseline))) != "27eb63a7bd4aac37cdff52459d7f59a3f7b27a0a2958b1e8bf593b67c67616e6" {
		t.Fatal("do not move the initial baseline when updating delivery status")
	}
	for layer, expected := range map[string][2]int{"low-level": {438, 139}, "high-level": {98, 59}} {
		c := r.Layers[layer]
		if c == nil || c.Total != expected[0] || c.Done-c.Added+c.Reopened != expected[1] || c.Done+c.Open != c.Total {
			t.Fatalf("inconsistent counts for %s: %+v", layer, c)
		}
	}
	md, err := formatMilestones("markdown", r)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(root, "docs/cpp-feature-milestones.md"))
	if err != nil || !bytes.Equal(md, saved) {
		t.Fatal("refresh docs/cpp-feature-milestones.md with -surface-milestones", err)
	}
	if bytes.Count(md, []byte("- [x] ")) != r.Layers["low-level"].Done+r.Layers["high-level"].Done ||
		bytes.Count(md, []byte("- [ ] ")) != r.Layers["low-level"].Open+r.Layers["high-level"].Open {
		t.Fatal("checklist differs from summary")
	}
	data, err := formatMilestones("json", r)
	var decoded milestoneReport
	if err != nil || json.Unmarshal(data, &decoded) != nil || len(decoded.Families) != len(surface.Rows) {
		t.Fatal("missing families in checklist JSON", err)
	}
	if _, err := formatMilestones("html", r); err == nil {
		t.Fatal("unknown format accepted")
	}
}

func TestMilestoneChanges(t *testing.T) {
	rows := []cppSurfaceRow{{ID: "group", Layer: "low-level", Status: syntaxPartial, Evidence: []backendEvidence{{Path: "a_test.go", Test: "TestA"}}}}
	before := map[string][]milestoneSpec{"group": {testedGoal("a", "First", "TestA"), openGoal("b", "Second")}}
	after := map[string][]milestoneSpec{"group": {testedGoal("b", "Second", "TestA"), openGoal("a", "First")}}
	first, err := buildMilestones("", rows, before, "group/a")
	if err != nil {
		t.Fatal(err)
	}
	current, err := buildMilestones("", rows, after, "group/a")
	if err != nil {
		t.Fatal(err)
	}
	want := milestoneCounts{Done: 1, Open: 1, Total: 2, Added: 1, Reopened: 1}
	if current.Fingerprint != first.Fingerprint || *current.Layers["low-level"] != want || current.Families[0].Counts != want {
		t.Fatalf("changes with equal net totals lost: %+v", current)
	}
	md, err := formatMilestones("markdown", current)
	if err != nil || !bytes.Contains(md, []byte("**Completed** [group/b]")) || !bytes.Contains(md, []byte("**Reopened** [group/a]")) {
		t.Fatalf("missing change names: %s", md)
	}
}

func TestMilestoneRejections(t *testing.T) {
	rows := []cppSurfaceRow{{ID: "group", Layer: "low-level", Status: syntaxPartial}}
	a := openGoal("a", "First")
	for _, tc := range []struct {
		name           string
		items          []milestoneSpec
		baseline, want string
	}{
		{"missing group", nil, "", "missing milestones"},
		{"duplicate", []milestoneSpec{a, a}, "", "duplicate milestone"},
		{"unknown evidence", []milestoneSpec{testedGoal("a", "First", "TestMissing")}, "", "missing family test"},
		{"bad fixture", []milestoneSpec{cImportGoal("a", "First", "missing")}, "", "C fixture outside"},
		{"stale baseline", []milestoneSpec{a}, "group/b", "unknown milestone"},
		{"duplicate snapshot", []milestoneSpec{a}, "group/a group/a", "duplicate milestone"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := buildMilestones("", rows, map[string][]milestoneSpec{"group": tc.items}, tc.baseline)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted %s, got %v", tc.want, err)
			}
		})
	}
}
