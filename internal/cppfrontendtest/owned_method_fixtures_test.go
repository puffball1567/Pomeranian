package cppfrontendtest

import "strings"

func ownedMethodSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
function Store_$T(p:Box<$T>,v:$T):void{boxWrite(p,v);}
class MethodCell_$T{
 owner:Box<$T>;writes:int64=0;
 Read():$T{return boxRead(this.owner);}
 Put(v:$T):void{boxWrite(this.owner,v);this.writes++;}
 Reset(v:$T):void{this.owner=box(v);this.writes++;}
 Forward(v:$T):void{Store_$T(this.owner,v);this.writes++;}
 Fresh():Box<$T>{return box(this.Read());}
}
function Method_$T(seed:uint64):[8]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new MethodCell_$T(box(left));const before=p.Read();
 p.Put(right);const first=p.Read();p.Reset(left);const second=p.Read();p.Forward(right);const third=p.Read();
 let next=p;next.Put(left);const fourth=next.Read();const fresh=next.Fresh();const other=new MethodCell_$T(box(right));
 return [before,first,second,third,fourth,boxRead(fresh),other.Read(),next.Read()];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const ownedMethodCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Put(v:int64):void{boxWrite(this.owner,v);}}`
const ownedMethodScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Add(n:int64):void{boxWrite(this.owner,boxRead(this.owner)+n);this.writes++;}Forward(n:int64):void{this.Add(n);}}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));for(let i=0;i<64;i++){p.Add(1);p.Forward(1);p.Add(-1);}const before=p.Read();p.Forward(3);return [before,p.Read(),p.writes,boxRead(p.owner)];}function result():int64{return 0;}`

func ownedMethodShapes() []string {
	return []string{
		`class Cell{owner:Box<int64>;Read():int64{boxWrite(this.owner,42);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Read();}`,
		`class Cell{owner:Box<int64>;count:int64=0;Tick():void{this.count++;}}function result():int64{let p=new Cell(box(40));p.Tick();p.Tick();return boxRead(p.owner)+p.count;}`,
		`class Cell{owner:Box<int64>;Put(v:int64=42):void{boxWrite(this.owner,v);}Read():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));p.Put();return p.Read();}`,
		ownedMethodCell + `function result():int64{let p=new Cell(box(0));p.Put(42);return p.Read();}`,
		ownedMethodCell + `function Change(p:Cell):void{p.Put(42);}function result():int64{let p=new Cell(box(0));Change(p);return p.Read();}`,
		`class Cell{owner:Box<int64>;Put(v:int64):void{this.owner=box(v);}Read():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));p.Put(42);return p.Read();}`,
		`class Cell{owner:Box<int64>;Put(v:Box<int64>):void{this.owner=v;}Read():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));const v:Box<int64>=box(42);p.Put(v);return p.Read();}`,
		`class Cell{owner:Box<int64>;Put(v:Box<int64>):void{boxWrite(v,boxRead(this.owner)+boxRead(v));boxWrite(this.owner,boxRead(v));}Read():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(40));p.Put(box(2));return p.Read();}`,
		`class Cell{owner:Box<int64>;set value(v:int64){boxWrite(this.owner,v);}Put(v:int64):void{this.value=v;}get value():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));p.Put(42);return p.value;}`,
		`class Cell{owner:Box<int64>;Put(v:int64):void{boxWrite(this.owner,v);}set value(v:int64){this.Put(v);}get value():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));p.value=42;return p.value;}`,
		`class Queue{items:Array<Box<int64>>;Push(v:int64):void{arrayBoxPush(this.items,box(v));}Last():int64{return arrayBoxRead(this.items,len(this.items)-1).value;}}function result():int64{let q=new Queue([box(1)]);q.Push(42);return q.Last();}`,
		`class Cell{owner:Box<int64>;count:int64=0;Add(n:int64):void{if(n==0){return;}boxWrite(this.owner,boxRead(this.owner)+1);this.count++;this.Forward(n-1);}Forward(n:int64):void{this.Add(n);}Read():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));p.Forward(21);return p.Read()+p.count;}`,
		`class Leaf{n:int64;}class Cell{owner:Box<int64>;leaf:Leaf;Put(n:int64):void{this.leaf.n=n;boxWrite(this.owner,n);}}function result():int64{let p=new Cell(box(0),new Leaf(0));p.Put(21);return p.leaf.n+boxRead(p.owner);}`,
		`class Cell{owner:Box<int64>;Put(v:int64):void{const old=boxRead(this.owner);try{boxWrite(this.owner,v);if(v<0){throw 7;}}catch(e){boxWrite(this.owner,old);return;}}Read():int64{return boxRead(this.owner);}}function result():int64{let p=new Cell(box(42));p.Put(-1);return p.Read();}`,
		ownedMethodCell + `type Alias=Cell;function result():int64{let p:Alias=new Alias(box(0));p.Put(42);let next=p;return next.Read();}`,
		ownedMethodCell + `function result():int64{const p=new Cell(box(42));return p.Read();}`,
	}
}

func ownedMethodBadSources() []ownedArrayCrossBadSource {
	var out []ownedArrayCrossBadSource
	for _, s := range []string{
		`class Cell{readonly owner:Box<int64>;Put(v:int64):void{this.owner=box(v);}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;readonly n:int64=0;Put(v:int64):void{this.n=v;}}function result():int64{return 0;}`,
		ownedMethodCell + `function result():int64{let p=new Cell(box(0));p.Put("bad");return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{s, true})
	}
	for _, s := range []string{
		ownedMethodCell + `function result():int64{const p=new Cell(box(0));p.Put(42);return 0;}`,
		ownedMethodCell + `function Change(p:Cell):void{p.Put(42);}function result():int64{const p=new Cell(box(0));Change(p);return 0;}`,
		`class Cell{owner:Box<int64>;Take():Cell{return this;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Take():void{const moved=this;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Take():void{Drop(this);}}function Drop(p:Cell):void{const taken=p;}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Reset():void{this=new Cell(box(1));}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Put():void{boxWrite(this.owner,1);}get value():int64{this.Put();return 0;}}function result():int64{return 0;}`,
		ownedMethodCell + `function result():int64{let p=new Cell(box(0));let next=p;p.Put(1);return next.Read();}`,
		ownedMethodCell + `function Change(p:Cell,n:int64):int64{p.Put(n);return p.Read();}function result():int64{let p=new Cell(box(0));return Change(p,p.Read());}`,
		`class Cell{owner:Box<int64>;Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{let p=new Cell(box(0));const v:Box<int64>=box(1);p.Replace(v);return boxRead(v);}`,
		`class Cell{owner:Box<int64>;Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{let p=new Cell(box(0));let q=new Cell(box(1));p.Replace(q.owner);return 0;}`,
	} {
		out = append(out, ownedArrayCrossBadSource{s, false})
	}
	return out
}
