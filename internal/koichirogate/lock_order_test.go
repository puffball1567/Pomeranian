package koichirogate

import (
	"path/filepath"
	"testing"

	"github.com/puffball1567/pomeranian/internal/koichirochecks"
)

func TestLockOrdersRequireExactAdvisories(t *testing.T) {
	order := koichirochecks.LockOrder{First: "one", Second: "two"}
	path := filepath.Join(t.TempDir(), "checked.cpp")
	source := "int example();\n" + order.Directive() + "\n"
	notice := Finding{
		File: path, Line: 2, Code: "LOCK_ORDER", Severity: "advisory",
		Message: "advisory: acquire 'one' before 'two'. Reviewer: verify no path acquires them in the reverse order (deadlock risk).",
	}
	violation := Finding{File: path, Line: 1, Code: "LOCK_ORDER_VIOLATION", Severity: "error"}
	remaining, err := ValidateLockOrderFindings(path, source, []koichirochecks.LockOrder{order}, []Finding{notice, violation})
	if err != nil || len(remaining) != 1 || remaining[0] != violation {
		t.Fatalf("expected only the advisory to be consumed: %v %v", remaining, err)
	}
	wrongLine, wrongSeverity := notice, notice
	wrongLine.Line++
	wrongSeverity.Severity = "error"
	for name, findings := range map[string][]Finding{
		"missing": nil, "duplicate": {notice, notice}, "misplaced": {wrongLine}, "error": {wrongSeverity},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ValidateLockOrderFindings(path, source, []koichirochecks.LockOrder{order}, findings); err == nil {
				t.Fatal("accepted invalid lock order advisory")
			}
		})
	}
}
