package main

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const milestoneVersion = 3

// The current snapshot records reviewed deliveries, independently of later
// changes to their evidence files or to the enclosing family's status.
//
//go:embed milestones/v2-start.txt
var milestoneBaseline string

type milestoneSpec struct {
	id, goal, test, cCall string
}

func testedGoal(id, goal, test string) milestoneSpec {
	return milestoneSpec{id: id, goal: goal, test: test}
}

func cImportGoal(id, goal, call string) milestoneSpec {
	return milestoneSpec{id: id, goal: goal, cCall: call}
}

func openGoal(id, goal string) milestoneSpec {
	return milestoneSpec{id: id, goal: goal}
}

type milestone struct {
	ID            string           `json:"id"`
	Goal          string           `json:"goal"`
	Done          bool             `json:"done"`
	InitiallyDone bool             `json:"initiallyDone"`
	Evidence      *backendEvidence `json:"evidence,omitempty"`
	Fixture       string           `json:"fixture,omitempty"`
	Call          string           `json:"call,omitempty"`
}

type milestoneCounts struct {
	Total    int `json:"total"`
	Done     int `json:"done"`
	Open     int `json:"open"`
	Added    int `json:"added"`
	Reopened int `json:"reopened"`
}

func (c *milestoneCounts) count(m milestone) {
	c.Total++
	if m.Done {
		c.Done++
	} else {
		c.Open++
	}
	if m.Done && !m.InitiallyDone {
		c.Added++
	}
	if !m.Done && m.InitiallyDone {
		c.Reopened++
	}
}

type milestoneFamily struct {
	ID     string          `json:"id"`
	Layer  string          `json:"layer"`
	Counts milestoneCounts `json:"counts"`
	Items  []milestone     `json:"items"`
}

type milestoneReport struct {
	Version     int                         `json:"version"`
	Fingerprint string                      `json:"goalFingerprint"`
	Baseline    string                      `json:"baseline"`
	Layers      map[string]*milestoneCounts `json:"layers"`
	Families    []milestoneFamily           `json:"families"`
}

func collectMilestones(root string, rows []cppSurfaceRow) (milestoneReport, error) {
	specs := map[string][]milestoneSpec{}
	for _, part := range []map[string][]milestoneSpec{basicMilestones, nativeMilestones, managedMilestones, standardMilestones()} {
		for id, goals := range part {
			if _, ok := specs[id]; ok {
				return milestoneReport{}, fmt.Errorf("duplicate milestone family %s", id)
			}
			specs[id] = goals
		}
	}
	return buildMilestones(root, rows, specs, milestoneBaseline)
}

func buildMilestones(root string, rows []cppSurfaceRow, specs map[string][]milestoneSpec, baseline string) (milestoneReport, error) {
	report := milestoneReport{Version: milestoneVersion, Baseline: "v2-start", Layers: map[string]*milestoneCounts{}}
	initial := map[string]bool{}
	for _, key := range strings.Fields(baseline) {
		if initial[key] {
			return report, fmt.Errorf("duplicate milestone in baseline: %s", key)
		}
		initial[key] = true
	}
	if len(specs) != len(rows) {
		return report, fmt.Errorf("milestone families must match the correspondence catalog")
	}
	seen := map[string]bool{}
	var goals [][3]string
	for _, row := range rows {
		group := milestoneFamily{ID: row.ID, Layer: row.Layer}
		if len(specs[row.ID]) == 0 {
			return report, fmt.Errorf("missing milestones for %s", row.ID)
		}
		if report.Layers[row.Layer] == nil {
			report.Layers[row.Layer] = &milestoneCounts{}
		}
		for _, spec := range specs[row.ID] {
			key := row.ID + "/" + spec.id
			if seen[key] || spec.id == "" || strings.ContainsAny(spec.id, "/ \n\t") || strings.TrimSpace(spec.goal) == "" {
				return report, fmt.Errorf("invalid or duplicate milestone %q", key)
			}
			seen[key] = true
			item := milestone{ID: key, Goal: spec.goal, InitiallyDone: initial[key]}
			delete(initial, key)
			if err := item.resolve(root, row, spec); err != nil {
				return report, fmt.Errorf("%s: %w", key, err)
			}
			group.Items = append(group.Items, item)
			group.Counts.count(item)
			report.Layers[row.Layer].count(item)
			goals = append(goals, [3]string{row.Layer, key, spec.goal})
		}
		if row.Status == syntaxSupported && group.Counts.Open != 0 || row.Status == syntaxUnsupported && group.Counts.Done != 0 {
			return report, fmt.Errorf("milestones contradict family status for %s", row.ID)
		}
		report.Families = append(report.Families, group)
	}
	for key := range initial {
		return report, fmt.Errorf("baseline refers to unknown milestone %s", key)
	}
	slices.SortFunc(goals, func(a, b [3]string) int { return strings.Compare(a[1], b[1]) })
	data, err := json.Marshal(goals)
	if err != nil {
		return report, err
	}
	hash := sha256.Sum256(data)
	report.Fingerprint = hex.EncodeToString(hash[:])
	return report, nil
}

// Test declarations are checked by validateCPPSurface. The C projection
// suite instead exercises the public CLI with a handwritten C reference.
func (m *milestone) resolve(root string, row cppSurfaceRow, s milestoneSpec) error {
	switch {
	case s.test != "" && s.cCall != "":
		return fmt.Errorf("ambiguous milestone evidence")
	case s.test != "":
		for _, e := range row.Evidence {
			if e.Test == s.test {
				m.Evidence = &e
				m.Done = true
				return nil
			}
		}
		return fmt.Errorf("missing family test %s", s.test)
	case s.cCall != "":
		if row.ID != "native-functions" {
			return fmt.Errorf("C fixture outside native-functions")
		}
		const dir = "internal/cppfrontendtest/testdata/c_projections/"
		for _, path := range []string{dir + "main.pome", dir + "reference.c", "scripts/verify-c-import-projections.py", "docs/verification/c-import-projections.md"} {
			if err := checkBackendPath(root, path); err != nil {
				return err
			}
			if strings.HasPrefix(path, dir) {
				data, err := os.ReadFile(filepath.Join(root, path))
				if err != nil {
					return err
				}
				if !strings.Contains(string(data), s.cCall+"(") {
					return fmt.Errorf("missing call %s in %s", s.cCall, path)
				}
			}
		}
		m.Fixture, m.Call, m.Done = dir+"main.pome", s.cCall, true
	}
	return nil
}
