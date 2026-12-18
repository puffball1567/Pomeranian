package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func tupleAliasShapeSources() []string {
	wide := strings.Repeat("int64,", 64)
	items := strings.TrimSuffix(strings.Repeat("1,", 64), ",")
	return []string{
		`type Pair=[Later,boolean,];type Later=int64;
function result():int64{const value:Pair=[42,true];return value[1]?value[0]:0;}`,
		`type Only=[int64,];
function result():int64{const value:Only=[42];return value[0];}`,
		`type Pair=[int64,boolean];type Rows=[2]Pair;
function result():int64{const rows:Rows=[[20,true],[22,false]];return rows[0][0]+rows[1][0];}`,
		`type Pair=[int64,boolean];type Read=(value:int64,fallback:boolean)=>Pair;
function result():int64{const read:Read=(value:int64,fallback:boolean):Pair=>[value,fallback];const [value,ok]=read(42,true);return ok?value:0;}`,
		`type Pair=[Map<string,int64>,(value:int64,other:int64)=>int64,];
function Add(value:int64,other:int64):int64{return value+other;}
function result():int64{const pair:Pair=[mapSet(new Map<string,int64>(),"a",40),Add];return pair[1](mapGet(pair[0],"a").value,2);}`,
		`type Row=[min(2,3)]int64;
function result():int64{const row:Row=[20,22];return row[0]+row[1];}`,
		`type Packet=[Array<[string,int64]>,{count:int64,valid:boolean},];
function result():int64{const packet:Packet=[[["answer",40]],{count:2,valid:true}];return arrayRead(packet[0],0).value[1]+packet[1].count;}`,
		fmt.Sprintf("type Wide=[%s];function result():int64{const wide:Wide=[%s];return wide[0]+wide[63]+40;}", wide, items),
	}
}

func tupleAliasBadSources() []string {
	overwide := strings.Repeat("int64,", 64) + "boolean"
	nested := "int64"
	for range 34 {
		nested = "[" + nested + ",boolean]"
	}
	return []string{
		`type Pair=[int64,];function result():int64{const value:Pair=[1,2];return 0;}`,
		`type Pair=[int64,string];function result():int64{const value:Pair=[true,1];return 0;}`,
		`type Pair=[int64,string];function result():int64{const value:Pair=[1,"x"];return value[2];}`,
		`type Pair=[int64,string];function result():int64{const value:Pair=[1,"x"];let index=0;return value[index];}`,
		`type Pair=[int64];function result():int64{return 0;}`,
		`type Pair=[,];function result():int64{return 0;}`,
		`type Pair=[,int64];function result():int64{return 0;}`,
		`type Pair=[int64,,boolean];function result():int64{return 0;}`,
		`type Pair=[int64,boolean;function result():int64{return 0;}`,
		`type Pair=[void,boolean];function result():int64{return 0;}`,
		`type Pair=[Missing,boolean];function result():int64{return 0;}`,
		`type Pair=[int64,Pair];function result():int64{return 0;}`,
		`type Pair=[int64,Other];type Other=[boolean,Pair];function result():int64{return 0;}`,
		`function Bad<T>(value:T):int64{type Pair=[T,int64];return 0;}function result():int64{return 0;}`,
		"type Pair=[" + overwide + "];function result():int64{return 0;}",
		"type Pair=" + nested + ";function result():int64{return 0;}",
	}
}

func TestCPPFrontendTupleAliasShapes(t *testing.T) {
	for i, source := range tupleAliasShapeSources() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}

func TestCPPFrontendTupleAliasRejections(t *testing.T) {
	for i, source := range tupleAliasBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid tuple alias accepted", i, err)
		}
	}
}

func TestCPPFrontendTupleAliasCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(tupleAliasFiles(), false)
	add(map[string]string{"main.kirsrc": tupleAliasEffects}, false)
	for _, source := range tupleAliasShapeSources() {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, source := range tupleAliasBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(tupleAliasBadSources()))
}
