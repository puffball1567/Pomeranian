package cppbindings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppdefine"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// cContracts is the Koichiro vocabulary that determines ownership in an import.
type cContracts struct {
	Kind      string `json:"kind"`
	Resources []struct {
		Name        string   `json:"name"`
		Alloc       []string `json:"alloc"`
		Free        []string `json:"free"`
		ReturnsNull []string `json:"freeReturnsNull"`
	} `json:"resources"`
	Contracts []struct {
		Function string `json:"function"`
		Effect   string `json:"effect"`
		Param    string `json:"param"`
	} `json:"contracts"`
}

func cInclude(h CHeader) string {
	var out strings.Builder
	if h.Contracts != "" {
		fmt.Fprintf(&out, "#include \"%s\"\n", h.Contracts)
	}
	fmt.Fprintf(&out, "#include \"%s\"\n", h.Header)
	return out.String()
}

func koichiroCFlags(o DiscoveryOptions) ([]string, error) {
	args, err := discoveryClangArgs(o)
	if err != nil {
		return nil, err
	}
	// Keep the include, definition and target options of header discovery.
	index := slices.Index(args, "-ast-dump=json")
	return append([]string{"--", "-x", "c", "-std=c11"}, args[index+1:len(args)-1]...), nil
}

func runKoichiroC(ctx context.Context, o DiscoveryOptions, args ...string) ([]byte, error) {
	flags, err := koichiroCFlags(o)
	if err != nil {
		return nil, err
	}
	out, diagnostic := discoveryBuffer{limit: 64 * 1024 * 1024}, discoveryBuffer{limit: 64 * 1024}
	command := exec.CommandContext(ctx, o.Koichiro, append(args, flags...)...)
	command.Stdout, command.Stderr = &out, &diagnostic
	err = command.Run()
	if out.exceeded {
		return nil, fmt.Errorf("Koichiro output exceeds 64 MiB")
	}
	if err != nil && diagnostic.Len() != 0 {
		err = fmt.Errorf("%w: %s", err, diagnostic.String())
	}
	return out.Bytes(), err
}

// readCContracts asks Koichiro for the contracts visible in the header and its
// optional overlay. The compiler does not parse annotation comments itself.
func readCContracts(ctx context.Context, h CHeader, o DiscoveryOptions) (cContracts, error) {
	var result cContracts
	if o.Koichiro == "" {
		return result, fmt.Errorf("C imports require Koichiro to read ownership contracts")
	}
	dir, err := os.MkdirTemp("", "pomec-c-contracts-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(dir)
	probe := filepath.Join(dir, "contracts.c")
	if err := os.WriteFile(probe, []byte(cInclude(h)), 0600); err != nil {
		return result, err
	}
	data, err := runKoichiroC(ctx, o, "--emit-contracts", probe)
	if err != nil {
		return result, fmt.Errorf("Koichiro could not read C contracts: %w", err)
	}
	if err := json.NewDecoder(bytes.NewReader(data)).Decode(&result); err != nil || result.Kind != "contract-set" {
		return result, fmt.Errorf("Koichiro returned an invalid contract set")
	}
	return result, nil
}

// parameterEffect reports "borrow", "consume" or "" for an undeclared pointer.
func (c cContracts) parameterEffect(function string, index int, name string) (string, error) {
	effect := ""
	for _, contract := range c.Contracts {
		if contract.Function != function || contract.Param != "$"+strconv.Itoa(index+1) && (name == "" || contract.Param != name) {
			continue
		}
		next := ""
		switch contract.Effect {
		case "@borrows", "@unique":
			next = "borrow"
		case "@moves", "@frees":
			next = "consume"
		default:
			continue
		}
		if effect != "" && effect != next {
			return "", fmt.Errorf("has conflicting Koichiro ownership contracts")
		}
		effect = next
	}
	return effect, nil
}

func (c cContracts) allocates(function string) bool {
	for _, resource := range c.Resources {
		if slices.Contains(resource.Alloc, function) {
			return true
		}
	}
	return false
}

// verifyCImplementation checks the registered C sources. Every imported call
// that handles memory must be proven there, without relying on a trusted callee.
func verifyCImplementation(ctx context.Context, h CHeader, functions []string, o DiscoveryOptions) error {
	if len(h.Implementation) == 0 {
		return nil
	}
	data, runErr := runKoichiroC(ctx, o, append([]string{"--format=json"}, h.Implementation...)...)
	var report struct {
		Version  any    `json:"version"`
		Tool     string `json:"tool"`
		Findings []struct {
			File     string `json:"file"`
			Line     int    `json:"line"`
			Code     string `json:"code"`
			Severity string `json:"severity"`
			Message  string `json:"message"`
		} `json:"findings"`
		Coverage *struct {
			Flows []struct {
				Entry    string `json:"entry"`
				Verified bool   `json:"verified"`
			} `json:"flows"`
		} `json:"coverage"`
	}
	if err := json.Unmarshal(data, &report); err != nil || report.Tool != "koichiro" || report.Coverage == nil {
		return fmt.Errorf("Koichiro did not report on the C implementation: %v", runErr)
	}
	for _, finding := range report.Findings {
		if finding.Severity == "error" {
			return fmt.Errorf("C implementation %s:%d: %s [%s]", finding.File, finding.Line, finding.Message, finding.Code)
		}
	}
	if runErr != nil {
		return fmt.Errorf("Koichiro rejected the C implementation: %w", runErr)
	}
	verified := map[string]bool{}
	for _, flow := range report.Coverage.Flows {
		verified[flow.Entry] = flow.Verified
	}
	for _, function := range functions {
		if !verified[function] {
			return fmt.Errorf("C function %s is not verified by Koichiro in the registered implementation", function)
		}
	}
	return nil
}

// cHandle is a C pointer type with exactly one declared release function.
type cHandle struct{ Type, Release string }

// registerHandles derives owners from resources with both alloc and free names.
func (g *cGenerator) registerHandles() error {
	for _, resource := range g.contracts.Resources {
		releases := slices.Concat(resource.Free, resource.ReturnsNull)
		declared := slices.ContainsFunc(resource.Alloc, func(name string) bool { return len(g.index.functions[name]) != 0 })
		if !declared || len(releases) == 0 {
			continue
		}
		if len(releases) != 1 {
			return fmt.Errorf("resource %s needs exactly one release function", resource.Name)
		}
		release := releases[0]
		function, err := g.function(release)
		if err != nil {
			return fmt.Errorf("release function %s: %w", release, err)
		}
		parameters := cParameters(function)
		if len(parameters) != 1 {
			return fmt.Errorf("release function %s must take one pointer", release)
		}
		spelling := parameters[0].Type.Qual
		typ, err := g.index.resolve(spelling)
		if err != nil || typ.stars != 1 || typ.constant || !strings.HasPrefix(typ.base, "struct ") {
			return fmt.Errorf("release function %s must take a mutable struct pointer", release)
		}
		words := strings.Fields(strings.ReplaceAll(spelling, "*", " "))
		words = slices.DeleteFunc(words, func(word string) bool { return word == "struct" || word == "const" })
		if len(words) != 1 || !cppdefine.IsIdentifier(words[0]) {
			return fmt.Errorf("release function %s has an unsupported handle type", release)
		}
		if previous, ok := g.handles[typ]; ok {
			return fmt.Errorf("%s and %s both release %s", previous.Release, release, words[0])
		}
		g.handles[typ] = cHandle{words[0], release}
	}
	for _, function := range g.config.Functions {
		if _, ok := g.index.functions[function.Name]; !ok {
			return fmt.Errorf("cHeaders describes %s, but the header does not declare it", function.Name)
		}
	}
	return nil
}
