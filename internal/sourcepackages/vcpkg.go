package sourcepackages

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/puffball1567/pomeranian/internal/bundle"
	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

var triplets = map[string]string{
	"x64-linux": "linux-x86_64", "arm64-linux": "linux-arm64",
	"x64-windows": "windows-x86_64", "arm64-windows": "windows-arm64",
	"x64-osx": "macos-x86_64", "arm64-osx": "macos-arm64",
}
var portName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type vcpkgRecord struct {
	Manifest      string                `json:"manifestSha256"`
	Configuration string                `json:"configurationSha256,omitempty"`
	Ports         map[string]portRecord `json:"ports"`
}

type portRecord struct {
	Version       string                    `json:"version,omitempty"`
	ABI           string                    `json:"abiInfoSha256,omitempty"`
	Compatibility *nativecompat.Declaration `json:"compatibility,omitempty"`
	Native        nativecompat.Selection    `json:"native"`
}

func validateVcpkg(records map[string]vcpkgRecord) error {
	for triplet, record := range records {
		target := triplets[triplet]
		if target == "" || !bundle.ValidDigest(record.Manifest) || record.Ports == nil || (record.Configuration != "" && !bundle.ValidDigest(record.Configuration)) {
			return fmt.Errorf("invalid native vcpkg lock for %q", triplet)
		}
		for name, port := range record.Ports {
			if !portName.MatchString(name) || !port.Compatibility.ValidLock() || port.Native.Target != target || (port.ABI != "" && !bundle.ValidDigest(port.ABI)) {
				return fmt.Errorf("invalid vcpkg port lock for %q in %s", name, triplet)
			}
		}
	}
	return nil
}

func installedDirectories(path string) ([]os.DirEntry, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("expected a local directory at %s", path)
	}
	return os.ReadDir(path)
}

func metadataHash(path string, optional bool) (string, error) {
	info, err := os.Lstat(path)
	if optional && os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() > fileLimit {
		return "", fmt.Errorf("invalid vcpkg metadata %s", path)
	}
	return bundle.Digest(path)
}

func inspectTriplet(root, triplet string, settings settingsMap) (vcpkgRecord, error) {
	var rec vcpkgRecord
	var err error
	rec.Manifest, err = metadataHash(filepath.Join(root, "vcpkg.json"), false)
	if err != nil {
		return rec, err
	}
	rec.Configuration, err = metadataHash(filepath.Join(root, "vcpkg-configuration.json"), true)
	if err != nil {
		return rec, err
	}
	tree := filepath.Join(root, "vcpkg_installed")
	for _, dir := range []string{tree, filepath.Join(tree, triplet)} {
		if err = ensureDirectory(dir, false); err != nil {
			return rec, err
		}
	}
	versions, err := installedVersions(tree, triplet)
	if err != nil {
		return rec, err
	}
	share := filepath.Join(tree, triplet, "share")
	ports, err := installedDirectories(share)
	if err != nil {
		return rec, err
	}
	rec.Ports = map[string]portRecord{}
	for _, entry := range ports {
		name := entry.Name()
		if !entry.IsDir() || !portName.MatchString(name) {
			continue
		}
		path := filepath.Join(share, name)
		decl, err := nativecompat.ReadPackage(path)
		if err != nil {
			return rec, fmt.Errorf("vcpkg:%s (%s): %w", name, triplet, err)
		}
		abi, err := metadataHash(filepath.Join(path, "vcpkg_abi_info.txt"), true)
		if err != nil {
			return rec, err
		}
		r, err := decl.Select(triplets[triplet], settings["vcpkg:"+name])
		if err != nil {
			return rec, fmt.Errorf("vcpkg:%s (%s): %w", name, triplet, err)
		}
		rec.Ports[name] = portRecord{Version: versions[name], ABI: abi, Compatibility: decl, Native: r}
	}
	return rec, nil
}
