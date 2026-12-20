package cppbindings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Filter before dumping JSON so unrelated standard-library definitions do not
// consume the AST budget. All queries share one deadline and byte budget.
// Return the final index directly. Serializing the decoded nodes would expand
// absent fields and count those synthetic bytes against the input limit.
func queryDiscoveryDeclarations(ctx context.Context, p DiscoveryPlan, o DiscoveryOptions, args []string, cancel context.CancelFunc) (discoveryIndex, error) {
	root := discoveryNode{Kind: "TranslationUnitDecl"}
	remaining := MaxDiscoveryASTBytes
	query := func(filter string) ([]discoveryNode, error) {
		return filteredDiscoveryAST(ctx, cancel, o.Clang, args, p.Header, filter, &remaining)
	}
	probes, err := query(discoveryProbe)
	if err != nil {
		return discoveryIndex{}, err
	}
	for _, n := range probes {
		if n.Kind == "NamespaceDecl" && n.Name == discoveryProbe {
			root.Inner = append(root.Inner, n)
		}
	}
	seen := map[string]bool{}
	for _, s := range p.Functions {
		top := strings.Split(s.Symbol, "::")[0]
		if seen[top] {
			continue
		}
		seen[top] = true
		nodes, err := query(top)
		if err != nil {
			return discoveryIndex{}, err
		}
		selected, err := discoveryTopLevel(nodes, top)
		if err != nil {
			return discoveryIndex{}, err
		}
		global := false
		for _, n := range selected {
			global = global || n.Kind == "FunctionDecl"
		}
		if global {
			c, err := queryDiscoveryCLinkage(ctx, p, o, args, top)
			if err != nil {
				return discoveryIndex{}, err
			}
			if c {
				for i := range selected {
					if selected[i].Kind == "FunctionDecl" {
						selected[i].Language = "C"
					}
				}
			}
		}
		root.Inner = append(root.Inner, selected...)
	}
	probedEnums := make(map[string]bool)
	for round := 0; round < 4; round++ {
		x, err := indexDiscoveryRoot(root)
		if err != nil {
			return discoveryIndex{}, err
		}
		var exposedTypes []string
		if round == 0 {
			resolvedOwners, err := queryNamespaceClassOwners(ctx, cancel, p, o, args, x, &root, seen, &remaining)
			if err != nil {
				return discoveryIndex{}, err
			}
			if resolvedOwners {
				x, err = indexDiscoveryRoot(root)
				if err != nil {
					return discoveryIndex{}, err
				}
			}
			functions, typeNames, err := queryNamespaceUsingDeclarations(ctx, cancel, p, o, args, x, &remaining)
			if err != nil {
				return discoveryIndex{}, err
			}
			exposedTypes = typeNames
			if len(functions) != 0 {
				root.Inner = append(root.Inner, functions...)
				x, err = indexDiscoveryRoot(root)
				if err != nil {
					return discoveryIndex{}, err
				}
			}
		}
		resolved, err := queryDiscoveryEnumAliases(ctx, cancel, p, o, args, x, exposedTypes, probedEnums, &remaining)
		if err != nil {
			return discoveryIndex{}, err
		}
		if len(resolved) != 0 {
			root.Inner = append(root.Inner, resolved...)
			x, err = indexDiscoveryRoot(root)
			if err != nil {
				return discoveryIndex{}, err
			}
		}
		aliases := x.missingDiscoveryAliases(p, seen)
		if len(aliases) == 0 {
			return x, nil
		}
		if len(seen)+len(aliases) > 2*MaxFunctions+1 {
			return discoveryIndex{}, fmt.Errorf("discovery alias query inventory exceeds limits")
		}
		for _, name := range aliases {
			seen[name] = true
			// Capture the enclosing declaration tree, not a nested record
			// wrapped in synthetic namespaces. Class access is meaningful.
			top := strings.Split(name, "::")[0]
			if seen[top] && top != name {
				continue
			}
			seen[top] = true
			nodes, err := query(top)
			if err != nil {
				return discoveryIndex{}, err
			}
			selected, err := discoveryTopLevel(nodes, top)
			if err != nil {
				return discoveryIndex{}, err
			}
			root.Inner = append(root.Inner, selected...)
		}
	}
	return indexDiscoveryRoot(root)
}

func filteredDiscoveryAST(ctx context.Context, cancel context.CancelFunc, clang string, args []string, header, filter string, remaining *int) ([]discoveryNode, error) {
	data, err := filteredDiscoveryDump(ctx, cancel, clang, args, discoveryTranslationUnit(header), filter, remaining)
	if err != nil {
		return nil, err
	}
	return discoveryJSONStream(data)
}

func filteredDiscoveryDump(ctx context.Context, cancel context.CancelFunc, clang string, args []string, source, filter string, remaining *int) ([]byte, error) {
	flags := append([]string(nil), args[:len(args)-1]...)
	flags = append(flags, "-Xclang", "-ast-dump-filter", "-Xclang", filter, "-")
	command := exec.CommandContext(ctx, clang, flags...)
	command.Stdin = strings.NewReader(source)
	ast := discoveryBuffer{limit: *remaining, cancel: cancel}
	diagnostic := discoveryBuffer{limit: 64 << 10}
	command.Stdout = &ast
	command.Stderr = &diagnostic
	err := command.Run()
	if ast.exceeded {
		return nil, fmt.Errorf("Clang AST exceeds shared 64 MiB budget")
	}
	if err != nil {
		return nil, fmt.Errorf("Clang declaration discovery failed: %w: %s", err, diagnostic.String())
	}
	*remaining -= ast.Len()
	return ast.Bytes(), nil
}

// Clang's filtered dump can contain several consecutive JSON declarations.
// The public structural decoder still requires one translation-unit document.
func discoveryJSONStream(data []byte) ([]discoveryNode, error) {
	d := json.NewDecoder(bytes.NewReader(data))
	var out []discoveryNode
	for {
		var n discoveryNode
		err := d.Decode(&n)
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("filtered Clang AST: %w", err)
		}
		out = append(out, n)
	}
}

func discoveryTopLevel(nodes []discoveryNode, name string) ([]discoveryNode, error) {
	var namespaces, namespaceAliases, records, functions, values []discoveryNode
	for _, n := range nodes {
		if n.Name != name {
			continue
		}
		switch n.Kind {
		case "NamespaceDecl":
			namespaces = append(namespaces, n)
		case "NamespaceAliasDecl":
			namespaceAliases = append(namespaceAliases, n)
		case "CXXRecordDecl":
			if n.Complete && !n.Implicit {
				records = append(records, n)
			}
		case "FunctionDecl", "FunctionTemplateDecl":
			functions = append(functions, n)
		case "EnumDecl":
			// A substring filter can return a nested enum with this short name.
			// Its enumerators retain the qualified declaration identity.
			if identity := discoveryEnumIdentity(n); identity != "" && identity != name {
				continue
			}
			values = append(values, n)
		case "TypedefDecl", "TypeAliasDecl":
			values = append(values, n)
		}
	}
	if len(namespaces) > 0 {
		return append(namespaces, namespaceAliases...), nil
	}
	if len(records) > 1 {
		return nil, fmt.Errorf("ambiguous top-level record %s; use a qualified namespace", name)
	}
	return append(append(append(records, functions...), values...), namespaceAliases...), nil
}

func discoveryShortName(name string) string { p := strings.Split(name, "::"); return p[len(p)-1] }
