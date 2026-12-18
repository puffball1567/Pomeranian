package sourcepackagecli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/projectconfig"
	"github.com/puffball1567/pomeranian/internal/sourcepackages"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type searchHit struct {
	name, description, location string
	installReference            string
}

type searchMatches struct {
	hits       []searchHit
	total      int
	incomplete bool
}

type searchProvider struct {
	name string
	find func(context.Context) (searchMatches, error)
}

func runSearch(parent context.Context, args []string, output, diagnostics io.Writer, client *http.Client) error {
	flags := flag.NewFlagSet("pomec search", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	project := flags.String("project", "pomec.json", "project file for the Pomeranian catalog")
	source := flags.String("source", "all", "search all, pomeranian, vcpkg, conan, github or gitlab")
	limit := flags.Int("limit", 20, "maximum matches to display per source (0 means all fetched matches)")
	timeout := flags.Duration("timeout", 10*time.Second, "search deadline")
	flags.Usage = func() {
		fmt.Fprintln(diagnostics, "Usage: pomec search [options] [QUERY ...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *limit < 0 {
		return fmt.Errorf("search result limit must be nonnegative")
	}
	if *timeout <= 0 {
		return fmt.Errorf("search deadline must be positive")
	}
	var explicitProject bool
	flags.Visit(func(f *flag.Flag) { explicitProject = explicitProject || f.Name == "project" })
	query := strings.Join(strings.Fields(strings.Join(flags.Args(), " ")), " ")
	providers, err := searchProviders(client, *source, *project, explicitProject, query)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, *timeout)
	defer cancel()
	return searchAll(ctx, output, diagnostics, providers, *limit)
}

func searchProviders(client *http.Client, source, project string, explicitProject bool, query string) ([]searchProvider, error) {
	var providers []searchProvider
	if source == "all" || source == "pomeranian" {
		config, err := projectconfig.Read(project)
		if err != nil && (source == "pomeranian" || explicitProject || !errors.Is(err, fs.ErrNotExist)) {
			return nil, fmt.Errorf("project: %w", err)
		}
		if config.SourceRegistry != nil {
			providers = append(providers, searchProvider{"Pomeranian", func(ctx context.Context) (searchMatches, error) {
				return searchPomeranian(ctx, config.Path, *config.SourceRegistry, query)
			}})
		} else if source == "pomeranian" {
			return nil, fmt.Errorf("set sourceRegistry in the project file to search Pomeranian packages")
		}
	}
	if source == "pomeranian" {
		return providers, nil
	}
	for _, public := range []struct {
		key, name  string
		needsQuery bool
		find       func(context.Context, *http.Client, string) (searchMatches, error)
	}{
		{"vcpkg", "vcpkg", false, searchVcpkg},
		{"conan", "Conan Center", false, searchConan},
		{"github", "GitHub", true, searchGitHub},
		{"gitlab", "GitLab.com", true, searchGitLab},
	} {
		if source != "all" && source != public.key {
			continue
		}
		if query == "" && public.needsQuery {
			if source != "all" {
				return nil, fmt.Errorf("%s search requires a query", source)
			}
			continue
		}
		providers = append(providers, searchProvider{public.name, func(ctx context.Context) (searchMatches, error) {
			return public.find(ctx, client, query)
		}})
	}
	if len(providers) == 0 {
		return nil, fmt.Errorf("unknown search source %q", source)
	}
	return providers, nil
}

func searchPomeranian(ctx context.Context, project, registry, query string) (searchMatches, error) {
	results, err := sourcepackages.Search(ctx, filepath.Dir(project), registry, strings.Fields(query))
	if err != nil {
		return searchMatches{}, err
	}
	hits := make([]searchHit, 0, len(results))
	for _, result := range results {
		hits = append(hits, searchHit{name: result.Name, description: result.Description, location: result.Repository})
	}
	return searchMatches{hits: hits, total: len(hits)}, nil
}

func searchAll(ctx context.Context, output, diagnostics io.Writer, providers []searchProvider, limit int) error {
	type result struct {
		matches searchMatches
		err     error
	}
	results := make([]result, len(providers))
	var workers sync.WaitGroup
	for i, provider := range providers {
		workers.Add(1)
		go func() {
			defer workers.Done()
			results[i].matches, results[i].err = provider.find(ctx)
		}()
	}
	workers.Wait()
	var failures []error
	for i, result := range results {
		name := providers[i].name
		if result.err != nil {
			failures = append(failures, fmt.Errorf("%s search: %w", name, result.err))
			continue
		}
		if err := printSearchResults(output, name, result.matches, limit); err != nil {
			return err
		}
	}
	if len(failures) == len(providers) {
		return errors.Join(failures...)
	}
	for _, err := range failures {
		if _, writeErr := fmt.Fprintf(diagnostics, "warning: %v\n", err); writeErr != nil {
			return writeErr
		}
	}
	return nil
}

func printSearchResults(output io.Writer, source string, matches searchMatches, limit int) error {
	count := len(matches.hits)
	if limit > 0 {
		count = min(count, limit)
	}
	partial := ""
	if matches.incomplete {
		partial = ", partial results"
	}
	if _, err := fmt.Fprintf(output, "%s (showing %d of %d%s)\n", source, count, matches.total, partial); err != nil {
		return err
	}
	for _, hit := range matches.hits[:count] {
		displayName := hit.name
		if hit.installReference != "" {
			displayName = hit.installReference
		}
		line := searchText(displayName)
		for _, field := range []string{hit.location, hit.description} {
			if field = searchText(field); field != "" {
				line += "\t" + field
			}
		}
		if _, err := fmt.Fprintf(output, "  %s\n", line); err != nil {
			return err
		}
	}
	return nil
}
