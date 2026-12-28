package cppfrontendtest

import "strings"

const boundOwnerCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Update(n:int64):int64{boxWrite(this.owner,n);return this.Read();}Copy(v:Box<int64>,n:int64):int64{boxWrite(this.owner,boxRead(v)+n);return this.Read();}Adopt(v:Box<int64>,n:int64):int64{this.owner=v;return this.Read()+n;}Clone(n:int64):Box<int64>{return box(this.Read()+n);}Default(n:int64=this.Read()+2):int64{boxWrite(this.owner,n);return this.Read();}Echo<T>(n:int64,v:T):T{boxWrite(this.owner,n);return v;}}
function Make(n:int64):Cell{return new Cell(box(n));}`

func boundOwnerMethodsShapes() []string {
	return []string{
		`class Cell{owner:Box<int64>;Write(n:int64,out:Box<int64>):void{boxWrite(this.owner,n);boxWrite(out,boxRead(this.owner));}}function result():int64{let output:Box<int64>=box(0);const write=(new Cell(box(0))).Write;write(42,output);return boxRead(output);}`,

		boundOwnerCell + `function MakeFrom(v:Box<int64>):Cell{boxWrite(v,boxRead(v)+1);return Make(boxRead(v));}function result():int64{let seed:Box<int64>=box(20);const update=MakeFrom(seed).Update;update(1);const n=update(42);return boxRead(seed)==21&&n==42?42:0;}`,
		boundOwnerCell + `function result():int64{let source=Make(20);const read=source.Read;source=Make(22);return read()+source.Read();}`,
		boundOwnerCell + `function result():int64{const update=Make(20).Update;const alias=update;{const update=Make(100).Update;update(1);}return alias(42);}`,
		boundOwnerCell + `function result():int64{const copy=Make(20).Copy;const source:{owner:Box<int64>}={owner:box(22)};return copy(source.owner,20);}`,
		boundOwnerCell + `function Fresh():{owner:Box<int64>,spare:Box<int64>}{return {owner:box(22),spare:box(99)};}function result():int64{const adopt=Make(0).Adopt;return adopt(Fresh().owner,20);}`,
		`class Cell{items:Array<Box<int64>>;Update(n:int64=arrayBoxRead(this.items,0).value+2):int64{arrayBoxWrite(this.items,0,n);return arrayBoxRead(this.items,0).value;}}function result():int64{const update=(new Cell([box(40)])).Update;return update();}`,
		`class Cell{owner:Box<int64>;Update(n:int64):int64{boxWrite(this.owner,n);return boxRead(this.owner);}Update(n:boolean):int64{return n?42:0;}}function result():int64{const update:(n:int64)=>int64=(new Cell(box(0))).Update;return update(42);}`,
		`class Cell{owner:Box<int64>;Mix<T>(head:T,...xs:Array<int64>):T{boxWrite(this.owner,len(xs));return head;}}function result():int64{const mix=(new Cell(box(0))).Mix<int64>;const alias=mix;return alias(42,...[20,22]);}`,

		boundOwnerCell + `function result():int64{let p=Make(20);const update=p.Update;return update(42);}`,
		boundOwnerCell + `function result():int64{const p=Make(42);const read=p.Read;return read();}`,
		boundOwnerCell + `function result():int64{const update=Make(20).Update;update(21);return update(42);}`,
		boundOwnerCell + `function result():int64{const update=Make(20).Update;const alias=update;alias(21);return update(42);}`,
		boundOwnerCell + `function result():int64{const update:(n:int64)=>int64=Make(20).Update;return update(42);}`,
		boundOwnerCell + `function result():int64{const copy=Make(20).Copy;const source:Box<int64>=box(22);return copy(source,20);}`,
		boundOwnerCell + `function result():int64{const adopt=Make(20).Adopt;const source:Box<int64>=box(22);return adopt(source,20);}`,
		boundOwnerCell + `function result():int64{const clone=Make(20).Clone;const owned=clone(22);return boxRead(owned);}`,
		boundOwnerCell + `function result():int64{const update=Make(40).Default;return update();}`,
		boundOwnerCell + `function result():int64{const echo=Make(20).Echo<int64>;return echo(21,42);}`,
		`function Sum(a:int64,b:int64):int64{return a+b;}class Cell{owner:Box<int64>;Sum(...xs:Array<int64>):int64{boxWrite(this.owner,xs.reduce(Sum,0));return boxRead(this.owner);}}function result():int64{const sum=(new Cell(box(0))).Sum;return sum(20,22);}`,
		boundOwnerCell + `function result():int64{const update=Make(20).Update;{const alias=update;alias(21);}return (update)(42);}`,
	}
}

func boundOwnerMethodsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
 class BoundCell_$T{
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Write(v:$T):$T{boxWrite(this.owner,v);return boxRead(this.owner);}
 Before(v:$T):$T{const before=boxRead(this.owner);boxWrite(this.owner,v);return before;}
 Resource(v:Box<$T>,n:$T):[2]$T{const before=boxRead(this.owner);boxWrite(v,n);boxWrite(this.owner,boxRead(v));return [before,boxRead(this.owner)];}
 Adopt(v:Box<$T>,n:$T):[2]$T{const before=boxRead(this.owner);this.owner=v;return [before,boxRead(this.owner)];}
 Clone(v:$T):Box<$T>{return box(boxRead(this.owner));}
 Default(v:$T=boxRead(this.owner)):$T{boxWrite(this.owner,v);return boxRead(this.owner);}
 Generic<U>(v:$T,value:U):U{boxWrite(this.owner,v);return value;}
 Rest(...xs:Array<$T>):$T{if(len(xs)>0){boxWrite(this.owner,arrayRead(xs,len(xs)-1).value);}return boxRead(this.owner);}
 }
 class BoundArray_$T{items:Array<Box<$T>>;Write(v:$T):$T{arrayBoxWrite(this.items,0,v);return arrayBoxRead(this.items,0).value;}}
 function Bound_$T(seed:uint64):[23]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;
 const source=new BoundCell_$T(box(right));const read=source.Read;const observed=read();
 const write=(new BoundCell_$T(box(right))).Write;const alias=write;const w0=write(left);const w1=alias(right);
 const before=(new BoundCell_$T(box(right))).Before;const b0=before(left);const b1=before(right);
 const resource=(new BoundCell_$T(box(left))).Resource;let value=box(left);const r=resource(value,right);const mutated=boxRead(value);
 const adopt=(new BoundCell_$T(box(left))).Adopt;const incoming=box(right);const a0=adopt(incoming,left);const a1=adopt(box(left),right);
 let held=box(left);{const clone=(new BoundCell_$T(box(right))).Clone;held=clone(left);}
 const defaults=(new BoundCell_$T(box(right))).Default;const d0=defaults();const d1=defaults(left);const d2=defaults();
 const generic=(new BoundCell_$T(box(left))).Generic<$T>;const g0=generic(right,left);const g1=generic(left,right);
 const rest=(new BoundCell_$T(box(left))).Rest;const z0=rest(right,left);const z1=rest(...[right]);const z2=rest();
 const array=(new BoundArray_$T([box(left)])).Write;const x0=array(right);const x1=array(left);
 return [observed,w0,w1,b0,b1,r[0],r[1],mutated,a0[0],a0[1],a1[0],a1[1],boxRead(held),d0,d1,d2,g0,g1,z0,z1,z2,x0,x1];
 }
 `))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const boundOwnerScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Update(n:int64):[3]int64{const before=boxRead(this.owner);boxWrite(this.owner,n);this.writes++;return [before,boxRead(this.owner),this.writes];}}
function Exercise(seed:int64):[4]int64{const source=new Counter(box(seed));const update=source.Update;const alias=update;let value=seed;for(let i=0;i<64;i++){value=update(value+1)[1];value=alias(value+1)[1];value=update(value-1)[1];}const before=value;const last=alias(value+3);return [before,last[0],last[1],last[2]];}function result():int64{return 0;}`

func boundOwnerMethodsBadSources() []string {
	return []string{
		boundOwnerCell + `function result():int64{const p=Make(0);const read=p.Read;return p.Read();}`,
		boundOwnerCell + `function result():int64{const p=Make(0);const read=p.Read;const again=p.Update;return again(42);}`,
		boundOwnerCell + `function result():int64{const p=Make(0);const view=boxRef(p.owner);const read=p.Read;return read()+refRead(view).value;}`,
		`class Cell{owner:Box<int64>;Update(n:int64):int64{boxWrite(this.owner,n);return n;}Save():int64{const update=this.Update;return update(42);}}function result():int64{let p=new Cell(box(0));return p.Save();}`,
		boundOwnerCell + `function result():int64{const adopt=Make(0).Adopt;const v:Box<int64>=box(22);adopt(v,20);return boxRead(v);}`,
		`class Cell{owner:Box<int64>;Pair(a:Box<int64>,b:Box<int64>):int64{this.owner=a;return boxRead(b);}}function result():int64{const pair=(new Cell(box(0))).Pair;const v:Box<int64>=box(42);return pair(v,v);}`,
		boundOwnerCell + `function Bad():()=>int64{const read=Make(42).Read;const nested=():int64=>read();return nested;}function result():int64{return Bad()();}`,
		boundOwnerCell + `function Bad():(n:int64)=>int64{const update=Make(0).Update;return update;}function result():int64{return Bad()(42);}`,
		boundOwnerCell + `function result():int64{const update=Make(0).Update;const callbacks:Array<(n:int64)=>int64>=[update];return 0;}`,
		boundOwnerCell + `function result():int64{let update=Make(0).Update;return update(42);}`,
		boundOwnerCell + `function Invoke(f:(n:int64)=>int64):int64{return f(42);}function result():int64{const update=Make(0).Update;return Invoke(update);}`,
		`class Cell{owner:Box<int64>;Only<T extends integer>(v:T):T{return v;}}function result():int64{const only=(new Cell(box(0))).Only<string>;return 0;}`,
	}
}
