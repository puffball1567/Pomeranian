package cppfrontendtest

import "strings"

const genericOwnerMethodHost = `class GenericHost {
 owner:Box<int64>;
 Read():int64{return boxRead(this.owner);}
 Observe<T>(n:int64,value:T):T{this.Read();return value;}
 Update<T>(n:int64,value:T):T{boxWrite(this.owner,n);return value;}
 Borrow<T>(v:Box<int64>,value:T):T{boxRead(v);return value;}
 Mutate<T>(v:Box<int64>,n:int64,value:T):T{boxWrite(v,n);boxWrite(this.owner,boxRead(v));return value;}
 Adopt<T>(v:Box<int64>,value:T):T{this.owner=v;return value;}
 Pass<T>(v:Box<int64>,value:T):Box<int64>{this.Read();return v;}
 Default<T>(value:T,before:int64=this.Read()):T{boxWrite(this.owner,before+1);return value;}
 First<T,U>(first:T,second:U):T{this.Read();return first;}
}
function MakeHost(n:int64):GenericHost{return new GenericHost(box(n));}`

func genericOwnerMethodsSource() string {
	var b strings.Builder
	b.WriteString(genericOwnerMethodHost)
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
function GenericMethod_$T(seed:uint64):{state:[7]int64,values:[10]$T}{
 const left:$T=$LEFT;const right:$T=$RIGHT;const n=int64(seed%uint64(1000));let p=MakeHost(n);
 const a=p.Update<$T>(p.Read()+1,left);const first=p.Read();
 const b=p.Observe<$T>(p.Read(),right);const c=p.Borrow<$T>(box(p.Read()),left);
 const d=p.Mutate<$T>(box(p.Read()),p.Read()+1,right);const second=p.Read();
 const e=p.Adopt<$T>(box(p.Read()+1),left);const third=p.Read();
 const held=p.Pass<$T>(box(p.Read()),right);const f=p.Default<$T>(right);const fourth=p.Read();
 const g=MakeHost(n).Update<$T>(n+1,left);const h=p.Update(p.Read()+1,right);
 const flag=seed%uint64(2)==uint64(0);
 const i=(flag?MakeHost(n):MakeHost(n+1)).Observe<$T>(p.Read(),flag?left:right);
 const j=p.First<$T,int64>(right,p.Read());
 return {state:[n,first,second,third,boxRead(held),fourth,p.Read()],values:[a,b,c,d,e,f,g,h,i,j]};
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const genericOwnerMethodScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Add<T>(n:int64,value:T):int64{boxWrite(this.owner,this.Read()+n);this.writes++;return this.Read();}Replace<T>(v:Box<int64>,value:T):void{this.owner=v;this.writes++;}}
function FreshCounter(n:int64):Counter{return new Counter(box(n));}
function Exercise(seed:int64):[4]int64{let p=FreshCounter(seed);for(let i=0;i<64;i++){p.Add<int64>(1,p.Read());p.Add<int64>(1,p.Read());p.Add<int64>(-1,p.Read());}const before=p.Read();p.Replace<int64>(box(p.Read()+3),p.Read());return [before,p.Read(),p.writes,FreshCounter(seed).Add<int64>(42,p.Read())];}
function result():int64{return 0;}`

func genericOwnerMethodsShapes() []string {
	return []string{
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(20);return p.Update<int64>(22,p.Read())+p.Read();}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);return p.Update<int64>(p.Read()+1,p.Read())+1;}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);const before=p.Update(p.Read()+1,p.Read());return p.Read();}`,
		genericOwnerMethodHost + `function result():int64{const p=MakeHost(42);return p.Observe<int64>(p.Read(),p.Read());}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(40);const before=p.Mutate<int64>(box(p.Read()),p.Read()+2,p.Read());return p.Read();}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);p.Adopt<boolean>(box(p.Read()+1),true);return p.Read();}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);const held=p.Pass<string>(box(p.Read()+1),"value\0");return boxRead(held);}`,
		genericOwnerMethodHost + `function result():int64{return MakeHost(41).Default<int64>(42);}`,
		genericOwnerMethodHost + `function result():int64{return (true?MakeHost(0):MakeHost(1)).Update<int64>(42,42);}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(0);const original:[2]int64=[20,22];let copied=p.First<[2]int64,string>(original,"array\0");copied[0]=0;return original[0]+original[1]+copied[0];}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(0);const original:Array<int64>=[20,22];const copied=p.First<Array<int64>,int64>(original,p.Read());const changed=arrayWrite(copied,0,0).value;return arrayRead(original,0).value+arrayRead(original,1).value+arrayRead(changed,0).value;}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(0);const original=mapSet(new Map<string,int64>(),"answer",42);const copied=p.First<Map<string,int64>,int64>(original,p.Read());const changed=mapSet(copied,"answer",0);return mapGet(original,"answer").value+mapGet(changed,"answer").value;}`,
		genericOwnerMethodHost + `type Value={n:int64,text:string};function result():int64{let p=MakeHost(0);const original:Value={n:42,text:"record\0"};let copied=p.First<Value,int64>(original,p.Read());copied.n=0;return original.n+copied.n;}`,
		genericOwnerMethodHost + `type Unary=(n:int64)=>int64;function Add(n:int64):int64{return n+1;}function result():int64{const p=MakeHost(0);const fn=p.First<Unary,int64>(Add,p.Read());return fn(41);}`,
		`function Sum(a:int64,b:int64):int64{return a+b;}class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Sum<T>(value:T,...items:Array<int64>):T{boxWrite(this.owner,items.reduce(Sum,0));return value;}}function result():int64{let p=new Host(box(20));const before=p.Sum<int64>(p.Read(),p.Read(),2);return before+p.Read();}`,
		`class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Default<T=int64>(n:int64):int64{boxWrite(this.owner,n);return this.Read();}}function result():int64{let p=new Host(box(41));return p.Default(p.Read()+1);}`,
		`class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Less<T extends ordered>(a:T,b:T):boolean{this.Read();return a<b;}}function result():int64{const p=new Host(box(41));return p.Less<int64>(p.Read(),p.Read()+1)&&p.Less<string>("a","b")?42:0;}`,
		`class Trace{owner:Box<int64>;Step(n:int64):int64{boxWrite(this.owner,boxRead(this.owner)*10+n);return boxRead(this.owner);}Read():int64{return boxRead(this.owner);}}class Host{owner:Box<int64>;Combine<T>(a:int64,b:int64,value:T):int64{return boxRead(this.owner)*1000000+a*1000+b;}}function Make(trace:Trace):Host{return new Host(box(trace.Step(1)));}function result():int64{let trace=new Trace(box(0));const value=Make(trace).Combine<string>(trace.Step(2),trace.Step(3),"value\0");return value==1012123&&trace.Read()==123?42:0;}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);return p.Update<int64>(p.Update<int64>(p.Read()+1,p.Read())+1,p.Read());}`,
	}
}

func genericOwnerMethodsBadSources() []string {
	return []string{
		genericOwnerMethodHost + `function result():int64{const p=MakeHost(41);return p.Update<int64>(42,p.Read());}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);const view=boxRef(p.owner);return p.Update<int64>(42,refRead(view).value);}`,
		genericOwnerMethodHost + `function Drop(p:GenericHost):int64{const taken=p;return taken.Read();}function result():int64{let p=MakeHost(41);return p.Update<int64>(42,Drop(p));}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);const moved=p;return p.Update<int64>(42,p.Read())+p.Read();}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);return p.Adopt<int64>(p.owner,p.Read());}`,
		genericOwnerMethodHost + `function Forward(p:GenericHost):GenericHost{return p;}function result():int64{let p=MakeHost(41);return Forward(p).Update<int64>(42,p.Read());}`,
		genericOwnerMethodHost + `function result():int64{let p=MakeHost(41);const v=p.Observe<Box<int64>>(p.Read(),box(42));return boxRead(v);}`,
		genericOwnerMethodHost + `function Side<T>(value:T):T{return value;}function Symbolic<T>(p:GenericHost,value:T):T{return p.Update<T>(p.Read()+1,Side<T>(value));}function result():int64{return Symbolic<int64>(MakeHost(41),42);}`,
		`class Host{owner:Box<int64>;Escape<T>(value:T):Host{return this;}}function result():int64{return 0;}`,
		`class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Update<T>(n:int64,value:T):T{boxWrite(this.owner,n);return value;}get value():int64{return this.Update<int64>(42,this.Read());}}function result():int64{return 0;}`,
	}
}
