package cppfrontendtest

import (
	"fmt"
	"strings"
)

func setterUpdateSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures()[:8] {
		width := "32"
		if strings.HasSuffix(f.name, "64") {
			width = "64"
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$SHIFT_WIDTH", width).Replace(`
class UpdateCell_$T{state:$T;writes:int64=0;get value():$T{return this.state;}set value(v:$T){this.state=v;this.writes++;}Read():$T{return this.state;}}
function Update_$T(seed:uint64):[18]$T{
 let p=new UpdateCell_$T($T(seed));const old=p;const bound=p.Read;
 p.value+=$T(seed^uint64(0x9e3779b97f4a7c15));const a=p.value;
 p.value-=$T(seed>>7);const b=p.value;p.value*=$T(seed|uint64(1));const c=p.value;
 p.value/=$T(seed%7+1);const d=p.value;p.value%=$T(3);const e=p.value;
 p.value&=$T(0x55);const f=p.value;p.value|=$T(0xaa);const g=p.value;p.value^=$T(0x3f);const h=p.value;
 p.value<<=int64(seed%$SHIFT_WIDTH);const i=p.value;p.value>>=(seed>>6)%$SHIFT_WIDTH;const j=p.value;
 ++p.value;const k=p.value;p.value++;const l=p.value;--p.value;const m=p.value;p.value--;const n=p.value;
 p["value"]+=$T(1);const o=p.value;
 return [old.value,bound(),a,b,c,d,e,f,g,h,i,j,k,l,m,n,o,$T(p.writes)];
}
`))
	}
	for _, f := range []struct{ name, bits string }{{"float32", "uint32(seed)"}, {"float64", "seed"}} {
		s := strings.NewReplacer("$T", f.name, "$BITS", f.bits).Replace(`
class UpdateCell_$T{state:$T;writes:int64=0;get value():$T{return this.state;}set value(v:$T){this.state=v;this.writes++;}Read():$T{return this.state;}}
function Update_$T(seed:uint64):[11]$T{
 let p=new UpdateCell_$T(bitCast<$T>($BITS));const old=p;const bound=p.Read;
 p.value+=3.25;const a=p.value;p.value-=.5;const b=p.value;p.value*=-2.0;const c=p.value;p.value/=4.0;const d=p.value;
 ++p.value;const e=p.value;p.value++;const f=p.value;--p.value;const g=p.value;p.value--;const h=p.value;
 return [old.value,bound(),a,b,c,d,e,f,g,h,$T(p.writes)];
}
`)
		b.WriteString(s)
	}
	b.WriteString(`
class UpdateCell_string{state:string;writes:int64=0;get value():string{return this.state;}set value(v:string){this.state=v;this.writes++;}Read():string{return this.state;}}
function Update_string(seed:uint64):[5]string{
 let p=new UpdateCell_string(formatInteger(seed)+"\0long-owned-abcdefghijklmnopqrstuvwxyz");const old=p;const bound=p.Read;
 p.value+="\xff\0🐱";const first=p.value;p["value"]+=p.value;
 return [old.value,bound(),first,p.value,formatInteger(p.writes)];
}
function result():int64{return 0;}`)
	return b.String()
}

func setterUpdateShapes() []string {
	const cell = `class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}}`
	out := []string{
		cell + `function result():int64{let p=new Cell(39);for(let i=0;i<3;p.value++){i++;}return p.value;}`,
		cell + `function result():int64{let p=new Cell(-9223372036854775808);p.value/=2;const quotient=p.value;p.value%=-3;return quotient==-4611686018427387904&&p.value==-1?42:0;}`,
		cell + `function Change(p:Cell):Cell{p.value+=1;return p;}function result():int64{const old=new Cell(41);return old.value==41?Change(old).value:0;}`,
		`class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}set plus(v:int64){this.value+=v;}}function result():int64{let p=new Cell(21);p.plus=21;return p.value;}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";function Rhs():int64{Step(uint8(2));return 4;}class Cell{state:int64;get value():int64{Step(uint8(1));return this.state;}set value(v:int64){Step(uint8(3));this.state=v;}}function result():int64{Reset();let p=new Cell(38);p.value+=Rhs();return Trace()==uint64(123)&&Calls()==uint64(3)?p.state:0;}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";class Cell{state:int64;get value():int64{Step(uint8(1));return this.state;}set value(v:int64){Step(uint8(3));this.state=v;}}function result():int64{Reset();let p=new Cell(41);p.value++;return Trace()==uint64(13)&&Calls()==uint64(2)?p.state:0;}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";function Rhs():boolean{Step(uint8(2));return true;}class Cell{state:boolean;get value():boolean{Step(uint8(1));return this.state;}set value(v:boolean){Step(uint8(3));this.state=v;}}function result():int64{let p=new Cell(true);Reset();p.value||=Rhs();const skip=Trace()==uint64(1)&&Calls()==uint64(1);p.state=false;Reset();p.value||=Rhs();return skip&&p.state&&Trace()==uint64(123)&&Calls()==uint64(3)?42:0;}`,
	}
	for _, typ := range []string{"complex64", "complex128"} {
		out = append(out, strings.ReplaceAll(`class Cell{state:$T;get value():$T{return this.state;}set value(v:$T){this.state=v;}}function result():int64{let p=new Cell($T(4,2));const old=p;p.value+=$T(3,4);p.value-=$T(1,1);p.value*=$T(2,0);p.value/=$T(2,0);return old.value==$T(4,2)&&real(p.value)==6&&imag(p.value)==5?42:0;}`, "$T", typ))
	}
	return out
}

func setterUpdateBadSources() []string {
	var out []string
	const cell = `class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}}`
	for _, body := range []string{
		`const p=new Cell(0);p.value+=1;return 0;`,
		`let p=new Cell(0);p.value+="bad";return 0;`,
		`let p=new Cell(0);p.value<<=-1;return 0;`,
		`let p=new Cell(0);p.value>>=1.0;return 0;`,
		`const p={cell:new Cell(0)};p.cell.value+=1;return 0;`,
		`const p=[new Cell(0)];p[0].value++;return 0;`,
		`let p=new Cell(0);const v=p.value++;return v;`,
	} {
		out = append(out, cell+`function result():int64{`+body+`}`)
	}
	for _, body := range []string{`p.value+=1;`, `++p.value;`} {
		out = append(out, `class Cell{state:int64;set value(v:int64){this.state=v;}}function result():int64{let p=new Cell(0);`+body+`return 0;}`)
	}
	for _, c := range []struct{ typ, value, update string }{
		{"boolean", "false", "p.value+=true;"}, {"string", `"x"`, "p.value++;"}, {"string", `"x"`, `p.value-="y";`},
		{"float32", "float32(1)", "p.value%=2.0;"}, {"float64", "1.0", "p.value&=1.0;"},
		{"complex64", "complex64(1,2)", "p.value++;"},
		{"[2]int64", "[1,2]", "p.value+=[3,4];"},
	} {
		out = append(out, fmt.Sprintf(`class Cell{state:%s;get value():%s{return this.state;}set value(v:%s){this.state=v;}}function result():int64{let p=new Cell(%s);%s return 0;}`, c.typ, c.typ, c.typ, c.value, c.update))
	}
	out = append(out, `class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}Change():int64{this.value++;return this.state;}}function result():int64{return 0;}`)
	return out
}
