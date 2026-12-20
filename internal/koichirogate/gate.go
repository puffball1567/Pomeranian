package koichirogate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// FrontendTimeout covers a single report for the complete frontend inventory.
// Individual generated programs retain their own shorter verification budgets.
const FrontendTimeout = 30 * time.Minute

type Options struct {
	Tool              string
	Files             []string
	ClangFlags        []string
	CompileCommands   string
	WorkDir           string
	Checks            koichirochecks.Set
	ReviewNotes       []string
	LockOrders        []koichirochecks.LockOrder
	LockRequirements  []koichirochecks.LockRequirement
	ReallocCount      int
	UnsafeReviewCount int
	ReviewLog         io.Writer
	Progress          func(string)
	MoveContracts     int
	OwnsContracts     int
	OverlayContracts  int
	ContractPackages  []koichirochecks.ContractPackage
	BoxCopy           bool
	BoxMem            bool
	BoxAllocator      bool
	FreesParameters   int
	BoxAdoptionIDs    []string
	BoxFinallyIDs     []string
	BoxEscapeIDs      []string
	BoxMove           bool
	BoxRAII           bool
	CallTargetSets    int
	BackwardLoops     int
	TerminalPaths     int
	VariantPayloads   []string
	ArrayArenas       []koichirochecks.ArenaUse
}

func check(ctx context.Context, o Options, files []string) (Report, error) {
	args := []string{"--format=json"}
	if o.CompileCommands != "" {
		args = append(args, "--compile-commands="+o.CompileCommands)
	}
	args = append(args, files...)
	args = append(args, "--")
	args = append(args, o.ClangFlags...)
	out, err := exec.CommandContext(ctx, o.Tool, args...).Output()
	if ctx.Err() != nil {
		return Report{}, fmt.Errorf("koichiro deadline: %w", ctx.Err())
	}
	var report Report
	if parseErr := json.Unmarshal(out, &report); parseErr != nil {
		return report, fmt.Errorf("koichiro did not return JSON: %v (%v)", parseErr, err)
	}
	if report.Version != 1 || report.Tool != "koichiro" || report.Findings == nil ||
		report.Coverage.Red == nil || *report.Coverage.Red < 0 || report.Coverage.UnsafeVouches == nil {
		return report, fmt.Errorf("invalid koichiro report envelope")
	}
	return report, err
}

// Verify never compiles or executes the deliberately invalid positive control.
// Both the source builder and frontend tests use this same gate.
func Verify(ctx context.Context, o Options) (string, error) {
	if o.Tool == "" {
		return "", fmt.Errorf("a Koichiro release executable is required before C++ compilation")
	}
	if len(o.Files) == 0 {
		return "", fmt.Errorf("implementation files missing")
	}
	if o.ReallocCount != 0 || o.UnsafeReviewCount != 0 {
		unvouched, err := unvouchedImplementation(o.Files, o.ReallocCount, o.UnsafeReviewCount)
		if err != nil {
			return "", err
		}
		defer os.Remove(unvouched)
		if o.CompileCommands != "" {
			path, err := compileCommandAlias(o.CompileCommands, o.Files[0], unvouched)
			if err != nil {
				return "", err
			}
			defer os.Remove(path)
			o.CompileCommands = path
		}
		o.Files = []string{unvouched}
	}
	path := filepath.Join(o.WorkDir, "koichiro-positive.cpp")
	source, required := positiveControls(o.Checks)
	if o.MoveContracts > 0 || o.BoxMove || o.BoxRAII {
		source = append(source, moveContractControl...)
		required = append(required, staticControl{code: "USE_AFTER_MOVE", symbol: "gateMovedBox"})
	}
	if o.OverlayContracts > 0 {
		source = append(source, overlayContractControl...)
		required = append(required, staticControl{code: "USE_AFTER_MOVE", symbol: "gateOverlayMoved"})
	}
	if o.OwnsContracts > 0 {
		source = append(source, ownedResultControl...)
		required = append(required, staticControl{code: "USE_AFTER_MOVE", symbol: "gateReturnedBox"})
	}
	if o.BoxCopy {
		source = append(source, boxCopyControl...)
		required = append(required, staticControl{code: "LEAK", symbol: "gate_box_copy"})
	}
	if o.BoxMem {
		source = append(source, boxMemControl...)
		required = append(required, staticControl{code: "LEAK", symbol: "gate_box_allocation"})
	}
	if o.BoxMove {
		source = append(source, boxMoveControl...)
		required = append(required, staticControl{code: "DOUBLE_MOVE", symbol: "gateMovedPointer"})
	}
	if o.BoxRAII {
		source = append(source, boxRAIIControl...)
		required = append(required, staticControl{code: "LEAK", symbol: "gate_raii_payload"})
	}
	if o.MoveContracts > 0 || o.OwnsContracts > 0 || o.BoxCopy || o.BoxMem || o.BoxMove || o.BoxRAII {
		source = (o.Checks &^ koichirochecks.Mandatory).Annotate(append(source, ImplementationOptIns...))
	}
	if err := os.WriteFile(path, source, 0600); err != nil {
		return "", err
	}
	if o.Progress != nil {
		o.Progress("Validating static controls")
	}
	control, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return "", fmt.Errorf("koichiro failed to reject static controls: %v", err)
	}
	if _, err = validateScope([]string{path}, control.Scope, o.Checks); err != nil {
		return "", err
	}
	for _, expectation := range required {
		if !slices.ContainsFunc(control.Findings, func(f Finding) bool {
			return f.Code == expectation.code &&
				(expectation.symbol == "" || strings.Contains(f.Message, "'"+expectation.symbol+"'"))
		}) {
			return "", fmt.Errorf("koichiro static control did not detect %s (%s)", expectation.code, expectation.symbol)
		}
	}
	if len(control.Coverage.UnsafeVouches) != 0 {
		return "", fmt.Errorf("koichiro positive control contains unsafe vouches")
	}
	reviews, err := locateReviewNotes(o.Files, o.ReviewNotes)
	if err != nil {
		return "", err
	}
	if o.Progress != nil {
		o.Progress(fmt.Sprintf("Analyzing %d translation units", len(o.Files)))
	}
	result, err := check(ctx, o, o.Files)
	if err == nil {
		if o.Progress != nil {
			o.Progress("Validating the analysis report")
		}
		var remaining []Finding
		remaining, err = lockFindings(o.Files, o.LockOrders, o.LockRequirements, result.Findings)
		if err == nil {
			err = validateReviewFindings(reviews, remaining)
		}
	}
	if err != nil || len(result.Coverage.UnsafeVouches) != 0 {
		return "", fmt.Errorf("koichiro findings/unchecked overrides: %v; findings=%+v %s", err, result.Findings, unsafeVouchSummary(result.Coverage.UnsafeVouches))
	}
	if *result.Coverage.Red != 0 {
		return "", fmt.Errorf("koichiro reported Red for %d memory functions", *result.Coverage.Red)
	}
	if err := verifyContractPackages(o, result.Coverage.ContractPackages); err != nil {
		return "", err
	}
	scope, err := validateScope(o.Files, result.Scope, o.Checks)
	if err != nil {
		return "", err
	}
	if o.MoveContracts > 0 || o.OwnsContracts > 0 || o.BoxAllocator || o.FreesParameters > 0 ||
		len(o.BoxAdoptionIDs) != 0 || len(o.BoxEscapeIDs) != 0 {
		if err := verifyOwnershipContracts(ctx, o); err != nil {
			return "", err
		}
	}
	if o.BoxAllocator {
		if err := requireVerifiedFlows(result.Coverage, "@allocator", "kir_box_family_allocate", "kir_checked_box_family"); err != nil {
			return "", err
		}
		if err := verifyBoxAllocatorPair(ctx, o); err != nil {
			return "", err
		}
	}
	if o.FreesParameters > 0 {
		if err := requireVerifiedFlows(result.Coverage, "@frees", "kir_release_box_payload", "kir_release_checked", "~kir_box_release_guard<T>"); err != nil {
			return "", err
		}
		if err := verifyBoxFreesControl(ctx, o); err != nil {
			return "", err
		}
	}
	if len(o.BoxAdoptionIDs) != 0 {
		if err := verifyBoxAdoptions(ctx, o, result.Coverage); err != nil {
			return "", err
		}
	}
	if len(o.BoxFinallyIDs) != 0 {
		if err := verifyBoxFinally(ctx, o, result.Coverage); err != nil {
			return "", err
		}
	}
	if len(o.BoxEscapeIDs) != 0 {
		if err := verifyBoxEscapes(ctx, o, result.Coverage); err != nil {
			return "", err
		}
	}
	if o.BoxCopy {
		if err := requireVerifiedFlows(result.Coverage, "@copy", "kir_copy_box_payload", "kir_checked_box_copy"); err != nil {
			return "", err
		}
	}
	if o.BoxMem {
		if err := requireVerifiedFlows(result.Coverage, "@mem", "kir_allocate_box_payload", "kir_checked_box_allocate"); err != nil {
			return "", err
		}
	}
	if o.BoxRAII {
		if err := requireVerifiedFlows(result.Coverage, "@raii", "kir_owned_scalar<T>"); err != nil {
			return "", err
		}
	}
	if o.CallTargetSets > 0 {
		if err := verifyCallTargetSets(ctx, o); err != nil {
			return "", err
		}
	}
	if o.BackwardLoops > 0 {
		if err := verifyBackwardLoopControl(ctx, o); err != nil {
			return "", err
		}
	}
	if o.TerminalPaths > 0 {
		if err := verifyTerminalPaths(ctx, o); err != nil {
			return "", err
		}
	}
	if len(o.VariantPayloads) != 0 {
		if err := verifyVariantControl(ctx, o); err != nil {
			return "", err
		}
	}
	if len(o.ArrayArenas) != 0 {
		if err := verifyArrayArenas(ctx, o, result.Coverage); err != nil {
			return "", err
		}
	}
	if o.ReviewLog != nil {
		for _, finding := range result.Findings {
			if _, err := fmt.Fprintf(o.ReviewLog, "Koichiro %s at generated C++ line %d %s\n",
				finding.Code, finding.Line, finding.Message); err != nil {
				return "", err
			}
		}
	}
	return fmt.Sprintf("koichiro positive control passed; %d translation units: memoryFunctions=%d verified=%d red=0; %s", len(o.Files), result.Coverage.MemoryFunctions, result.Coverage.Verified, scope), nil
}
