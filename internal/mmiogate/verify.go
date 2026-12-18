// Package mmiogate checks the C translation unit that performs device accesses.
package mmiogate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type Input struct {
	Source, Map []byte
	Assumption  string
	Accesses    []kir.MMIOAccess
}

type obligation struct {
	File, Function, Profile, Status string
	Assumptions                     []string
	MMIOAccesses                    []accessEvidence
}

type accessEvidence struct {
	File, Source, Register, Access, Status, Operation string
	Address                                           uint64
	Width                                             int
	Value                                             *uint64
}

type report struct {
	SchemaVersion             int
	Kind, Tool, Phase, Status string
	Accepted                  bool
	Capabilities              []string
	Obligations               []obligation
	Findings                  []struct{ Code, Message string }
}

// Verify requests one configured check per generated C function and requires
// evidence of the exact volatile operation in each definition.
func Verify(ctx context.Context, checker, work, source string, flags []string, input Input) error {
	mapPath := filepath.Join(work, "register-map.json")
	if err := os.WriteFile(mapPath, input.Map, 0600); err != nil {
		return err
	}
	checks := make([]map[string]string, 0, len(input.Accesses))
	for _, access := range input.Accesses {
		checks = append(checks, map[string]string{"file": source, "function": access.Symbol, "profile": "mmio"})
	}
	project := map[string]any{
		"schemaVersion": 1, "kind": "project", "id": "pomec.mmio",
		"sources": []string{source}, "clangArgs": flags,
		"protocols": []string{mapPath}, "acceptedAssumptions": []string{input.Assumption},
		"profiles": map[string]any{"mmio": map[string]bool{"memoryAccess": true}}, "checks": checks,
	}
	data, err := json.Marshal(project)
	if err != nil {
		return err
	}
	path := filepath.Join(work, "mmio-project.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, checker, "--format=json", "--safety="+path)
	cmd.Dir = work
	out, runErr := cmd.Output()
	var result report
	if err := json.Unmarshal(out, &result); err != nil {
		return fmt.Errorf("configured Koichiro MMIO report unavailable: %w", errors.Join(runErr, err))
	}
	if runErr != nil || len(result.Findings) != 0 {
		var details []string
		for _, finding := range result.Findings {
			details = append(details, finding.Code+": "+finding.Message)
		}
		return fmt.Errorf("configured Koichiro MMIO rejected the build (%s): %s", result.Status, strings.Join(details, "; "))
	}
	return checkEvidence(result, input, source, mapPath)
}

func checkEvidence(result report, input Input, source, mapPath string) error {
	if result.SchemaVersion != 1 || result.Kind != "safety-result" || result.Tool != "koichiro" || result.Phase != "source" ||
		!result.Accepted || result.Status != "conditional" || !slices.Contains(result.Capabilities, "source-mmio-registers.c.v1") ||
		len(result.Obligations) != len(input.Accesses) || result.Findings == nil || len(result.Findings) != 0 {
		return fmt.Errorf("incomplete configured Koichiro MMIO evidence")
	}
	wanted := make(map[string]kir.MMIOAccess, len(input.Accesses))
	for _, access := range input.Accesses {
		wanted[access.Symbol] = access
	}
	for _, proof := range result.Obligations {
		access, ok := wanted[proof.Function]
		if !ok || proof.File != source || proof.Profile != "mmio" || proof.Status != "conditional" ||
			len(proof.Assumptions) != 1 || proof.Assumptions[0] != input.Assumption || len(proof.MMIOAccesses) != 1 {
			return fmt.Errorf("incomplete configured Koichiro MMIO evidence for %s", proof.Function)
		}
		event := proof.MMIOAccesses[0]
		operation := ""
		if access.Mode == "write" {
			operation = "="
		}
		valueMatches := event.Value == nil && access.StoreValue == nil || event.Value != nil && access.StoreValue != nil && *event.Value == *access.StoreValue
		if event.File != source || event.Source != mapPath || event.Register == "" || event.Status != "verified" ||
			event.Address != access.Address || event.Width != access.Width || event.Access != access.Mode || event.Operation != operation || !valueMatches {
			return fmt.Errorf("configured Koichiro MMIO evidence does not match %s", proof.Function)
		}
		delete(wanted, proof.Function)
	}
	return nil
}
