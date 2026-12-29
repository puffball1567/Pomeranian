package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

const destructureTargetsOrderSource = `import cpp {Reset,Calls,Add} from "demo";
function Index():int64{return int64(Add(Calls(),0)%uint64(2));}
function Values(x:int64):[2]int64{return [int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls()))];}
function Evaluate(x:int64):string {
 Reset();let a=[int64(0),int64(0)];
 [a[Index()],a[Index()]]=Values(x);
 const first=a;const count1=Calls();
 ({v:a[Index()]}={v:int64(Add(uint64(x),Calls()))});
 const second=a;const count2=Calls();
 let box={items:[[int64(0),int64(0)],[int64(0),int64(0)]]};
 [...box.items[Index()]]=Values(x);
 return formatInteger(first[0])+","+formatInteger(first[1])+":"+formatInteger(count1)+"|"+formatInteger(second[0])+","+formatInteger(second[1])+":"+formatInteger(count2)+"|"+formatInteger(box.items[0][0])+","+formatInteger(box.items[0][1])+","+formatInteger(box.items[1][0])+","+formatInteger(box.items[1][1])+":"+formatInteger(Calls());
}
function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendDestructureTargetsEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, destructureTargetsOrderSource, func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		index := func() int { return int(add(count, 0) % 2) }
		values := func() [2]int64 {
			first := int64(add(uint64(x), count))
			second := int64(add(uint64(x), count))
			return [2]int64{first, second}
		}
		var a [2]int64
		rhs := values()
		a[index()] = rhs[0]
		a[index()] = rhs[1]
		first, count1 := a, count
		v := int64(add(uint64(x), count))
		a[index()] = v
		second, count2 := a, count
		var items [2][2]int64
		rest := values()
		items[index()] = rest
		return fmt.Sprintf("%d,%d:%d|%d,%d:%d|%d,%d,%d,%d:%d", first[0], first[1], count1, second[0], second[1], count2,
			items[0][0], items[0][1], items[1][0], items[1][1], count)
	}, true)
}

func TestCPPFrontendDestructureTargetsSingleEvaluation(t *testing.T) {
	source := `function Values():[2]int64{return [3,4];}function Index():int64{return 0;}
function result():int64{let a=[[0,0],[0,0]];[a[Index()][Index()],a[1][1]]=Values();return a[0][0]+a[1][1];}`
	out, diagnostic, err := invoke(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("%v %s", err, diagnostic)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Functions) != 3 || strings.Count(string(out), `"op":"call"`) != 3 || strings.Count(string(out), `"op":"value-set"`) != 2 {
		t.Fatal("destructuring repeated its RHS/selector or bypassed checked value writes")
	}
}

func TestCPPFrontendDestructureTargetsWidths(t *testing.T) {
	var source strings.Builder
	source.WriteString(`function Evaluate(x:int64):int64{let total:int64=0;`)
	var widths []func(int64) int64
	for _, width := range []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"} {
		fmt.Fprintf(&source, `let box_%s={values:[%s(0),%s(0)]};[box_%s.values[0],box_%s.values[1]]=[%s(x),%s(x+1)];total+=int64(box_%s.values[0])+int64(box_%s.values[1]);`,
			width, width, width, width, width, width, width, width, width)
	}
	source.WriteString(`let flags={values:[false,false]};[flags.values[0],flags.values[1]]=[x<0,x==0];return total+(flags.values[0]?1:0)+(flags.values[1]?2:0);}function result():int64{return Evaluate(5);}`)
	widths = []func(int64) int64{
		func(x int64) int64 { return int64(int8(x)) }, func(x int64) int64 { return int64(uint8(x)) },
		func(x int64) int64 { return int64(int16(x)) }, func(x int64) int64 { return int64(uint16(x)) },
		func(x int64) int64 { return int64(int32(x)) }, func(x int64) int64 { return int64(uint32(x)) },
		func(x int64) int64 { return x }, func(x int64) int64 { return int64(uint64(x)) },
	}
	checkScalarLoopDifferential(t, source.String(), func(x int64) int64 {
		var total int64
		for _, cast := range widths {
			total += cast(x) + cast(x+1)
		}
		if x < 0 {
			total++
		}
		if x == 0 {
			total += 2
		}
		return total
	})
}

func TestCPPFrontendDestructureTargetsTraps(t *testing.T) {
	for i, body := range []string{
		`let a={values:[0]};let i=1;[a.values[i]]=[3];`,
		`let a={values:[0]};let i=-1;({x:a.values[i]}={x:3});`,
		`let a={rows:[[0]]};let i=1;[...a.rows[i]]=[3];`,
		`let a={rows:[{x:0}]};let i=1;({...a.rows[i]}={x:3});`,
		`let a={x:0};[a.x]=[Crash()];`,
		`let a={values:[0]};[a.values[Crash()]]=[3];`,
		`let a={rows:[[0]]};let i=1;[a.rows[0][i]]=[3];`,
		`let a={rows:[{x:0}]};let i=1;[a.rows[i].x]=[3];`,
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{`+body+`return 0;}`)
		})
	}
}
