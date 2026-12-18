package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"reflect"
	"strings"
	"testing"
)

func ownedForEachFiles() map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name}
		for i, name := range []string{"$A", "$Z", "$B", "$N", "$O"} {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			r = append(r, name, strings.ReplaceAll(f.items[i], "seed", seed))
		}
		source.WriteString(strings.NewReplacer(r...).Replace(`
function Noop$T(v:$T,i:int64):void{}
function Walk$T(xs:Array<Box<$T>>,cb:(v:$T,i:int64)=>void):void{forEach(xs,cb??Noop$T);}
function MakeVisit$T(x:uint64,y:uint64,n:int64):Array<Box<$T>>{const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;const xs:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];return slice(xs,0,n);}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

func TestCPPFrontendOwnedAlgorithmsForEach(t *testing.T) {
	m := standardTextModule(t, ownedForEachFiles(), "main.kirsrc", sourcecompiler.Options{})
	functions := map[string]kir.Function{}
	for _, f := range kir.InferOwnership(m).Functions {
		functions[f.Name] = f
		if strings.HasPrefix(f.Name, "Walk") && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("visitor must borrow read-only", f.Name)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var h, input, want strings.Builder
	h.WriteString(checkedFixedWriterCPP())
	h.WriteString("\nstatic std::uint64_t visits=0,trace=0;static bool bad=false;\n")
	for _, f := range ownedArrayFamilies() {
		fmt.Fprintf(&h, "static std::array<%s,5> observed_%s{};static void Observe_%s(%s v,std::int64_t i) noexcept {++visits;trace=trace*131+static_cast<std::uint64_t>(i+1);if(i<0||i>=5){bad=true;return;}observed_%s.at(static_cast<std::size_t>(i))=std::move(v);}\n", f.cpp, f.name, f.name, f.cpp, f.name)
	}
	h.WriteString("int main(){std::uint64_t x,y;std::int64_t n;while(std::cin>>x>>y>>n){")
	for _, f := range ownedArrayFamilies() {
		fmt.Fprintf(&h, "{const auto xs=%s(x,y,n);visits=0;trace=0;bad=false;observed_%s={};%s(xs,Observe_%s);if(bad)return 1;std::cout<<visits<<' '<<trace<<' ';WriteValues(observed_%s);}", functions["MakeVisit"+f.name].Symbol, f.name, functions["Walk"+f.name].Symbol, f.name, f.name)
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := nestedStorageInputs()
	for i, row := range rows {
		n := i % 6
		fmt.Fprintln(&input, row[0], row[1], n)
		for _, f := range ownedArrayFamilies() {
			a, b := f.values(row[0]), f.values(row[1])
			values := []collectionValue{a[0], a[1], b[2], a[3], a[4]}
			zero := collectionToken(reflect.Zero(reflect.TypeOf(a[0].value)).Interface())
			trace := uint64(0)
			for j := 0; j < n; j++ {
				trace = trace*131 + uint64(j+1)
			}
			fmt.Fprint(&want, n, " ", trace, " 5 ")
			for j := 0; j < 5; j++ {
				v := zero
				if j < n {
					v = values[j]
				}
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows × %d payload types: ordered visitor count/trace and five independent payload snapshots, including empty/singleton and non-null fallbacks", len(rows), len(ownedArrayFamilies()))
}
