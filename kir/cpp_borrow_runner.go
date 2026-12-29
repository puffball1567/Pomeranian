package kir

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func readCPPVerificationLimited(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("Koichiro input exceeds size limit")
	}
	return data, nil
}

type cppVerificationBuffer struct {
	buffer bytes.Buffer
	limit  int
}

func (b *cppVerificationBuffer) Len() int       { return b.buffer.Len() }
func (b *cppVerificationBuffer) Bytes() []byte  { return b.buffer.Bytes() }
func (b *cppVerificationBuffer) String() string { return b.buffer.String() }

func (b *cppVerificationBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, fmt.Errorf("Koichiro report exceeds size limit")
	}
	return b.buffer.Write(p)
}

func verifyCPPBorrowHeader(ctx context.Context, header []byte, functions []Function, tool string) ([]byte, []byte, error) {
	dir, err := os.MkdirTemp("", "kir-cpp-contract-*")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "checked.cpp")
	database := filepath.Join(dir, "compile_commands.json")
	// The implementation must be the primary translation unit: an included
	// header's declarations alone do not establish a verified implementation.
	var source strings.Builder
	source.Write(header)
	source.WriteString("\n#include <cstdint>\n#include <cstddef>\n#include <type_traits>\n")
	for i, f := range functions {
		nativeResult := cppType(f.Result)
		if f.CPPReturnsInto != "" {
			nativeResult = cppReturnsIntoNativeType(f)
		}
		fmt.Fprintf(&source, "using kir_checked_signature_%d = %s (*)(%s) noexcept;\nstatic_assert(std::is_same_v<decltype(&%s), kir_checked_signature_%d>, \"Koichiro import signature/noexcept mismatch\");\n", i, nativeResult, strings.Join(cppBorrowNativeTypes(f), ", "), f.ForeignCPP.Symbol, i)
	}
	if err = os.WriteFile(path, []byte(source.String()), 0600); err != nil {
		return nil, nil, err
	}
	if err = os.WriteFile(database, []byte("[]"), 0600); err != nil {
		return nil, nil, err
	}
	run := func(mode, input string, wantExit int) ([]byte, error) {
		args := []string{mode, "--compile-commands=" + database, input, "--", "-std=c++20"}
		if hasCPPLocks(functions) {
			args = append(args, "-pthread")
		}
		cmd := exec.CommandContext(ctx, tool, args...)
		out := cppVerificationBuffer{limit: 4 * 1024 * 1024}
		diagnostic := cppVerificationBuffer{limit: 1024 * 1024}
		cmd.Stdout = &out
		cmd.Stderr = &diagnostic
		if err := cmd.Run(); err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != wantExit {
				return nil, fmt.Errorf("Koichiro %s failed: %w: %s %s", mode, err, diagnostic.String(), out.String())
			}
		} else if wantExit != 0 {
			return nil, fmt.Errorf("Koichiro did not reject static control %s", filepath.Base(input))
		}
		return out.Bytes(), nil
	}
	runControl := func(name, source string, validate func([]byte, string) error) error {
		control := filepath.Join(dir, name)
		if err := os.WriteFile(control, []byte(source), 0600); err != nil {
			return err
		}
		data, err := run("--format=json", control, 1)
		if err != nil {
			return err
		}
		return validate(data, control)
	}
	if hasCPPUnique(functions) {
		if err := runControl("unique-control.cpp", cppUniqueControl, validateCPPUniqueControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPReturnsInto(functions) {
		if err := runControl("returns-into-control.cpp", cppReturnsIntoControl, validateCPPReturnsIntoControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPPointerNullability(functions) {
		if err := runControl("nullability-control.cpp", cppNullabilityControl, validateCPPNullabilityControl); err != nil {
			return nil, nil, err
		}
	}
	checked, err := run("--format=json", path, 0)
	if err != nil {
		return nil, nil, err
	}
	if err = validateCPPBorrowCheck(checked, functions, path, source.String()); err != nil {
		return nil, nil, err
	}
	if hasCPPCountedBy(functions) {
		if err = validateCPPCountedByScope(checked, path); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPReturnsInto(functions) {
		if err = validateCPPNativeAxis(checked, path, "@returns_into", "references"); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPList(functions) {
		if err = validateCPPNativeAxis(checked, path, "@list", "ownership"); err != nil {
			return nil, nil, err
		}
		if err = verifyCPPListControls(source.String(), functions, runControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPLocks(functions) {
		if err = validateCPPNativeAxis(checked, path, "Koichiro lock contracts", "locks"); err != nil {
			return nil, nil, err
		}
		checkShared := func(code string) error {
			probe := filepath.Join(dir, "locks-shared.cpp")
			if err := os.WriteFile(probe, []byte(code), 0600); err != nil {
				return err
			}
			report, err := run("--format=json", probe, 0)
			if err != nil {
				return err
			}
			if err := validateCPPBorrowCheck(report, functions, probe, code); err != nil {
				return err
			}
			return validateCPPNativeAxis(report, probe, "@guarded_by", "locks")
		}
		if err = verifyCPPLockControls(source.String(), functions, checkShared, runControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPJump(functions) {
		if err = validateCPPNativeAxis(checked, path, "@longjmps", "ownership"); err != nil {
			return nil, nil, err
		}
		if err = verifyCPPJumpControls(source.String(), functions, runControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPRealloc(functions) {
		if err = validateCPPNativeAxis(checked, path, "@realloc", "ownership"); err != nil {
			return nil, nil, err
		}
		if err = verifyCPPReallocControls(source.String(), functions, runControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPDistinct(functions) {
		if err = validateCPPNativeAxis(checked, path, "@distinct", "ownership"); err != nil {
			return nil, nil, err
		}
		if err = verifyCPPDistinctControls(source.String(), functions, runControl); err != nil {
			return nil, nil, err
		}
	}
	if contracts := cppRefcountContracts(functions); len(contracts) != 0 {
		if err = validateCPPNativeAxis(checked, path, "@refcounted", "ownership"); err != nil {
			return nil, nil, err
		}
		if err = verifyCPPRefcountControls(source.String(), contracts, runControl); err != nil {
			return nil, nil, err
		}
	}
	if hasCPPUnsafeReview(functions) {
		if err = validateCPPNativeAxis(checked, path, "@unsafe release review", "ownership"); err != nil {
			return nil, nil, err
		}
		if err = verifyCPPUnsafeReview(source.String(), dir, functions, run, runControl); err != nil {
			return nil, nil, err
		}
	}
	contracts, err := run("--emit-contracts", path, 0)
	if err != nil {
		return nil, nil, err
	}
	if err = validateCPPBorrowContracts(contracts, functions, path); err != nil {
		return nil, nil, err
	}
	return checked, contracts, nil
}

func validateCPPBorrowCheck(data []byte, functions []Function, path, source string) error {
	var r struct {
		Version  int
		Tool     string
		Findings []koichirogate.Finding
		Coverage *struct {
			MemoryFunctions, Verified, Adopted, Red int
			TrustedFrontier, UnsafeVouches          []json.RawMessage
			Flows                                   []struct {
				Entry    string
				Verified bool
				Blockers []json.RawMessage
			}
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return fmt.Errorf("invalid Koichiro check report: %w", err)
	}
	c := r.Coverage
	remaining, err := koichirogate.ValidateLockFindings(path, source, cppLockOrders(functions), cppLockRequirements(functions), r.Findings)
	if err != nil {
		return err
	}
	if r.Version != 1 || r.Tool != "koichiro" || r.Findings == nil || len(remaining) != 0 || c == nil || c.MemoryFunctions < 1 || c.Verified != c.MemoryFunctions || c.Adopted != c.MemoryFunctions || c.Red != 0 || c.TrustedFrontier == nil || len(c.TrustedFrontier) != 0 || c.UnsafeVouches == nil || len(c.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro borrow check requires fully verified memory coverage without findings, trust residue or unsafe vouches")
	}
	for _, f := range functions {
		symbols := []string{f.ForeignCPP.Symbol}
		if f.CPPDistinct != nil {
			symbols = append(symbols, f.CPPDistinct.Helper)
		}
		for _, symbol := range symbols {
			matches := 0
			for _, flow := range c.Flows {
				if flow.Entry == symbol && flow.Verified && flow.Blockers != nil && len(flow.Blockers) == 0 {
					matches++
				}
			}
			if matches != 1 {
				return fmt.Errorf("Koichiro borrow check lacks one verified flow for %s", symbol)
			}
		}
	}
	return nil
}

func validateCPPBorrowContracts(data []byte, functions []Function, path string) error {
	var r struct {
		Version    int
		Tool, Kind string
		Contracts  []struct {
			Function, Effect, Param, File, DeclaredBy, Status string
			ImplementationSeen                                bool
		}
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return fmt.Errorf("invalid Koichiro contract report: %w", err)
	}
	if r.Version != 1 || r.Tool != "koichiro" || r.Kind != "contract-set" || r.Contracts == nil {
		return fmt.Errorf("invalid Koichiro contract-set envelope")
	}
	checkBorrow := func(name, symbol, parameter string) error {
		matches := 0
		for _, c := range r.Contracts {
			if c.Function == symbol && c.Effect == "@borrows" && c.Param == parameter && c.ImplementationSeen && c.DeclaredBy == "inline" && c.Status == "verified" && filepath.Clean(c.File) == path {
				matches++
			}
		}
		if matches != 1 {
			return fmt.Errorf("Koichiro import %s lacks one verified implementation borrow contract for %s", name, parameter)
		}
		return nil
	}
	for _, f := range functions {
		if err := checkBorrow(f.Name, f.ForeignCPP.Symbol, f.ForeignCPP.BorrowParameter); err != nil {
			return err
		}
		if contract := f.CPPDistinct; contract != nil {
			for _, parameter := range []string{contract.First, contract.Second} {
				if err := checkBorrow(contract.Helper, contract.Helper, parameter); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
