package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"strconv"
	"testing"
)

func checkedValueMethodInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	var inputs []standardTextCompilerInput
	add := func(files map[string]string, reject bool) {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), reject})
	}
	for _, s := range []string{
		`function result():int64{const m=new Map<string,int64>().set("a",42);return m.get("a").value;}`,
		`function result():int64{const m=new Map<uint8,string>().set(255,"x");return len(m.delete(255));}`,
		`function result():int64{const m=new Map<string,int64>().set("a",42);let n=0;for(const {key,value} of m.entries()){n+=value;}return n;}`,
		`function result():int64{const m=new Map<string,int64>().set("a",42);let n=0;for(const entry of m.entries()){n+=entry.value;}return n;}`,
		`function result():int64{const m=new Map<int64,int64>().set(1,42);const rows=m.entries();let n=0;for(const [i,{key,value}] of rows.entries()){n+=i+value;}return n;}`,
		`function result():int64{const m=new Map<string,int64>().set("a",42);const get=0;return m.get("a").value;}`,
		`function get(this:Map<string,int64>,key:string):int64{return 42;}function result():int64{return new Map<string,int64>().get("a");}`,
		`function F<T extends comparable>(m:Map<string,T>,v:T):T{return m.set("x",v).get("x").value;}function result():int64{return F(new Map<string,int64>(),42);}`,
		`function result():int64{const m=new Map<string,Array<string>>().set("a",["owned-long-012345678901234567890"]);return len(m.get("a").value.read(0).value);}`,
		`function F(v:int64):void{}function result():int64{const m=new Map<string,(v:int64)=>void>().set("x",F).set("none",null);m.get("x").value?.(42);m.get("none").value?.(42);return 0;}`,
		`function result():int64{const xs:Array<int64>=[1,2];return xs.append(3).pop().value;}`,
		`function result():int64{const xs:Array<int64>=[];const item=xs.shift();return item.ok?1:len(item.rest);}`,
		`function result():int64{const xs:[2]int64=[1,2];const r=xs.read(-1);const w=xs.write(99,3);return (r.ok?1:0)+(w.ok?1:0);}`,
		`function F<T extends comparable>(xs:Array<T>,v:T):T{return xs.append(v).pop().value;}function result():int64{const xs:Array<int64>=[];return F(xs,42);}`,
		`function result():int64{const xs:Array<Array<int64>>=[[1]];return xs.pop().value.read(0).value;}`,
		`function result():int64{const r={get:1,read:2};return r.get+r.read;}`,
	} {
		add(map[string]string{"main.kirsrc": s}, false)
	}
	for _, index := range extractIndexTypes {
		add(map[string]string{"main.kirsrc": `function F(xs:Array<int64>,fixed:[2]int64,i:` + index + `):int64{xs.write(i,1);fixed.write(i,1);xs.removeAt(i);return xs.read(i).value+fixed.read(i).value;}function result():int64{return 0;}`}, false)
	}
	profiles := mapSnapshotProfiles()
	for i := 0; i < len(profiles); i += 30 {
		add(map[string]string{"main.kirsrc": valueMapMethodSource(profiles[i:min(i+30, len(profiles))])}, false)
	}
	for _, s := range []string{
		`function result():int64{const m=new Map<string,int64>();return m.get(1).value;}`,
		`function result():int64{const m=new Map<uint8,int64>();return m.set(256,1).get(1).value;}`,
		`function result():int64{const m=new Map<int64,string>();return len(m.set(1,true));}`,
		`function result():int64{const m=new Map<int64,int64>();return len(m.merge(new Map<string,int64>()));}`,
		`function result():int64{const m=new Map<int64,int64>();return len(m.delete());}`,
		`function result():int64{const m=new Map<int64,int64>();return m.has(1,2)?1:0;}`,
		`function result():int64{const m=new Map<int64,int64>();return len(m.keys(1));}`,
		`function result():int64{const m=new Map<int64,int64>();const f=m.get;return 0;}`,
		`function result():int64{const m=new Map<int64,int64>();m.get?.(1);return 0;}`,
		`function result():int64{const m=new Map<int64,int64>();return m.get<int64>(1).value;}`,
		`function result():int64{const m=new Map<int64,int64>();for(const [key,value] of m.entries()){}return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.read(1.0).value;}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.write(0,true).value);}`,
		`function result():int64{const xs:[1]int64=[1];return len(xs.append(2));}`,
		`function result():int64{const xs:[1]int64=[1];return xs.pop().value;}`,
		`function result():int64{const xs:Array<int64>=[1];return len(xs.append());}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.removeAt(true).value;}`,
		`function result():int64{const xs:Array<int64>=[1];const f=xs.read;return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];xs.read?.(0);return 0;}`,
		`function result():int64{const xs:Array<int64>=[1];return xs.read<int64>(0).value;}`,
		`function result():int64{const m=new Map<float64,int64>();return 0;}`,
		`function get(this:Map<string,int64>,key:string):int64{return 0;}function result():int64{return new Map<int64,int64>().get(1);}`,
		`function get(this:Map<string,int64>,key:string):int64{return 0;}function result():int64{const get=0;return new Map<string,int64>().get("a");}`,
	} {
		add(map[string]string{"main.kirsrc": s}, true)
	}
	return inputs
}

func testCheckedValueMethodInputs(t *testing.T) {
	inputs := checkedValueMethodInputs(t)
	accepted := 0
	for i, c := range inputs {
		if !c.reject {
			accepted++
		}
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: c.path, Emit: "cpp"}, nil)
			if c.reject {
				if err == nil || len(out) != 0 {
					t.Fatal("invalid value method accepted", err)
				}
			} else if err != nil || len(out) == 0 {
				t.Fatal("valid value method rejected", err)
			}
		})
	}
	t.Logf("%d graphs: %d accepted / %d rejected", len(inputs), accepted, len(inputs)-accepted)
}

func testValueMethodMapRangeInputs(t *testing.T) {
	for i, source := range mapRangesFrontendRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid Map range accepted", i, err)
		}
	}
}

func testValueMethodIterationInputs(t *testing.T) {
	inputs := dynamicIterationRejections()
	// Focus on iterator binding and shape rules rather than separate concat
	// and direct Map iteration capabilities.
	for _, i := range []int{0, 1, 2, 3, 4, 5, 6, 15, 16} {
		out, err := generateCPPImport(t, inputs[i], sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid array iteration accepted", i, err)
		}
	}
}
