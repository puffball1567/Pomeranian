package koichirogate

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"regexp"
	"strings"
)

func validateLockRequirementFindings(path, source string, requirements []koichirochecks.LockRequirement, findings []Finding) ([]Finding, error) {
	if len(requirements) == 0 {
		return findings, nil
	}
	lines := strings.Split(source, "\n")
	expected := make(map[int]string, len(requirements))
	for _, requirement := range requirements {
		signature := regexp.MustCompile(`^\s*inline\b[^()]*\b` + regexp.QuoteMeta(requirement.Helper) + `\s*\(`)
		found := 0
		for i, line := range lines {
			definition, ok := strings.CutPrefix(strings.TrimSpace(line), requirement.Directive())
			if ok && signature.MatchString(definition) {
				expected[i+1] = "advisory: callers must already hold '" + requirement.Lock +
					"' when calling this. Reviewer: verify every call site holds it."
				found++
			}
		}
		if found != 1 {
			return nil, fmt.Errorf("generated C++ requires one @requires_lock definition of %s", requirement.Helper)
		}
	}
	return validateLockAdvisories(path, "REQUIRES_LOCK", expected, findings)
}
