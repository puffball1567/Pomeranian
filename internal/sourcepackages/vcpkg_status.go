package sourcepackages

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Read only installed base packages for this triplet. Feature stanzas and
// host tools can have the same package name.
func installedVersions(tree, triplet string) (map[string]string, error) {
	versions := map[string]string{}
	dir := filepath.Join(tree, "vcpkg")
	if err := ensureDirectory(dir, false); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return versions, nil
		}
		return nil, err
	}
	file := filepath.Join(dir, "status")
	info, err := os.Lstat(file)
	if os.IsNotExist(err) {
		return versions, nil
	}
	if err != nil {
		return nil, err
	}
	const limit = 16 << 20
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("invalid vcpkg status file")
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rd := bufio.NewScanner(io.LimitReader(f, limit+1))
	var name, version, revision, arch, status, feature string
	flush := func() {
		if arch == triplet && status == "install ok installed" && feature == "" && version != "" && portName.MatchString(name) {
			if revision != "" && revision != "0" {
				version += "#" + revision
			}
			versions[name] = version
		}
		name, version, revision, arch, status, feature = "", "", "", "", "", ""
	}
	for rd.Scan() {
		line := rd.Text()
		if line == "" {
			flush()
			continue
		}
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		switch key {
		case "Package":
			name = value
		case "Version":
			version = value
		case "Port-Version":
			revision = value
		case "Architecture":
			arch = value
		case "Feature":
			feature = value
		case "Status":
			status = value
		}
	}
	flush()
	return versions, rd.Err()
}
