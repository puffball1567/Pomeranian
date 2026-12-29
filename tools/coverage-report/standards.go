package main

import (
	"fmt"
	"strings"
)

type standardFamily struct {
	id, topic, headers string
	checks             []milestoneSpec
}

type standardSection struct {
	label, reference string
	families         []standardFamily
}

// Each later edition lists additional checks only. Common functionality
// stays in its original family, even when another language also uses it.
var standardSections = []standardSection{
	{"C17 language", "https://www.compsci.hunter.cuny.edu/~sweiss/resources/c17_draft_standard.pdf", cCoreGaps},
	{"C17 library", "https://en.cppreference.com/w/c/header.html", cLibraryGaps},
	{"C++20 language", "https://timsong-cpp.github.io/cppwp/n4861/", cppCoreGaps},
	{"C++20 library", "https://timsong-cpp.github.io/cppwp/n4861/headers", cppLibraryGaps},
	{"C23 additions", "https://en.cppreference.com/w/c/23.html", c23Gaps},
	{"C++23 additions", "https://timsong-cpp.github.io/cppwp/n4950/", cpp23Gaps},
}

func standardSpecs() []cppSurfaceSpec {
	var specs []cppSurfaceSpec
	for _, section := range standardSections {
		for _, f := range section.families {
			topic := section.label + " — " + f.topic
			if f.headers != "" {
				topic += " (" + strings.Join(strings.Fields(f.headers), ", ") + ")"
			}
			specs = append(specs, cppSurfaceSpec{ID: f.id, Layer: "low-level", CPP: topic,
				Source: "Mapping under review", Independent: true,
				Acceptance: "Verify " + f.topic + " against independent native cases for the stated edition.",
				Remaining:  "Verify the listed behavior and diagnostics on the target toolchain."})
		}
	}
	return specs
}

func standardMilestones() map[string][]milestoneSpec {
	specs := map[string][]milestoneSpec{}
	for _, section := range standardSections {
		for _, f := range section.families {
			specs[f.id] = f.checks
		}
	}
	return specs
}

// Display the old denominator alongside the additions. A later completion
// in a new family must not change the progress of the original cohort.
func writeStandardSummary(out *strings.Builder, r milestoneReport, prefix string) {
	if r.Layers["low-level"] == nil || r.Baseline != "v2-start" {
		return
	}
	groups := map[string]milestoneCounts{}
	for _, f := range r.Families {
		if f.Layer == "low-level" {
			groups[f.ID] = f.Counts
		}
	}
	out.WriteString("## Standards inventory\n\n")
	out.WriteString("The previous low-level checklist closed 139 of 233 checks, including nine additions since [version 1](../tools/coverage-report/milestones/v1-start.txt). The expanded checklist keeps all of those goals. New checks start open until evidence is reviewed. Existing support for a related operation can coexist with an open check.\n\n")
	out.WriteString("| Scope and reference | Families | Done | Open |\n| --- | ---: | ---: | ---: |\n")
	for _, section := range standardSections {
		var total, done int
		for _, f := range section.families {
			c := groups[f.id]
			total += c.Total
			done += c.Done
			delete(groups, f.id)
		}
		fmt.Fprintf(out, "| [%s](%s) · [checks](%s#%s) | %d | %d/%d | %d |\n", section.label, section.reference, prefix, section.families[0].id, len(section.families), done, total, total-done)
	}
	var total, done int
	for _, c := range groups {
		total += c.Total
		done += c.Done
	}
	fmt.Fprintf(out, "| Original low-level families | %d | %d/%d | %d |\n\n", len(groups), done, total, total-done)
	out.WriteString("C17 and C++20 are the reference editions. The 2023 rows track additional work independently of compiler mode. C cases include importing headers and linking separately compiled units. Preprocessor cases can use the native preprocessor. Unsupported or unsafe operations can require a diagnostic. Conditional facilities require target capability checks.\n\n")
	out.WriteString("Header names identify where to look for declarations. The [C++23 header tables](https://timsong-cpp.github.io/cppwp/n4950/headers) include C library wrappers. Compatibility aliases, individual overloads, optional profiles, defect reports and every paragraph of the standards have not been exhaustively audited. A header does not earn implementation credit by appearing here.\n\n")
}
