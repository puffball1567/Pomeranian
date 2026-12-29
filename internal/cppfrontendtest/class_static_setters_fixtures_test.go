package cppfrontendtest

import "strconv"

const classStaticSetterDeclarations = `
import cpp {Reset,Step,Trace,Calls} from "enums";
type Fn=(v:uint64)=>uint64;
function Rhs(v:uint64):uint64{Step(2);return v;}
function Flag(v:boolean):boolean{Step(2);return v;}
function Plus(v:uint64):uint64{Step(13);return v+3;}
function Action():Fn{Step(2);return Plus;}
function Text(v:string):string{Step(2);return v;}
class Access {
 static get value():uint64{Step(1);return 31;}
 static set value(v:uint64){Step(3);Step(uint8(v));}
 static get flag():boolean{Step(4);return false;}
 static set flag(v:boolean):void{Step(5);Step(v?uint8(6):uint8(7));}
 static get action():Fn{Step(8);return null;}
 static set action(v:Fn){Step(9);Step(uint8(v(10)));}
 static get present():Fn{Step(22);return Plus;}
 static set present(v:Fn){Step(23);}
 static set resource(v:Box<uint64>){Step(11);boxWrite(v,boxRead(v)+1);Step(uint8(boxRead(v)));}
 static set take(v:Box<uint64>){const owner=v;Step(12);Step(uint8(boxRead(owner)));}
 static get number():float64{Step(17);return 20.0;}
 static set number(v:float64){Step(18);const converted=tryInteger<uint8>(v);Step(converted.value);}
 static get text():string{Step(19);return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff";}
 static set text(v:string){Step(20);Step(uint8(len(v)));}
 static set record({value,text}:{value:uint64;text:string}){Step(21);Step(uint8(value));Step(uint8(len(text)));}
 static set early(v:uint64){Step(14);if(v>uint64(0)){return;}Step(15);}
 static set twice(v:uint64){Alias.value=v;Access.value=v+1;}
}
type Alias=Access;
`

const classStaticSetterSource = classStaticSetterDeclarations + `
function Evaluate(x:uint64,y:uint64):[13]uint64 {
 Reset();Alias.value=Rhs(x);const a=Trace();
 Alias["value"]+=Rhs(y);const b=Trace();
 ++Alias.value;const c=Trace();
 Alias.flag||=Flag(true);const d=Trace();
 Alias.flag&&=Flag(true);const e=Trace();
 Alias.action??=Action();Alias.present??=Action();const f=Trace();
 let p=box(x);Alias.resource=p;const g=Trace();
 Alias.take=box(y);Alias.number+=22.0;Alias.text+=Text(formatInteger(x));Alias.record={value:y,text:formatInteger(x)};const h=Trace();
 for(let i=0;i<2;Alias.value++){i++;}const j=Trace();
 Alias.early=x;const k=Trace();Alias.twice=y;const l=Trace();
 return [a,b,c,d,e,f,g,h,j,k,l,boxRead(p),Calls()];
}
function result():int64{return 42;}
`

func handwrittenClassStaticSetters(x, y uint64) [13]uint64 {
	var trace, calls uint64
	step := func(v uint8) { trace = trace*10 + uint64(v); calls++ }
	set := func(v uint64) { step(3); step(uint8(v)) }
	step(2)
	set(x)
	a := trace
	step(1)
	step(2)
	set(31 + y)
	b := trace
	step(1)
	set(32)
	c := trace
	step(4)
	step(2)
	step(5)
	step(6)
	d := trace
	step(4)
	e := trace
	step(8)
	step(2)
	step(9)
	step(13)
	step(13)
	step(22)
	f := trace
	step(11)
	step(uint8(x + 1))
	g := trace
	step(12)
	step(uint8(y))
	step(17)
	step(18)
	step(42)
	step(19)
	step(2)
	step(20)
	step(uint8(64 + len(strconv.FormatUint(x, 10))))
	step(21)
	step(uint8(y))
	step(uint8(len(strconv.FormatUint(x, 10))))
	h := trace
	for i := 0; i < 2; i++ {
		step(1)
		set(32)
	}
	j := trace
	step(14)
	if x == 0 {
		step(15)
	}
	k := trace
	set(y)
	set(y + 1)
	l := trace
	return [13]uint64{a, b, c, d, e, f, g, h, j, k, l, x + 1, calls}
}

const classStaticSetterPureSource = `
class Signal {
 static get value():uint64{return 31;}
 static set value(v:uint64){throw int64(v);}
 static set resource(v:Box<uint64>){boxWrite(v,boxRead(v)+1);}
}
function Evaluate(x:uint64,y:uint64):[8]uint64 {
 let a=uint64(0),b=uint64(0),c=uint64(0),d=uint64(0),e=uint64(0),f=uint64(0),g=uint64(0);
 try{Signal.value=x;}catch(error){a=uint64(error);}
 try{Signal.value+=y;}catch(error){b=uint64(error);}
 try{Signal.value-=y;}catch(error){c=uint64(error);}
 try{Signal.value*=y;}catch(error){d=uint64(error);}
 const shift=y%uint64(130);
 if(shift<uint64(64)){
  try{Signal.value<<=shift;}catch(error){e=uint64(error);}
  try{Signal.value>>=shift;}catch(error){f=uint64(error);}
 }
 try{--Signal.value;}catch(error){g=uint64(error);}
 let p=box(x);Signal.resource=p;return [a,b,c,d,e,f,g,boxRead(p)];
}
function result():int64{return 42;}
`

func handwrittenClassStaticSetterPure(x, y uint64) [8]uint64 {
	shift := y % 130
	var left, right uint64
	if shift < 64 {
		left, right = uint64(31)<<shift, uint64(31)>>shift
	}
	return [8]uint64{x, 31 + y, 31 - y, 31 * y, left, right, 30, x + 1}
}
