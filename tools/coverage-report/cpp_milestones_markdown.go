package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func formatMilestones(format string, r milestoneReport) ([]byte, error) {
	if format == "json" {
		return json.MarshalIndent(r, "", "  ")
	}
	if format != "markdown" {
		return nil, fmt.Errorf("unsupported milestone format: %s", format)
	}
	var out strings.Builder
	out.WriteString("# Feature progress\n\n")
	out.WriteString("Each item describes one selected behavior. A family can remain partial while individual items close. See the [correspondence table](cpp-pomeranian-correspondence.md) for the broader acceptance criteria.\n\n")
	out.WriteString("| Layer | Progress | Done | Open | Completed since start | Reopened |\n| --- | --- | ---: | ---: | ---: | ---: |\n")
	for _, layer := range []string{"low-level", "high-level"} {
		if c := r.Layers[layer]; c != nil {
			countRow(&out, fmt.Sprintf("[%s](#%s)", layer, layer), *c)
		}
	}
	fmt.Fprintf(&out, "\nVersion %d · [Initial snapshot](../tools/coverage-report/milestones/%s.txt) · Counts measure checklist items. They do not estimate development effort or overall language coverage.\n\n", r.Version, r.Baseline)
	writeStandardSummary(&out, r, "")
	out.WriteString("## Changes since the initial snapshot\n\n")
	changed := false
	for _, f := range r.Families {
		for _, m := range f.Items {
			if m.InitiallyDone == m.Done {
				continue
			}
			changed = true
			status := "Completed"
			if !m.Done {
				status = "Reopened"
			}
			fmt.Fprintf(&out, "- **%s** [%s](#%s) — %s\n", status, m.ID, f.ID, surfaceCell(m.Goal))
		}
	}
	if !changed {
		out.WriteString("The current checklist matches this version’s opening snapshot. Earlier work with recorded evidence appears below.\n")
	}
	out.WriteString("\n## C import history\n\n")
	out.WriteString("These items belong to the native functions family. Counts use the same ten-item set at each [verification checkpoint](verification/c-import-projections.md).\n\n")
	out.WriteString("| Checkpoint | New behavior | Completed in this set |\n| --- | --- | ---: |\n")
	out.WriteString("| Dec 18, 2026 | Counted buffers, fixed buffers, direct callbacks and context callbacks | 4/10 |\n")
	out.WriteString("| Dec 19 | Nullable fixed buffers | 5/10 |\n")
	out.WriteString("| Dec 19 | Byte counts and checked strides | 7/10 |\n")
	out.WriteString("| Dec 19 | Retained events and dependent handles | 9/10 |\n")
	out.WriteString("| Dec 19 | Writable fixed and dynamic buffers with checked capacities | 10/10 |\n\n")
	out.WriteString("## Family breakdown\n\nSelect a family to inspect its checklist. Each bar is rounded to ten steps. The counts are exact.\n\n")
	for _, layer := range []string{"low-level", "high-level"} {
		if r.Layers[layer] == nil {
			continue
		}
		fmt.Fprintf(&out, "### %s\n\n", layer)
		out.WriteString("| Family | Progress | Done | Open | Completed since start | Reopened |\n| --- | --- | ---: | ---: | ---: | ---: |\n")
		for _, f := range r.Families {
			if f.Layer == layer {
				countRow(&out, fmt.Sprintf("[%s](#%s)", f.ID, f.ID), f.Counts)
			}
		}
		out.WriteString("\n")
	}
	out.WriteString("## Acceptance checks\n\n")
	out.WriteString("A checked item has a reviewed implementation and a linked test or comparison fixture. Open items still need implementation or acceptance evidence. The generator checks references without running the compiler tests. A checkmark does not report a fresh test pass.\n\n")
	for _, f := range r.Families {
		fmt.Fprintf(&out, "### %s\n\n**%d/%d** completed · [Back to %s](#%s)\n\n", f.ID, f.Counts.Done, f.Counts.Total, f.Layer, f.Layer)
		for _, m := range f.Items {
			if !m.Done {
				fmt.Fprintf(&out, "- [ ] %s\n", surfaceCell(m.Goal))
				continue
			}
			fmt.Fprintf(&out, "- [x] %s", surfaceCell(m.Goal))
			if e := m.Evidence; e != nil {
				fmt.Fprintf(&out, " · [%s](../%s)", strings.TrimPrefix(e.Test, "TestCPPFrontend"), e.Path)
			} else {
				fmt.Fprintf(&out, " · [%s](../%s) · [C comparison](verification/c-import-projections.md)", m.Call, m.Fixture)
			}
			out.WriteString("\n")
		}
		out.WriteString("\n")
	}
	out.WriteString("## Maintaining the checklist\n\n")
	out.WriteString("Use the development report generator from the repository root. Add `-format=json` for stable item IDs and evidence.\n\n")
	out.WriteString("```sh\ngo run -buildvcs=false ./tools/coverage-report -surface-milestones > docs/cpp-feature-milestones.md\ngo run -buildvcs=false ./tools/coverage-report -surface-only > docs/cpp-pomeranian-correspondence.md\n```\n\n")
	out.WriteString("To close an item, replace its `openGoal` in the [catalog](../tools/coverage-report) with a `testedGoal` using the same ID and goal. Link a corresponding frontend test in the family evidence. Keep the baseline unchanged when closing or reopening items. Adding, removing or redefining goals requires a new inventory version and a separate baseline.\n\n")
	fmt.Fprintf(&out, "Goal fingerprint: `%s`.\n", r.Fingerprint)
	return []byte(out.String()), nil
}

func countRow(out *strings.Builder, label string, c milestoneCounts) {
	steps := (c.Done*10 + c.Total/2) / c.Total
	bar := strings.Repeat("█", steps) + strings.Repeat("░", 10-steps)
	fmt.Fprintf(out, "| %s | `%s` | %d/%d | %d | +%d | %d |\n", label, bar, c.Done, c.Total, c.Open, c.Added, c.Reopened)
}
