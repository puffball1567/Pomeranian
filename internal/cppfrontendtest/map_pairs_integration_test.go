package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestCPPFrontendMapPairsCLI(t *testing.T) {
	var output, diagnostic bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{
		"-frontend", buildFrontend(t), "-executable", "../../examples/map-pairs.kirsrc",
	}, nil, &output, &diagnostic)
	if err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(output.Bytes()), "", "42\n",
		[]string{"O0", "O2", "asan", "valgrind"})
}

func TestCPPFrontendMapPairsModules(t *testing.T) {
	module := standardTextModule(t, map[string]string{
		"main.kirsrc": `import {Snapshot,Rebuild} from "./pairs.kirsrc";
function result():int64{
 let table=new Map<string,string>();
 table=mapSet(table,"key","owned-012345678901234567890");
 const saved=Snapshot(table);table=mapDelete(table,"key");
 const rebuilt=Rebuild(saved);
 return len(table)+len(mapGet(rebuilt,"key").value);
}`,
		"pairs.kirsrc": `export type Pair=[string,string];
export function Snapshot(table:Map<string,string>):Array<Pair>{return table.pairs();}
export function Rebuild(pairs:Array<Pair>):Map<string,string>{return mapFromPairs(pairs);}`,
	}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%d\n", len("owned-012345678901234567890"))
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", want, []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
