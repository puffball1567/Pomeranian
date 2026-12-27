package nativecompat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const DatabaseName = "compile_commands.json"
const databaseLimit = 1 << 20

// Keep distinct observations. The snapshot retains the original database
// with the file-to-command mapping, including multiple commands per file.
type Database struct {
	SHA256   string    `json:"sha256"`
	Commands []Command `json:"commands"`
}

type entry struct {
	dir, file, command string
	args               []string
}

func readEntry(d *json.Decoder) (entry, error) {
	var e entry
	err := object(d, func(key string) error {
		switch key {
		case "directory":
			return d.Decode(&e.dir)
		case "file":
			return d.Decode(&e.file)
		case "command":
			return d.Decode(&e.command)
		case "arguments":
			if err := d.Decode(&e.args); err != nil || len(e.args) == 0 {
				return fmt.Errorf("expected compiler arguments")
			}
			for _, a := range e.args {
				if strings.ContainsRune(a, 0) {
					return fmt.Errorf("invalid compiler argument")
				}
			}
			return nil
		default: // output and tool-specific metadata do not select a compiler.
			var ignored json.RawMessage
			return d.Decode(&ignored)
		}
	})
	if err == nil && (e.dir == "" || e.file == "" || (e.command == "" && e.args == nil)) {
		err = fmt.Errorf("expected directory, file and arguments or command")
	}
	return e, err
}

func (e entry) source(root string) string {
	if filepath.IsAbs(e.file) {
		return filepath.Clean(e.file)
	}
	if filepath.IsAbs(e.dir) {
		return filepath.Join(e.dir, e.file)
	}
	return filepath.Join(root, e.dir, e.file)
}

func readCommands(data []byte, root string, sources []string) ([]Command, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("expected UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if tok, err := d.Token(); err != nil || tok != json.Delim('[') {
		return nil, fmt.Errorf("expected an array of compilation commands")
	}
	selected := map[string]bool{}
	for _, s := range sources {
		if !filepath.IsAbs(s) {
			s = filepath.Join(root, s)
		}
		selected[filepath.Clean(s)] = true
	}
	seen := map[Command]bool{}
	var commands []Command
	for i := 0; d.More(); i++ {
		e, err := readEntry(d)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		if len(selected) > 0 && !selected[e.source(root)] {
			continue
		}
		if e.args == nil {
			e.args, err = splitCommand(e.command)
			if err != nil {
				return nil, fmt.Errorf("entry %d: %w", i, err)
			}
		}
		c, err := inspectCommand(e.args)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		if !seen[c] {
			commands = append(commands, c)
			seen[c] = true
		}
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing data")
	}
	return commands, nil
}
