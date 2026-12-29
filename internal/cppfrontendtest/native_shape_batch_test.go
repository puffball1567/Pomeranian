package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

type nativeShapeProgram struct {
	index  int
	source string
}

func checkNativeShapePrograms(t *testing.T, moduleGraph map[string]string, programs []string) {
	t.Helper()
	modes := []string{"O0", "O2", "asan", "valgrind"}
	if moduleGraph != nil {
		t.Run("module", func(t *testing.T) {
			checkStandaloneNativeShape(t, moduleGraph, modes)
		})
	}
	cases := make([]nativeShapeProgram, 0, len(programs))
	for i, source := range programs {
		cases = append(cases, nativeShapeProgram{i + 1, source})
	}
	checkNativeShapeBatches(t, cases, "", modes)
}

// Shared fixtures declare the same class and helpers. Keep that declaration
// in the entry module and give each case its own function.
func checkSharedNativeShapePrograms(t *testing.T, shared string, programs []string, modes []string) {
	t.Helper()
	cases := make([]nativeShapeProgram, 0, len(programs))
	for i, program := range programs {
		if source, ok := strings.CutPrefix(program, shared); ok {
			cases = append(cases, nativeShapeProgram{i + 1, source})
			continue
		}
		t.Run(fmt.Sprintf("standalone-%d", i+1), func(t *testing.T) {
			checkStandaloneNativeShape(t, map[string]string{"main.kirsrc": program}, modes)
		})
	}
	checkNativeShapeBatches(t, cases, shared, modes)
}

func checkStandaloneNativeShape(t *testing.T, files map[string]string, modes []string) {
	t.Helper()
	module := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", modes)
}

func checkNativeShapeBatches(t *testing.T, programs []nativeShapeProgram, shared string, modes []string) {
	t.Helper()
	if len(programs) == 0 {
		t.Fatal("missing native shape programs")
	}
	// Keep a suite's translation units small enough for instrumented builds.
	// Balance the batches so a large group does not leave a single-case tail.
	const maxCasesPerBuild = 8
	groups := (len(programs) + maxCasesPerBuild - 1) / maxCasesPerBuild
	groupSize := (len(programs) + groups - 1) / groups
	for start := 0; start < len(programs); start += groupSize {
		end := min(start+groupSize, len(programs))
		t.Run(fmt.Sprintf("cases-%d-%d", programs[start].index, programs[end-1].index), func(t *testing.T) {
			checkNativeShapeBatch(t, programs[start:end], shared, modes)
		})
	}
}

func checkNativeShapeBatch(t *testing.T, programs []nativeShapeProgram, shared string, modes []string) {
	t.Helper()
	files := make(map[string]string, len(programs)+1)
	cases := make([]nativeProgramCase, 0, len(programs))
	var entry, dispatch strings.Builder
	if shared != "" {
		entry.WriteString(shared)
		entry.WriteByte('\n')
	}
	for _, program := range programs {
		index := program.index
		if shared == "" {
			file := fmt.Sprintf("shape-%d.pome", index)
			files[file] = program.source + "\nexport {result as Run};\n"
			fmt.Fprintf(&entry, "import {Run as Shape%d} from %q;\n", index, "./"+file)
		} else {
			const result = "function result():int64{"
			if strings.Count(program.source, result) != 1 {
				t.Fatalf("case %d must declare a single int64 result", index)
			}
			fmt.Fprintln(&entry, strings.Replace(program.source, result, fmt.Sprintf("function Shape%d():int64{", index), 1))
		}
		fmt.Fprintf(&dispatch, "case %d: return {index:%d, value:Shape%d()};\n", index, index, index)
		cases = append(cases, nativeProgramCase{name: fmt.Sprint(index), input: fmt.Sprintln(index), want: fmt.Sprintln(index, 42)})
	}
	fmt.Fprintf(&entry, `type ShapeResult={index:int64,value:int64};
function RunShape(index:int64):ShapeResult {
  switch(index) {
%s    default: return {index:0,value:0};
  }
}
function result():int64{return 0;}
`, dispatch.String())
	files["main.pome"] = entry.String()

	// The driver selects one fixture per process so failures and sanitizer
	// reports identify the case.
	module := standardTextModule(t, files, "main.pome", sourcecompiler.Options{})
	for _, function := range module.Functions {
		if function.Name != "RunShape" {
			continue
		}
		cpp, err := kir.EmitCPP(module)
		if err != nil {
			t.Fatal(err)
		}
		driver := fmt.Sprintf(`
#include <cstdio>
#include <iostream>
int main() {
  std::int64_t index{};
  if (!(std::cin >> index)) return 2;
  const auto result = %s(index);
  return std::printf("%%lld %%lld\n", static_cast<long long>(result.%s), static_cast<long long>(result.%s)) < 0 ? 1 : 0;
}
`, function.Symbol, collectionResultSlot(t, function.Result, "index"), collectionResultSlot(t, function.Result, "value"))
		checkNativeCasesWithObjects(t, enumMapKeyChecked(append(cpp, driver...)), cases, modes, nil)
		return
	}
	t.Fatal("missing shape dispatcher")
}
