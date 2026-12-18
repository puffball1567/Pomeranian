package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Native fixture units are checked before building the generated application.
func checkInOutSpanOutput(t *testing.T, source string, oracle func(int64) string) {
	t.Helper()
	checkMutableNativeOutput(t, source, inoutSpanBindings(), "testdata/inout.c", "testdata/mutable_span.cpp", oracle)
}

func checkMutableNativeOutput(t *testing.T, source string, bindings []outBinding, cUnit, cppUnit string, oracle func(int64) string) {
	t.Helper()
	checkOutFixtureUnits(t, cUnit, cppUnit)
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: writeOutCatalog(t, bindings)})
	if err != nil {
		t.Fatal(err)
	}
	checkMutableNativeKIR(t, data, cUnit, cppUnit, oracle)
}

func checkMutableNativeKIR(t *testing.T, data []byte, cUnit, cppUnit string, oracle func(int64) string) {
	t.Helper()
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("Evaluate missing")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x){const auto value="+symbol+"(x);std::cout.write(value.data(),static_cast<std::streamsize>(value.size()));std::cout<<'\\n';}}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err = os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	values := []int64{-1 << 63, 1<<63 - 1, -2147483648, 2147483647, -32768, 32767, -128, 127, 255, 65535, 4294967295}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		want.WriteString(oracle(x))
		want.WriteByte('\n')
	}
	checkMixedNativeOutput(t, dir, path, cUnit, cppUnit, input.String(), want.String())
	if t.Failed() {
		return
	}
	t.Log("212 inputs match handwritten Go with full-byte results in every executed native configuration")
}

func inoutSpanScalarSource() string {
	var source strings.Builder
	source.WriteString(inoutSpanImports() + `function Evaluate(x:int64):string{let total=uint64(0);`)
	for _, prefix := range []string{"D", "F"} {
		for _, width := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(width, "uint", "u"), "int", "i")
			fmt.Fprintf(&source, `{const original=[%s(x),%s(x+1),%s(x+2)];let changed=%s%s(original);const saved=changed;changed[0]=%s(0);assert(original==[%s(x),%s(x+1),%s(x+2)]);assert(saved==[%s(x+1),%s(x+2),%s(x)]);total+=uint64(saved[0])*3+uint64(saved[1])*5+uint64(saved[2])*7;}`, width, width, width, prefix, short, width, width, width, width, width, width, width)
		}
		fmt.Fprintf(&source, `{const flags=[x<0,x==0,true];const changed=%sbool(flags);assert(flags==[x<0,x==0,true]);assert(changed==[x==0,true,x<0]);total+=(changed[0]?uint64(1):uint64(0))+uint64(2)+(changed[2]?uint64(4):uint64(0));}
{const original=[[uint16(x),uint16(2)],[uint16(3),uint16(x+1)]];const changed=%sMatrix(original);assert(original[0][0]==uint16(x));assert(changed[0]==original[1]);total+=uint64(changed[0][0])*3+uint64(changed[0][1])*5+uint64(changed[1][0])*7+uint64(changed[1][1])*11;}
{const empty:[0]uint8=[];assert(len(%sEmpty(empty))==0);const large=repeat(uint8(x),4096);const changed=%sLarge(large);assert(changed==large);total+=uint64(changed[0])*13+uint64(changed[4095])*17;}
{const original=[uint8(x),uint8(2),uint8(3)];const changed=%sPartial(original,uint8(x+7));assert(original[0]==uint8(x));assert(changed[1]==uint8(2)&&changed[2]==uint8(3));total+=uint64(changed[0])*19;}`, prefix, prefix, prefix, prefix, prefix)
	}
	source.WriteString(`const original=[uint8(x),uint8(2),uint8(3)];const changed=Ordered(original,original,7);assert(original[0]==uint8(x));assert(changed[0]==uint8(x+7));assert(changed[2]==uint8(x));total+=uint64(changed[0])*23+uint64(changed[2])*29;return formatInteger(total);}function result():int64{return len(Evaluate(5));}`)
	return source.String()
}

func inoutSpanScalarOracle(x int64) string {
	var total uint64
	for repeat := 0; repeat < 2; repeat++ {
		for _, cast := range []func(int64) uint64{func(v int64) uint64 { return uint64(int8(v)) }, func(v int64) uint64 { return uint64(int16(v)) }, func(v int64) uint64 { return uint64(int32(v)) }, func(v int64) uint64 { return uint64(v) }, func(v int64) uint64 { return uint64(uint8(v)) }, func(v int64) uint64 { return uint64(uint16(v)) }, func(v int64) uint64 { return uint64(uint32(v)) }, func(v int64) uint64 { return uint64(v) }} {
			input := []uint64{cast(x), cast(x + 1), cast(x + 2)}
			rotated := append(append([]uint64(nil), input[1:]...), input[0])
			total += rotated[0]*3 + rotated[1]*5 + rotated[2]*7
		}
		if x == 0 {
			total++
		}
		total += 2
		if x < 0 {
			total += 4
		}
		total += 3*3 + uint64(uint16(x+1))*5 + uint64(uint16(x))*7 + 2*11
		total += uint64(uint8(x))*30 + uint64(uint8(x+7))*19
	}
	return strconv.FormatUint(total+uint64(uint8(x+7))*23+uint64(uint8(x))*29, 10)
}

func TestCPPFrontendInOutSpansDifferential(t *testing.T) {
	checkInOutSpanOutput(t, inoutSpanScalarSource(), inoutSpanScalarOracle)
}

const inoutSpanStrings = `function Evaluate(x:int64):string{
 const word="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(x)+"\0\xff";
 const original=[word,"tail",word+"!"];let rotated=DWords(original);const saved=rotated;rotated[0]="changed";
 const fixed=FWords(original);const partial=DPartialWords(original,word+"?");const fixedPartial=FPartialWords(original,word+"?");
 assert(original==[word,"tail",word+"!"]);assert(fixed==saved);assert(partial==fixedPartial);assert(partial[1]=="tail");
 const rows=[[word,"a"],["b",word+"!"]];let changed=DRows(rows);const copied=changed;changed[0][0]="modified";
 assert(FRows(rows)==copied);assert(rows[1][0]=="b");
 const triple=[rows[0],rows[1],["c","d"]];const updated=DPartialRows(triple,[word+"?","new"]);assert(FPartialRows(triple,[word+"?","new"])==updated);assert(triple[0][0]==word);
 const empty:[0]string=[];const emptyRows:[0][2]string=[];assert(len(DEmptyWords(empty))==0&&len(FEmptyWords(empty))==0);assert(len(DEmptyRows(emptyRows))==0&&len(FEmptyRows(emptyRows))==0);
 Reset();DWords(original);FEmptyWords(empty);assert(Calls()==uint64(2));
 return saved[0]+"|"+saved[1]+"|"+saved[2]+"|"+rotated[0]+"|"+partial[0]+"|"+partial[1]+"|"+copied[0][0]+"|"+copied[0][1]+"|"+copied[1][0]+"|"+changed[0][0]+"|"+updated[0][0]+"|"+updated[0][1]+"|"+updated[1][1];
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendInOutSpansStrings(t *testing.T) {
	checkInOutSpanOutput(t, inoutSpanImports()+inoutSpanStrings, func(x int64) string {
		word := strings.Repeat("0123456789abcdef", 4) + strconv.FormatInt(x, 10) + "\x00\xff"
		original := []string{word, "tail", word + "!"}
		rotated := append(append([]string(nil), original[1:]...), original[0])
		saved := append([]string(nil), rotated...)
		rotated[0] = "changed"
		partial := append([]string(nil), original...)
		partial[0] = word + "?"
		return strings.Join([]string{saved[0], saved[1], saved[2], rotated[0], partial[0], partial[1], "b", word + "!", word, "modified", word + "?", "new", word + "!"}, "|")
	})
}

const inoutSpanOrder = `function Seed(x:int64):[3]uint8{return [uint8(uint64(x)+Next()),uint8(Next()),uint8(Next())];}
function Read():[3]uint8{return [uint8(Next()),uint8(Next()),uint8(Next())];}
function Evaluate(x:int64):string{
 Reset();const changed=Ordered(Seed(x),Read(),Next());const c1=Calls();Ordered(Seed(x),Read(),Next());const c2=Calls();
 const empty:[0]uint8=[];const a=DEmpty(empty);const b=FEmpty(empty);const c3=Calls();
 const pair=[Du8(Seed(x)),Fu8(Seed(x))];
 return formatInteger(changed[0])+","+formatInteger(changed[1])+","+formatInteger(changed[2])+":"+formatInteger(c1)+","+formatInteger(c2)+","+formatInteger(c3)+":"+formatInteger(pair[0][0])+","+formatInteger(pair[0][1])+","+formatInteger(pair[0][2])+","+formatInteger(pair[1][0])+","+formatInteger(pair[1][1])+","+formatInteger(pair[1][2])+":"+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendInOutSpansEvaluationOrder(t *testing.T) {
	checkInOutSpanOutput(t, inoutSpanImports()+inoutSpanOrder, func(x int64) string {
		var count uint64
		next := func() uint64 { count++; return count }
		seed := func() []uint8 {
			a := uint8(uint64(x) + next())
			b := uint8(next())
			c := uint8(next())
			return []uint8{a, b, c}
		}
		read := func() []uint8 { a := uint8(next()); b := uint8(next()); c := uint8(next()); return []uint8{a, b, c} }
		ordered := func(a, input []uint8, bias uint64) []uint8 {
			out := append([]uint8(nil), a...)
			count++
			out[0] = uint8(uint64(input[0]) + bias)
			out[2] = input[0]
			return out
		}
		a, input := seed(), read()
		bias := next()
		changed := ordered(a, input, bias)
		c1 := count
		a, input = seed(), read()
		bias = next()
		ordered(a, input, bias)
		c2 := count
		count += 2
		c3 := count
		rotate := func() []uint8 { input := seed(); count++; return append(append([]uint8(nil), input[1:]...), input[0]) }
		first, last := rotate(), rotate()
		return fmt.Sprintf("%d,%d,%d:%d,%d,%d:%d,%d,%d,%d,%d,%d:%d", changed[0], changed[1], changed[2], c1, c2, c3, first[0], first[1], first[2], last[0], last[1], last[2], count)
	})
}

func TestCPPFrontendInOutSpansCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, inoutSpanBindings()), inoutSpanImports()+inoutSpanStrings)
}
