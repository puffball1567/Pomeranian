package cppfrontendtest

import "strings"

func namedOwnerMethodsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class NamedCell_$T {
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Replace(v:Box<$T>):void{this.owner=v;}
 Borrow(v:Box<$T>,before:$T):[2]$T{return [boxRead(v),before];}
 Mutate(v:Box<$T>,n:$T,before:$T):$T{boxWrite(v,n);boxWrite(this.owner,boxRead(v));return before;}
 Pass(v:Box<$T>,before:$T):Box<$T>{return v;}
 Defaults(v:Box<$T>,before:$T=this.Read()):$T{boxWrite(this.owner,boxRead(v));return before;}
 Pair(a:Box<$T>,b:Box<$T>):[2]$T{return [boxRead(a),boxRead(b)];}
 Touch(other:NamedCell_$T,before:$T):$T{boxWrite(this.owner,other.Read());return before;}
 Generic<V>(v:Box<$T>,tag:V,n:$T):V{boxWrite(v,n);return tag;}
 Same(other:NamedCell_$T):[2]$T{return [this.Read(),other.Read()];}
}
function Named_$T(seed:uint64):[18]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new NamedCell_$T(box(left));
 let a=box(right);const borrowed=p.Borrow(a,p.Read());const observed=boxRead(a);
 const before=p.Mutate(a,left,p.Read());const mutated=boxRead(a);p.Replace(a);const replaced=p.Read();
 let b=box(right);const defaulted=p.Defaults(b);const afterDefault=boxRead(b);
 const passed=box(left);const held=p.Pass(passed,p.Read());const pair=p.Pair(b,b);
 const other=new NamedCell_$T(box(left));const beforeOther=p.Touch(other,p.Read());const afterOther=p.Read();
 const generic=p.Generic<$T>(b,p.Read(),left);const same=p.Same(p);
 return [borrowed[0],borrowed[1],observed,before,mutated,replaced,defaulted,afterDefault,boxRead(held),pair[0],pair[1],beforeOther,afterOther,other.Read(),generic,boxRead(b),same[0],same[1]];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const namedOwnerMethodCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Mutate(v:Box<int64>,n:int64):int64{boxWrite(v,n);boxWrite(this.owner,boxRead(v));return this.Read();}Adopt(v:Box<int64>,n:int64):int64{boxWrite(v,n);this.owner=v;return this.Read();}Borrow(v:Box<int64>,n:int64):int64{return boxRead(v)+n;}Pass(v:Box<int64>,n:int64):Box<int64>{return v;}}
function Make(n:int64):Cell{return new Cell(box(n));}`

func namedOwnerMethodsShapes() []string {
	return []string{
		namedOwnerMethodCell + `function result():int64{let p=Make(19);let other:Box<int64>=box(0);return p.Mutate(other,p.Read()+2)+boxRead(other);}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(40);let other:Box<int64>=box(0);p.Mutate(other,p.Read()+2);return boxRead(other);}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(40);const other:Box<int64>=box(0);return p.Adopt(other,p.Read()+2);}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(20);const other:Box<int64>=box(22);return p.Borrow(other,p.Read());}`,
		namedOwnerMethodCell + `function result():int64{const other:Box<int64>=box(42);const held=Make(0).Pass(other,1);return boxRead(held);}`,
		namedOwnerMethodCell + `function Update(v:Box<int64>):int64{boxWrite(v,42);return boxRead(v);}function result():int64{let p=Make(0);let other:Box<int64>=box(0);return p.Adopt(other,Update(other));}`,
		namedOwnerMethodCell + `function Update(v:Box<int64>):int64{boxWrite(v,42);return boxRead(v);}function result():int64{let p=Make(0);let other:Box<int64>=box(0);p.Mutate(other,Update(other));return boxRead(other);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Same(other:Cell):int64{return this.Read()+other.Read();}}function result():int64{const p=new Cell(box(21));return p.Same(p);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Pair(a:Box<int64>,b:Box<int64>,n:int64):int64{return boxRead(a)+boxRead(b)+n;}}function result():int64{const p=new Cell(box(0));const other:Box<int64>=box(21);return p.Pair(other,other,p.Read());}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Mix(a:Box<int64>,b:Box<int64>,n:int64):int64{boxWrite(a,boxRead(b)+n);boxWrite(this.owner,boxRead(a));return this.Read();}}function result():int64{let p=new Cell(box(20));let other:Box<int64>=box(0);return p.Mix(other,box(22),p.Read());}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set<T>(v:Box<int64>,n:int64,value:T):T{boxWrite(v,n);boxWrite(this.owner,n);return value;}}function result():int64{let p=new Cell(box(41));let other:Box<int64>=box(0);const before=p.Set<int64>(other,p.Read()+1,p.Read());return boxRead(other)+before-41;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Default(v:Box<int64>,n:int64=this.Read()):int64{boxWrite(v,n+2);return boxRead(v);}}function result():int64{const p=new Cell(box(40));let other:Box<int64>=box(0);return p.Default(other);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Other(v:Cell,n:int64):int64{boxWrite(this.owner,v.Read()+n);return this.Read();}}function result():int64{let p=new Cell(box(20));const other=new Cell(box(22));return p.Other(other,p.Read());}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Values(v:Array<Box<int64>>,n:int64):int64{boxWrite(this.owner,arrayBoxRead(v,0).value+n);return this.Read();}}function result():int64{let p=new Cell(box(20));const values:Array<Box<int64>>=[box(22)];const answer=p.Values(values,p.Read());return answer+arrayBoxRead(values,0).value-22;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Values(v:Array<Box<int64>>,n:int64):int64{arrayBoxWrite(v,0,n);boxWrite(this.owner,arrayBoxRead(v,0).value);return this.Read();}}function result():int64{let p=new Cell(box(40));let values:Array<Box<int64>>=[box(0)];p.Values(values,p.Read()+2);return arrayBoxRead(values,0).value;}`,
		`class Queue{items:Array<Box<int64>>;Read():int64{return arrayBoxRead(this.items,0).value;}Adopt(v:Array<Box<int64>>,n:int64):int64{arrayBoxWrite(v,0,n);this.items=v;return this.Read();}}function result():int64{let p=new Queue([box(40)]);const values:Array<Box<int64>>=[box(0)];return p.Adopt(values,p.Read()+2);}`,
		namedOwnerMethodCell + `function result():int64{const p=Make(20);const other:Box<int64>=box(22);const view=boxRef(other);const value=p.Borrow(other,p.Read());return value+refRead(view).value-22;}`,
	}
}

const namedOwnerMethodScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Update(v:Box<int64>,n:int64):void{boxWrite(v,n);boxWrite(this.owner,boxRead(v));this.writes++;}Adopt(v:Box<int64>,n:int64):void{boxWrite(v,n);this.owner=v;this.writes++;}}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));let value=box(seed+1);for(let i=0;i<64;i++){p.Update(value,p.Read()+1);p.Update(value,p.Read()+1);p.Update(value,p.Read()-1);}const before=p.Read();p.Adopt(value,p.Read()+3);return [before,p.Read(),p.writes,boxRead(p.owner)];}function result():int64{return 0;}`

func namedOwnerMethodsBadSources() []string {
	return []string{
		namedOwnerMethodCell + `function result():int64{let p=Make(40);const other:Box<int64>=box(0);return p.Mutate(other,p.Read()+2);}`,
		namedOwnerMethodCell + `function result():int64{const p=Make(40);let other:Box<int64>=box(0);return p.Mutate(other,p.Read()+2);}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(0);let other:Box<int64>=box(42);const view=boxRef(other);return p.Adopt(other,p.Read());}`,
		namedOwnerMethodCell + `function Drop(v:Box<int64>):int64{const taken=v;return boxRead(taken);}function result():int64{let p=Make(0);const other:Box<int64>=box(42);return p.Adopt(other,Drop(other));}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(0);const other:Box<int64>=box(42);p.Adopt(other,42);return boxRead(other);}`,
		namedOwnerMethodCell + `function result():int64{const other:Box<int64>=box(42);const held=Make(0).Pass(other,1);return boxRead(other)+boxRead(held);}`,
		`class Cell{owner:Box<int64>;Pair(a:Box<int64>,b:Box<int64>):void{boxWrite(a,boxRead(b));}}function result():int64{const p=new Cell(box(0));let other:Box<int64>=box(42);p.Pair(other,other);return 0;}`,
		`class Cell{owner:Box<int64>;Pair(a:Box<int64>,b:Box<int64>):void{const left=a;const right=b;}}function result():int64{const p=new Cell(box(0));const other:Box<int64>=box(42);p.Pair(other,other);return 0;}`,
		`class Cell{owner:Box<int64>;Other(v:Cell):void{boxWrite(this.owner,boxRead(v.owner));}}function result():int64{let p=new Cell(box(42));p.Other(p);return 0;}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(40);let other:Box<int64>=box(0);const view=boxRef(other);return p.Mutate(other,p.Read()+2)+boxRead(other);}`,
		namedOwnerMethodCell + `function Borrowed(p:Cell,v:Box<int64>):int64{return p.Adopt(v,boxRead(v));}function result():int64{let p=Make(0);const other:Box<int64>=box(42);const kept=Borrowed(p,other);return boxRead(other)+kept;}`,
		namedOwnerMethodCell + `function result():int64{let p=Make(0);let other={owner:box(int64(42))};return p.Adopt(other.owner,p.Read());}`,
		namedOwnerMethodCell + `function result():int64{const other:Box<int64>=box(42);return (new Cell(other)).Borrow(other,0);}`,
		`class Cell{owner:Box<int64>;Pair(a:Box<int64>,b:Box<int64>):int64{boxWrite(a,boxRead(b));return boxRead(a);}}function Take(v:Box<int64>):Box<int64>{return v;}function result():int64{const p=new Cell(box(0));let other:Box<int64>=box(42);return p.Pair(other,Take(other));}`,
	}
}
