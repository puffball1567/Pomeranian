package main

import (
	"encoding/json"
	"testing"
)

func TestCPPClassMilestones(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	rows := cppClassMilestones()
	if err := validateCPPSourceMilestones(root, rows); err != nil {
		t.Fatal(err)
	}
	p := summarizeBackend("class-milestones-v1", rows)
	if p.Total != 8 || p.Supported != 3 || p.Partial != 2 || p.Unsupported != 3 || p.SupportedPercent != 37.5 || p.ReachPercent != 62.5 {
		t.Fatalf("review class milestone denominator/status change: %+v", p)
	}
	progress, err := collectCPPSourceProgress(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := formatCPPSourceProgress("json", progress)
	if err != nil {
		t.Fatal(err)
	}
	var output struct {
		Classes backendTargetProgress `json:"classMilestonesV1"`
	}
	if err := json.Unmarshal(data, &output); err != nil || output.Classes.Total != 8 || output.Classes.Supported != 3 || output.Classes.Partial != 2 || output.Classes.ReachPercent != 62.5 {
		t.Fatalf("class milestone JSON: %v %+v", err, output)
	}
	rows[0].Evidence[0].Test = "TestMissingClassEvidence"
	if err := validateCPPSourceMilestones(root, rows); err == nil {
		t.Fatal("accepted unsubstantiated class milestone")
	}
}
