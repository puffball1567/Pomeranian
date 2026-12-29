package cppfrontendtest

import "strings"

func freshArgumentsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class FreshCell_$T {
 owner:Box<$T>;writes:int64=0;
 Read():$T{return boxRead(this.owner);}
 Replace(v:Box<$T>):void{this.owner=v;this.writes++;}
 Borrow(v:Box<$T>):$T{return boxRead(v);}
 Mutate(v:Box<$T>,n:$T):$T{boxWrite(v,n);return boxRead(v);}
 Pass(v:Box<$T>):Box<$T>{return v;}
 WithDefault(v:Box<$T>,before:$T=this.Read()):$T{this.owner=v;this.writes++;return before;}
 Pair(a:Box<$T>,b:Box<$T>):[2]$T{boxWrite(a,boxRead(b));return [boxRead(a),boxRead(b)];}
}
function Fresh_$T(seed:uint64):[12]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new FreshCell_$T(box(left));
 p.Replace(box(p.Read()));const a=p.Read();p.Replace(box(right));const b=p.Read();
 const borrowed=p.Borrow(box(p.Read()));const mutated=p.Mutate(box(p.Read()),left);const c=p.Read();
 const passed=p.Pass(box(p.Read()));p.Replace(seed%uint64(2)==uint64(0)?box(left):box(right));const d=p.Read();
 const picked=p.Borrow(seed%uint64(2)==uint64(0)?box(p.Read()):box(right));const before=p.WithDefault(box(left));
 const pair=p.Pair(box(p.Read()),box(right));
 return [a,b,borrowed,mutated,c,boxRead(passed),d,picked,before,p.Read(),pair[0],pair[1]];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const freshArgumentsCell = `class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Replace(v:Box<int64>):void{this.owner=v;}}`
const freshArgumentsScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Replace(v:Box<int64>):void{this.owner=v;this.writes++;}}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));for(let i=0;i<64;i++){p.Replace(box(p.Read()+1));p.Replace(box(p.Read()+1));p.Replace(box(p.Read()-1));}const before=p.Read();p.Replace(box(p.Read()+3));return [before,p.Read(),p.writes,boxRead(p.owner)];}function result():int64{return 0;}`

func freshArgumentsShapes() []string {
	return []string{
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step():int64{boxWrite(this.owner,21);return this.Read();}Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{let p=new Cell(box(0));p.Replace(box(p.Step()+p.Read()));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step(v:Box<int64>):int64{this.owner=v;return this.Read();}}function result():int64{let p=new Cell(box(20));return p.Step(box(p.Read()+1))+p.Read();}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(41));p.Replace(box(p.Read()+1));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Fresh():Box<int64>{return box(this.Read()+1);}Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{let p=new Cell(box(41));p.Replace(p.Fresh());return p.Read();}`,
		freshArgumentsCell + `function Make(p:Cell):Box<int64>{return box(p.Read()+1);}function result():int64{let p=new Cell(box(41));p.Replace(Make(p));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(v:Box<int64>,n:int64):void{boxWrite(v,n);this.owner=v;}}function result():int64{let p=new Cell(box(40));p.Set(box(p.Read()),p.Read()+2);return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step():int64{boxWrite(this.owner,this.Read()+1);return this.Read();}Set(v:Box<int64>,after:int64):void{boxWrite(this.owner,boxRead(v)+after);}}function result():int64{let p=new Cell(box(20));p.Set(box(p.Step()),p.Read());return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(v:Box<int64>,n:int64):void{boxWrite(v,n);boxWrite(this.owner,boxRead(v));}}function result():int64{let p=new Cell(box(40));p.Set(box(p.Read()),42);return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Inspect(v:Box<int64>):int64{boxWrite(v,boxRead(v)+2);return boxRead(v);}}function result():int64{const p=new Cell(box(40));return p.Inspect(box(p.Read()));}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Pass(v:Box<int64>):Box<int64>{return v;}}function result():int64{const p=new Cell(box(42));const held=p.Pass(box(p.Read()));return boxRead(held);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(v:Box<int64>,before:int64=this.Read()):int64{this.owner=v;return before+boxRead(this.owner);}}function result():int64{let p=new Cell(box(20));return p.Set(box(p.Read()+2));}`,
		`class Value{owner:Box<int64>;}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(v:Value):void{const taken=v;boxWrite(this.owner,boxRead(taken.owner));}}function result():int64{let p=new Cell(box(41));p.Set(new Value(box(p.Read()+1)));return p.Read();}`,
		`class Value{owner:Box<int64>;}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(v:Value):void{boxWrite(v.owner,42);boxWrite(this.owner,boxRead(v.owner));}}function result():int64{let p=new Cell(box(40));p.Set(new Value(box(p.Read())));return p.Read();}`,
		`class Queue{items:Array<Box<int64>>;Replace(v:Array<Box<int64>>):void{this.items=v;}Total():int64{return arrayBoxRead(this.items,0).value+arrayBoxRead(this.items,1).value;}}function result():int64{let p=new Queue([box(20),box(22)]);p.Replace(arrayBoxClone(p.items));return p.Total();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Take(v:Array<Box<int64>>):void{const values=v;boxWrite(this.owner,arrayBoxRead(values,0).value+arrayBoxRead(values,1).value);}}function result():int64{let p=new Cell(box(20));p.Take([box(p.Read()),box(22)]);return p.Read();}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(0));const other:Box<int64>=box(42);const view=boxRef(other);p.Replace(box(refRead(view).value));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{let p=new Cell(box(0));const other:Box<int64>=box(42);p.Replace(true?other:box(p.Read()));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Replace(v:Box<int64>):void{this.owner=v;}}function Make(v:Box<int64>):Box<int64>{return v;}function result():int64{let p=new Cell(box(0));const other:Box<int64>=box(42);p.Replace(Make(other));return p.Read();}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(0));const named:Box<int64>=box(42);p.Replace(named);return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Inspect(v:Box<int64>):int64{return boxRead(v);}get value():int64{return this.Inspect(box(this.Read()));}}function result():int64{const p=new Cell(box(42));return p.value;}`,
	}
}

const freshArgumentsBoundedSource = `class Host{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Borrow(v:BoundedBox<int64>):int64{return boxReadChecked(v).value+this.Read();}Mutate(v:BoundedBox<int64>):int64{boxWriteChecked(v,this.Read()+2);return boxReadChecked(v).value;}Take(v:BoundedBox<int64>):int64{const owned=v;return boxReadChecked(owned).value;}}
function result():int64{const p=new Host(box(40));const a=p.Borrow(tryBox(p.Read()-38));const b=p.Mutate(tryBox(0));const c=p.Take(tryBox(p.Read()+2));const last=tryBox(42);return a==42&&b==42&&c==42&&boxHas(last)&&boxReadChecked(last).value==42?42:0;}`
const freshArgumentsNativeSource = `import cpp {Create,Read,Add} from "counter";import cpp {Live,Released} from "native_stats";type Native=CppObject<"native_counter.hpp","native_fixture::Counter">;
class Host{owner:Box<int64>;Value():int64{return boxRead(this.owner);}Borrow(v:Native):int64{return Read(v)+this.Value();}Mutate(v:Native):int64{Add(v,2);return Read(v);}Take(v:Native):int64{const owned=v;return Read(owned);}}
function result():int64{const freed=Released();const p=new Host(box(20));const a=p.Borrow(Create(p.Value()+2));const b=p.Mutate(Create(p.Value()+20));const c=p.Take(Create(p.Value()+22));return a==42&&b==42&&c==42&&Released()-freed==3&&Live()==0?42:0;}`

func freshArgumentsBadSources() []string {
	return []string{
		freshArgumentsCell + `function result():int64{const p=new Cell(box(0));p.Replace(box(p.Read()+1));return 0;}`,
		freshArgumentsCell + `function Drop(p:Cell):int64{const taken=p;return taken.Read();}function result():int64{let p=new Cell(box(1));p.Replace(box(Drop(p)));return 0;}`,
		freshArgumentsCell + `function Pass(p:Cell):Cell{return p;}function result():int64{let p=new Cell(box(1));p.Replace(box(Pass(p).Read()));return 0;}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(42));const view=boxRef(p.owner);p.Replace(box(refRead(view).value));return 0;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step(v:Box<int64>):int64{this.owner=v;return this.Read();}}function result():int64{let p=new Cell(box(1));const view=boxRef(p.owner);return p.Step(box(p.Read()))+p.Read();}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(0));let other=new Cell(box(42));p.Replace(other.owner);return 0;}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(0));let next=p;p.Replace(box(42));return next.Read();}`,
		freshArgumentsCell + `function result():int64{let p=new Cell(box(0));const old:Box<int64>=box(42);p.Replace(true?old:box(p.Read()));return boxRead(old);}`,
		freshArgumentsCell + `function Pass(v:Box<int64>):Box<int64>{return v;}function result():int64{let p=new Cell(box(0));const old:Box<int64>=box(42);p.Replace(Pass(old));return boxRead(old);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Replace(v:Box<int64>):void{this.owner=v;}get value():int64{this.Replace(box(this.Read()));return 0;}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step():int64{boxWrite(this.owner,1);return this.Read();}Replace(v:Box<int64>):void{this.owner=v;}}function result():int64{const p=new Cell(box(0));p.Replace(box(p.Step()+p.Read()));return 0;}`,
	}
}
