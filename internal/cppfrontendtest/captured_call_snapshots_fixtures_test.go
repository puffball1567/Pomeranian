package cppfrontendtest

import "strings"

func capturedCallSnapshotShapes() []string {
	p := optionalOwnerCell
	return []string{
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);return f(f(42));}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const alias=f;return (alias)((f)(42));}`,
		p + `function result():int64{const before=Make(0).Before;return ((n:int64):int64=>before(n))(before(42));}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);f?.(f(42));return before(0)+42;}`,
		p + `function result():int64{const before=Make(0).Before;const seed=20;const f=(n:int64):int64=>before(n)+seed;return f(before(22));}`,
		p + `function result():int64{const a=Make(0).Before;const b=Make(0).Before;const f=(n:int64):int64=>a(n)+b(n);return f(a(42));}`,
		p + `function result():int64{const a=Make(0).Before;const b=Make(0).Before;const seed=20;const f=(n:int64):int64=>{const old=a(n)+b(n);return old+seed;};return f(a(22));}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64=before(42)):int64=>before(n);return f();}`,
		p + `function result():int64{const before=Make(0).Before;const seed=20;const f=(n:int64=before(22)):int64=>before(n)+seed;return f();}`,
		p + `function result():int64{const before=Make(0).Before;const f=(...xs:Array<int64>):int64=>before(arrayRead(xs,0).value);return f(before(42));}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const g=(n:int64):int64=>f(n);return g(f(42));}`,
		p + `function result():int64{const before=Make(0).Before;const seed=0;const f=(n:int64):int64=>before(n)+seed;const g=(n:int64):int64=>f(n);return g(f(42));}`,
		p + `function result():int64{const before=Make(0).Before;const method=Make(0).Produce;const f=(n:int64):Box<int64>=>method(n);const held=f(before(42));return boxRead(held)+before(0);}`,
		p + `function result():int64{const before=Make(0).Before;const method=Make(0).Adopt;const f=(v:Box<int64>,n:int64):int64=>method(v,n);const incoming:Box<int64>=box(42);f(incoming,before(1));return before(0)+41;}`,
		p + `function result():int64{const before=Make(0).Before;const method=Make(0).Observe;const f=(v:Box<int64>,n:int64):int64=>method(v,n);let out:Box<int64>=box(0);f(out,before(42));return before(0)+boxRead(out);}`,
		p + `function result():int64{const before=Make(0).Before;const seed=0;const f=(n:int64):int64=>before(n)+seed;false&&f?.(f(1));true&&f?.(f(42));return before(0)+42;}`,
		p + `function result():int64{const before=Make(0).Before;const method=Make(0).Observe;const seed=0;const f=(v:Box<int64>,n:int64):int64=>method(v,n)+seed;let record:{owner:Box<int64>}={owner:box(0)};f(record.owner,before(42));return before(0)+boxRead(record.owner);}`,
		p + `function Fresh():{owner:Box<int64>,spare:Box<int64>}{return {owner:box(42),spare:box(99)};}function result():int64{const before=Make(0).Before;const method=Make(0).Adopt;const seed=0;const f=(v:Box<int64>,n:int64):int64=>method(v,n)+seed;f(Fresh().owner,before(1));return before(0)+41;}`,
	}
}

func capturedCallSnapshotSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class SnapshotCell_$T{
 owner:Box<$T>;
 Before(v:$T):$T{const old=boxRead(this.owner);boxWrite(this.owner,v);return old;}
 Observe(out:Box<$T>,v:$T):$T{boxWrite(out,v);return boxRead(this.owner);}
 Adopt(v:Box<$T>,n:$T):$T{this.owner=v;return n;}
 Generic<U>(v:$T,tag:U):U{boxWrite(this.owner,v);return tag;}
 Rest(...xs:Array<$T>):$T{if(len(xs)>0){boxWrite(this.owner,arrayRead(xs,len(xs)-1).value);}return boxRead(this.owner);}
 Produce(v:$T):Box<$T>{boxWrite(this.owner,v);return box(v);}
}
function Captured_$T(seed:uint64):[18]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;
 const before=(new SnapshotCell_$T(box(left))).Before;const simple=(v:$T):$T=>before(v);
 const a=simple(simple(right));const b=before(right);
 const prefix=(v:$T):[2]$T=>[left,before(v)];const pair=prefix(simple(left));
 const other=(new SnapshotCell_$T(box(right))).Before;const multi=(v:$T):[2]$T=>[before(v),other(v)];const both=multi(simple(left));
 const g=simple(other(left));prefix?.(simple(left));const h=before(left);
 const observeMethod=(new SnapshotCell_$T(box(right))).Observe;const observe=(out:Box<$T>,v:$T):$T=>observeMethod(out,v);
 let out=box(left);const i=observe(out,simple(right));const j=boxRead(out);
 const adoptMethod=(new SnapshotCell_$T(box(right))).Adopt;const adopt=(v:Box<$T>,n:$T):$T=>adoptMethod(v,n);
 const incoming=box(left);const k=adopt(incoming,simple(left));
 const genericMethod=(new SnapshotCell_$T(box(left))).Generic<$T>;const generic=(v:$T):$T=>genericMethod(v,left);const l=generic(simple(right));
 const restMethod=(new SnapshotCell_$T(box(right))).Rest;const rest=(...xs:Array<$T>):$T=>restMethod(...xs);const m=rest(simple(left),simple(right));
 const produceMethod=(new SnapshotCell_$T(box(left))).Produce;const produce=(v:$T):Box<$T>=>produceMethod(v);const held=produce(simple(left));const n=boxRead(held);
 const defaulted=(v:$T=before(right)):$T=>before(v);const o=defaulted();
 const prefixDefault=(v:$T=before(left)):[2]$T=>[left,before(v)];const last=prefixDefault();
 const r=before(right);return [a,b,pair[0],pair[1],both[0],both[1],g,h,i,j,k,l,m,n,o,last[0],last[1],r];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const capturedCallSnapshotScalar = `class Counter{owner:Box<int64>;writes:int64=0;Before(n:int64):int64{const old=boxRead(this.owner);boxWrite(this.owner,n);this.writes++;return old;}}
function Exercise(seed:int64):[4]int64{const before=(new Counter(box(seed))).Before;const base=0;const call=(n:int64):int64=>before(n)+base;const nested=(n:int64):int64=>call(n);let n=seed;for(let i=0;i<64;i++){n=nested(call(n+1));n=call(nested(n+2));n=nested(nested(n-1));}const old=call(n+3);return [n,old,call(seed),call(seed+7)];}function result():int64{return 0;}`

func capturedCallSnapshotBadSources() []string {
	p := optionalOwnerCell
	return []string{
		p + `function result():int64{const source=Make(0);const before=source.Before;const f=(n:int64):int64=>before(n);return f(source.Read());}`,
		p + `function result():int64{const method=Make(0).Adopt;const f=(v:Box<int64>,n:int64):int64=>method(v,n);const v:Box<int64>=box(42);f(v,0);return boxRead(v);}`,
		`class Cell{owner:Box<int64>;Take():Cell{return this;}}function result():int64{const method=(new Cell(box(0))).Take;const f=():Cell=>method();const v=f();return 0;}`,
		`class Cell{owner:Box<int64>;Reset():void{this=new Cell(box(1));}}function result():int64{const method=(new Cell(box(0))).Reset;const f=():void=>method();f();return 0;}`,
		p + `function Bad():(n:int64)=>int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);return f;}function result():int64{return 0;}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const callbacks:Array<(n:int64)=>int64>=[f];return 0;}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);return f("42");}`,
		p + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const value=f?.(f(42));return value;}`,
	}
}

const capturedCallSnapshotBounded = `class Host{owner:Box<int64>;Use(token:BoundedBox<int64>,n:int64):BoundedBox<int64>{boxWriteChecked(token,n);boxWrite(this.owner,n);return token;}}
function result():int64{const use=(new Host(box(0))).Use;const salt=2;const f=(token:BoundedBox<int64>,n:int64):BoundedBox<int64>=>use(token,n+salt);const token:BoundedBox<int64>=tryBox(0);f?.(token,boxReadChecked(token).value+40);const last=tryBox(42);return boxHas(last)&&boxReadChecked(last).value==42?42:0;}`
const capturedCallSnapshotNative = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Use(native:Native,n:int64):Native{Add(native,n);boxWrite(this.owner,NativeRead(native));return native;}}
function result():int64{const freed=Released();const use=(new Host(box(0))).Use;const salt=2;const f=(native:Native,n:int64):Native=>use(native,n+salt);const native=Create(40);f?.(native,NativeRead(native)-40);return Released()-freed==1&&Live()==0?42:0;}`
