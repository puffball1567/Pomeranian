package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const mapReadKeySuffix = "\x00🐱-stable-map-key-012345678901234567890123456789"
const mapReadKeyPayload = "\x00🐱-owned-payload-012345678901234567890"
const mapReadKeySource = `
function Key(seed:uint64):string{
  if(seed%5==0){return "";}
  return formatInteger(seed)+"\0🐱-stable-map-key-012345678901234567890123456789";
}
function MakeKey(seed:uint64):{text:string}{return {text:Key(seed)};}
function Work(seed:uint64,n:uint32):{values:[6]Array<string>,flags:[6]boolean,counts:[4]int64}{
  const key=Key(seed);const holder={text:key};const missing=key+"missing";
  const keys:[2]string=[key,missing];
  const payload=formatInteger(seed)+"\0🐱-owned-payload-012345678901234567890";
  const table=mapSet(new Map<string,Array<string>>(),key,[key,payload]);
  let sum=0;
  for(let i:uint32=0;i<n%17;i+=1){sum+=len(mapGet(table,key).value)+(mapHas(table,holder.text)?1:0);}
  const original=mapGet(table,key).value;
  const byField=mapGet(table,holder.text).value;
  const byTemporary=mapGet(table,MakeKey(seed).text).value;
  const byIndex=mapGet(table,keys[0]).value;
  const removed=mapDelete(table,holder.text);
  const absent=mapGet(removed,key);
  const changed=arrayWrite(original,0,"changed\0🐱-012345678901234567890").value;
  return {values:[original,byField,byTemporary,byIndex,absent.value,changed],
    flags:[mapHas(table,key),mapHas(table,holder.text),mapHas(removed,holder.text),mapHas(table,missing),absent.ok,arrayRead(mapGet(table,key).value,0).value==key],
    counts:[len(table),len(removed),sum,len(key)]};
}
function result():int64{return Work(1,0).counts[0];}
`

func mapReadKeyExpected(seed uint64, n uint32) string {
	key := strconv.FormatUint(seed, 10) + mapReadKeySuffix
	if seed%5 == 0 {
		key = ""
	}
	payload := strconv.FormatUint(seed, 10) + mapReadKeyPayload
	table := map[string][]string{key: {key, payload}}
	removed := map[string][]string{}
	for k, v := range table {
		removed[k] = append([]string(nil), v...)
	}
	delete(removed, key)
	sum := 0
	for i := uint32(0); i < n%17; i++ {
		sum += len(table[key])
		if _, ok := table[key]; ok {
			sum++
		}
	}
	changed := append([]string(nil), table[key]...)
	changed[0] = "changed\x00🐱-012345678901234567890"
	var out strings.Builder
	for _, values := range [][]string{table[key], table[key], table[key], table[key], removed[key], changed} {
		items := make([]collectionValue, len(values))
		for i, v := range values {
			items[i] = collectionToken(v)
		}
		writeCollection(&out, items)
	}
	fmt.Fprintf(&out, "1 1 0 0 0 1 %d %d %d %d \n", len(table), len(removed), sum, len(key))
	return out.String()
}

func TestCPPFrontendMapReadKeys(t *testing.T) {
	t.Run("Values", func(t *testing.T) {
		m := floatingClassificationModule(t, mapReadKeySource)
		cpp, err := kir.EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		var target kir.Function
		for _, f := range m.Functions {
			if f.Name == "Work" {
				target = f
			}
		}
		h := checkedFixedWriterCPP() + fmt.Sprintf("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){const auto r=%s(seed,n);for(const auto& row:r.%s)WriteValues(row);for(const auto v:r.%s)std::cout<<v<<' ';for(const auto v:r.%s)std::cout<<v<<' ';std::cout<<'\\n';}}", target.Symbol, collectionResultSlot(t, target.Result, "values"), collectionResultSlot(t, target.Result, "flags"), collectionResultSlot(t, target.Result, "counts"))
		var input, want strings.Builder
		rows := mapSnapshotInputs()
		for _, row := range rows {
			fmt.Fprintln(&input, row.seed, row.n)
			want.WriteString(mapReadKeyExpected(row.seed, row.n))
		}
		checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
		t.Logf("%d rows: empty/NUL/UTF-8/long keys, stable fields, temporary-record and fixed-read key values, independent get/update/delete results and complete string arrays match handwritten Go", len(rows))
	})
	t.Run("Allocations", testMapReadKeyAllocations)
}
