// Package nativecompat reads library authors' native compatibility declarations.
// A declaration is input to compatibility checks, never a verification result.
package nativecompat

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

const Filename = "pomec.compat.json"
const maxBytes = 64 << 10

type Declaration struct {
	Inputs   map[string]BuildInput `json:"inputs,omitempty"`
	SHA256   string                `json:"sha256,omitempty"`
	Build    *Build                `json:"build,omitempty"`
	Database *Database             `json:"database,omitempty"`
	Targets  map[string]Profile    `json:"targets,omitempty"`
}

type Profile struct {
	Compiler               string            `json:"compiler,omitempty"`
	Stdlib                 string            `json:"stdlib,omitempty"`
	Libc                   string            `json:"libc,omitempty"`
	ArgumentEvaluation     string            `json:"argumentEvaluation,omitempty"`
	FileArgumentEvaluation map[string]string `json:"fileArgumentEvaluation,omitempty"`
}

// Lookup only uses the requested target. Absence of an order means unknown.
func (d *Declaration) Lookup(target, source string) (Profile, bool) {
	if d == nil {
		return Profile{}, false
	}
	p, ok := d.Targets[target]
	if d.Build != nil && p.Compiler == "" {
		p.Compiler = d.Build.Compiler
	}
	if order, found := p.FileArgumentEvaluation[source]; found {
		p.ArgumentEvaluation = order
	}
	return p, ok || d.Build != nil || d.Database != nil
}

func Read(root string) (*Declaration, error) {
	return ReadForSources(root, nil)
}

// ReadForSources limits project-level observations to the requested native
// files. Library snapshots retain the full set for later target selection.
func ReadForSources(root string, sources []string) (*Declaration, error) {
	data, err := optionalFile(root, Filename, maxBytes)
	if err != nil {
		return nil, err
	}
	var decl *Declaration
	if data != nil {
		decl, err = parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", Filename, err)
		}
		decl.SHA256 = digest(data)
	}
	data, err = optionalFile(root, DatabaseName, databaseLimit)
	if err != nil {
		return nil, err
	}
	if data != nil {
		cmds, err := readCommands(data, root, sources)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", DatabaseName, err)
		}
		if decl == nil {
			decl = &Declaration{}
		}
		decl.Database = &Database{SHA256: digest(data), Commands: cmds}
	}
	if err := decl.checkBuild(); err != nil {
		return nil, err
	}
	return decl, nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func optionalFile(root, name string, limit int64) ([]byte, error) {
	path := filepath.Join(root, name)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("%s must be a regular file of at most %d bytes", name, limit)
	}
	return os.ReadFile(path)
}
