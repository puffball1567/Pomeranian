package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const recordWritesSource = `type Point={x:int64,y:int64};
type RecordBox={rows:[2]Point,values:[2]int64,step:(v:int64)=>int64,flag:boolean};
function Inc(v:int64):int64{return v+1;}
function Change(p:Point):Point{p.x+=3;++p.y;return p;}
function Evaluate(x:int64):int64{
 const original:Point={x:x,y:x+1};let p=original;p.x+=2;p.y--;p=Change(p);
 let box:RecordBox={rows:[original,p],values:[1,2],step:null,flag:false};
 const saved=box;
 let index=1;box.rows[index].x+=x;box.rows[0].y=box.rows[1].y;
 box.values[0]=x;box.values[1]*=3;box.step=Inc;box.flag=true;
 let outer=[box];outer[0].rows[0]=p;outer[0].rows[1].y-=2;
 for(let i=0;i<2;i++,outer[0].rows[0].x++){outer[0].values[i]+=i;}
 const mutate=(v:Point):Point=>{v.x+=4;return v;};
 return original.x+saved.rows[1].x+box.rows[1].x+outer[0].rows[0].x+outer[0].rows[1].y+outer[0].values[1]+box.step(mutate(p).x)+(box.flag?1:0);
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordWritesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordWritesSource, func(x int64) int64 {
		type point struct{ x, y int64 }
		type boxType struct {
			rows   [2]point
			values [2]int64
			step   func(int64) int64
			flag   bool
		}
		original := point{x, x + 1}
		p := original
		p.x += 2
		p.y--
		change := func(p point) point { p.x += 3; p.y++; return p }
		p = change(p)
		box := boxType{rows: [2]point{original, p}, values: [2]int64{1, 2}}
		saved := box
		index := 1
		box.rows[index].x += x
		box.rows[0].y = box.rows[1].y
		box.values[0] = x
		box.values[1] *= 3
		box.step = func(v int64) int64 { return v + 1 }
		box.flag = true
		outer := [1]boxType{box}
		outer[0].rows[0] = p
		outer[0].rows[1].y -= 2
		for i := 0; i < 2; i++ {
			outer[0].values[i] += int64(i)
			outer[0].rows[0].x++
		}
		mutate := func(v point) point { v.x += 4; return v }
		return original.x + saved.rows[1].x + box.rows[1].x + outer[0].rows[0].x + outer[0].rows[1].y + outer[0].values[1] + box.step(mutate(p).x) + 1
	})
}

func TestCPPFrontendRecordWriteRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`const p={x:1};p.x=2;return 0;`,
		`p.x=2;let p={x:1};return 0;`,
		`missing.x=2;return 0;`,
		`let p={x:1};p.z=2;return 0;`,
		`let p={x:1};p.x="bad";return 0;`,
		`let p={x:1};p.x+="bad";return 0;`,
		`let p={x:1};p.x<<=-1;return 0;`,
		`let p={x:true};p.x++;return 0;`,
		`let p={x:[1]};p.x[true]=2;return 0;`,
		`let p={x:[1]};p.x[1]=2;return 0;`,
		`let p={x:1};p.x[0]=2;return 0;`,
		`let p={x:1};p.x.y=2;return 0;`,
		`const p={x:1};const f=():int64=>{p.x++;return p.x;};return f();`,
		`let p={x:true};p.x&&=1;return 0;`,
	} {
		if out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`}`); err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid field write accepted: %s", body)
		}
	}
}

func TestCPPFrontendRecordWriteTraps(t *testing.T) {
	for _, body := range []string{
		`let p={x:[1]};let i=1;p.x[i]=2;return 0;`,
		`let p={x:1};p.x/=0;return 0;`,
		`let p=[{x:1}];let i=-1;++p[i].x;return 0;`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`}`) })
	}
}

func recordWriteWidth[T fixedInteger](t *testing.T, name string) {
	source := fmt.Sprintf(`function Evaluate(x:int64):int64{
 let p={value:%s(x)};
 p.value+=3;p.value*=5;p.value-=7;p.value/=3;p.value%%=11;
 p.value^=5;p.value|=2;p.value&=31;p.value<<=uint8(2);p.value>>=uint64(1);
 ++p.value;p.value++;--p.value;p.value--;
 return int64(p.value);
 }function result():int64{return Evaluate(5);}`, name)
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		p := struct{ value T }{T(x)}
		p.value += 3
		p.value *= 5
		p.value -= 7
		p.value /= 3
		p.value %= 11
		p.value ^= 5
		p.value |= 2
		p.value &= 31
		p.value <<= uint8(2)
		p.value >>= uint64(1)
		p.value++
		p.value++
		p.value--
		p.value--
		return int64(p.value)
	})
}

func TestCPPFrontendRecordWriteWidths(t *testing.T) {
	t.Run("int8", func(t *testing.T) { recordWriteWidth[int8](t, "int8") })
	t.Run("int16", func(t *testing.T) { recordWriteWidth[int16](t, "int16") })
	t.Run("int32", func(t *testing.T) { recordWriteWidth[int32](t, "int32") })
	t.Run("int64", func(t *testing.T) { recordWriteWidth[int64](t, "int64") })
	t.Run("uint8", func(t *testing.T) { recordWriteWidth[uint8](t, "uint8") })
	t.Run("uint16", func(t *testing.T) { recordWriteWidth[uint16](t, "uint16") })
	t.Run("uint32", func(t *testing.T) { recordWriteWidth[uint32](t, "uint32") })
	t.Run("uint64", func(t *testing.T) { recordWriteWidth[uint64](t, "uint64") })
}

func TestCPPFrontendRecordWriteSelectors(t *testing.T) {
	out, diagnostic, err := invoke(t, buildFrontend(t), `function First():int64{return 0;}function Second():int64{return 0;}function RHS():int64{return 3;}function result():int64{let p=[{values:[1]}];p[First()].values[Second()]+=RHS();return p[0].values[0];}`)
	if err != nil {
		t.Fatalf("%v %s", err, diagnostic)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range m.Functions {
		names[f.Symbol] = f.Name
	}
	writes := 0
	for _, f := range m.Functions {
		for _, s := range f.Body {
			if s.Op == "value-update" {
				writes++
				if len(s.Path) != 3 || s.Path[0].Index == nil || s.Path[1].Field != "values" || s.Path[2].Index == nil || s.Value == nil {
					t.Fatal("incorrect mixed selector path")
				}
				if names[s.Path[0].Index.Target] != "First" || names[s.Path[2].Index.Target] != "Second" || names[s.Value.Target] != "RHS" {
					t.Fatal("selector/RHS order changed")
				}
			}
		}
	}
	if writes != 1 {
		t.Fatalf("expected one path update, got %d", writes)
	}
}
