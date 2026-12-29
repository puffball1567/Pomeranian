package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
)

const genericNumericUpdateBody = `{const original:[2]T=[a,b];let xs=original;xs[0]+=b;xs[1]-=a;
let grid:[2][2]T=[original,original];grid[0][1]*=a;if(b!=b-b){grid[1][0]/=b;}
let state={cell:{values:original,value:a},tail:b};state.cell.value+=b;state.cell.values[0]-=b;state.cell.values[1]*=a;if(b!=b-b){state.tail/=b;}
let copy=state;copy.cell.value-=a;let rows=[{v:a},{v:b}];rows[0].v+=b;rows[1].v*=a;
return [xs[0],xs[1],grid[0][1],grid[1][0],state.cell.value,state.cell.values[0],state.cell.values[1],state.tail,copy.cell.value,rows[0].v,rows[1].v,original[0],original[1]];}`

const genericIntegerUpdateBody = `{let xs:[4]T=[a,a,a,a];xs[0]&=b;xs[1]|=b;xs[2]^=b;if(b!=b-b){xs[3]%=b;}
let state={value:a,left:a,right:a,mask:a};state.value+=b;state.left<<=count;state.right>>=count;state.mask&=b;
return [xs[0],xs[1],xs[2],xs[3],state.value,state.left,state.right,state.mask];}`

const genericOverflowValuesBody = `{const add=checkedAdd(a,b);const sub=checkedSub(a,b);const mul=checkedMul(a,b);
return [add.value,sub.value,mul.value,saturatingAdd(a,b),saturatingSub(a,b),saturatingMul(a,b)];}`

func genericUpdateHelpers() string {
	var s strings.Builder
	fmt.Fprintf(&s, "export function Update<T extends number>(a:T,b:T):[13]T%s\n", genericNumericUpdateBody)
	fmt.Fprintf(&s, "export function FloatUpdate<T extends floating>(a:T,b:T):[13]T%s\n", genericNumericUpdateBody)
	for _, entry := range []struct{ name, constraint string }{{"Integer", "integer"}, {"Signed", "signedInteger"}, {"Unsigned", "unsignedInteger"}} {
		fmt.Fprintf(&s, "export function %sUpdate<T extends %s>(a:T,b:T,count:int64):[8]T%s\n", entry.name, entry.constraint, genericIntegerUpdateBody)
		fmt.Fprintf(&s, "export function %sValues<T extends %s>(a:T,b:T):[6]T%s\n", entry.name, entry.constraint, genericOverflowValuesBody)
		fmt.Fprintf(&s, "export function %sFlags<T extends %s>(a:T,b:T):[3]boolean{return [checkedAdd(a,b).overflow,checkedSub(a,b).overflow,checkedMul(a,b).overflow];}\n", entry.name, entry.constraint)
	}
	return s.String()
}

func genericUpdateFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for i, f := range numericConstraintFamilies() {
		if i < 8 {
			kind := "Signed"
			if i >= 4 {
				kind = "Unsigned"
			}
			fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,count:int64):{values:[41]%s,flags:[6]boolean}{const a:%s=%s;const b:%s=%s;
const updates=API.Update(a,b);const integer=API.IntegerUpdate(a,b,count);const specific=API.%sUpdate(a,b,count);const generalValues=API.IntegerValues(a,b);const specificValues=API.%sValues(a,b);const generalFlags=API.IntegerFlags(a,b);const specificFlags=API.%sFlags(a,b);
return {values:[...updates,...integer,...specific,...generalValues,...specificValues],flags:[generalFlags[0],generalFlags[1],generalFlags[2],specificFlags[0],specificFlags[1],specificFlags[2]]};}
`, f.name, f.name, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"), kind, kind, kind)
		} else {
			fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,count:int64):{values:[26]%s}{const a:%s=%s;const b:%s=%s;const general=API.Update(a,b);const specific=API.FloatUpdate(a,b);return {values:[...general,...specific]};}
`, f.name, f.name, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"))
		}
	}
	s.WriteString(`function result():int64{let data={values:[20,22]};data.values[0]+=data.values[1];return data.values[0];}`)
	return map[string]string{"core.kirsrc": genericUpdateHelpers(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

func genericUpdateInputs() [][2]uint64 {
	edges := []uint64{0, 1, 2, 3, 127, 128, 255, 32767, 32768, 65535, 0x7fffffff, 0x80000000, 0xffffffff, 0x7fffffffffffffff, 0x8000000000000000, ^uint64(0), 0x3f800000, 0xbf800000, 0x7f7fffff, 0x00800000, 0x7f800000, 0xff800000, 0x7fc01234, 0x7f801234, 0x3ff0000000000000, 0xbff0000000000000, 0x7fefffffffffffff, 0x0010000000000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000001234, 0x7ff0000000001234}
	var rows [][2]uint64
	for _, a := range edges {
		for _, b := range edges {
			rows = append(rows, [2]uint64{a, b})
		}
	}
	rng := rand.New(rand.NewSource(793311))
	for i := 0; i < 256; i++ {
		rows = append(rows, [2]uint64{rng.Uint64(), rng.Uint64()})
	}
	// The signed remainder is undefined when its quotient is unrepresentable.
	return slices.DeleteFunc(rows, func(row [2]uint64) bool {
		a, b := row[0], row[1]
		return int32(a) == math.MinInt32 && int32(b) == -1 ||
			int64(a) == math.MinInt64 && int64(b) == -1
	})
}
