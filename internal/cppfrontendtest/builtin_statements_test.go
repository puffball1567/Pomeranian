package cppfrontendtest

import (
	"strings"
	"testing"
)

const builtinStatementsSource = `type Packet={value:int64};
const Consume=(x:int64):void=>parseInteger<int64>(formatInteger(x));
function Evaluate(x:int64):int64{
 parseInteger<int64>(formatInteger(x),10);(parseInteger<int64>("2a",16));
 stringToBytes<3>("abc");bitCast<uint64>(x);int8(x);
 toBytesLE(x);toBytesBE(x);fromBytesLE<int64>(toBytesLE(x));fromBytesBE<int64>(toBytesBE(x));
 sizeOf<Packet>();alignOf<Packet>();offsetOf<Packet>(value);
 const local=(v:int64):void=>bitCast<uint64>(v);local(x);Consume(x);
 let total=x;
 for(parseInteger<int64>("0");total<x+3;parseInteger<int64>("1"),total++){}
 if(parseInteger<int64>("2");true){total+=1;}
 switch(bitCast<uint64>(x);1){default:total+=2;break;}
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendBuiltinStatementsDifferential(t *testing.T) {
	// Avoid arithmetic overflow in the loop condition: both languages use
	// wrapping arithmetic, so MAX_INT64 does not enter this particular loop.
	checkScalarLoopDifferential(t, builtinStatementsSource, func(x int64) int64 {
		total := x
		for total < x+3 {
			total++
		}
		return total + 3
	})
}

func TestCPPFrontendBuiltinStatementsRejections(t *testing.T) {
	for _, body := range []string{
		`1+2;`, `("text");`, `let x=1;x<2;`, `parseInteger<boolean>("1");`,
		`stringToBytes<2>(1);`, `bitCast<uint8>(int64(1));`, `fromBytesLE<int64>([uint8(1)]);`,
		`const bad=():void=>1+2;`, `const bad=():void=>"x";`,
		`parseInteger<int64>("1").value;`, `let p={x:1};p.x;`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendBuiltinStatementsTraps(t *testing.T) {
	for _, body := range []string{
		`parseInteger<int64>("1",1);`, `stringToBytes<2>("a");`, `bitCast<uint64>(int64(1)/0);`,
		`fromBytesLE<int64>(toBytesLE(int64(1)/0));`, `uint8(1/0);`,
		`const bad=():void=>parseInteger<int64>("1",0);bad();`,
		`for(parseInteger<int64>("1",0);false;){}`,
	} {
		checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`)
	}
}

func TestCPPFrontendBuiltinStatementsSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function V():int64{return 1;}function S():string{return "a";}function result():int64{bitCast<uint64>(V());stringToBytes<1>(S());parseInteger<int64>(formatInteger(V()));return 0;}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 {
		t.Fatalf("operands: %v %s", e, d)
	}
}
