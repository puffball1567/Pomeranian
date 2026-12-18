package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func testMapBulkModules(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"table.kirsrc": `export function make(keys:Array<string>,values:Array<string>):{ok:boolean,value:Map<string,string>}{return mapFromArrays(keys,values);}export function merge(a:Map<string,string>,b:Map<string,string>):Map<string,string>{return mapMerge(a,b);}`,
		"main.kirsrc":  `import {make,merge} from "./table.kirsrc";function result():int64{const keys:Array<string> = ["a","a","b"];const values:Array<string> = ["first","last-owned-012345678901234567890","tail"];const made=make(keys,values);let right=new Map<string,string>();right=mapSet(right,"b","replacement");const joined=merge(made.value,right);return (made.ok?10000:0)+len(joined)*1000+len(mapGet(joined,"a").value)*10+len(mapGet(joined,"b").value);}`,
	})
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	table := map[string]string{}
	keys := []string{"a", "a", "b"}
	values := []string{"first", "last-owned-012345678901234567890", "tail"}
	for i, key := range keys {
		table[key] = values[i]
	}
	table["b"] = "replacement"
	want := 10000 + len(table)*1000 + len(table["a"])*10 + len(table["b"])
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
