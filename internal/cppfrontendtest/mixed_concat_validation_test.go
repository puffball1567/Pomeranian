package cppfrontendtest

import "strings"

func mixedConcatCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{mixedConcatEffects, false}}
	for _, source := range []string{
		`function Copy<T>(values:Array<T>):Array<T>{return [...values];}function result():int64{return 0;}`,
		`function result():int64{const a:[2]int64=[20,22];const b:Array<int64>=[...a];return len(b);}`,
		`function F<T extends comparable>(a:[2]T,b:Array<T>):Array<T>{return concat(a,b,a);}function result():int64{return 0;}`,
		`function result():int64{const a:[0]string=[];const b:Array<string>=[];return len(concat(a,b,a));}`,
		`function result():int64{const a:[1]Array<string>=[["owned"]];const b:Array<Array<string>>=[[]];return len(concat(a,b));}`,
		`function Identity(v:int64):int64{return v;}function result():int64{const a:[2](v:int64)=>int64=[Identity,null];const b:Array<(v:int64)=>int64>=[Identity];return len(concat(a,b));}`,
		`function result():int64{const a:[1]int64=[1];const b:Array<int64>=[];return len(concat(` + strings.Repeat("a,", 63) + `b));}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function F<T>(a:[1]T,b:Array<T>):Array<T>{return concat(a,b);}`,
		`function F<T>(a:[1]T):Array<T>{return [...a];}`,
		`function F(a:[1]int64,b:Array<uint64>):int64{return len(concat(a,b));}`,
		`function F(a:[0]string,b:Array<int64>):int64{return len(concat(b,a));}`,
		`function F(a:[1]int64,b:Array<int64>):[2]int64{return concat(a,b);}`,
		`function F(a:[1]int64,b:Array<int64>):Array<boolean>{return concat(a,b);}`,
		`function F(a:[1]int64,b:Array<int64>):Array<int64>{return concat<int64>(a,b);}`,
		`function F(a:Array<int64>):Array<int64>{return concat(a);}`,
		`function F(a:[1]int64,b:Array<int64>):Array<int64>{return concat(a,1,b);}`,
		`function F(a:[1]int64,b:Array<int64>):Array<int64>{return concat(a,b,"bad");}`,
		`function F(a:[1]int64,b:Array<int64>):Array<int64>{const flags:boolean[1]=[true];return concat(a,flags,b);}`,
		`function F(a:[1]int64,b:Array<int64>):int64{return len(concat([],a,b));}`,
		`function F(a:[1]int64,b:Array<int64>):Array<int64>{return concat(` + strings.Repeat("a,", 64) + `b);}`,
		`function F(a:[1]Box<int64>,b:Array<Box<int64>>):int64{return len(concat(a,b));}`,
	} {
		cases = append(cases, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return cases
}

func mixedConcatOwnershipRejections() []string {
	const helpers = `function Read(v:Box<int64>):Array<int64>{return [boxRead(v)];}function Drop(v:Box<int64>):[1]int64{let moved=v;return [boxRead(moved)];}`
	return []string{
		helpers + `function result():int64{let owner:Box<int64>=box(1);return len(concat(Drop(owner),Read(owner)));}`,
		helpers + `function result():int64{let owner:Box<int64>=box(1);const empty:Array<int64>=[];return len(concat(Drop(owner),empty,Drop(owner)));}`,
	}
}
