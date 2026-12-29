package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

type stringConstantCase struct{ expression, want string }

func constantStringCases() []stringConstantCase {
	// Spell the signed minimum as in portable C++: the magnitude of the
	// single negated token is outside the signed decimal literal range.
	const signedMinimum = `(-9223372036854775807 - 1)`
	cases := []stringConstantCase{
		{`""`, ""}, {`"\0\xff日本語"`, "\x00\xff日本語"},
		{`"a\0"+"\xffb"`, "a\x00\xffb"},
		{`slice("a\0\xffb",1,3)`, "\x00\xff"}, {`slice("abc",3,3)`, ""},
		{`slice("abc",uint8(0),uint64(3))`, "abc"},
		{`true?"chosen":slice("bad",9,0)`, "chosen"},
		{`false?formatInteger(1,0):"chosen"`, "chosen"},
		{`§${true}${false}:${` + signedMinimum + `}:${uint64(18446744073709551615)}§`, "truefalse:-9223372036854775808:18446744073709551615"},
		{`§a${§(${int8(-128)})§}\0\xff§`, "a(-128)\x00\xff"},
		{`replace("aaaa","aa","b")`, "baa"}, {`replaceAll("aaaaa","aa","b")`, "bba"},
		{`replaceAll("abc","","-")`, "-a-b-c-"}, {`replace("abc","","-")`, "-abc"},
		{`replaceAll("","","x")`, "x"}, {`replaceAll("aaa","a","aa")`, "aaaaaa"},
		{`replaceAll("\x01\x23","\x12","X")`, "\x01\x23"},
		{`replaceAll("a\0a\xff","a","$&")`, "$&\x00$&\xff"},
		{`replaceAll("abc","abc","")`, ""}, {`replace("abc","missing","x")`, "abc"},
	}
	for _, c := range []struct {
		expression string
		want       int64
	}{
		{`len("日本語\0\xff")`, 11}, {`"\x00\xff"[1]`, 255},
		{`indexOf("a\0b\0","\0")`, 1}, {`lastIndexOf("a\0b\0","\0")`, 3},
		{`indexOf("\x01\x23","\x12")`, -1}, {`lastIndexOf("\x01\x23","\x12")`, -1},
		{`indexOf("aaa","aa")`, 0}, {`lastIndexOf("aaa","aa")`, 1},
		{`indexOf("abc","")`, 0}, {`lastIndexOf("abc","")`, 3},
		{`lastIndexOf("","")`, 0}, {`indexOf("a","long")`, -1},
		{`len(replaceAll("abcd","","x"))`, 9},
	} {
		cases = append(cases, stringConstantCase{`§${` + c.expression + `}§`, strconv.FormatInt(c.want, 10)})
	}
	for _, c := range []struct {
		expression string
		want       bool
	}{
		{`"\xff">"\x80"`, true}, {`"\x00"<"\x01"`, true}, {`"abc"<="abc"`, true},
		{`"abc">="abcd"`, false}, {`"abc"=="abc"`, true}, {`"abc"!="abc"`, false},
		{`"abc"<"abcd"`, true}, {`"abc">"abcd"`, false},
		{`includes("a\0b","\0")`, true}, {`includes("\x01\x23","\x12")`, false},
		{`startsWith("a\0b","a\0")`, true}, {`endsWith("a\0b","\0b")`, true},
		{`startsWith("abc","")`, true}, {`endsWith("abc","abcd")`, false},
		{`false&&len(slice("x",2,1))==0`, false}, {`true||""[0]==uint8(0)`, true},
	} {
		cases = append(cases, stringConstantCase{`§${` + c.expression + `}§`, strconv.FormatBool(c.want)})
	}
	for radix := 2; radix <= 36; radix++ {
		expression := fmt.Sprintf(`formatInteger(%s,uint8(%d))+":"+formatInteger(uint64(18446744073709551615),%d)`, signedMinimum, radix, radix)
		cases = append(cases, stringConstantCase{expression, strconv.FormatInt(-9223372036854775808, radix) + ":" + strconv.FormatUint(18446744073709551615, radix)})
	}
	for _, bits := range []int{8, 16, 32, 64} {
		min := int64(-1) << (bits - 1)
		max := ^uint64(0)
		if bits < 64 {
			max = (uint64(1) << bits) - 1
		}
		expression := fmt.Sprintf(`formatInteger(int%d(%d),16)+":"+formatInteger(uint%d(%d),2)`, bits, min, bits, max)
		cases = append(cases, stringConstantCase{expression, strconv.FormatInt(min, 16) + ":" + strconv.FormatUint(max, 2)})
	}
	return cases
}

func TestCPPFrontendConstantStringsDifferential(t *testing.T) {
	cases := constantStringCases()
	if len(cases) > 201 {
		t.Fatal("fixture exceeds the oracle input range")
	}
	var source strings.Builder
	for i, c := range cases {
		fmt.Fprintf(&source, "const C%d:string=%s;\n", i, c.expression)
	}
	source.WriteString("function Evaluate(x:int64):string{switch(x){")
	for i, c := range cases {
		fmt.Fprintf(&source, "case %d:{assert(C%d==(%s));return C%d;}", i-100, i, c.expression, i)
	}
	source.WriteString(`default:{return "default";}}}function result():int64{return len(Evaluate(0));}`)
	text := templateSource(source.String())
	data, d, err := invoke(t, buildFrontend(t), text)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Functions) != 2 {
		t.Fatal("constants became runtime functions")
	}
	for _, branch := range m.Functions[0].Body[0].Cases {
		body := branch.Body
		if len(body) == 1 && body[0].Op == "block" {
			body = body[0].Body
		}
		last := body[len(body)-1]
		if last.Value == nil || last.Value.Op != "string-literal" {
			t.Fatalf("constant was not folded: %+v", last)
		}
	}
	checkTemplateOutput(t, text, func(x int64) string {
		if x >= -100 && x < int64(len(cases))-100 {
			return cases[x+100].want
		}
		return "default"
	}, false)
	t.Logf("%d distinct expressions: folded constants and runtime equivalents match Go across 212 inputs in five modes", len(cases))
}
