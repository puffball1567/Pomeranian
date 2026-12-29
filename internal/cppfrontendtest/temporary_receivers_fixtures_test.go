package cppfrontendtest

import "strings"

func temporaryReceiversSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class Temporary_$T {
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Change(v:$T):$T{boxWrite(this.owner,v);return this.Read();}
 Swap(v:$T,before:$T=this.Read()):[2]$T{boxWrite(this.owner,v);return [before,this.Read()];}
 Borrow(v:Box<$T>):$T{return boxRead(v);}
 Mutate(v:Box<$T>,n:$T):$T{boxWrite(v,n);return boxRead(v);}
 Pass(v:Box<$T>):Box<$T>{return v;}
}
function Make_$T(v:$T):Temporary_$T{return new Temporary_$T(box(v));}
function Observe_$T(p:Temporary_$T):Temporary_$T{return Make_$T(p.Read());}
function Forward_$T(p:Temporary_$T):Temporary_$T{return p;}
function TemporaryProfile_$T(seed:uint64):[11]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;
 const a=(new Temporary_$T(box(left))).Read();
 const b=(new Temporary_$T(box(left))).Change(right);
 const pair=Make_$T(left).Swap(right);
 const borrowed=Make_$T(left).Borrow(box(right));
 const mutated=Make_$T(left).Mutate(box(left),right);
 const passed=Make_$T(right).Pass(box(left));
 const nested=Forward_$T(Make_$T(right)).Read();
 const picked=(seed%uint64(2)==uint64(0)?Make_$T(left):Make_$T(right)).Read();
 let source=Make_$T(left);
 const ordered=Observe_$T(source).Change(source.Change(right));
 return [a,b,pair[0],pair[1],borrowed,mutated,boxRead(passed),nested,picked,ordered,source.Read()];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const temporaryReceiversCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Change(n:int64):int64{boxWrite(this.owner,n);return this.Read();}Swap(v:Box<int64>,before:int64=this.Read()):int64{this.owner=v;return before+this.Read();}}
function Make(n:int64):Cell{return new Cell(box(n));}
function Forward(p:Cell):Cell{return p;}`

const temporaryReceiversScalarSource = temporaryReceiversCell + `
function Exercise(seed:int64):[4]int64{let sum:int64=0;for(let i:int64=0;i<64;i++){
 sum+=Make(seed+i).Change(seed+i+1);sum+=Make(seed-i).Read();sum+=Make(seed).Swap(box(i));}
 return [sum,Make(seed).Read(),Make(seed).Change(seed+42),Make(seed).Swap(box(int64(3)))];}
function result():int64{return 0;}`

const temporaryReceiversOrder = `class Trace{owner:Box<int64>;Step(n:int64):int64{boxWrite(this.owner,boxRead(this.owner)*10+n);return boxRead(this.owner);}Read():int64{return boxRead(this.owner);}}
class Cell{owner:Box<int64>;Combine(a:int64,b:int64):int64{return boxRead(this.owner)*1000000+a*1000+b;}}
function Make(trace:Trace):Cell{return new Cell(box(trace.Step(1)));}
function result():int64{let trace=new Trace(box(0));const value=Make(trace).Combine(trace.Step(2),trace.Step(3));return value==1012123&&trace.Read()==123?42:0;}`

func temporaryReceiversShapes() []string {
	return []string{
		temporaryReceiversCell + `function result():int64{return (new Cell(box(40))).Change(42);}`,
		temporaryReceiversCell + `function result():int64{return Make(42).Read();}`,
		temporaryReceiversCell + `function result():int64{return Forward(Make(40)).Change(42);}`,
		temporaryReceiversCell + `function result():int64{return (true?Make(42):Make(0)).Read();}`,
		temporaryReceiversCell + `function result():int64{return Make(20).Swap(box(22));}`,
		temporaryReceiversCell + `function result():int64{let p=Make(40);const answer=Forward(p).Change(42);return answer;}`,
		temporaryReceiversCell + `function Observe(p:Cell):Cell{return Make(p.Read());}function result():int64{let p=Make(0);return Observe(p).Change(p.Change(42));}`,
		temporaryReceiversCell + `function result():int64{let total=0;for(let i=0;i<3;i++){total+=Make(i).Change(14);}return total;}`,
		`class Cell{owner:Box<int64>;Fresh(n:int64):Box<int64>{return box(boxRead(this.owner)+n);}}function result():int64{const retained=(new Cell(box(20))).Fresh(22);return boxRead(retained);}`,
		`class Cell{owner:Box<int64>;Values(n:int64):Array<Box<int64>>{return [box(boxRead(this.owner)),box(n)];}}function result():int64{const values=(new Cell(box(20))).Values(22);return arrayBoxRead(values,0).value+arrayBoxRead(values,1).value;}`,
		`class Cell{owner:Box<int64>;get value():int64{return boxRead(this.owner);}Inspect():int64{return this.value;}}function result():int64{return (new Cell(box(42))).Inspect();}`,
		temporaryReceiversOrder,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Value(n:int64=this.Read()):int64{return n;}}function result():int64{return (new Cell(box(42))).Value();}`,
		`class Cell{owner:Box<int64>;Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{(new Cell(box(0))).Replace(box(42));return 42;}`,
		`class Queue{items:Array<Box<int64>>;Sum():int64{return arrayBoxRead(this.items,0).value+arrayBoxRead(this.items,1).value;}}function result():int64{return (new Queue([box(20),box(22)])).Sum();}`,
	}
}

func temporaryReceiversBadSources() []string {
	return []string{
		temporaryReceiversCell + `function result():int64{let p=Make(41);return Forward(p).Change(p.Read());}`,
		temporaryReceiversCell + `function result():int64{let p=Make(41);const a=Forward(p).Change(42);return p.Read()+a;}`,
		temporaryReceiversCell + `function result():int64{let p=Make(41);const view=boxRef(p.owner);const a=Forward(p).Change(42);return refRead(view).value+a;}`,
		temporaryReceiversCell + `function result():int64{let p=Make(41);return Forward(p).Change(42)+p.Read();}`,
		temporaryReceiversCell + `function result():int64{let p=Make(41);const a=(true?p:Make(0)).Read();return p.Read()+a;}`,
		temporaryReceiversCell + `function result():int64{const p=Make(41);p.Change(42);return p.Read();}`,
		`class Cell{owner:Box<int64>;Escape():Cell{return this;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Take(v:Box<int64>):int64{const moved=v;return boxRead(moved);}}function result():int64{let p={owner:box(int64(42))};return (new Cell(box(0))).Take(p.owner);}`,
		temporaryReceiversCell + `function Consume(p:Cell):Box<int64>{const moved=p;return box(moved.Read());}function result():int64{let p=Make(20);return Forward(p).Swap(Consume(p));}`,
		`class Cell{owner:Box<int64>;View():Ref<int64>{return boxRef(this.owner);}}function result():int64{const view=(new Cell(box(42))).View();return refRead(view).value;}`,
	}
}
