package kir

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/koichirochecks"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type CPPVerificationOptions struct{ Koichiro, IncludeRoot string }

// VerifyCPPImports explicitly performs IO. Ordinary Validate/Emit remain pure
// and reject unresolved obligations. No saved report is used as authority.
func VerifyCPPImports(ctx context.Context, m Module, o CPPVerificationOptions) (Module, error) {
	if err := ctx.Err(); err != nil {
		return Module{}, err
	}
	needed := false
	for _, f := range m.Functions {
		needed = needed || f.RequireKoichiro
	}
	if !needed {
		return m, nil
	}
	m = InferOwnership(m)
	plain := m
	plain.Functions = append([]Function(nil), m.Functions...)
	groups := map[string][]int{}
	for i, f := range m.Functions {
		if !f.RequireKoichiro {
			continue
		}
		if err := validateCPPBorrowProfile(f); err != nil {
			return Module{}, err
		}
		groups[f.ForeignCPP.Header] = append(groups[f.ForeignCPP.Header], i)
		plain.Functions[i].RequireKoichiro = false
		plain.Functions[i].CPPCountedBy = nil
		plain.Functions[i].CPPUnique = ""
		plain.Functions[i].CPPReturnsInto = ""
		plain.Functions[i].CPPNonnull = ""
		plain.Functions[i].CPPNullable = false
		plain.Functions[i].CPPList = nil
		plain.Functions[i].CPPLocks = nil
		plain.Functions[i].CPPJump = nil
		plain.Functions[i].CPPRealloc = nil
		plain.Functions[i].CPPDistinct = nil
		plain.Functions[i].CPPRefcounted = nil
		plain.Functions[i].CPPUnsafeRelease = ""
		plain.Functions[i].koichiroBorrow = nil
	}
	if len(groups) == 0 {
		return m, nil
	}
	if err := Validate(plain); err != nil {
		return Module{}, err
	}
	if err := validateCPPNativeAnnotationBindings(m.Functions); err != nil {
		return Module{}, err
	}
	if err := validateCPPListBindings(m.Functions); err != nil {
		return Module{}, err
	}
	if err := validateCPPLockBindings(m.Functions); err != nil {
		return Module{}, err
	}
	if err := validateCPPJumpBindings(m.Functions); err != nil {
		return Module{}, err
	}
	if err := validateCPPDistinctBindings(m.Functions); err != nil {
		return Module{}, err
	}
	if err := validateCPPRefcountBindings(m.Functions); err != nil {
		return Module{}, err
	}
	if o.Koichiro == "" || o.IncludeRoot == "" {
		return Module{}, fmt.Errorf("@koichiro imports require an explicit Koichiro executable and binding include root")
	}
	if m.PointerBits != 0 || m.DataModel != "" {
		return Module{}, fmt.Errorf("Koichiro imports do not yet support explicit cross-target contracts")
	}
	root, err := filepath.Abs(o.IncludeRoot)
	if err != nil {
		return Module{}, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return Module{}, err
	}
	toolPath, err := exec.LookPath(o.Koichiro)
	if err != nil {
		return Module{}, fmt.Errorf("Koichiro executable: %w", err)
	}
	o.Koichiro, err = filepath.Abs(toolPath)
	if err != nil {
		return Module{}, err
	}
	tool, err := readCPPVerificationFile(o.Koichiro, 64*1024*1024)
	if err != nil {
		return Module{}, fmt.Errorf("Koichiro executable: %w", err)
	}
	toolHash := cppVerificationHash(tool)
	var headers []string
	for h := range groups {
		headers = append(headers, h)
	}
	sort.Strings(headers)
	totalBytes := 0
	for _, header := range headers {
		path, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(header)))
		if err != nil {
			return Module{}, err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return Module{}, fmt.Errorf("Koichiro header escapes binding root")
		}
		data, err := readCPPVerificationHeader(path)
		if err != nil {
			return Module{}, err
		}
		totalBytes += len(data)
		if totalBytes > 8*1024*1024 {
			return Module{}, fmt.Errorf("verified headers exceed 8 MiB")
		}
		var functions []Function
		for _, i := range groups[header] {
			functions = append(functions, m.Functions[i])
		}
		snapshot, err := cppBorrowHeaderSnapshot(data, functions)
		if err != nil {
			return Module{}, err
		}
		checkedSource := data
		if hasCPPNativeAnnotations(functions) {
			snapshot, err = cppNativeAnnotationSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			checkedSource = []byte(snapshot)
		}
		if hasCPPList(functions) {
			snapshot, err = cppListSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			checkedSource = []byte(snapshot)
		}
		if hasCPPLocks(functions) {
			snapshot, err = cppLockSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			checkedSource = []byte(snapshot)
		}
		if hasCPPJump(functions) {
			snapshot, err = cppJumpSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			checkedSource = []byte(snapshot)
		}
		if hasCPPDistinct(functions) {
			snapshot, err = cppDistinctSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			checkedSource = []byte(snapshot)
		}
		if contracts := cppRefcountContracts(functions); len(contracts) != 0 {
			snapshot, err = cppRefcountSnapshot(snapshot, contracts)
			if err != nil {
				return Module{}, err
			}
			checkedSource = []byte(snapshot)
		}
		if hasCPPRealloc(functions) {
			snapshot, err = cppReallocSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			unvouched, _ := koichirochecks.UnvouchRealloc(snapshot)
			checkedSource = []byte(unvouched)
		}
		if hasCPPUnsafeReview(functions) {
			snapshot, err = cppUnsafeReviewSnapshot(snapshot, functions)
			if err != nil {
				return Module{}, err
			}
			unvouched, _ := koichirochecks.UnvouchUnsafeReview(snapshot)
			if hasCPPRealloc(functions) {
				unvouched, _ = koichirochecks.UnvouchRealloc(unvouched)
			}
			checkedSource = []byte(unvouched)
		}
		check, contracts, err := verifyCPPBorrowHeader(ctx, checkedSource, functions, o.Koichiro)
		if err != nil {
			return Module{}, err
		}
		var counts struct {
			Coverage struct{ MemoryFunctions, Verified int }
		}
		if err = json.Unmarshal(check, &counts); err != nil {
			return Module{}, err
		}
		after, err := readCPPVerificationHeader(path)
		if err != nil || cppVerificationHash(after) != cppVerificationHash(data) {
			return Module{}, fmt.Errorf("Koichiro header changed during verification")
		}
		for _, i := range groups[header] {
			f := &m.Functions[i]
			f.koichiroBorrow = &cppBorrowProof{
				binding: cppBorrowBinding(*f), snapshot: snapshot,
				evidence: CPPBorrowEvidence{
					MemoryFunctions: counts.Coverage.MemoryFunctions, VerifiedFunctions: counts.Coverage.Verified,
					Profile: "koichiro-borrow.v1", Symbol: f.ForeignCPP.Symbol, Parameter: f.ForeignCPP.BorrowParameter,
					Header: header, HeaderSHA256: cppVerificationHash(data), KoichiroSHA256: toolHash,
					CheckSHA256: cppVerificationHash(check), ContractsSHA256: cppVerificationHash(contracts),
				},
			}
			if f.CPPCountedBy != nil {
				f.koichiroBorrow.evidence.CountParameter = f.CPPCountedBy.Count
			}
			f.koichiroBorrow.evidence.UniqueParameter = f.CPPUnique
			f.koichiroBorrow.evidence.ReturnsInto = f.CPPReturnsInto
			f.koichiroBorrow.evidence.NonnullParameter = f.CPPNonnull
			f.koichiroBorrow.evidence.NullableResult = f.CPPNullable
			if f.CPPList != nil {
				list := *f.CPPList
				f.koichiroBorrow.evidence.List = &list
			}
			if f.CPPRefcounted != nil {
				contract := *f.CPPRefcounted
				f.koichiroBorrow.evidence.Refcounted = &contract
			}
			if f.hasCPPNativeAnnotation() || f.CPPList != nil || f.CPPLocks != nil || f.CPPJump != nil ||
				f.CPPRealloc != nil || f.CPPDistinct != nil || f.CPPRefcounted != nil || f.CPPUnsafeRelease != "" {
				f.koichiroBorrow.evidence.SnapshotSHA256 = cppVerificationHash(checkedSource)
			}
		}
	}
	after, err := readCPPVerificationFile(o.Koichiro, 64*1024*1024)
	if err != nil || cppVerificationHash(after) != toolHash {
		return Module{}, fmt.Errorf("Koichiro executable changed during verification")
	}
	if err := Validate(m); err != nil {
		return Module{}, err
	}
	return m, nil
}

func readCPPVerificationHeader(path string) ([]byte, error) {
	return readCPPVerificationFile(path, 1024*1024)
}

func readCPPVerificationFile(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("Koichiro input requires a regular file of at most %d bytes", limit)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("Koichiro input requires a regular file of at most %d bytes", limit)
	}
	return readCPPVerificationLimited(f, limit)
}
