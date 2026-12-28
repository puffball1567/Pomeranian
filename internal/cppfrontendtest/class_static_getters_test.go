package cppfrontendtest

import "testing"

const classStaticGettersDeclarations = `
type Fn=(v:int64)=>int64;type Info={count:int64,text:string};
function Choose(v:int64):int64{return v+3;}
function Choose(v:boolean):int64{return v?17:19;}
class Point{constructor(readonly id:int64,public text:string){}get total():int64{return this.id+len(this.text);}}
class Catalog{
 public static get label():string{return "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff";}
 static get rows():string[2]{return [Catalog.label+"left",Catalog.label+"right"];}
 static get info():Info{return {count:3,text:Catalog.label+"meta"};}
 static get point():Point{return new Point(7,Catalog.label);}
 static get action():Fn{return Choose;}
 static get missing():Fn{return null;}
 static get active():boolean{return true;}
 static get byte():uint8{return 255;}
 static Read(v:int64=Catalog.point.total):int64{return v+int64(Catalog.byte);}
 get instance():int64{return Catalog.point.total;}
}
type Alias=Catalog;
`

const classStaticGettersSource = classStaticGettersDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;let rows=Alias.rows;const saved=rows;rows[0]+="changed";
 let info=Catalog.info;const original=info;info.text+="changed";info.count++;
 let point=Alias.point;const old=point;point.text+="changed";
 const call:Fn=Catalog.action;const calls:Fn[2]=[Catalog.action,Alias["action"]];
 const record:{call:Fn}={call:Alias.action};const mapped=map([n,int64(2)],Catalog.action);
 const local=(v:int64=Catalog.action(n)):int64=>v+Alias.Read(2);
 const selected:Fn=Catalog.missing??Catalog.action;Catalog.missing?.(n);
 const instance=new Catalog();
 return len(Catalog.label)+len(rows[0])+len(saved[0])+len(saved[1])+len(info.text)+len(original.text)+info.count+original.count+point.total+old.total+Catalog.point.total+int64(Catalog.byte)+(Catalog.active?5:9)+call(n)+calls[0](2)+calls[1](3)+record.call(4)+mapped[0]+mapped[1]+Catalog.action(n)+local()+local(4)+selected(6)+Alias.Read()+instance.instance;
}
function result():int64{return Evaluate(5);}`

func classStaticGettersOracle(x int64) int64 {
	n := x % 31
	label := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff"
	rows := [2]string{label + "left", label + "right"}
	saved := rows
	rows[0] += "changed"
	info := struct {
		count int64
		text  string
	}{3, label + "meta"}
	original := info
	info.text += "changed"
	info.count++
	point := struct {
		id   int64
		text string
	}{7, label}
	old := point
	point.text += "changed"
	call := func(v int64) int64 { return v + 3 }
	read := func(v int64) int64 { return v + 255 }
	local := func(v int64) int64 { return v + read(2) }
	return int64(len(label)+len(rows[0])+len(saved[0])+len(saved[1])+len(info.text)+len(original.text)) + info.count + original.count + point.id + int64(len(point.text)) + old.id + int64(len(old.text)) + 7 + int64(len(label)) + 255 + 5 + call(n) + call(2) + call(3) + call(4) + call(n) + call(2) + call(n) + local(call(n)) + local(4) + call(6) + read(7+int64(len(label))) + 7 + int64(len(label))
}

func TestCPPFrontendClassStaticGettersDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classStaticGettersSource, classStaticGettersOracle)
}

func TestCPPFrontendClassStaticGettersNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classStaticGettersSource, classStaticGettersOracle)
}
