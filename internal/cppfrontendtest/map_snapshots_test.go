package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendMapSnapshots(t *testing.T) {
	if !t.Run("Transport", testMapSnapshotsTransport) || !t.Run("Rejections", testMapSnapshotsRejections) || !t.Run("Modules", testMapSnapshotsModules) {
		return
	}
	ok := t.Run("Matrix", testMapSnapshotsMatrix)
	ok = t.Run("Effects", testMapSnapshotsEffects) && ok
	ok = t.Run("Library", testMapSnapshotsLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testMapSnapshotsCompilerMemory)
	}
}

func testMapSnapshotsTransport(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		m := floatingClassificationModule(t, mapSnapshotsSource(profiles[first:min(first+30, len(profiles))]))
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		m, err = kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	floatingClassificationModule(t, mapSnapshotsEffectsSource)
	data, diag, err := invokeLibrary(t, buildFrontend(t), mapSnapshotsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "snapshot_api"); err != nil {
		t.Fatal(err)
	}
}

func testMapSnapshotsMatrix(t *testing.T) {
	profiles := mapSnapshotProfiles()
	for first := 0; first < len(profiles); first += 30 {
		t.Run(fmt.Sprintf("batch%d", first/30), func(t *testing.T) {
			batch := profiles[first:min(first+30, len(profiles))]
			m := floatingClassificationModule(t, mapSnapshotsSource(batch))
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			functions := map[string]kir.Function{}
			for _, f := range m.Functions {
				functions[f.Name] = f
			}
			writer, _, ok := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
			if !ok {
				t.Fatal("missing writer")
			}
			var harness strings.Builder
			harness.WriteString(writer)
			harness.WriteString(mapSnapshotsCanonicalCPP)
			harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
			for _, p := range batch {
				f := functions[fmt.Sprintf("Snap%d", p.id)]
				fmt.Fprintf(&harness, "{const auto result=%s(seed,n);", f.Symbol)
				for _, field := range []string{"keys", "values", "nextKeys", "nextValues"} {
					index, _, ok := kir.RecordFieldInfo(f.Result, field)
					if !ok {
						t.Fatal("missing snapshot field", field)
					}
					fmt.Fprintf(&harness, "WriteCanonical(result.F%d);", index)
				}
				harness.WriteString("}")
			}
			harness.WriteString("std::cout<<'\\n';}}\n")
			cpp = append(cpp, []byte(harness.String())...)
			checkNativeOwnerProgram(t, cpp)
			var input, want strings.Builder
			rows := mapSnapshotInputs()
			for _, row := range rows {
				fmt.Fprintln(&input, row.seed, row.n)
				for _, p := range batch {
					for _, values := range mapSnapshotExpected(p, row) {
						writeCollection(&want, values)
					}
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d distinct seed/count tuples × %d Map profiles; four complete snapshot arrays per profile; order normalized only in test protocol", len(rows), len(batch))
		})
	}
}

func testMapSnapshotsEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, mapSnapshotsEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;bool flag;while(std::cin>>n>>flag)std::cout<<%s(n)<<' '<<%s()<<' '<<%s(n)<<' '<<%s(n,flag)<<' '<<%s()<<' '<<%s()<<' '<<%s(n)<<'\\n';}\n", symbols["Ordered"], symbols["Identity"], symbols["Visit"], symbols["Discard"], symbols["Owner"], symbols["Consume"], symbols["Callback"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	identity := 1 + len("original-owned-012345678901234567890") + len("changed") + len("changed-owned-012345678901234567890") + len("original-owned-012345678901234567890") + len("other") + 100
	for n := 0; n <= 3; n++ {
		for _, flag := range []bool{false, true} {
			fmt.Fprintln(&input, n, boolDigit(flag))
			size := min(n, 2)
			fmt.Fprintln(&want, 1100+size*11, identity, mapSnapshotsVisitExpected(n), size, 272, 9, size)
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("eight count/flag rows: once-only input evaluation, bidirectional value independence, sorted key traversal while deleting the original, callbacks, owner borrow/consume and discarded/guarded Map calls")
}
