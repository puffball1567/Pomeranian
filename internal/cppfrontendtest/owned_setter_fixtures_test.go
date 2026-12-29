package cppfrontendtest

import "strings"

func ownedSetterSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class OwnedCell_$T{
 owner:Box<$T>;writes:int64=0;
 get value():$T{return boxRead(this.owner);}
 set value(v:$T){boxWrite(this.owner,v);this.writes++;}
 set reset(v:$T){this.value=v;}
 Read():$T{return boxRead(this.owner);}
}
function Owned_$T(seed:uint64):[6]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new OwnedCell_$T(box(left));const before=p.value;
 p.value=right;const first=p.Read();p["value"]=left;const second=p.value;let next=p;next.reset=right;
 return [before,first,second,next.value,before,next.Read()];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const ownedSetterScalarSource = `
class Counter{owner:Box<int64>;writes:int64=0;get value():int64{return boxRead(this.owner);}set value(v:int64){boxWrite(this.owner,v);this.writes++;}}
function Exercise(seed:int64):[4]int64{
 let p=new Counter(box(seed));for(let i=0;i<64;i++){p.value+=1;p.value++;--p.value;}
 const before=p.value;p.value=p.value+3;return [before,p.value,p.writes,boxRead(p.owner)];
}
function result():int64{return 0;}`
const ownedSetterCell = `class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set value(v:int64){boxWrite(this.owner,v);}}`

func ownedSetterShapes() []string {
	return []string{
		ownedSetterCell + `function result():int64{let p=new Cell(box(0));p.value=42;return p.value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set value(v:int64){if(v<0){return;}boxWrite(this.owner,v);}}function result():int64{let p=new Cell(box(42));p.value=-1;return p.value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set input(v:Box<int64>){boxWrite(this.owner,boxRead(v));}}function result():int64{let p=new Cell(box(0));const own:Box<int64>=box(21);p.input=own;return p.value+boxRead(own);}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set replace(v:Box<int64>){this.owner=v;}}function result():int64{let p=new Cell(box(0));const own:Box<int64>=box(42);p.replace=own;return p.value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set replace(v:Box<int64>){this.owner=v;}}function result():int64{let p=new Cell(box(42));p.replace=box(p.value);return p.value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}get fresh():Box<int64>{return box(this.value);}set replace(v:Box<int64>){this.owner=v;}}function result():int64{let p=new Cell(box(42));p.replace=p.fresh;return p.value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set value(v:int64){const old=boxRead(this.owner);try{boxWrite(this.owner,v);if(v<0){throw 7;}}catch(e){boxWrite(this.owner,old);return;}}}function result():int64{let p=new Cell(box(42));p.value=-1;return p.value;}`,
		`class Leaf{state:int64;get value():int64{return this.state;}set value(v:int64){this.state=v;}}class Parent{owner:Box<int64>;leaf:Leaf;set total(v:int64){this.leaf.value=v;boxWrite(this.owner,v);}}function result():int64{let p=new Parent(box(0),new Leaf(0));p.total=21;return p.leaf.value+boxRead(p.owner);}`,
		ownedSetterCell + `function Change(p:Cell):int64{p.value+=1;return p.value;}function result():int64{let p=new Cell(box(41));Change(p);return p.value;}`,
		ownedSetterCell + `type Alias=Cell;function result():int64{let p:Alias=new Alias(box(0));p.value=42;return p.value;}`,
		ownedSetterCell + `function result():int64{const p=new Cell(box(42));return p.value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}set input(v:Box<int64>){boxWrite(v,boxRead(v)+boxRead(this.owner));boxWrite(this.owner,boxRead(v));}}function result():int64{let p=new Cell(box(40));p.input=box(42-p.value);return p.value;}`,
		`class Queue{items:Array<Box<int64>>;get value():int64{return arrayBoxRead(this.items,len(this.items)-1).value;}set value(v:int64){arrayBoxPush(this.items,box(v));}}function result():int64{let q=new Queue([box(20)]);q.value=22;return q.value+arrayBoxRead(q.items,0).value;}`,
		`import cpp {Reset,Step,Trace,Calls} from "enums";function Rhs():int64{Step(uint8(2));return 2;}class Cell{owner:Box<int64>;get value():int64{Step(uint8(1));return boxRead(this.owner);}set value(v:int64){Step(uint8(3));boxWrite(this.owner,v);}}function result():int64{let p=new Cell(box(40));Reset();p.value+=Rhs();return Trace()==uint64(123)&&Calls()==uint64(3)?boxRead(p.owner):0;}`,
		`class Cell{owner:Box<boolean>;get value():boolean{return boxRead(this.owner);}set value(v:boolean){boxWrite(this.owner,v);}}function result():int64{let p=new Cell(box(false));p.value||=true;p.value&&=false;return p.value?0:42;}`,
	}
}
func ownedSetterBadSources() []ownedArrayCrossBadSource {
	var out []ownedArrayCrossBadSource
	for _, s := range []string{
		ownedSetterCell + `function result():int64{const p=new Cell(box(0));p.value=42;return 0;}`,
		ownedSetterCell + `function result():int64{let p=new Cell(box(0));p.value="wrong";return 0;}`,
		`class Cell{readonly owner:Box<int64>;set value(v:int64){this.owner=box(v);}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;readonly count:int64=0;set value(v:int64){this.count=v;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;set value(v:int64){return v;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;get value():string{return "x";}set value(v:int64){}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;set value(v:int64){this=new Cell(box(v));}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;set value(v:int64){throw 7;}}function result():int64{return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{s, true})
	}
	for _, s := range []string{
		`class Cell{owner:Box<int64>;set value(v:int64){const moved=this;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;set value(v:int64){Drop(this);}}function Drop(v:Cell):void{const own=v;}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;get value():int64{boxWrite(this.owner,42);return 0;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Read():int64{const moved=this;return 0;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;get value():int64{const moved=this;return 0;}}function result():int64{return 0;}`,
		ownedSetterCell + `function result():int64{let p=new Cell(box(0));let next=p;p.value=42;return next.value;}`,
		`class Cell{owner:Box<int64>;set replace(v:Box<int64>){this.owner=v;}}function result():int64{let p=new Cell(box(0));const own:Box<int64>=box(42);p.replace=own;return boxRead(own);}`,
		`class Cell{owner:Box<int64>;set replace(v:Box<int64>){this.owner=v;}}function result():int64{let p=new Cell(box(0));let other=new Cell(box(42));p.replace=other.owner;return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{s, false})
	}
	out = append(out, ownedArrayCrossBadSource{ownedSetterCell + `function Change(p:Cell):void{p.value=42;}function result():int64{const p=new Cell(box(0));Change(p);return p.value;}`, false})
	return out
}
