package cppfrontendtest

import "strings"

const optionalOwnerCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Update(n:int64):int64{boxWrite(this.owner,n);return n;}Before(n:int64):int64{const before=this.Read();boxWrite(this.owner,n);return before;}Default(n:int64=this.Read()+2):int64{return this.Before(n);}Generic<T>(n:int64,out:Box<int64>,tag:T):T{boxWrite(this.owner,n);boxWrite(out,n);return tag;}Rest(...xs:Array<int64>):int64{const before=this.Read();let n:int64=0;for(const x of xs){n+=x;}boxWrite(this.owner,n);return before;}Observe(out:Box<int64>,n:int64):int64{boxWrite(out,n);return this.Read();}Adopt(v:Box<int64>,n:int64):int64{const before=this.Read();this.owner=v;return before;}Produce(n:int64):Box<int64>{const before=this.Read();boxWrite(this.owner,n);return box(before);}}
function Make(n:int64):Cell{return new Cell(box(n));}`

func optionalOwnerMethodsShapes() []string {
	return []string{
		optionalOwnerCell + `function result():int64{let p=Make(0);p.Update?.(42);return p.Read();}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;before?.(20);return before(0)+22;}`,
		optionalOwnerCell + `function result():int64{const before=Make(0).Before;const alias=before;(before)?.(20);(alias)?.(22);return before(0)+20;}`,
		optionalOwnerCell + `function result():int64{let p=Make(40);p.Default?.();return p.Read();}`,
		optionalOwnerCell + `function result():int64{const update=Make(40).Default;update?.();return update(0);}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);let out:Box<int64>=box(0);p.Generic<int64>?.(42,out,0);return p.Read();}`,
		optionalOwnerCell + `function result():int64{const update=Make(0).Generic<int64>;let out:Box<int64>=box(0);update?.(42,out,0);return boxRead(out);}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);p.Rest?.(20,22);return p.Read();}`,
		optionalOwnerCell + `function result():int64{const sum=Make(0).Rest;const amounts:int64[2]=[20,22];sum?.(...amounts);return sum();}`,
		optionalOwnerCell + `function result():int64{const p=Make(0);let out:Box<int64>=box(0);p.Observe?.(out,42);return boxRead(out);}`,
		optionalOwnerCell + `function result():int64{const observe=Make(0).Observe;let out:Box<int64>=box(0);observe?.(out,42);return boxRead(out);}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);const source:Box<int64>=box(42);p.Adopt?.(source,0);return p.Read();}`,
		optionalOwnerCell + `function Fresh():{owner:Box<int64>,spare:Box<int64>}{return {owner:box(42),spare:box(99)};}function result():int64{const adopt=Make(0).Adopt;adopt?.(Fresh().owner,0);return adopt(box(0),0);}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);p.Produce?.(42);return p.Read();}`,
		optionalOwnerCell + `function result():int64{const produce=Make(0).Produce;produce?.(42);const last=produce(0);return boxRead(last);}`,
		`class Cell{items:Array<Box<int64>>;Write(n:int64=arrayBoxRead(this.items,0).value+2):int64{arrayBoxWrite(this.items,0,n);return n;}}function result():int64{let p=new Cell([box(40)]);p.Write?.();return arrayBoxRead(p.items,0).value;}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);false&&p.Update?.(1);true&&p.Update?.(42);return p.Read();}`,
		`type Callback=(n:int64)=>int64;function Mark(out:Box<int64>):int64{boxWrite(out,1);return 1;}class Holder{owner:Box<int64>;callback:Callback;}function result():int64{const p=new Holder(box(42),null);let out:Box<int64>=box(0);p.callback?.(Mark(out));return boxRead(p.owner)==42&&boxRead(out)==0?42:0;}`,
		`type Callback=(n:int64)=>int64;function Mark(out:Box<int64>):int64{boxWrite(out,1);return 1;}class Holder{owner:Box<int64>;get callback():Callback{return null;}}function result():int64{const p=new Holder(box(42));let out:Box<int64>=box(0);p.callback?.(Mark(out));return boxRead(p.owner)==42&&boxRead(out)==0?42:0;}`,
		optionalOwnerCell + `function result():int64{const rest=Make(42).Rest;rest?.();return rest(0)+42;}`,
		optionalOwnerCell + `function MakeFrom(n:Box<int64>):Cell{boxWrite(n,boxRead(n)+1);return Make(0);}function result():int64{let counter:Box<int64>=box(20);MakeFrom(counter).Update?.(42);return boxRead(counter)+21;}`,
	}
}

func optionalOwnerMethodsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
 class OptionalCell_$T{
 owner:Box<$T>;writes:int64=0;
 Read():$T{return boxRead(this.owner);}
 Before(v:$T):$T{const before=this.Read();boxWrite(this.owner,v);this.writes++;return before;}
 Default(v:$T=this.Read()):$T{return this.Before(v);}
 Generic<U>(v:$T,tag:U):U{boxWrite(this.owner,v);this.writes++;return tag;}
 Rest(...xs:Array<$T>):$T{if(len(xs)>0){boxWrite(this.owner,arrayRead(xs,len(xs)-1).value);}this.writes++;return this.Read();}
 Observe(v:Box<$T>,n:$T):$T{boxWrite(v,n);return this.Read();}
 Adopt(v:Box<$T>,n:$T):$T{this.owner=v;this.writes++;return n;}
 Produce(n:$T):Box<$T>{boxWrite(this.owner,n);this.writes++;return box(n);}
 Pair(v:Array<Box<$T>>,n:$T):$T{arrayBoxWrite(v,0,n);return this.Read();}
 }
 function Optional_$T(seed:uint64):[21]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new OptionalCell_$T(box(left));
 p.Before?.(right);const a=p.Read();p.Default?.();const b=p.Read();p.Generic<$T>?.(left,right);const c=p.Read();
 p.Rest?.(right,left);const d=p.Read();p.Rest?.(...[right]);const e=p.Read();p.Rest?.();const f=p.Read();
 let out=box(left);p.Observe?.(out,right);const g=boxRead(out);const h=p.Read();
 const incoming=box(left);p.Adopt?.(incoming,p.Read());const i=p.Read();p.Produce?.(right);const j=p.Read();
 const owned=new OptionalCell_$T(box(right));const before=owned.Before;const alias=before;alias?.(left);const k=before(right);(before)?.(left);const l=alias(right);const m=alias(left);
 const defaults=(new OptionalCell_$T(box(left))).Default;defaults?.(right);const n=defaults();defaults?.();const o=defaults(left);
 const generic=(new OptionalCell_$T(box(left))).Generic<$T>;generic?.(right,left);const z=generic(left,right);
 const rest=(new OptionalCell_$T(box(left))).Rest;rest?.(right);const r0=rest();rest?.(left,...[right,left]);const r1=rest();rest?.();const r2=rest();
 let values:Array<Box<$T>>=[box(left)];p.Pair?.(values,right);const y=arrayBoxRead(values,0).value;
 (new OptionalCell_$T(box(right))).Observe?.(out,left);const q=boxRead(out);
 return [a,b,c,d,e,f,g,h,i,j,k,l,m,n,o,z,r0,r1,r2,y,q];
 }
 `))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const optionalOwnerScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Produce(n:int64,out:Box<int64>):Box<int64>{boxWrite(this.owner,n);boxWrite(out,n);this.writes++;return box(this.writes);}}
function Exercise(seed:int64):[4]int64{let output=box(seed);const produce=(new Counter(box(seed))).Produce;const alias=produce;for(let i=0;i<64;i++){produce?.(boxRead(output)+1,output);alias?.(boxRead(output)+1,output);produce?.(boxRead(output)-1,output);}const before=boxRead(output);const last=alias(boxRead(output)+3,output);return [before,boxRead(output),boxRead(last),boxRead(output)];}function result():int64{return 0;}`

func optionalOwnerMethodsBadSources() []string {
	return []string{
		optionalOwnerCell + `function result():int64{const p=Make(0);p.Update?.(42);return 0;}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);const view=boxRef(p.owner);p.Update?.(42);return refRead(view).value;}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);const source:{owner:Box<int64>}={owner:box(42)};p.Adopt?.(source.owner,0);return 0;}`,
		optionalOwnerCell + `function Transfer(p:Cell):Cell{return p;}function result():int64{let p=Make(0);p.Adopt?.(Transfer(p).owner,p.Read());return 0;}`,
		optionalOwnerCell + `function result():int64{const p=Make(0);const update=p.Before;update?.(42);return p.Read();}`,
		optionalOwnerCell + `function result():int64{const adopt=Make(0).Adopt;const v:Box<int64>=box(42);adopt?.(v,0);return boxRead(v);}`,
		optionalOwnerCell + `function result():int64{const update=Make(0).Before;const value=update?.(42);return value;}`,
		optionalOwnerCell + `function result():int64{let p=Make(0);return p.Update?.(42);}`,
		optionalOwnerCell + `function result():int64{const update=Make(0).Before;return update?.(42)+0;}`,
		optionalOwnerCell + `function result():int64{const update=Make(0).Before;update?.("42");return 0;}`,
		optionalOwnerCell + `function result():int64{const update=Make(0).Generic<int64>;let out:Box<int64>=box(0);update<int64>?.(42,out,0);return 0;}`,
		`class Cell{owner:Box<int64>;Only<T extends integer>(v:T):T{return v;}}function result():int64{let p=new Cell(box(0));p.Only<string>?.("x");return 0;}`,
	}
}
