package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestStandardsExpansionKeepsOriginalChecklist(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.ReadFile("milestones/v1-start.txt")
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(old)) != "78866c5b80062fd85e6d833c83eeec1660a1a7ed263904f7b8514c964286eb93" {
		t.Fatal("version 1 baseline changed", err)
	}
	s, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	specs := map[string][]milestoneSpec{}
	for _, part := range []map[string][]milestoneSpec{basicMilestones, nativeMilestones, managedMilestones} {
		for id, items := range part {
			specs[id] = items
		}
	}
	original, err := buildMilestones(root, s.Rows[:cppSurfaceVersion13Baseline().Total], specs, string(old))
	if err != nil || original.Fingerprint != "318f60a08a3730bb90026d1d4e684bdb92994f75fd0d2527adda381b2195f1a8" {
		t.Fatal("previous milestone goals changed", err)
	}
	for _, family := range s.Milestones.Families {
		if _, legacy := specs[family.ID]; !legacy && family.Counts.Done-family.Counts.Added+family.Counts.Reopened != 0 {
			t.Fatal("new checks must not earn credit in the opening snapshot", family.ID)
		}
	}
}

func TestStandardsHeaderGroups(t *testing.T) {
	// Include the C compatibility wrappers in the C++ tables. Later editions
	// contribute only the names added since the preceding reference edition.
	totals := map[string]int{"C17 library": 29, "C23 additions": 2, "C++20 language": 7, "C++20 library": 91, "C++23 additions": 9}
	seen := map[string]string{}
	for _, section := range standardSections {
		count := 0
		for _, f := range section.families {
			for _, h := range strings.Fields(f.headers) {
				if previous := seen[h]; previous != "" {
					t.Fatalf("header %s counted in %s and %s", h, previous, f.id)
				}
				seen[h] = f.id
				count++
			}
		}
		if count != totals[section.label] {
			t.Errorf("%s has %d headers, expected %d", section.label, count, totals[section.label])
		}
	}
}
