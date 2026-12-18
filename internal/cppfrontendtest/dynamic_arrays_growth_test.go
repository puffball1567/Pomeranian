package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestCPPFrontendDynamicArraysGrowth(t *testing.T) {
	source := `function grow(n:int64):int64{let xs:Array<int64> = [];for(let j:int64=0;j<n;j++){xs=append(xs,j);}const r=arrayRead(xs,n-1);return len(xs)+r.value;}function result():int64{return grow(8192);}`
	out, diag, err := invoke(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdlib>
#include <cstdio>
#include <new>
static std::size_t allocations=0;
void* operator new(std::size_t size){++allocations;if(void* p=std::malloc(size?size:1))return p;throw std::bad_alloc();}
void operator delete(void* p) noexcept{std::free(p);}
void operator delete(void* p,std::size_t) noexcept{std::free(p);}
int main(){const auto value=`+m.Functions[len(m.Functions)-1].Symbol+`();if(value!=16383 || allocations>32)return 1;std::printf("%zu\n",allocations);}
`)...)
	dir := t.TempDir()
	path := filepath.Join(dir, "growth.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	for _, optimization := range []string{"-O0", "-O2"} {
		binary := filepath.Join(dir, "growth"+optimization)
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		out, err := exec.CommandContext(ctx, "clang++", "-std=c++20", "-Wall", "-Wextra", "-Werror", optimization, "-fsanitize=undefined", "-fno-sanitize-recover=all", path, "-o", binary).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("compile: %v %s", err, out)
		}
		ctx, cancel = context.WithTimeout(context.Background(), time.Minute)
		out, err = exec.CommandContext(ctx, binary).CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("growth result/allocation bound: %v %s", err, out)
		}
		t.Logf("%s: 8192 self-appends, valid length/last read; %s allocations (bound 32)", optimization, out)
	}
}
