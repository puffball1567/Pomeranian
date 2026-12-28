package cppfrontendtest

import (
	"strconv"
	"testing"
)

const classStaticDeclarations = `
type Fn=(v:int64)=>int64;type TextFn=(v:string)=>int64;
type Info={count:int64,text:string};
class Point{readonly id:int64;readonly text:string;value:int64;get total():int64{return this.id+len(this.text)+this.value;}}
class Factory{
 static Build(n:int64,text:string="default"):Point{return new Point(n,text,n+2);}
 static Rows(text:string):string[2]{return [text+"left",text+"right"];}
 static Info(text:string):Info{return {count:3,text:text+"meta"};}
}
class Math{
 static Pick(v:int64=3):int64{return v+1;}
 static Pick(v:boolean):int64{return v?7:-7;}
 static Pick(v:string):int64{return len(v);}
 static Pick(v:uint8):int64{return int64(v)+11;}
 static Pick(v:int64[2]):int64{v[0]+=2;return v[0]-v[1];}
 static Pick(v:Point):int64{return v.total;}
 static Pick(v:Fn):int64{return v(5)+9;}
 static Choice():Fn{return Math.Pick;}
 static Default(n:int64,f:Fn=Math.Pick):int64{return f(n);}
 static Walk(n:int64):int64{return n<=0?0:Math.Walk(n-1)+1;}
 static Walk(n:boolean):int64{return n?Math.Walk(int64(3)):0;}
 static Context(kind:boolean,values:int64[0]):int64{return len(values)+11;}
 static Context(kind:string,values:string[0]):int64{return len(values)+13;}
 static Nullable(kind:boolean,f:Fn):int64{return f==null?17:f(3);}
 static Nullable(kind:string,f:TextFn):int64{return f==null?19:f(kind);}
 static Ignore(v:int64):void{}
 static Ignore(v:string):void{}
}
class Other{static Pick(v:int64):int64{return v+9;}}
type Alias=Math;
function Pick(v:int64):int64{return v*3;}
`

const classStaticSource = classStaticDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;const text="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff"+formatInteger(x);
 let p=Factory.Build(n,text);const saved=p;p.value+=5;
 let rows=Factory.Rows(text);let info=Factory.Info(text);rows[0]+="copy";info.count++;info.text+="copy";
 let total=Alias.Pick()+Math.Pick(n)+Math.Pick(n<0)+Math.Pick(text)+Math.Pick(uint8(x))+Math.Pick([n,int64(4)])+Math.Pick(saved)+Math.Pick((v:int64):int64=>v+2);
 const f:Fn=Math.Pick;const alias=f;let current:Fn=Math.Pick;current=(v:int64):int64=>v*2;
 const nested=(v:int64=Math.Pick(n)):int64=>alias(v)+Alias.Pick(v<0);
 const calls:Fn[2]=[Math.Pick,Math.Choice()];const row:{call:Fn}={call:Math.Pick};const mapped=map([n,int64(2)],f);
 total+=nested()+nested(4)+f(2)+calls[0](2)+calls[1](3)+row.call(4)+mapped[0]+mapped[1];
 total+=Math.Default(n)+current(5)+Math.Walk(n%5)+Alias.Walk(true)+Math.Context(true,[])+Alias.Context("X",[])+Math.Nullable(true,null)+Math.Nullable("X",null)+Other.Pick(n);
 const optional:Fn=null;const selected:Fn=optional??Math.Pick;const choice:Fn=n<0?Alias.Pick:Math.Choice();total+=selected(6)+choice(7);
 Math.Ignore(1);Math.Ignore("x");const ignore:(v:int64)=>void=Math.Ignore;ignore?.(2);
 {const Pick=(v:int64):int64=>v*3;total+=Math.Pick(int64(4))+Pick(4)+Alias["Pick"](int64(5));}
 return total+p.total+saved.total+len(rows[0])+len(rows[1])+info.count+len(info.text)+Factory.Build(n).total+Pick(7);
}
function result():int64{return Evaluate(5);}`

func classStaticOracle(x int64) int64 {
	n := x % 31
	text := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	pointTotal := func(n int64, s string, value int64) int64 { return n + int64(len(s)) + value }
	p := pointTotal(n, text, n+2)
	number := func(v int64) int64 { return v + 1 }
	boolean := func(v bool) int64 {
		if v {
			return 7
		}
		return -7
	}
	pair := func(v [2]int64) int64 { v[0] += 2; return v[0] - v[1] }
	callback := func(f func(int64) int64) int64 { return f(5) + 9 }
	total := number(3) + number(n) + boolean(n < 0) + int64(len(text)) + int64(uint8(x)) + 11 + pair([2]int64{n, 4}) + p + callback(func(v int64) int64 { return v + 2 })
	f := number
	alias := f
	current := func(v int64) int64 { return v * 2 }
	nested := func(v int64) int64 { return alias(v) + boolean(v < 0) }
	calls := [2]func(int64) int64{number, number}
	row := struct{ call func(int64) int64 }{number}
	mapped := [2]int64{number(n), number(2)}
	total += nested(number(n)) + nested(4) + f(2) + calls[0](2) + calls[1](3) + row.call(4) + mapped[0] + mapped[1]
	walk := n % 5
	if walk < 0 {
		walk = 0
	}
	total += number(n) + current(5) + walk + 3 + 11 + 13 + 17 + 19 + n + 9
	total += number(6) + number(7) + number(4) + 12 + number(5)
	return total + (p + 5) + p + int64(len(text+"leftcopy")+len(text+"right")) + 4 + int64(len(text+"metacopy")) + pointTotal(n, "default", n+2) + 21
}

func TestCPPFrontendClassStaticDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classStaticSource, classStaticOracle)
}
func TestCPPFrontendClassStaticNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classStaticSource, classStaticOracle)
}
