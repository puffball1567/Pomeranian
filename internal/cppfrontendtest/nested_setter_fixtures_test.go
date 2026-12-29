package cppfrontendtest

import "strings"

func nestedSetterSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class NestedCell_$T{state:$T;get value():$T{return this.state;}set value(v:$T){this.state=v;}Read():$T{return this.state;}}
function Nested_$T(seed:uint64):[10]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;
 let p:{node:{rows:[2]NestedCell_$T},pair:[NestedCell_$T,int64]}={node:{rows:[new NestedCell_$T(left),new NestedCell_$T(left)]},pair:[new NestedCell_$T(left),7]};
 const old=p;const bound=p.node.rows[0].Read;const index=int64(seed&uint64(1));const other=1-index;
 p.node.rows[index].value=right;const first=p.node.rows[index].value;p.pair[0]["value"]=right;const pair=p.pair[0].value;
 p.node.rows[other].value=right;p.node.rows[index]["value"]=left;
 return [old.node.rows[0].value,old.pair[0].value,bound(),first,pair,p.node.rows[index].value,p.node.rows[other].value,old.node.rows[1].value,p.pair[0].value,left];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const nestedSetterScalarSource = `class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}Read():int64{return this.state;}}
function NestedScalar(seed:int64):[8]int64{
 let p={rows:[new Cell(seed),new Cell(seed+1)],other:{cell:new Cell(seed+2)}};
 const old=p;const bound=p.rows[0].Read;p.rows[0].value+=3;const first=p.rows[0].value;p.other.cell.value++;p.rows[1].value-=2;
 return [old.rows[0].value,bound(),first,p.other.cell.value,p.rows[1].value,old.other.cell.value,p.rows[0].value,old.rows[1].value];
}
function result():int64{return 0;}`

const nestedSetterCell = `class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}}`

func nestedSetterShapes() []string {
	return []string{
		nestedSetterCell + `function result():int64{let p={cell:new Cell(0)};p.cell.value=42;return p.cell.value;}`,
		nestedSetterCell + `function result():int64{let p=[new Cell(41)];p[0].value++;return p[0].value;}`,
		`class Cell{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v+1;}}class Parent{child:Cell;set total(v:int64){this.child.value=v;}}function result():int64{let p=new Parent(new Cell(0));p.total=41;return p.child.value;}`,
		`class Cell{state:int64;set input(v:Box<int64>){this.state=boxRead(v);}}function result():int64{let p={cell:new Cell(0)};const owner:Box<int64>=box(21);p.cell.input=owner;return p.cell.state+boxRead(owner);}`,
		`class Cell{state:int64;set input(v:BoundedBox<int64>){const own=v;this.state=boxReadChecked(own).value;}}function result():int64{let p=[new Cell(0)];const owner:BoundedBox<int64>=tryBox(42);p[0].input=owner;const next=tryBox(7);return boxHas(next)?p[0].state:0;}`,
		`class Cell{state:{n:int64,text:string};get value():{n:int64,text:string}{return this.state;}set value(v:{n:int64,text:string}){this.state=v;}}function result():int64{let p=[new Cell({n:0,text:"old-owned-long-abcdefghijklmnopqrstuvwxyz"})];const old=p;p[0].value={n:42,text:"new-owned-long-abcdefghijklmnopqrstuvwxyz"};return old[0].value.n==0&&old[0].value.text=="old-owned-long-abcdefghijklmnopqrstuvwxyz"&&p[0].value.text=="new-owned-long-abcdefghijklmnopqrstuvwxyz"?p[0].value.n:0;}`,
		`class Cell{state:Array<string>;get value():Array<string>{return this.state;}set value(v:Array<string>){this.state=append(v,"tail");}}function result():int64{let p=[new Cell(["old"])];const old=p;p[0].value=["hello"];return len(old[0].value)==1&&len(p[0].value)==2&&old[0].value.read(0).value=="old"&&p[0].value.read(0).value=="hello"&&p[0].value.read(1).value=="tail"?42:0;}`,
		`type Fn=(v:int64)=>int64;function Plus(v:int64):int64{return v+1;}function Minus(v:int64):int64{return v-1;}class Cell{state:Fn;get action():Fn{return this.state;}set action(v:Fn){this.state=v;}}function result():int64{let p:[Cell,int64]=[new Cell(null),0];p[0].action??=Plus;p[0].action??=Minus;return (p[0].action??Minus)(41);}`,
		`class Cell{state:boolean;get value():boolean{return this.state;}set value(v:boolean){this.state=v;}}function result():int64{let p={cells:[new Cell(false)]};p.cells[0].value||=true;p.cells[0].value&&=false;return p.cells[0].value?0:42;}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";function Index(v:uint8):int64{Step(v);return 0;}function Rhs():int64{Step(uint8(4));return 2;}class Cell{state:int64;get value():int64{Step(uint8(3));return this.state;}set value(v:int64){Step(uint8(5));this.state=v;}}function result():int64{Reset();let p=[[new Cell(40)]];p[Index(uint8(1))][Index(uint8(2))].value+=Rhs();return Trace()==uint64(12345)&&Calls()==uint64(5)?p[0][0].state:0;}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";function Index():int64{Step(uint8(1));return 0;}function Rhs():boolean{Step(uint8(3));return true;}class Cell{state:boolean;get value():boolean{Step(uint8(2));return this.state;}set value(v:boolean){Step(uint8(4));this.state=v;}}function result():int64{let p=[new Cell(true)];Reset();p[Index()].value||=Rhs();const skipped=Trace()==uint64(12)&&Calls()==uint64(2);p[0].state=false;Reset();p[Index()].value||=Rhs();return skipped&&p[0].state&&Trace()==uint64(1234)&&Calls()==uint64(4)?42:0;}`,
		nestedSetterCell + `function result():int64{let p={cell:new Cell(0),owner:box(42)};p.cell.value=boxRead(p.owner);return p.cell.value;}`,
		nestedSetterCell + `type Row={cell:Cell};function Change(p:[2]Row):[2]Row{p[1].cell.value+=1;return p;}function result():int64{const p:[2]Row=[{cell:new Cell(0)},{cell:new Cell(41)}];return p[1].cell.value==41?Change(p)[1].cell.value:0;}`,
	}
}
func nestedSetterBadSources() []ownedArrayCrossBadSource {
	var out []ownedArrayCrossBadSource
	for _, body := range []string{
		`const p={cell:new Cell(0)};p.cell.value=42;return 0;`,
		`const p=[new Cell(0)];p[0].value++;return 0;`,
		`let p=[new Cell(0)];p[0].value="bad";return 0;`,
		`let p=[new Cell(0)];p[1].value=42;return 0;`,
		`let p=[new Cell(0)];p[-1].value=42;return 0;`,
		`let p=[new Cell(0)];p[false].value=42;return 0;`,
		`let p:[Cell,int64]=[new Cell(0),7];let i=0;p[i].value=42;return 0;`,
		`let p={cell:new Cell(0)};p.cell.value<<=-1;return 0;`,
		`let p=[new Cell(0)];p[0].value.missing=42;return 0;`,
		`let p:Array<Cell>=[new Cell(0)];p[0].value=42;return 0;`,
	} {
		out = append(out, ownedArrayCrossBadSource{nestedSetterCell + `function result():int64{` + body + `}`, true})
	}
	for _, s := range []string{
		nestedSetterCell + `class Parent{readonly child:Cell;}function result():int64{let p=new Parent(new Cell(0));p.child.value=42;return 0;}`,
		nestedSetterCell + `class Parent{child:Cell;get copied():Cell{return this.child;}}function result():int64{let p=new Parent(new Cell(0));p.copied.value=42;return 0;}`,
		nestedSetterCell + `class Parent{child:Cell;Change():int64{this.child.value++;return 0;}}function result():int64{return 0;}`,
		`class Cell{readonly state:int64;set value(v:int64){this.state=v;}}function result():int64{let p=[new Cell(0)];p[0].value=42;return 0;}`,
		`class Cell{state:int64;set value(v:int64){this.state=v;}}function result():int64{let p=[new Cell(0)];p[0].value++;return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{s, true})
	}
	out = append(out, ownedArrayCrossBadSource{nestedSetterCell + `function Take(v:Box<int64>):int64{const own=v;return boxRead(own);}function result():int64{let p={cell:new Cell(0),owner:box(int64(42))};p.cell.value=Take(p.owner);return p.cell.value;}`, false})
	out = append(out, ownedArrayCrossBadSource{`class Cell{state:int64;set input(v:Box<int64>){const own=v;this.state=boxRead(own);}}function result():int64{let p=[new Cell(0)];const owner:Box<int64>=box(42);p[0].input=owner;return boxRead(owner);}`, false})
	return out
}
