package sourcepackages

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"

	"github.com/puffball1567/pomeranian/internal/nativecompat"
)

// SaveVcpkg refreshes only selected installed trees under the caller's manifest
// lock. On Linux the source-package guard also serializes Git lock updates.
func SaveVcpkg(ctx context.Context, root, triplet string, settings settingsMap, out io.Writer) error {
	if triplet == "" {
		triplet = os.Getenv("VCPKG_DEFAULT_TRIPLET")
	}
	tree := filepath.Join(root, "vcpkg_installed")
	entries, err := installedDirectories(tree)
	if err != nil {
		return err
	}
	selected := ""
	for _, entry := range entries {
		if !entry.IsDir() || triplets[entry.Name()] == "" || (triplet != "" && entry.Name() != triplet) {
			continue
		}
		if selected != "" {
			return fmt.Errorf("multiple vcpkg targets installed. Specify -triplet to record native compatibility")
		}
		selected = entry.Name()
	}
	if selected == "" && triplet != "" && triplets[triplet] == "" {
		return nil
	}
	if selected == "" {
		if _, err := os.Lstat(filepath.Join(root, lockName)); os.IsNotExist(err) {
			return nil
		}
	}
	if runtime.GOOS == "linux" {
		state, err := packageState(root, true)
		if err != nil {
			return err
		}
		guard, err := acquire(ctx, filepath.Join(state, "guard"), true)
		if err != nil {
			return err
		}
		defer guard.Close()
	}
	lock, err := readLock(root)
	if err != nil {
		return err
	}
	if selected == "" {
		if len(lock.Vcpkg) == 0 || (triplet != "" && lock.Vcpkg[triplet].Ports == nil) {
			return nil
		}
		return fmt.Errorf("missing previously recorded vcpkg installation. Check vcpkg_installed and -triplet")
	} else {
		rec, err := inspectTriplet(root, selected, settings)
		if err != nil {
			return err
		}
		for _, name := range slices.Sorted(maps.Keys(rec.Ports)) {
			port := rec.Ports[name]
			if port.Compatibility != nil {
				profile, _ := port.Compatibility.Lookup(triplets[selected], "")
				report := struct {
					nativecompat.Profile
					Build    *nativecompat.Build    `json:"build,omitempty"`
					Database *nativecompat.Database `json:"database,omitempty"`
					Native   nativecompat.Selection `json:"native"`
				}{profile, port.Compatibility.Build, port.Compatibility.Database, port.Native}
				data, err := json.Marshal(report)
				if err != nil {
					return err
				}
				if _, err = fmt.Fprintf(out, "vcpkg:%s declared compatibility (%s): %s\n", name, triplets[selected], data); err != nil {
					return err
				}
			}
			if len(port.Native.Missing) > 0 {
				fmt.Fprintln(out, port.Native.Check("vcpkg:"+name))
			}
		}
		if reflect.DeepEqual(lock.Vcpkg[selected], rec) {
			return nil
		}
		if lock.Vcpkg == nil {
			lock.Vcpkg = map[string]vcpkgRecord{}
		}
		lock.Vcpkg[selected] = rec
	}
	return writeLock(ctx, filepath.Join(root, "vcpkg.json"), lock)
}

func checkVcpkg(root string, lock lockFile, target string, settings settingsMap) error {
	for triplet, record := range lock.Vcpkg {
		if triplets[triplet] != target {
			continue
		}
		rec, err := inspectTriplet(root, triplet, settings)
		if err != nil {
			return fmt.Errorf("vcpkg %s: %w. Run pomec install -source vcpkg", triplet, err)
		}
		if !reflect.DeepEqual(rec, record) {
			return fmt.Errorf("vcpkg compatibility changed. Run pomec install -source vcpkg -triplet %s", triplet)
		}
		for _, name := range slices.Sorted(maps.Keys(rec.Ports)) {
			if err := rec.Ports[name].Native.Check("vcpkg:" + name); err != nil {
				return err
			}
		}
	}
	return nil
}
