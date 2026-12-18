package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const mapReadKeyAllocationSource = `
function Work(n:uint32):int64{
  const key="stable\0🐱-lookup-key-012345678901234567890123456789";
  let table=mapSet(new Map<string,int64>(),key,0);let sum=0;
  for(let i:uint32=0;i<n;i+=1){
    table=mapSet(table,key,int64(i));
    sum+=mapGet(table,key).value+(mapHas(table,key)?1:0);
  }
  return sum;
}
function result():int64{return Work(4096);}
`

type mapKeyHeapUsage struct{ allocations, bytes uint64 }

func testMapReadKeyAllocations(t *testing.T) {
	m := floatingClassificationModule(t, mapReadKeyAllocationSource)
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	const borrowed = "const auto& kir_map_arg1 ="
	if strings.Count(string(cpp), borrowed) != 2 {
		t.Fatal("lookup/membership keys not borrowed")
	}
	baseline := strings.ReplaceAll(string(cpp), borrowed, "auto kir_map_arg1 =")
	// Reproduce the old staging only. Map updates and all observable source
	// operations stay identical, so allocator counts isolate the key copies.
	var want int64
	const key = "stable\x00🐱-lookup-key-012345678901234567890123456789"
	table := map[string]int64{key: 0}
	for i := int64(0); i < 4096; i++ {
		table[key] = i
		value, present := table[key]
		want += value
		if present {
			want++
		}
	}
	var results [2]mapKeyHeapUsage
	for i, source := range []string{baseline, string(cpp)} {
		name := []string{"legacy", "borrowed"}[i]
		t.Run(name, func(t *testing.T) {
			results[i] = runMapReadKeyAllocationProbe(t, source, fmt.Sprintln(want))
		})
	}
	if results[1].allocations > results[0].allocations || results[1].bytes > results[0].bytes {
		t.Fatal("key borrowing increased allocator work", results)
	}
	t.Logf("4096 updates plus lookup/membership pairs: legacy staging %d allocations/%d bytes; borrowed keys %d allocations/%d bytes; saved %d allocations/%d bytes, equal handwritten-Go result %d; both full Valgrind runs clean", results[0].allocations, results[0].bytes, results[1].allocations, results[1].bytes, results[0].allocations-results[1].allocations, results[0].bytes-results[1].bytes, want)
}

func runMapReadKeyAllocationProbe(t *testing.T, source, want string) mapKeyHeapUsage {
	t.Helper()
	dir := t.TempDir()
	path, binary, log := filepath.Join(dir, "program.cpp"), filepath.Join(dir, "program"), filepath.Join(dir, "valgrind.log")
	if err := os.WriteFile(path, []byte("// @koichiro\n"+source), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiroFlags(t, nil, path)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	flags := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", "-gdwarf-4", "-fno-pie", "-no-pie", path, "-o", binary}
	if out, err := exec.CommandContext(ctx, "clang++", flags...).CombinedOutput(); err != nil {
		t.Fatal("compile allocation probe", err, string(out))
	}
	cmd := exec.CommandContext(ctx, "valgrind", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", "--log-file="+log, binary)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	if out, err := cmd.CombinedOutput(); err != nil || string(out) != want {
		t.Fatal("allocation probe result", err, string(out), want)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`total heap usage: ([0-9,]+) allocs, ([0-9,]+) frees, ([0-9,]+) bytes allocated`).FindStringSubmatch(string(data))
	if len(match) != 4 || match[1] != match[2] || !strings.Contains(string(data), "in use at exit: 0 bytes in 0 blocks") || !strings.Contains(string(data), "ERROR SUMMARY: 0 errors") {
		t.Fatal("missing clean allocation evidence", string(data))
	}
	parse := func(s string) uint64 {
		n, err := strconv.ParseUint(strings.ReplaceAll(s, ",", ""), 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	return mapKeyHeapUsage{parse(match[1]), parse(match[3])}
}
