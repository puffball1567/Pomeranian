package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const fixedFilterCompositionSource = `
type Row = {name:string;rows:Array<string>;pair:[2]string};
function Inc(v:int64):int64{return v+1;}
function Dec(v:int64):int64{return v-1;}
function Yes(v:int64):boolean{return true;}
function Defaults(xs:[2]int64,cb:(v:int64)=>boolean=Yes):Array<int64>{return filter(xs,cb??Yes);}
function Observe(seed:uint64,mask:uint64):{selected:Array<Row>;saved:Array<Row>;changed:Array<Row>;original:[3]Row;functions:Array<(v:int64)=>int64>;defaults:Array<int64>} {
  const savedMask=mask;
  const a=formatInteger(seed)+"-owned-012345678901234567890\0🐱";
  const b="tail-012345678901234567890";
  const xs:[3]Row=[{name:a,rows:[a,b],pair:[a,b]},{name:b,rows:[],pair:[b,a]},{name:a+b,rows:[b],pair:[a,a]}];
  const selected=filter(xs,(v:Row,i:int64):boolean=>(savedMask&(uint64(1)<<uint64(i)))!=0);
  const saved=selected;
  const changed=arrayWrite(selected,0,{name:b,rows:[b,a,b],pair:[b,b]}).value;
  const nullable:(v:int64)=>int64=null;
  const functions=filter([Inc,nullable,Dec],(fn:(v:int64)=>int64,i:int64):boolean=>(savedMask&(uint64(1)<<uint64(i)))!=0);
  return {selected:selected,saved:saved,changed:changed,original:xs,functions:functions,defaults:concat(Defaults([int64(seed),int64(seed)+1]),Defaults([int64(seed)+2,int64(seed)+3],null))};
}
function result():int64{return 42;}
`

func testFixedFilterComposition(t *testing.T) {
	m := floatingClassificationModule(t, fixedFilterCompositionSource)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Observe" {
			f = fn
		}
	}
	fields, _ := kir.RecordInfo(f.Result)
	var rowType kir.Type
	for _, field := range fields {
		if field.Name == "selected" {
			rowType, _ = kir.DynamicArrayInfo(field.Type)
		}
	}
	name := collectionResultSlot(t, rowType, "name")
	rows := collectionResultSlot(t, rowType, "rows")
	pair := collectionResultSlot(t, rowType, "pair")
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	fmt.Fprintf(&h, "int main(){std::uint64_t seed,mask;while(std::cin>>seed>>mask){const auto result=%s(seed,mask);", f.Symbol)
	for _, field := range []string{"selected", "saved", "changed", "original"} {
		fmt.Fprintf(&h, "std::cout<<result.%s.size()<<' ';for(const auto& row:result.%s){WriteValue(row.%s);WriteValues(row.%s);for(const auto& v:row.%s)WriteValue(v);}", collectionResultSlot(t, f.Result, field), collectionResultSlot(t, f.Result, field), name, rows, pair)
	}
	fmt.Fprintf(&h, "std::cout<<result.%s.size()<<' ';for(const auto fn:result.%s){std::cout<<(fn!=nullptr)<<' ';if(fn!=nullptr)WriteValue(fn(std::bit_cast<std::int64_t>(seed)));}WriteValues(result.%s);std::cout<<'\\n';}}", collectionResultSlot(t, f.Result, "functions"), collectionResultSlot(t, f.Result, "functions"), collectionResultSlot(t, f.Result, "defaults"))
	type row struct {
		name string
		rows []string
		pair [2]string
	}
	for _, seed := range []uint64{0, 1, 255, 1<<63 - 1, 1 << 63, ^uint64(0)} {
		for mask := uint64(0); mask < 8; mask++ {
			fmt.Fprintln(&input, seed, mask)
			a, b := strconv.FormatUint(seed, 10)+"-owned-012345678901234567890\x00🐱", "tail-012345678901234567890"
			xs := []row{{a, []string{a, b}, [2]string{a, b}}, {b, nil, [2]string{b, a}}, {a + b, []string{b}, [2]string{a, a}}}
			var selected []row
			for j, v := range xs {
				if mask&(1<<uint(j)) != 0 {
					selected = append(selected, v)
				}
			}
			changed := append([]row{}, selected...)
			if len(changed) != 0 {
				changed[0] = row{b, []string{b, a, b}, [2]string{b, b}}
			}
			for _, group := range [][]row{selected, selected, changed, xs} {
				fmt.Fprint(&want, len(group), " ")
				for _, v := range group {
					fmt.Fprint(&want, collectionToken(v.name).token, " ")
					writeGenericCollectionValues(&want, v.rows)
					for _, word := range v.pair {
						fmt.Fprint(&want, collectionToken(word).token, " ")
					}
				}
			}
			count := 0
			for j := 0; j < 3; j++ {
				if mask&(1<<uint(j)) != 0 {
					count++
				}
			}
			fmt.Fprint(&want, count, " ")
			for j := 0; j < 3; j++ {
				if mask&(1<<uint(j)) == 0 {
					continue
				}
				if j == 1 {
					fmt.Fprint(&want, "0 ")
				} else {
					v := int64(seed) + 1
					if j == 2 {
						v = int64(seed) - 1
					}
					fmt.Fprint(&want, "1 ", collectionToken(v).token, " ")
				}
			}
			v := int64(seed)
			writeGenericCollectionValues(&want, []int64{v, v + 1, v + 2, v + 3})
			want.WriteByte('\n')
		}
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("48 seed/mask rows: complete owning records, nested strings/fixed arrays, independent replacements, nullable function values and callback defaults match handwritten Go")
}
