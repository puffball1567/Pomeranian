package cppfrontendtest

import "strings"

func fieldOwnerMethodsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
type FieldResource_$T={owner:Box<$T>,second:Box<$T>};
class FieldCell_$T {
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Borrow(v:Box<$T>,before:$T):[2]$T{return [boxRead(v),before];}
 Mutate(v:Box<$T>,n:$T,before:$T):$T{boxWrite(v,n);boxWrite(this.owner,boxRead(v));return before;}
 Copy(v:Box<$T>,before:$T=this.Read()):$T{boxWrite(this.owner,boxRead(v));return before;}
 Pair(a:Box<$T>,b:Box<$T>):[2]$T{return [boxRead(a),boxRead(b)];}
 Generic<V>(v:Box<$T>,tag:V,n:$T):V{boxWrite(v,n);return tag;}
 Clone(v:Box<$T>,before:$T):Box<$T>{return box(boxRead(v));}
 Same(v:Box<$T>):[2]$T{return [this.Read(),boxRead(v)];}
}
function ReplaceField_$T(v:FieldResource_$T,n:$T):$T{const before=boxRead(v.owner);v.owner=box(n);return before;}
function Field_$T(seed:uint64):[18]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new FieldCell_$T(box(left));
 let source:FieldResource_$T={owner:box(right),second:box(right)};
 const borrowed=p.Borrow(source.owner,p.Read());const observed=boxRead(source.owner);
 const before=p.Mutate(source.owner,left,p.Read());const mutated=boxRead(source.owner);const afterMutate=p.Read();
 const defaulted=p.Copy(source.second);const afterCopy=p.Read();const pair=p.Pair(source.owner,source.second);
 const generic=p.Generic<$T>(source.second,p.Read(),left);const afterGeneric=boxRead(source.second);
 const cloned=p.Clone(source.owner,p.Read());const same=p.Same(p.owner);
 const replacing=p.Mutate(source.owner,left,ReplaceField_$T(source,right));
 return [borrowed[0],borrowed[1],observed,before,mutated,afterMutate,defaulted,afterCopy,pair[0],pair[1],generic,afterGeneric,boxRead(cloned),same[0],same[1],replacing,boxRead(source.owner),p.Read()];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const fieldOwnerMethodCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Mutate(v:Box<int64>,n:int64):int64{boxWrite(v,n);boxWrite(this.owner,boxRead(v));return this.Read();}Borrow(v:Box<int64>,n:int64):int64{return boxRead(v)+n;}Clone(v:Box<int64>,n:int64):Box<int64>{return box(boxRead(v)+n);}}
function Make(n:int64):Cell{return new Cell(box(n));}`

func fieldOwnerMethodsShapes() []string {
	return []string{
		fieldOwnerMethodCell + `function result():int64{let p=Make(40);let source:{owner:Box<int64>}={owner:box(0)};p.Mutate(source.owner,p.Read()+2);return boxRead(source.owner);}`,
		fieldOwnerMethodCell + `function result():int64{const p=Make(20);const source:{owner:Box<int64>}={owner:box(22)};return p.Borrow(source.owner,p.Read());}`,
		fieldOwnerMethodCell + `function result():int64{const source:{owner:Box<int64>}={owner:box(22)};return Make(20).Borrow(source.owner,20);}`,
		fieldOwnerMethodCell + `function result():int64{let source:{owner:Box<int64>}={owner:box(0)};return Make(40).Mutate(source.owner,42);}`,
		fieldOwnerMethodCell + `function Replace(source:{owner:Box<int64>}):int64{source.owner=box(1);return 42;}function result():int64{let p=Make(0);let source:{owner:Box<int64>}={owner:box(99)};p.Mutate(source.owner,Replace(source));return boxRead(source.owner);}`,
		fieldOwnerMethodCell + `function Replace(source:{owner:Box<int64>}):int64{source.owner=box(20);return 22;}function result():int64{const p=Make(0);let source:{owner:Box<int64>}={owner:box(99)};return p.Borrow(source.owner,Replace(source));}`,
		fieldOwnerMethodCell + `function result():int64{const p=Make(20);let value=0;{const source:{owner:Box<int64>}={owner:box(22)};const cloned=p.Clone(source.owner,p.Read());value=boxRead(cloned);}return value;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Same(v:Box<int64>):int64{return this.Read()+boxRead(v);}}function result():int64{const p=new Cell(box(21));return p.Same(p.owner);}`,
		`class Cell{owner:Box<int64>;Pair(a:Box<int64>,b:Box<int64>,n:int64):int64{return boxRead(a)+boxRead(b)+n;}}function result():int64{const p=new Cell(box(0));const source:{first:Box<int64>,second:Box<int64>}={first:box(20),second:box(22)};return p.Pair(source.first,source.second,0);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Pair(a:Box<int64>,b:Box<int64>,n:int64):int64{boxWrite(a,boxRead(b)+n);boxWrite(this.owner,boxRead(a));return this.Read();}}function result():int64{let p=new Cell(box(20));let first:{owner:Box<int64>}={owner:box(0)};const second:{owner:Box<int64>}={owner:box(22)};return p.Pair(first.owner,second.owner,p.Read());}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set<T>(v:Box<int64>,n:int64,value:T):T{boxWrite(v,n);boxWrite(this.owner,n);return value;}}function result():int64{let p=new Cell(box(41));let source:{owner:Box<int64>}={owner:box(0)};const before=p.Set<int64>(source.owner,p.Read()+1,p.Read());return boxRead(source.owner)+before-41;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Default(v:Box<int64>,n:int64=this.Read()):int64{boxWrite(v,n+2);return boxRead(v);}}function result():int64{const p=new Cell(box(40));let source:{owner:Box<int64>}={owner:box(0)};return p.Default(source.owner);}`,
		fieldOwnerMethodCell + `function result():int64{const p=Make(20);const source:{owner:Box<int64>}={owner:box(22)};const view=boxRef(source.owner);const value=p.Borrow(source.owner,p.Read());return value+refRead(view).value-22;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Values(v:Array<Box<int64>>,n:int64):int64{boxWrite(this.owner,arrayBoxRead(v,0).value+n);return this.Read();}}function result():int64{let p=new Cell(box(20));const source:{items:Array<Box<int64>>}={items:[box(22)]};return p.Values(source.items,p.Read());}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Values(v:Array<Box<int64>>,n:int64):int64{arrayBoxWrite(v,0,n);boxWrite(this.owner,arrayBoxRead(v,0).value);return this.Read();}}function result():int64{let p=new Cell(box(40));let source:{items:Array<Box<int64>>}={items:[box(0)]};p.Values(source.items,p.Read()+2);return arrayBoxRead(source.items,0).value;}`,
		`class Cell{owner:Box<int64>;Values(v:Array<Box<int64>>,n:int64):int64{return arrayBoxRead(v,0).value+n;}}function Replace(source:{items:Array<Box<int64>>}):int64{source.items=[box(20)];return 22;}function result():int64{const p=new Cell(box(0));let source:{items:Array<Box<int64>>}={items:[box(99)]};return p.Values(source.items,Replace(source));}`,
	}
}

const fieldOwnerMethodScalarSource = `type Source={owner:Box<int64>};class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Update(v:Box<int64>,n:int64):void{boxWrite(v,n);boxWrite(this.owner,boxRead(v));this.writes++;}}
function Replace(source:Source,n:int64):int64{const before=boxRead(source.owner);source.owner=box(n);return before;}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));let source:Source={owner:box(seed+1)};for(let i=0;i<64;i++){p.Update(source.owner,p.Read()+1);p.Update(source.owner,p.Read()+1);p.Update(source.owner,p.Read()-1);}const before=p.Read();p.Update(source.owner,Replace(source,p.Read()+3)+3);return [before,p.Read(),p.writes,boxRead(source.owner)];}function result():int64{return 0;}`

func fieldOwnerMethodsBadSources() []string {
	return []string{
		fieldOwnerMethodCell + `function result():int64{let p=Make(40);const source:{owner:Box<int64>}={owner:box(0)};return p.Mutate(source.owner,p.Read()+2);}`,
		fieldOwnerMethodCell + `function result():int64{const p=Make(40);let source:{owner:Box<int64>}={owner:box(0)};return p.Mutate(source.owner,p.Read()+2);}`,
		fieldOwnerMethodCell + `function result():int64{let p=Make(40);let source:{owner:Box<int64>}={owner:box(0)};const view=boxRef(source.owner);return p.Mutate(source.owner,p.Read()+2);}`,
		fieldOwnerMethodCell + `function Drop(source:{owner:Box<int64>}):int64{const taken=source;return boxRead(taken.owner);}function result():int64{let p=Make(0);let source:{owner:Box<int64>}={owner:box(42)};return p.Mutate(source.owner,Drop(source));}`,
		fieldOwnerMethodCell + `function result():int64{let p=Make(0);return p.Mutate(p.owner,p.Read());}`,
		`class Cell{owner:Box<int64>;Pair(a:Box<int64>,b:Box<int64>):void{boxWrite(a,boxRead(b));}}function result():int64{const p=new Cell(box(0));let source:{first:Box<int64>,second:Box<int64>}={first:box(1),second:box(2)};p.Pair(source.first,source.second);return 0;}`,
		`class Cell{owner:Box<int64>;Take(v:Box<int64>,n:int64):void{this.owner=v;}}function result():int64{let p=new Cell(box(0));let source:{owner:Box<int64>}={owner:box(42)};p.Take(source.owner,0);return 0;}`,
		`class Cell{owner:Box<int64>;Take(v:Array<Box<int64>>,n:int64):void{const moved=v;}}function result():int64{const p=new Cell(box(0));let source:{items:Array<Box<int64>>}={items:[box(42)]};p.Take(source.items,0);return 0;}`,
		fieldOwnerMethodCell + `function Observe(source:{owner:Box<int64>},n:int64):int64{return boxRead(source.owner)+n;}function result():int64{let p=Make(40);let source:{owner:Box<int64>}={owner:box(0)};return Observe(source,p.Mutate(source.owner,p.Read()+2));}`,
		`class Cell{owner:Box<int64>;Pair(v:Box<int64>,source:{owner:Box<int64>}):void{boxWrite(v,0);const moved=source;}}function result():int64{const p=new Cell(box(0));let source:{owner:Box<int64>}={owner:box(42)};p.Pair(source.owner,source);return 0;}`,
		fieldOwnerMethodCell + `function result():int64{let p=Make(0);const source:{owner:Box<int64>}={owner:box(42)};const moved=source;return p.Mutate(source.owner,0);}`,
		fieldOwnerMethodCell + `function Transfer(p:Cell):Cell{return p;}function result():int64{let p=Make(0);return p.Mutate(Transfer(p).owner,p.Read());}`,
	}
}
