package koichirogate

import (
	"context"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type arrayArenaBuilder struct {
	name, allocate, payload string
}

func requestedArenaBuilders(code string, uses []koichirochecks.ArenaUse, coverage Coverage) ([]arrayArenaBuilder, error) {
	var builders []arrayArenaBuilder
	for _, use := range uses {
		id := use.Payload
		if err := requireVerifiedFlows(coverage, "@arena", "kir_create_array_region_"+id); err != nil {
			return nil, err
		}
		if use.Direct {
			builders = append(builders, arrayArenaBuilder{"kir_build_array_region_" + id, "kir_slot_array_region_" + id, id})
		}
		if use.Wrapped {
			allocator := "kir_borrow_array_region_" + id
			found := false
			lines := strings.Split(code, "\n")
			for i, line := range lines {
				if i+2 < len(lines) && line == "// @arena_alloc(region)" &&
					strings.Contains(lines[i+1], "* "+allocator+"(") &&
					lines[i+2] == "  return kir_slot_array_region_"+id+"(region);" {
					found = true
				}
			}
			if !found {
				return nil, fmt.Errorf("generated C++ is missing the @arena_alloc contract for %s", id)
			}
			builders = append(builders, arrayArenaBuilder{"kir_build_borrowed_array_region_" + id, allocator, id})
		}
	}
	return builders, nil
}

func verifyArrayArenas(ctx context.Context, o Options, coverage Coverage) error {
	if len(o.Files) != 1 {
		return fmt.Errorf("Koichiro arena checks require one generated C++ implementation")
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	builders, err := requestedArenaBuilders(string(data), o.ArrayArenas, coverage)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	unreleased := strings.Split(string(data), "\n")
	expired := strings.Split(string(data), "\n")
	leakLines, expiredLines := map[int]string{}, map[int]string{}
	for _, builder := range builders {
		if err := requireVerifiedFlows(coverage, "@arena", builder.name); err != nil {
			return err
		}
		found := false
		for i, line := range lines {
			if !strings.Contains(line, " "+builder.name+"(std::initializer_list<") {
				continue
			}
			close := "  kir_end_array_region_" + builder.payload + "(region);"
			if found || i+8 >= len(lines) ||
				!strings.Contains(lines[i+2], "* region = kir_create_array_region_"+builder.payload+"(storage, input.size());") ||
				!strings.HasSuffix(lines[i+4], "* slot = "+builder.allocate+"(region);") ||
				lines[i+5] != "    *slot = value;" || lines[i+8] != close {
				return fmt.Errorf("generated C++ contains an unexpected arena builder %s", builder.name)
			}
			found = true
			leakLines[i+3] = "kir_array_region_" + builder.payload
			expiredLines[i+6] = "slot"
			unreleased[i+8] = "  (void)region;"
			expired[i+5] = "  " + close + " *slot = value;"
			expired[i+8] = "  (void)region;"
		}
		if !found {
			return fmt.Errorf("generated C++ is missing arena builder %s", builder.name)
		}
	}
	if err := verifyArrayArenaControl(ctx, o, "unreleased", "LEAK", unreleased, leakLines); err != nil {
		return err
	}
	return verifyArrayArenaControl(ctx, o, "expired", "BORROW_OUTLIVES_OWNER", expired, expiredLines)
}

// Analyze the altered source without passing it to a compiler or runner.
func verifyArrayArenaControl(ctx context.Context, o Options, name, diagnostic string, lines []string, pending map[int]string) error {
	path := filepath.Join(o.WorkDir, "koichiro-arena-"+name+".cpp")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the %s arena control: %v", name, err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, finding := range report.Findings {
		symbol := pending[finding.Line]
		if symbol != "" && finding.File == path && finding.Code == diagnostic && finding.Severity == "error" &&
			strings.Contains(finding.Message, "'"+symbol+"'") {
			delete(pending, finding.Line)
		}
	}
	if len(pending) != 0 {
		return fmt.Errorf("Koichiro omitted %d %s arena findings", len(pending), name)
	}
	return nil
}
