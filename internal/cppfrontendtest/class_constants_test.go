package cppfrontendtest

import "testing"

const classConstantsDeclarations = `
type Alias=NextAlias;type NextAlias=Config;
type Info={count:int64,text:string,rows:[Alias.width]int64};
class Config{
 public static readonly width:uint8=Bounds.width;
 static readonly label:string="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff";
 static readonly rows:[Config.width]int64=[3,-7,9];
 static readonly info:Info={count:3,text:Config.label+"meta",rows:Config.rows};
 static readonly flag:boolean=Config.rows[2]>0;
 static readonly byte:uint8=255;
 static readonly mask:uint64=18446744073709551615;
 values:[Alias.width]int64=Config.rows;
 constructor(readonly id:int64=Config.rows[1]){}
 get total():int64{return this.id+this.values[0]+this.values[1]+this.values[2];}
 static Read(n:int64=Config.rows[2]):int64{return n+int64(Config.byte);}
 static get text():string{return Config.label;}
}
class Bounds{static readonly width:uint8=3;}
const TOTAL:int64=Alias.info.count+len(Alias.label);
`

const classConstantsSource = classConstantsDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;let rows=Alias.rows;const saved=rows;rows[0]+=n;
 let info=Alias.info;const original=info;info.rows[1]+=n;info.text+="changed";info.count++;
 let p=new Alias(n);const old=p;p.values[0]+=n;
 const read=(i:int64):int64=>Config.rows[i]+TOTAL;
 const indices:int64[2]=[0,2];const mapped=map(indices,read);const choice=x<0?Alias.info:Config.info;
 let out=rows[0]+rows[1]+rows[2]+saved[0]+saved[1]+saved[2]+info.rows[1]+original.rows[1];
 out+=info.count+original.count+len(info.text)+len(original.text)+p.total+old.total+new Config().total;
 out+=mapped[0]+mapped[1]+choice.rows[2]+Alias.Read()+Alias.Read(n)+len(Config.text);
 return out+int64(Alias.width)+int64(Alias.byte)+int64(Alias.mask)+(Alias.flag?5:7);
}function result():int64{return Evaluate(5);}`

func classConstantsOracle(x int64) int64 {
	n := x % 31
	label := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff"
	base := [3]int64{3, -7, 9}
	rows, saved := base, base
	rows[0] += n
	info := struct {
		count int64
		text  string
		rows  [3]int64
	}{3, label + "meta", base}
	original := info
	info.rows[1] += n
	info.text += "changed"
	info.count++
	pointTotal := func(id int64, values [3]int64) int64 { return id + values[0] + values[1] + values[2] }
	p := base
	p[0] += n
	total := int64(3 + len(label))
	read := func(i int) int64 { return base[i] + total }
	staticRead := func(v int64) int64 { return v + 255 }
	out := rows[0] + rows[1] + rows[2] + saved[0] + saved[1] + saved[2] + info.rows[1] + original.rows[1]
	out += info.count + original.count + int64(len(info.text)+len(original.text)) + pointTotal(n, p) + pointTotal(n, base) + pointTotal(-7, base)
	out += read(0) + read(2) + base[2] + staticRead(base[2]) + staticRead(n) + int64(len(label))
	return out + 3 + 255 - 1 + 5
}

func TestCPPFrontendClassConstantsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classConstantsSource, classConstantsOracle)
}

func TestCPPFrontendClassConstantsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classConstantsSource, classConstantsOracle)
}
