package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendChannelsModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"workers.kirsrc": `function Read(c:Channel<int64>):int64{let sum=0;while(true){const r=channelReceive(c);if(!r.ok){break;}sum+=r.value;}return sum;}export function Start(c:Channel<int64>):Task<int64>{return startTask(Read,c);}export function Make():Channel<int64>{return new Channel<int64>(2);}`,
		"main.kirsrc":    `import {Start,Make} from "./workers.kirsrc";function result():int64{const c=Make();const job=Start(c);if(!taskHas(job)){channelClose(c);return -1;}for(let i:int64=1;i<=12;i++){channelSend(c,i);}channelClose(c);return taskJoin(job).value;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "78\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}

func TestCPPFrontendChannelsLibrary(t *testing.T) {
	data, err := generateCPPImport(t, channelSource+`export function Run(n:int64):int64{return Evaluate(n);}export c function runC(n:int64):int64{return Evaluate(n);}`, sourcecompiler.Options{Emit: "kir", Library: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	header, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(artifact.Header), "kir_channel") || strings.Contains(string(header), "channel") {
		t.Fatal("private channel escaped public API")
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <iostream>
int main(){std::int64_t n;while(std::cin>>n)std::cout<<sample::Run(n)<<' '<<runC(n)<<'\n';}`
	dir := t.TempDir()
	for name, contents := range map[string][]byte{"library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "library.hpp": artifact.Header, "cabi.h": header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), contents, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiro(t, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	for _, seed := range []int64{-999, -1, 0, 1, 7, 42, 999} {
		fmt.Fprintln(&input, seed)
		v := handwrittenChannels(seed)
		fmt.Fprintln(&want, v, v)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String(), "-pthread")
}

func TestCPPFrontendChannelsSequencing(t *testing.T) {
	source := `function Prepare(c:Channel<int64>):Channel<int64>{channelSend(c,3);return c;}function Shut(c:Channel<int64>):int64{channelClose(c);return 7;}function result():int64{const c=new Channel<int64>(1);const accepted=channelSend(Prepare(c),Shut(c));const r=channelReceive(c);return r.value+(r.ok&&!accepted?11:0);}`
	m, cpp := channelNativeProgram(t, source)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "14\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-pthread")
}

func TestCPPFrontendChannelsMultipleConsumers(t *testing.T) {
	source := `function Sum(c:Channel<int64>):int64{let sum=0;while(true){const r=channelReceive(c);if(!r.ok){break;}sum+=r.value;}return sum;}function result():int64{const c=new Channel<int64>(1);const a=startTask(Sum,c);const b=startTask(Sum,c);if(!taskHas(a)||!taskHas(b)){channelClose(c);return -1;}for(let i:int64=1;i<=32;i++){channelSend(c,i);}channelClose(c);return taskJoin(a).value+taskJoin(b).value;}`
	m, cpp := channelNativeProgram(t, source)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<32;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("528\n", 32), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}
