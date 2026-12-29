package cppfrontendtest

import "strings"

func tupleSequencesFiles() map[string]string {
	var source strings.Builder
	source.WriteString(`
function Collect<T extends comparable>(pair:[T,T]):Array<T>{let out:Array<T>=[];for(const item of pair){out=append(out,item);}return out;}
`)
	for _, fixture := range collectionFixtures() {
		r := strings.NewReplacer("$T", fixture.name, "$A", strings.ReplaceAll(fixture.items[0], "seed", "x"), "$B", strings.ReplaceAll(fixture.items[0], "seed", "y"))
		source.WriteString(r.Replace(`
function Run$T(x:uint64,y:uint64):{before:[2]$T,after:[2]$T,walked:Array<$T>,checked:{ok:boolean,value:$T},lengths:[3]int64}{
 const a:$T=$A;const b:$T=$B;
 let pair:[$T,$T]=[a,b];
 const before=pair.toArray();const walked=Collect(pair);
 let after=before;after[0]=b;pair[0]=b;
 return {before,after,walked,checked:before.at(int64(y)),lengths:[len(pair),pair.length,len(before)]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

const tupleSequencesEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Make(tag:int64,n:int64):[int64,int64]{Mark(tag);return [n,n+1];}
function Heterogeneous(tag:int64):[string,boolean]{Mark(tag);return ["long-owning-tuple-string-0123456789",true];}
function Empty(tag:int64):[]{Mark(tag);return [];}
function Index(tag:int64):int64{Mark(tag);return -1;}
function Observe(n:int64):[9]int64{
 Reset();const count=len(Heterogeneous(1));const other=Empty(2).length;
 const items=Make(3,n).toArray();let total:int64=0;
 for(const value of Make(4,n)){total+=value;}
 const checked=Make(5,n).toArray().at(Index(6));
 const zero=Empty(7).toArray<string>();
 return [int64(Trace()),count,other,items[0],items[1],total,checked.ok?1:0,checked.value,len(zero)];
}
function result():int64{return 42;}
`
const tupleSequencesFreestanding = `
function Evaluate(n:int64):int64{
 const pair:[int64,int64]=[n,1];
 const array=pair.toArray();let sum:int64=0;
 for(const item of pair){sum+=item;}
 const heterogeneous:[int64,boolean]=[n,true];
 const empty:[]=[];const zero=empty.toArray<int64>();
 return sum+(len(heterogeneous)-2)+empty.length+len(zero)+(array.length-2);
}
function result():int64{return Evaluate(41);}
`
