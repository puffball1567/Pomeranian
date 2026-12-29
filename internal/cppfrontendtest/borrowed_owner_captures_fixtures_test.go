package cppfrontendtest

import "strings"

func borrowedOwnerCaptureShapes() []string {
	prefix := optionalOwnerCell
	return []string{
		prefix + `function result():int64{const read=Make(42).Read;const f=():int64=>read();return f();}`,
		prefix + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);f(42);return f(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const alias=f;alias(42);return (f)(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;return ((n:int64):int64=>before(n))(42)+before(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const alias=before;const f=(n:int64):int64=>before(n)+alias(0);return f(42);}`,
		prefix + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const g=(n:int64):int64=>f(n);g(42);return f(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const f=(n:int64=42):int64=>before(n);f();return f(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);f?.(42);return before(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const f:(n:int64)=>int64=(n:int64):int64=>before(n);const alias:(n:int64)=>int64=f;alias(42);return f(0);}`,
		prefix + `function Forward<T extends number>(value:T):T{const generic=Make(0).Generic<T>;return ((v:T):T=>{let out:Box<int64>=box(0);return generic(0,out,v);})(value);}function result():int64{return Forward<int64>(42);}`,
		prefix + `function result():int64{const before=Make(0).Before;((n:int64):int64=>before(n))?.(42);return before(0);}`,
		prefix + `function result():int64{const sum=Make(0).Rest;const f=(...xs:Array<int64>):int64=>sum(...xs);f(...[20,22]);return f();}`,
		prefix + `function result():int64{const sum=Make(0).Rest;const f=(...xs:Array<int64>):int64=>sum(...xs);f?.(20,22);return f();}`,
		prefix + `function result():int64{const method=Make(0).Generic<int64>;const f=(n:int64):int64=>method(n,box(int64(0)),42);return f(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const n=42;const f=():int64=>before(n);f();{const n=99;return before(0);}}`,
		prefix + `function result():int64{const a=Make(0).Before;const b=Make(0).Before;const f=(n:int64):int64=>a(n)+b(n);f(21);return f(0);}`,
		prefix + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const g=(n:int64):int64=>{const h=(v:int64):int64=>f(v);return h(n);};g(42);return before(0);}`,
		`class Cell{items:Array<Box<int64>>;Write(n:int64):int64{const old=arrayBoxRead(this.items,0).value;arrayBoxWrite(this.items,0,n);return old;}}function result():int64{const write=(new Cell([box(0)])).Write;const f=(n:int64):int64=>write(n);f(42);return f(0);}`,
	}
}

func borrowedOwnerCaptureSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class CaptureCell_$T{
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Before(v:$T):$T{const old=this.Read();boxWrite(this.owner,v);return old;}
 Default(v:$T=this.Read()):$T{return this.Before(v);}
 Generic<U>(v:$T,tag:U):U{boxWrite(this.owner,v);return tag;}
 Rest(...xs:Array<$T>):$T{if(len(xs)>0){boxWrite(this.owner,arrayRead(xs,len(xs)-1).value);}return this.Read();}
}
function Capture_$T(seed:uint64):[15]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;
 const source=new CaptureCell_$T(box(left));const before=source.Before;const alias=before;
 const call=(v:$T):$T=>alias(v);const a=call(right);const b=before(left);const c=call(left);
 const nested=(v:$T):$T=>call(v);const d=nested(right);const e=call(left);
 const pair=(v:$T):[2]$T=>[before(v),alias(left)];const p=pair(right);
 const method=(new CaptureCell_$T(box(right))).Default;
 const defaults=(v:$T=left):$T=>method(v);const h=defaults();const i=defaults(right);
 const genericMethod=(new CaptureCell_$T(box(left))).Generic<$T>;
 const generic=(v:$T):$T=>genericMethod(v,left);const j=generic(right);
 const restMethod=(new CaptureCell_$T(box(right))).Rest;
 const rest=(...xs:Array<$T>):$T=>restMethod(...xs);const k=rest(left,right);const l=rest(...[left]);const m=rest();
 const readMethod=(new CaptureCell_$T(box(left))).Read;const read=():$T=>readMethod();const n=read();
 nested?.(right);const o=before(left);return [a,b,c,d,e,p[0],p[1],h,i,j,k,l,m,n,o];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const borrowedOwnerCaptureScalar = `class Counter{owner:Box<int64>;writes:int64=0;Update(n:int64):[3]int64{const before=boxRead(this.owner);boxWrite(this.owner,n);this.writes++;return [before,boxRead(this.owner),this.writes];}}
function Exercise(seed:int64):[4]int64{const update=(new Counter(box(seed))).Update;const call=(n:int64):[3]int64=>update(n);const alias=call;const nested=(n:int64):[3]int64=>call(n);let value=seed;for(let i=0;i<64;i++){value=call(value+1)[1];value=alias(value+1)[1];value=nested(value-1)[1];}const before=value;const last=nested(value+3);return [before,last[0],last[1],last[2]];}function result():int64{return 0;}`

const borrowedOwnerCaptureBounded = `class Host{owner:Box<int64>;Use(token:BoundedBox<int64>,n:int64):BoundedBox<int64>{boxWriteChecked(token,n);boxWrite(this.owner,n);return token;}}
function result():int64{const use=(new Host(box(0))).Use;const f=(token:BoundedBox<int64>,n:int64):BoundedBox<int64>=>use(token,n);const token:BoundedBox<int64>=tryBox(0);f?.(token,42);const last=tryBox(42);return boxHas(last)&&boxReadChecked(last).value==42?42:0;}`

const borrowedOwnerCaptureNative = `import cpp {Create,Read as NativeRead,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Use(native:Native,n:int64):Native{Add(native,n);boxWrite(this.owner,NativeRead(native));return native;}}
function result():int64{const freed=Released();const use=(new Host(box(0))).Use;const f=(native:Native,n:int64):Native=>use(native,n);const native=Create(40);f?.(native,2);return Released()-freed==1&&Live()==0?42:0;}`

func borrowedOwnerCaptureBadSources() []string {
	return []string{
		optionalOwnerCell + `function result():int64{const p=Make(0);const before=p.Before;const f=(n:int64):int64=>before(n);f(42);return p.Read();}`,
		optionalOwnerCell + `function result():int64{const adopt=Make(0).Adopt;const f=(v:Box<int64>):int64=>adopt(v,0);const v:Box<int64>=box(42);f(v);return boxRead(v);}`,
		`class Cell{owner:Box<int64>;Bad():Box<int64>{return this.owner;}}function result():int64{const bad=(new Cell(box(0))).Bad;const f=():Box<int64>=>bad();return boxRead(f());}`,
		`class Cell{owner:Box<int64>;Bad():int64{this=new Cell(box(42));return 42;}}function result():int64{const bad=(new Cell(box(0))).Bad;const f=():int64=>bad();return f();}`,
		optionalOwnerCell + `function Bad():(n:int64)=>int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);return f;}function result():int64{return Bad()(42);}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const a:Array<(n:int64)=>int64>=[f];return 0;}`,
		optionalOwnerCell + `function Invoke(f:(n:int64)=>int64):int64{return f(42);}function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);return Invoke(f);}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;const values=[1,2];const out=values.toSorted((a:int64,b:int64):uint64=>uint64(before(a)-b));return 0;}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;let f=(n:int64):int64=>before(n);return f(42);}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);return f("42");}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const n=f?.(42);return n;}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;const f=(n:int64):int64=>before(n);const g=(n:int64):int64=>f(n);return g<int64>(42);}`,
	}
}
