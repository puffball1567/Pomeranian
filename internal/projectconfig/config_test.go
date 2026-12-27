package projectconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pomec.json")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadAndResolve(t *testing.T) {
	path := write(t, `{"version":1,"entry":"src/main.kirsrc","target":"linux-x86_64","optimization":0,"boxSlots":0,"runTimeout":"0s","tools":{"cxx":"clang++","koichiro":"../checker/bin/koichiro"}}`)
	c, err := Read(path)
	if err != nil || c.Optimization == nil || *c.Optimization != 0 || c.BoxSlots == nil || *c.BoxSlots != 0 {
		t.Fatal("explicit zero values were lost", c, err)
	}
	if c.FilePath(*c.Entry) != filepath.Join(filepath.Dir(path), "src/main.kirsrc") || c.ToolPath(*c.Tools.CXX) != "clang++" || c.ToolPath(*c.Tools.Koichiro) != filepath.Join(filepath.Dir(path), "../checker/bin/koichiro") {
		t.Fatal("project-relative and PATH lookup disagree", c)
	}
}

func TestReadReviewedHeaderSelections(t *testing.T) {
	const config = `{
	  "version": 1,
	  "cppHeaders": [{
	    "name": "vault",
	    "header": "api.hpp",
	    "selections": [{
	      "name": "Read",
	      "symbol": "facade::Item::read",
	      "trustReason": "Reviewed non-retention.",
	      "noEscape": true,
	      "signature": {"parameters": [], "result": "u64", "receiver": "const", "receiverQualifier": "&"}
	    }]
	  }]
	}`
	c, err := Read(write(t, config))
	if err != nil {
		t.Fatal(err)
	}
	s := c.CPPHeaders[0].Selections[0]
	if s.Symbol != "facade::Item::read" || !s.NoEscape || s.Signature == nil || s.Signature.Receiver != "const" || s.Signature.ReceiverQualifier != "&" {
		t.Fatalf("reviewed selection lost metadata: %+v", s)
	}
	for _, malformed := range []string{
		strings.Replace(config, `"noEscape": true`, `"noescape": true`, 1),
		strings.Replace(config, `"result": "u64"`, `"result": "u64", "result": "u16"`, 1),
		strings.Replace(config, `"result": "u64"`, `"result": null`, 1),
		`{"version":1,"selections":[]}`,
	} {
		if _, err := Read(write(t, malformed)); err == nil {
			t.Fatalf("invalid project accepted: %s", malformed)
		}
	}
}

func TestRejectAmbiguousOrUnsupportedConfiguration(t *testing.T) {
	inputs := []string{
		`{}`, `{"version":2}`, `{"version":1,"target":"windows-x86_64"}`,
		`{"version":1,"typo":true}`, `{"Version":1}`, `{"version":1,"Version":1}`,
		`{"version":1,"version":1}`, `{"version":1,"tools":{"koichiro":"a","koichiro":"b"}}`,
		`{"version":1,"tools":{"skipKoichiro":true}}`, `{"version":1,"cxx":"clang++"}`,
		`{"version":1,"boxSlots":null}`, `{"version":1,"tools":null}`,
		`{"version":1,"includeDirs":[null]}`, `{"version":1,"boxSlots":4097}`,
		`{"version":1,"boxSlots":-1}`,
		`{"version":1,"maxKirMiB":257}`, `{"version":1,"maxKirMiB":-1}`, `{"version":1,"optimization":4}`,
		`{"version":1,"buildTimeout":"0s"}`, `{"version":1,"runTimeout":"-1s"}`,
		`{"version":1,"buildTimeout":"not a duration"}`, `{"version":1,"entry":""}`,
		`{"version":1,"tools":{"frontend":""}}`, `{"version":1,"entry":"a\u0000b"}`,
		`{"version":1,"includeDirs":[""]}`, `{"version":1} {}`, `null`, `[]`, `1`,
		`{"version":1,"tools":{"cxx":"clang++"}`, strings.Repeat("[", 34) + "0" + strings.Repeat("]", 34),
	}
	for _, input := range inputs {
		t.Run(input, func(t *testing.T) {
			if _, err := Read(write(t, input)); err == nil {
				t.Fatal("invalid project accepted", input)
			}
		})
	}
}

func TestRejectLinksAndOversizedFiles(t *testing.T) {
	path := write(t, `{"version":1}`)
	link := filepath.Join(t.TempDir(), "linked.json")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(link); err == nil {
		t.Fatal("project symlink accepted")
	}
	if err := os.WriteFile(path, []byte(strings.Repeat(" ", MaxBytes+1)), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(path); err == nil {
		t.Fatal("oversized project accepted")
	}
}

// Adapter selections and handle release policies are part of cHeaders.
func TestReadCHeaderAdapterSelections(t *testing.T) {
	const config = `{
	  "version": 1,
	  "cHeaders": [{
	    "name": "nodes", "header": "api.h", "trustReason": "Reviewed.",
	    "functions": [
	      {"name": "node_open", "adapter": "handle-result"},
	      {"name": "rows", "buffers": [{"pointer": "rows", "extent": 2, "adapter": "copy-rows"}]}
	    ],
	    "handles": [{"type": "Node", "release": "scope"}]
	  }]
	}`
	c, err := Read(write(t, config))
	if err != nil {
		t.Fatal(err)
	}
	h := c.CHeaders[0]
	if h.Functions[0].Adapter != "handle-result" || h.Functions[1].Buffers[0].Adapter != "copy-rows" ||
		len(h.Handles) != 1 || h.Handles[0].Type != "Node" || h.Handles[0].Release != "scope" {
		t.Fatalf("adapter selections were lost: %+v", h)
	}
	if _, err := Read(write(t, strings.Replace(config, `"release": "scope"`, `"releases": "scope"`, 1))); err == nil {
		t.Fatal("misspelled release policy accepted")
	}
}

// nativeStructs selects C structs imported as their declared C type.
func TestReadCHeaderNativeStructs(t *testing.T) {
	const config = `{
	  "version": 1,
	  "cHeaders": [{"name": "telemetry", "header": "api.h", "trustReason": "Reviewed.", "nativeStructs": ["Reading", "Point"]}]
	}`
	c, err := Read(write(t, config))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.CHeaders[0].NativeStructs; len(got) != 2 || got[0] != "Reading" || got[1] != "Point" {
		t.Fatalf("native struct selection was lost: %v", got)
	}
	if _, err := Read(write(t, strings.Replace(config, `"nativeStructs"`, `"nativeStruct"`, 1))); err == nil {
		t.Fatal("misspelled native struct selection accepted")
	}
}
