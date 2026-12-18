package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func ownedAlgorithmAliases(files map[string]string) map[string]string {
	replace := strings.NewReplacer("arrayBoxMap(", "map(", "arrayBoxFlatMap(", "flatMap(", "arrayBoxReduce(", "reduce(", "arrayBoxReduceRight(", "reduceRight(", "arrayBoxFindIndex(", "findIndex(", "arrayBoxFindLastIndex(", "findLastIndex(", "arrayBoxSome(", "some(", "arrayBoxEvery(", "every(", "arrayBoxCountIf(", "countIf(", "arrayBoxForEach(", "forEach(")
	out := make(map[string]string, len(files))
	for name, source := range files {
		out[name] = replace.Replace(source)
	}
	return out
}

func TestCPPFrontendOwnedAlgorithmsMap(t *testing.T) {
	checkOwnedArrayMapMatrix(t, ownedAlgorithmAliases(ownedArrayMapFiles()))
}
func TestCPPFrontendOwnedAlgorithmsFold(t *testing.T) {
	checkOwnedArrayFoldMatrix(t, ownedAlgorithmAliases(ownedArrayFoldFiles()))
}
func TestCPPFrontendOwnedAlgorithmsQueries(t *testing.T) {
	checkOwnedArrayQueriesMatrix(t, ownedAlgorithmAliases(ownedArrayQueryFiles()))
}

func TestCPPFrontendOwnedAlgorithmsCanonicalIR(t *testing.T) {
	for name, files := range map[string]map[string]string{"map": ownedArrayMapFiles(), "fold": ownedArrayFoldFiles(), "queries": ownedArrayQueryFiles()} {
		t.Run(name, func(t *testing.T) {
			direct := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
			alias := standardTextModule(t, ownedAlgorithmAliases(files), "main.kirsrc", sourcecompiler.Options{})
			a, _, err := kir.Encode(direct)
			if err != nil {
				t.Fatal(err)
			}
			b, _, err := kir.Encode(alias)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(a, b) {
				t.Fatal("standard and explicit owner APIs must lower to identical KIR")
			}
		})
	}
}
