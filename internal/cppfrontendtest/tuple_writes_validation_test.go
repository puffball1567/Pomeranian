package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strings"
	"testing"
)

func tupleWritesShapes() []string {
	return []string{
		`function result():int64{let pair:[int8,uint64,string,boolean]=[40,1,"a",false];pair[0]++;++pair[0];pair[1]<<=uint8(1);pair[1]>>=uint16(1);pair[2]+="b";pair[3]||=true;return pair[3]&&pair[2]=="ab"?int64(pair[0]):0;}`,
		`function result():int64{let pair:[float32,float64]=[21.0,42.0];pair[0]*=2.0;pair[1]/=2.0;return pair[0]==42.0&&pair[1]==21.0?42:0;}`,
		`function result():int64{let pair:[complex64,complex128]=[complex64(20.0,1.0),complex128(21.0,0.0)];pair[0]+=complex64(1.0,-1.0);pair[1]*=complex128(2.0,0.0);return real(pair[0])==21.0&&real(pair[1])==42.0?42:0;}`,
		`function Plus(n:int64):int64{return n+1;}function result():int64{let pair:[(n:int64)=>int64,]=[null];pair[0]??=Plus;return pair[0](41);}`,
		`class Counter{pair:[int64,boolean];constructor(n:int64){this.pair=[n,false];}Read():int64{return this.pair[1]?this.pair[0]:0;}}function result():int64{let c=new Counter(40);c.pair[0]+=2;c.pair[1]||=true;return c.Read();}`,
		`function result():int64{let pair:[[int64,int64],[2]int64]=[[1,2],[40,0]];pair[0][0]=pair[1][0];[pair[0][1],pair[1][1]]=[2,3];return pair[0][0]+pair[0][1];}`,
		`function result():int64{let pair:[int8,]=[127];pair[0]++;--pair[0];pair[0]%=int8(85);return int64(pair[0]);}`,
		`function result():int64{let pair:[int64,]=[40];for(let i=0;i<2;pair[0]++,i++){}return pair[0];}`,
		`function result():int64{let pair:[[int64,int64],]=[[0,0]];const other:[int64,int64]=[42,1];[...pair[0]]=other;return pair[0][0];}`,
		`function result():int64{let pair:[int64,]=[0];pair[0x0]=42;return pair[0b0];}`,
		`function result():int64{let pair:[Array<string>,Map<string,int64>]=[["before"],mapSet(new Map<string,int64>(),"answer",40)];const saved=pair;const [...rest]=pair;pair[0]=append(pair[0],"after");pair[1]=mapSet(pair[1],"answer",42);return len(saved[0])==1&&len(pair[0])==2&&arrayRead(rest[0],0).value=="before"&&mapGet(saved[1],"answer").value==40?mapGet(pair[1],"answer").value:0;}`,
		"type Wide=[" + strings.Repeat("int64,", 64) + "];function result():int64{let wide:Wide=[" + strings.TrimSuffix(strings.Repeat("0,", 64), ",") + "];wide[63]=42;return wide[63];}",
	}
}
func tupleWritesBadSources() []string {
	bodies := []string{
		`const pair:[int64,]=[0];pair[0]=42;`,
		`let pair:[int64,]=[0];pair[1]=42;`,
		`let pair:[int64,]=[0];pair[-1]=42;`,
		`let pair:[int64,]=[0];let i=0;pair[i]=42;`,
		`let pair:[int64,]=[0];pair[true]=42;`,
		`let pair:[int64,]=[0];pair[0.0]=42;`,
		`let pair:[int64,]=[0];pair[0]="wrong";`,
		`let pair:[boolean,]=[false];pair[0]+=true;`,
		`let pair:[]=[];pair[0]=42;`,
		`const rows:[1][int64,]=[[0]];rows[0][0]++;`,
		`let pair:[int64,];pair[0]=42;`,
		`let rows:[1][int64,]=[[0]];rows[1][0]=42;`,
		`let pair:[int64,]=[0];pair[0]<<=-1;`,
		`let pair:[int64,]=[0];[pair[1]]=[42];`,
		`let box={pair:[0]};const pair:[int64,]=[0];[pair[0]]=[42];`,
		`let pair:[boolean,]=[false];let i=0;pair[i]||=true;`,
		`let pair:[int64,]=[0];pair[0]??=42;`,
		`let pair:[int64,]=[0];pair["0"]=42;`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, "function result():int64{"+body+"return 0;}")
	}
	sources = append(sources,
		`class A{pair:[int64,];constructor(){this.pair=[0];}Bad():void{this.pair[0]=42;}}function result():int64{return 0;}`,
		`class A{readonly pair:[int64,];constructor(){this.pair=[0];}}function result():int64{let value=new A();value.pair[0]=42;return 0;}`,
	)
	return sources
}
func TestCPPFrontendTupleWritesShapes(t *testing.T) {
	for i, source := range tupleWritesShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendTupleWritesRejections(t *testing.T) {
	for i, source := range tupleWritesBadSources() {
		cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(cpp) != 0 {
			t.Fatal("invalid tuple write accepted", i, err)
		}
	}
}
func TestCPPFrontendTupleWritesCompilerMemory(t *testing.T) {
	var cases []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	add(tupleWritesFiles(), false)
	add(map[string]string{"main.kirsrc": tupleWritesEffects}, false)
	add(map[string]string{"main.kirsrc": tupleWritesFreestanding}, false)
	for _, source := range tupleWritesShapes() {
		add(map[string]string{"main.kirsrc": source}, false)
	}
	for _, source := range tupleWritesBadSources() {
		add(map[string]string{"main.kirsrc": source}, true)
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d compiler graphs including %d normal rejections", len(cases), len(tupleWritesBadSources()))
}
