package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testFloatingNeighborLibrary(t *testing.T) {
	source := `export function Wide(a:float64,b:float64):float64{return nextAfter(copySign(nextUp(a),b),a);}export c function small(a:float32,b:float32):float32{return copySign(nextDown(a),b);}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{Library: "floating_neighbors"})
	artifact, err := kir.EmitLibrary(m, kir.BackendCPP, "floating_neighbors")
	if err != nil {
		t.Fatal(err)
	}
	cabi, err := kir.EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	client := `// @koichiro
#include "library.hpp"
#include "cabi.h"
#include <bit>
#include <cmath>
#include <iostream>
int main(){std::uint64_t a,b;std::uint32_t c,d;while(std::cin>>a>>b>>c>>d){
const auto wide=floating_neighbors::Wide(std::bit_cast<double>(a),std::bit_cast<double>(b));
const auto narrow=small(std::bit_cast<float>(c),std::bit_cast<float>(d));
std::cout<<(std::isnan(wide)?std::uint64_t{0x7ff8000000000000}:std::bit_cast<std::uint64_t>(wide))<<' '
<<(std::isnan(narrow)?std::uint32_t{0x7fc00000}:std::bit_cast<std::uint32_t>(narrow))<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.hpp": artifact.Header, "library.cpp": append([]byte("// @koichiro\n"), artifact.Source...), "cabi.h": cabi, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkNativeOwnerKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "library.cpp"), filepath.Join(dir, "client.cpp"))
	var input, want strings.Builder
	rows := floatingNeighborInputs()[:256]
	for _, r := range rows {
		fmt.Fprintln(&input, r.a, r.b, r.c, r.d)
		a, b := math.Float64frombits(r.a), math.Float64frombits(r.b)
		wide := handwrittenNextAfter64(math.Copysign(math.Nextafter(a, math.Inf(1)), b), a)
		c, d := math.Float32frombits(r.c), math.Float32frombits(r.d)
		narrow := handwrittenFloatingNeighbors32(math.Nextafter32(c, float32(math.Inf(-1))), d)[0]
		fmt.Fprintln(&want, floatingMathBits64(wide), floatingMathBits32(narrow))
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
	t.Logf("%d separately compiled C++/C ABI client pairs", len(rows))
}
