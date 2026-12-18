package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testChannelDataLibrary(t *testing.T) {
	files := channelDataFiles()
	files["main.kirsrc"] = strings.ReplaceAll(files["main.kirsrc"], "function Family", "export function Family")
	var lib strings.Builder
	for i := 0; i < 11; i++ {
		fmt.Fprintf(&lib, "import {Family%d} from \"./main.kirsrc\";export function Value%d(x:uint64,y:uint64):[32]uint64{return Family%d(x,y);}", i, i, i)
	}
	files["library.kirsrc"] = lib.String()
	m := standardTextModule(t, files, "library.kirsrc", sourcecompiler.Options{Library: "channel_data"})
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "channel_data")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a.Header), "kir_channel") || strings.Contains(string(a.Header), "shared_future") {
		t.Fatal("private capability in public header")
	}
	var client bytes.Buffer
	client.WriteString("// @koichiro\n#include \"library.hpp\"\n#include <iostream>\nint main(){std::uint64_t x,y;std::uint32_t a,b;while(std::cin>>x>>y>>a>>b){\n")
	for i := 0; i < 11; i++ {
		args := "x,y"
		if i == 9 {
			args = "a,b"
		}
		fmt.Fprintf(&client, "for(auto v:channel_data::Value%d(%s)){std::cout<<v<<' ';}\n", i, args)
	}
	client.WriteString("std::cout<<0<<'\\n';}}\n// @koichiro\n")
	d := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": append(append([]byte("// @koichiro\n"), a.Source...), []byte("\n// @koichiro\n")...), "library.hpp": a.Header, "client.cpp": client.Bytes()} {
		if err := os.WriteFile(filepath.Join(d, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + d, "-pthread"}, filepath.Join(d, "library.cpp"), filepath.Join(d, "client.cpp"))
	input, want := channelDataVectors()
	checkNativeLibraryClient(t, d, input, want, "-pthread")
}
