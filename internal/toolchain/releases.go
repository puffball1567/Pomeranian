package toolchain

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bundle"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

const repo = "puffball1567/pomeranian"
const api = "https://api.github.com/repos/" + repo + "/releases"

type asset struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}
type release struct {
	Tag     string  `json:"tag_name"`
	Draft   bool    `json:"draft"`
	Preview bool    `json:"prerelease"`
	Assets  []asset `json:"assets"`
}
type fetchFunc func(context.Context, string, int64) ([]byte, error)

func download(ctx context.Context, url string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "pomec-toolchain")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.Request.URL.Scheme != "https" {
		return nil, fmt.Errorf("cannot download %s (%s)", url, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("download exceeds limit for %s", url)
	}
	return data, err
}

func (r release) manifestHash() string {
	for _, a := range r.Assets {
		if a.Name == "build-manifest.json" && strings.HasPrefix(a.Digest, "sha256:") {
			return strings.TrimPrefix(a.Digest, "sha256:")
		}
	}
	return ""
}

func (m manager) releases(ctx context.Context, pre bool) ([]release, error) {
	var result []release
	for page := 1; ; page++ {
		data, err := m.fetch(ctx, fmt.Sprintf("%s?per_page=100&page=%d", api, page), 16<<20)
		if err != nil {
			return nil, err
		}
		var entries []release
		if err = json.Unmarshal(data, &entries); err != nil {
			return nil, err
		}
		for _, r := range entries {
			v, err := version(r.Tag)
			if err == nil && r.Tag == "v"+v && !r.Draft && (!r.Preview || pre) && compare(v, "0.3.0") >= 0 && bundle.ValidDigest(r.manifestHash()) {
				result = append(result, r)
			}
		}
		if len(entries) < 100 {
			break
		}
	}
	slices.SortFunc(result, func(a, b release) int { return compare(b.Tag[1:], a.Tag[1:]) })
	return result, nil
}

func checkedDownload(ctx context.Context, fetch fetchFunc, url, digest string, limit int64) ([]byte, error) {
	data, err := fetch(ctx, url, limit)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		return nil, fmt.Errorf("SHA-256 mismatch for %s", url)
	}
	return data, nil
}

func (m manager) manifest(ctx context.Context, v string) (bundle.Manifest, error) {
	var r release
	data, err := m.fetch(ctx, api+"/tags/v"+v, 2<<20)
	if err != nil {
		return bundle.Manifest{}, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return bundle.Manifest{}, err
	}
	if r.Draft || r.Tag != "v"+v || !bundle.ValidDigest(r.manifestHash()) {
		return bundle.Manifest{}, fmt.Errorf("no verified manifest available for v%s", v)
	}
	url := "https://github.com/" + repo + "/releases/download/" + r.Tag + "/build-manifest.json"
	data, err = checkedDownload(ctx, m.fetch, url, r.manifestHash(), bundle.MaxManifestBytes)
	if err != nil {
		return bundle.Manifest{}, err
	}
	manifest, err := bundle.Decode(data)
	if err != nil {
		return manifest, err
	}
	if manifest.Version != v || manifest.Host != "linux/amd64" || manifest.CompilerName() != "pomec" {
		return manifest, fmt.Errorf("unexpected release manifest for v%s", v)
	}
	return manifest, nil
}
