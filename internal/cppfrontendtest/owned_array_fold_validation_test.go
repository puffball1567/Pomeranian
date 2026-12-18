package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func ownedArrayFoldShapes() []string {
	return []string{
		`function Step<T>(a:int64,v:T,i:int64):int64{return a+i+1;}function result():int64{const xs:Array<Box<string>>=[box("a"),box("b")];return arrayBoxReduce(xs,Step,39);}`,
		`function Step(a:int32,v:int64):int32{return a+int32(v);}function Step(a:int64,v:int64):int64{return a+v;}function result():int64{const xs:Array<Box<int64>>=[box(1),box(2)];const left=arrayBoxReduce(xs,Step,int32(39));const right=arrayBoxReduceRight(xs,Step,39);return int64(left)==42&&right==42?42:0;}`,
		`function Step(this:string,a:int64,v:int64,i:int64):int64{return a+(len(this)==3?v:0);}function result():int64{const xs:Array<Box<int64>>=[box(1),box(2)];const tag="tag";return arrayBoxReduceRight(xs,tag.Step,39);}`,
		`type H={items:Array<Box<int64>>};function Sum(h:H):int64{return arrayBoxReduce(h.items,(a:int64,v:int64):int64=>a+v,18);}function Forward(h:H):int64{return Sum(h);}function result():int64{const xs:Array<Box<int64>>=[box(1),box(2)];const h:H={items:xs};return Forward(h)+arrayBoxReduceRight(h.items,(a:int64,v:int64):int64=>a+v,18);}`,
		`type H={items:Array<Box<int64>>};function Make():H{const xs:Array<Box<int64>>=[box(1)];return {items:xs};}function result():int64{return arrayBoxReduce(Make().items,(a:int64,v:int64):int64=>a+v,41);}`,
		`type S={total:int64;items:Array<int64>};function Step(a:S,v:int64):S{return {total:a.total+v,items:append(a.items,v)};}function result():int64{const xs:Array<Box<int64>>=[box(1),box(2)];let seed:S={total:39,items:[]};const r=arrayBoxReduce(xs,Step,seed);const other=arrayBoxReduceRight(xs,Step,{total:39,items:[]});return seed.total==39&&len(seed.items)==0&&other.total==42&&len(other.items)==2&&r.total==42&&len(r.items)==2&&arrayRead(r.items,0).value==1&&arrayRead(r.items,1).value==2?42:0;}`,
		`function Step(a:int64,v:int64):int64{return a+v;}function Fold(xs:Array<Box<int64>>,cb:(a:int64,v:int64)=>int64):int64{return arrayBoxReduce(xs,cb??Step,39);}function result():int64{const xs:Array<Box<int64>>=[box(1),box(2)];return Fold(xs,null);}`,
		`function result():int64{const xs:Array<Box<string>>=[box("a"),box("b")];const separator="\0雪";const left=arrayBoxReduce(xs,(a:string,v:string,i:int64):string=>a+separator+v,"start");const right=arrayBoxReduceRight(xs,(a:string,v:string,i:int64):string=>a+separator+v,"start");return left=="start\0雪a\0雪b"&&right=="start\0雪b\0雪a"?42:0;}`,
		`function Narrow(a:int32,v:int64):int32{return a+int32(v);}function result():int64{const xs:Array<Box<int64>>=[box(1),box(41)];const yes=arrayBoxReduce(xs,(a:boolean,v:int64):boolean=>a||v==41,false);const number=arrayBoxReduceRight(xs,(a:float64,v:int64):float64=>a+float64(v),0.0);const narrow=arrayBoxReduce(xs,Narrow,0);return yes&&number==42.0&&narrow==42?42:0;}`,
		`function result():int64{let xs:Array<Box<int64>>=[box(4),box(2)];const base=(v:int64):boolean=>v>0;const p=base;const step=(a:int64,v:int64):int64=>a+v;const inc=(v:int64):int64=>v+1;const compare=(a:int64,b:int64):int64=>a<b?-1:(a>b?1:0);const key=(v:int64):int64=>v;const counted=arrayBoxCountIf(xs,p);const first=arrayBoxFindIndex(xs,p);const last=arrayBoxFindLastIndex(xs,p);const some=arrayBoxSome(xs,p);const every=arrayBoxEvery(xs,p);const changed=arrayBoxTransform(xs,inc);const kept=arrayBoxRetain(xs,p);const sorted=arrayBoxSort(xs,compare);const keyed=arrayBoxSortBy(xs,key);const left=arrayBoxReduce(xs,step,34);const right=arrayBoxReduceRight(xs,step,34);return counted==2&&first==0&&last==1&&some&&every&&changed==2&&kept==0&&sorted==2&&keyed==2&&left==42&&right==42?42:0;}`,
	}
}

func ownedArrayFoldModules() map[string]string {
	return map[string]string{
		"fold.kirsrc": `export type Owners=Array<Box<int64>>;function Step(a:int64,v:int64):int64{return a*10+v;}export function Left(xs:Owners):int64{return arrayBoxReduce(xs,Step,0);}export function Right(xs:Owners):int64{return arrayBoxReduceRight(xs,Step,0);}`,
		"api.kirsrc":  `export {Owners,Left,Right} from "./fold.kirsrc";`,
		"main.kirsrc": `import {Owners,Left,Right} from "./api.kirsrc";function result():int64{const xs:Owners=[box(1),box(2)];return Left(xs)==12&&Right(xs)==21&&arrayBoxRead(xs,0).value==1?42:0;}`,
	}
}

func ownedArrayFoldBadSources() []ownedArrayCrossBadSource {
	return []ownedArrayCrossBadSource{
		{`function result():int64{const xs:Array<Box<int64>>=[];const moved=xs;return arrayBoxReduce(xs,(a:int64,v:int64):int64=>a,0);}`, false},
		{`function result():int64{const xs:Array<Box<int64>>=[];const cb:(a:int64,v:int64)=>int64=null;return arrayBoxReduce(xs,cb,0);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxReduce(xs,(a:int64,v:int64):int64=>a);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxReduce(xs,(a:int64,v:boolean):int64=>a,0);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxReduceRight(xs,(a:int64,v:int64,i:uint64):int64=>a,0);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxReduce(xs,(a:int64,v:int64):boolean=>true,0)?42:0;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxReduce(xs,(a:int64,v:int64):int64=>a,"seed");}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const r=arrayBoxReduce(xs,(a:Box<int64>,v:int64):Box<int64>=>a,box(0));return boxRead(r);}`, true},
		{`type S={owner:Box<int64>};function result():int64{const xs:Array<Box<int64>>=[];const seed:S={owner:box(0)};const r=arrayBoxReduce(xs,(a:S,v:int64):S=>a,seed);return 42;}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];const owner=box(1);return arrayBoxReduce(xs,(a:int64,v:int64):int64=>a+boxRead(owner),0);}`, true},
		{`function result():int64{let xs:Array<Box<int64>>=[];return arrayBoxReduce(xs,(a:int64,v:int64):int64=>a+arrayBoxPop(xs).value,0);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];return arrayBoxReduce<int64>(xs,(a:int64,v:int64):int64=>a,0);}`, true},
		{`function result():int64{const xs:Array<Box<int64>>=[];let cb=(a:int64,v:int64):int64=>a+v;return arrayBoxReduce(xs,cb,0);}`, true},
	}
}

func TestCPPFrontendOwnedArrayFoldShapes(t *testing.T) {
	graphs := []map[string]string{ownedArrayFoldModules()}
	for _, s := range ownedArrayFoldShapes() {
		graphs = append(graphs, map[string]string{"main.kirsrc": s})
	}
	for i, files := range graphs {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, files)
			cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}

func TestCPPFrontendOwnedArrayFoldRejections(t *testing.T) {
	for i, c := range ownedArrayFoldBadSources() {
		out, err := generateCPPImport(t, c.source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid fold accepted", i, err)
		}
	}
}

func TestCPPFrontendOwnedArrayFoldCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(ownedArrayFoldFiles(), false)
	add(ownedArrayFoldModules(), false)
	add(map[string]string{"main.kirsrc": ownedArrayFoldAllocationSource}, false)
	for _, s := range ownedArrayFoldShapes() {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, c := range ownedArrayFoldBadSources() {
		add(map[string]string{"main.kirsrc": c.source}, c.frontendReject)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs: thirteen valid, one downstream ownership rejection, twelve frontend rejections", len(cases))
}
