package cppfrontendtest

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

// The oracle uses mathematical relative indices, independently of the emitted
// exclusive-bound loops. Negative starts never require negating the start.
func arraySearchStartOracle[T comparable](values []T, needle T, start int64, reverse bool) int64 {
	n := int64(len(values))
	if start < 0 {
		start += n
	}
	if reverse {
		if start >= n {
			start = n - 1
		}
		for i := start; i >= 0; i-- {
			if values[i] == needle {
				return i
			}
		}
	} else {
		if start < 0 {
			start = 0
		}
		for i := start; i < n; i++ {
			if values[i] == needle {
				return i
			}
		}
	}
	return -1
}

const arraySearchStartSource = `function Evaluate(x:int64):int64{
 const a=[int64(7),int64(2),int64(7),int64(4)];const empty:[0]int64=[];
 const starts=[x,int64(-9223372036854775808),int64(9223372036854775807),int64(-5),int64(-4),int64(-1),int64(0),int64(3),int64(4),int64(5)];
 let total=0;
 for(const p of starts){
  total+=indexOf(a,7,p)*3+lastIndexOf(a,7,p)*7+(includes(a,7,p)?11:0);
  assert(indexOf(empty,0,p)==-1);assert(lastIndexOf(empty,0,p)==-1);assert(!includes(empty,0,p));
  assert(indexOf(a,99,p)==-1);assert(lastIndexOf(a,99,p)==-1);assert(!includes(a,99,p));
 }
 return total;
}function result():int64{return Evaluate(5);}`

func searchStartScalarOracle(x int64) int64 {
	var total int64
	for _, p := range []int64{x, -1 << 63, 1<<63 - 1, -5, -4, -1, 0, 3, 4, 5} {
		a := []int64{7, 2, 7, 4}
		first := arraySearchStartOracle(a, int64(7), p, false)
		last := arraySearchStartOracle(a, int64(7), p, true)
		total += first*3 + last*7
		if first >= 0 {
			total += 11
		}
	}
	return total
}

func TestCPPFrontendArraySearchStartDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arraySearchStartSource, searchStartScalarOracle)
}

func TestCPPFrontendArraySearchStartFreestanding(t *testing.T) {
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true,
		FreestandingMaxArrayElements: 16, FreestandingMaxRecordFields: 16,
	}, strings.NewReader(arraySearchStartSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", searchStartScalarOracle)
}

const arraySearchStartValues = `function Evaluate(x:int64):string{
 const words=["a\0\xff","b","a\0\xff","日本"];const empty:[0]string=[];
 const records=[{v:[uint8(7),uint8(2)],s:"a\0"},{v:[uint8(9),uint8(2)],s:"b"},{v:[uint8(7),uint8(2)],s:"a\0"}];
 const flags=[false,true,false];const small:[3]uint8=[1,2,1];
 const starts=[x,int64(-9223372036854775808),int64(9223372036854775807),int64(-5),int64(-4),int64(-3),int64(-1),int64(0),int64(2),int64(3),int64(4)];
 let out="";
 for(const p of starts){
  out+=formatInteger(indexOf(words,"a\0\xff",p))+","+formatInteger(lastIndexOf(words,"a\0\xff",p))+","+(includes(words,"a\0\xff",p)?"1":"0")+";";
  out+=formatInteger(indexOf(records,{v:[uint8(7),uint8(2)],s:"a\0"},p))+","+formatInteger(lastIndexOf(records,{v:[uint8(7),uint8(2)],s:"a\0"},p))+","+(includes(records,{v:[uint8(7),uint8(2)],s:"a\0"},p)?"1":"0")+";";
  out+=formatInteger(indexOf(flags,false,p))+","+formatInteger(lastIndexOf(flags,false,p))+","+(includes(flags,false,p)?"1":"0")+";";
  out+=formatInteger(indexOf(small,1,p))+","+formatInteger(lastIndexOf(small,1,p))+","+(includes(small,1,p)?"1":"0")+";";
  assert(indexOf(empty,"",p)==-1);assert(lastIndexOf(empty,"",p)==-1);assert(!includes(empty,"",p));
 }
 return out;
}function result():int64{return len(Evaluate(5));}`

func searchStartTriple[T comparable](values []T, needle T, start int64) string {
	first := arraySearchStartOracle(values, needle, start, false)
	last := arraySearchStartOracle(values, needle, start, true)
	included := 0
	if first >= 0 {
		included = 1
	}
	return fmt.Sprintf("%d,%d,%d;", first, last, included)
}

func TestCPPFrontendArraySearchStartValues(t *testing.T) {
	checkTemplateOutput(t, arraySearchStartValues, func(x int64) string {
		type row struct {
			v [2]uint8
			s string
		}
		needle := row{[2]uint8{7, 2}, "a\x00"}
		var out strings.Builder
		for _, p := range []int64{x, -1 << 63, 1<<63 - 1, -5, -4, -3, -1, 0, 2, 3, 4} {
			out.WriteString(searchStartTriple([]string{"a\x00\xff", "b", "a\x00\xff", "日本"}, "a\x00\xff", p))
			out.WriteString(searchStartTriple([]row{needle, {[2]uint8{9, 2}, "b"}, needle}, needle, p))
			out.WriteString(searchStartTriple([]bool{false, true, false}, false, p))
			out.WriteString(searchStartTriple([]uint8{1, 2, 1}, uint8(1), p))
		}
		return out.String()
	}, false)
}

const arraySearchStartOrder = `import cpp {Reset,Calls,Add} from "demo";
function Values(x:int64):[3]int64{return [int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls()))];}
function Needle(x:int64):int64{return int64(Add(uint64(x),Calls()));}
function Start():int64{return int64(Add(Calls(),0)%uint64(5))-2;}
function Evaluate(x:int64):string{
 Reset();const first=indexOf(Values(x),Needle(x),Start());const c1=Calls();
 const last=lastIndexOf(Values(x),Needle(x),Start());const c2=Calls();
 const has=includes(Values(x),Needle(x),Start());
 const empty:[0]int64=[];const absent=indexOf(empty,Needle(x),Start());
 return formatInteger(first)+","+formatInteger(c1)+","+formatInteger(last)+","+formatInteger(c2)+","+(has?"1":"0")+","+formatInteger(absent)+","+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArraySearchStartEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, arraySearchStartOrder, func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		values := func() []int64 {
			a := int64(add(uint64(x), count))
			b := int64(add(uint64(x), count))
			c := int64(add(uint64(x), count))
			return []int64{a, b, c}
		}
		needle := func() int64 { return int64(add(uint64(x), count)) }
		start := func() int64 { return int64(add(count, 0)%5) - 2 }
		a, n, p := values(), needle(), start()
		first := arraySearchStartOracle(a, n, p, false)
		c1 := count
		a, n, p = values(), needle(), start()
		last := arraySearchStartOracle(a, n, p, true)
		c2 := count
		a, n, p = values(), needle(), start()
		has := 0
		if arraySearchStartOracle(a, n, p, false) >= 0 {
			has = 1
		}
		n, p = needle(), start()
		absent := arraySearchStartOracle([]int64{}, n, p, false)
		return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d", first, c1, last, c2, has, absent, count)
	}, true)
}

func TestCPPFrontendArraySearchStartConstants(t *testing.T) {
	var source strings.Builder
	for i, p := range []int64{-1 << 63, 1<<63 - 1, -5, -4, -1, 0, 1, 2, 3, 4} {
		text := strconv.FormatInt(p, 10)
		fmt.Fprintf(&source, `const F%d:int64=indexOf([7,2,7,4],7,%s);const L%d:int64=lastIndexOf([7,2,7,4],7,%s);const H%d:boolean=includes([7,2,7,4],7,%s);`, i, text, i, text, i, text)
	}
	source.WriteString(`const Empty:[0]string=[];const E:int64=lastIndexOf(Empty,"",9223372036854775807);
const W:int64=indexOf(["a\0\xff","b","a\0\xff"],"a\0\xff",-1);
const R:int64=lastIndexOf([{v:[uint8(1)],s:"x"},{v:[uint8(2)],s:"y"},{v:[uint8(1)],s:"x"}],{v:[uint8(1)],s:"x"},-2);
const COUNT:int64=indexOf([7,2,7,4],7,1)+1;`)
	source.WriteString(`function Evaluate(x:int64):int64{`)
	source.WriteString(`assert(E==-1);assert(W==2);assert(R==0);const sized:[COUNT]uint8=[1,2,3];assert(len(sized)==3);`)
	for i, p := range []int64{-1 << 63, 1<<63 - 1, -5, -4, -1, 0, 1, 2, 3, 4} {
		first := arraySearchStartOracle([]int64{7, 2, 7, 4}, int64(7), p, false)
		last := arraySearchStartOracle([]int64{7, 2, 7, 4}, int64(7), p, true)
		fmt.Fprintf(&source, `assert(F%d==%d);assert(L%d==%d);assert(H%d==%t);`, i, first, i, last, i, first >= 0)
	}
	source.WriteString(`return x;}function result():int64{return Evaluate(5);}`)
	checkScalarLoopDifferential(t, source.String(), func(x int64) int64 { return x })
}

func TestCPPFrontendArraySearchStartWidths(t *testing.T) {
	var source strings.Builder
	source.WriteString(`function Evaluate(x:int64):int64{let total=0;`)
	for i, width := range []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64"} {
		fmt.Fprintf(&source, `const a%d=[%s(x),%s(x+1),%s(x)];total+=indexOf(a%d,%s(x),x)+lastIndexOf(a%d,%s(x),x)+(includes(a%d,%s(x),x)?1:0);`, i, width, width, width, i, width, i, width, i, width)
	}
	source.WriteString(`return total;}function result():int64{return Evaluate(5);}`)
	checkScalarLoopDifferential(t, source.String(), func(x int64) int64 {
		first := arraySearchStartOracle([]int{1, 2, 1}, 1, x, false)
		last := arraySearchStartOracle([]int{1, 2, 1}, 1, x, true)
		total := first + last
		if first >= 0 {
			total++
		}
		return total * 8
	})
}
