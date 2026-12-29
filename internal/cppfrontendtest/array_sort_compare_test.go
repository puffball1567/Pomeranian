package cppfrontendtest

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

const arraySortCompareSource = `type Row={key:int64,id:int64,text:string};
function Plus(x:int64):int64{return x+1;}
function Minus(x:int64):int64{return x-1;}
function Evaluate(x:int64):string{
 const longText="abcdefghijklmnopqrstuvwxyz0123456789abcdefghijklmnopqrstuvwxyz0123456789";
 const input:[7]Row=[{key:x,id:0,text:longText},{key:-1,id:1,text:longText},{key:x,id:2,text:longText},{key:x+1,id:3,text:longText},{key:0,id:4,text:longText},{key:-9223372036854775808,id:5,text:longText},{key:9223372036854775807,id:6,text:longText}];
 const descending=x<0;
 const compare=(a:Row,b:Row):int64=>a.key==b.key?0:(descending?a.key>b.key:a.key<b.key)?-9223372036854775808:9223372036854775807;
 let ordered=toSorted(input,compare);const saved=ordered;
 {const descending=false;assert(toSorted(input,compare)==saved);}
 ordered[0].text="changed";assert(saved[0].text==longText);assert(input[0].text==longText);
 const ties=toSorted(input,(a:Row,b:Row):int8=>0);assert(ties==input);
 const rows:int64[3][2]=[[2,0],[1,1],[2,2]];
 const nested=toSorted(rows,(a:int64[2],b:int64[2]):int16=>a[0]==b[0]?0:a[0]<b[0]?-1:1);
 const expectedRows:int64[3][2]=[[1,1],[2,0],[2,2]];assert(nested==expectedRows);
 const fns=toSorted([Plus,Minus],(a:(x:int64)=>int64,b:(x:int64)=>int64):int32=>a(0)<b(0)?-1:1);assert(fns[0](5)==4);
 const flags=toSorted([true,false,true],(a:boolean,b:boolean):int64=>a==b?0:a?1:-1);assert(flags==[false,true,true]);
 const suffix="!";
 const words=toSorted(["\xff","a","\0","\x80"],(a:string,b:string):int64=>a+suffix==b+suffix?0:a+suffix<b+suffix?-1:1);
 assert(words==["\0","a","\x80","\xff"]);
 const small:[3]uint8=toSorted([255,0,1],(a:uint8,b:uint8):int64=>a==b?0:a<b?-1:1);assert(small==[uint8(0),uint8(1),uint8(255)]);
 const empty:[0]int64=[];const absent:(a:int64,b:int64)=>int64=null;
 assert(len(toSorted(empty,absent))==0);assert(toSorted([x],absent)[0]==x);
 toSorted(input,compare);const consume=(a:[7]Row):void=>toSorted(a,(left:Row,right:Row):int64=>left.id-right.id);consume(input);
 let text="";for(const row of saved){text+=formatInteger(row.key)+":"+formatInteger(row.id)+":"+row.text+";";}
 return text;
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArraySortCompareDifferential(t *testing.T) {
	checkTemplateOutput(t, arraySortCompareSource, func(x int64) string {
		type row struct{ key, id int64 }
		rows := []row{{x, 0}, {-1, 1}, {x, 2}, {x + 1, 3}, {0, 4}, {-9223372036854775808, 5}, {9223372036854775807, 6}}
		sort.SliceStable(rows, func(i, j int) bool {
			if x < 0 {
				return rows[i].key > rows[j].key
			}
			return rows[i].key < rows[j].key
		})
		var out strings.Builder
		for _, row := range rows {
			fmt.Fprintf(&out, "%d:%d:%s;", row.key, row.id, "abcdefghijklmnopqrstuvwxyz0123456789abcdefghijklmnopqrstuvwxyz0123456789")
		}
		return out.String()
	}, false)
}

func TestCPPFrontendArraySortCompareWidths(t *testing.T) {
	for _, bits := range []int{8, 16, 32, 64} {
		t.Run(fmt.Sprint(bits), func(t *testing.T) {
			source := fmt.Sprintf(`function Evaluate(x:int64):int64{
const values:int64[4]=[x,x+1,-1,0];const sorted=toSorted(values,(a:int64,b:int64):int%d=>a==b?0:a<b?-1:1);
return sorted[0]+sorted[1]*3+sorted[2]*9+sorted[3]*27;
}function result():int64{return Evaluate(5);}`, bits)
			checkScalarLoopDifferential(t, source, func(x int64) int64 {
				a := []int64{x, x + 1, -1, 0}
				sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
				return a[0] + a[1]*3 + a[2]*9 + a[3]*27
			})
		})
	}
}
