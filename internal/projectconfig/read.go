package projectconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const MaxBytes = 1 << 20

// Exact spellings also reject encoding/json's case-insensitive field aliases.
// Typed decoding subsequently checks which object may contain each field.
var fieldNames = map[string]bool{
	"compatibility": true, "compilerVersion": true, "compiler": true, "stdlib": true, "libc": true, "standard": true,
	"examples": true, "tests": true, "include": true, "cases": true, "env": true, "platforms": true, "requiresEnv": true,
	"scripts": true, "prebuild": true, "native": true, "cpp": true, "sources": true, "bindings": true, "plan": true,
	"runtimeLibraryDirs": true, "rpath": true, "cache": true,
	"version": true, "target": true, "entry": true, "output": true,
	"moduleRoot": true, "cppBindings": true, "cppDefines": true, "koichiroChecks": true, "includeDirs": true,
	"cppHeaders": true, "header": true, "namespace": true, "trustReason": true,
	"cHeaders": true, "contracts": true, "implementation": true, "functions": true, "outputs": true,
	"buffers": true, "pointer": true, "count": true, "countUnit": true, "extent": true, "nullable": true, "writable": true,
	"layout": true, "width": true, "height": true, "stride": true, "bytesPerUnit": true, "zeroStrideIsPacked": true, "invalidResult": true,
	"callbacks": true, "context": true, "lifetime": true, "adapter": true, "handles": true, "release": true, "type": true, "nativeStructs": true,
	"parent": true, "queue": true, "owner": true, "unregister": true, "poll": true,
	"fields": true, "capacity": true, "returnValue": true,
	"selections": true, "symbol": true, "kind": true, "effects": true, "noEscape": true,
	"resultPassing": true, "resultLifetime": true, "signature": true, "result": true,
	"parameters": true, "parameterPassing": true, "receiver": true, "receiverQualifier": true,
	"libraryDirs": true, "libraries": true, "optimization": true,
	"boxSlots": true, "maxKirMiB": true, "buildTimeout": true, "runTimeout": true, "sourceRegistry": true,
	"tools": true, "frontend": true, "koichiro": true, "cxx": true,
	"package": true, "cShared": true, "name": true, "vcpkgManifest": true, "dependencies": true,
}

func Read(path string) (Config, error) {
	var c Config
	absolute, err := filepath.Abs(path)
	if err != nil {
		return c, err
	}
	info, err := os.Lstat(absolute)
	if err != nil {
		return c, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxBytes {
		return c, fmt.Errorf("project must be a regular file of at most 1 MiB")
	}
	f, err := os.Open(absolute)
	if err != nil {
		return c, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxBytes+1))
	if err != nil {
		return c, err
	}
	if len(data) > MaxBytes {
		return c, fmt.Errorf("project exceeds 1 MiB")
	}
	if err = uniqueKeys(data); err != nil {
		return c, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&c); err != nil {
		return c, err
	}
	c.Path = absolute
	return c, c.validate()
}

// Reject ambiguous duplicate keys, explicit null and excessive nesting before
// typed decoding; zero-valued options must not silently erase a safety bound.
func uniqueKeys(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var value func(int, string) error
	value = func(depth int, parent string) error {
		if depth > 32 {
			return fmt.Errorf("project JSON exceeds nesting limit")
		}
		token, err := d.Token()
		if err != nil {
			return err
		}
		if token == nil {
			return fmt.Errorf("project values cannot be null; omit unused fields")
		}
		if delimiter, ok := token.(json.Delim); ok {
			switch delimiter {
			case '{':
				keys := map[string]bool{}
				for d.More() {
					key, err := d.Token()
					if err != nil {
						return err
					}
					name, ok := key.(string)
					if !ok || keys[name] {
						return fmt.Errorf("duplicate/invalid project key %q", name)
					}
					if parent != "examples" && parent != "cases" && parent != "env" && parent != "compatibility" && !fieldNames[name] {
						return fmt.Errorf("unknown project field %q", name)
					}
					keys[name] = true
					child := name
					if parent == "examples" || parent == "cases" || parent == "env" || parent == "compatibility" {
						child = ""
					}
					if err = value(depth+1, child); err != nil {
						return err
					}
				}
			case '[':
				for d.More() {
					if err := value(depth+1, ""); err != nil {
						return err
					}
				}
			default:
				return fmt.Errorf("invalid project JSON delimiter")
			}
			_, err = d.Token()
			return err
		}
		return nil
	}
	if err := value(0, ""); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("project must contain one JSON document")
	}
	return nil
}
