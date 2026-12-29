package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestCPPStandardTextScope(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	data, err := os.ReadFile(filepath.Join(root, "frontend/cpp/source_stdlib_text.cpp"))
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range regexp.MustCompile(`export function ([A-Za-z][A-Za-z0-9]*)\(`).FindAllStringSubmatch(string(data), -1) {
		got = append(got, m[1])
	}
	sort.Strings(got)
	want := []string{"isValidUtf8", "countUtf8CodePoints", "decodeUtf8", "encodeUtf8", "utf8CodePointAt", "sliceUtf8CodePoints", "indexOfUtf8", "lastIndexOfUtf8", "splitUtf8", "splitNUtf8", "replaceUtf8", "replaceAllUtf8", "isEmpty", "isBlankAscii", "trimAsciiStart", "trimAsciiEnd", "trimAscii", "stripPrefix", "stripSuffix", "cut", "cutLast", "split", "splitN", "join", "toLowerAscii", "toUpperAscii", "toBytes", "fromBytes", "encodeHex", "decodeHex", "encodeBase64", "decodeBase64", "encodeBase64Url", "decodeBase64Url"}
	want = append(want, "repeatBytes", "padStartBytes", "padEndBytes")
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("standard text export scope drift", got, want)
	}
	found := 0
	for _, row := range cppSourceCatalog() {
		if row.ID != "strings" && row.ID != "standard-library" {
			continue
		}
		found++
		if row.Status != syntaxPartial {
			t.Fatal("standard text functions do not complete either whole goal", row.ID)
		}
		if !strings.Contains(row.Scope, "384-row") || !strings.Contains(row.Scope, "bytes") {
			t.Fatal("missing executable byte text scope", row.ID)
		}
		if row.ID == "standard-library" && (!strings.Contains(row.Remaining, "Unicode") || !strings.Contains(row.Remaining, "formatting")) {
			t.Fatal("text limits omitted")
		}
	}
	if found != 2 {
		t.Fatal("text scope missing", found)
	}
}
