package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const aggregateConstantsFixture = `type Alias=Packet;
type Packet={name:string;data:[3]int64;meta:{ready:boolean;code:uint8}};
type RuntimeBuffer=[SIZE]uint8;
const COPY:Alias=BASE;
const SIZE:int64=len(BASE.data);
const BASE:Packet={meta:{code:255,ready:true},data:[3,-7,9],name:TEXT};
const TEXT:string="\0\xff";
const ROWS:[2]Packet=[BASE,{...BASE,name:"second"}];
const CHECK:boolean=COPY==BASE&&ROWS[0]==BASE;
function Default(p:Alias=BASE):Alias{p.name+="!";return p;}
function Evaluate(x:int64):string{
 let p=COPY;let rows=ROWS;
 p.data[1]+=x;p.name+=formatInteger(x);p.meta.code+=uint8(x);
 rows[0].name="changed";rows[1].data[0]=x;
 const [first,second]=ROWS;
 const {name,data}=BASE;
 const read=(i:int64):int64=>BASE.data[i];
 const bytes:RuntimeBuffer=[1,2,3];
 let sum:int64=0;for(const item of ROWS){sum+=item.data[2];}
 assert(CHECK&&BASE==COPY);
 {const BASE={name:"local"};return §${p.name}|${p.data[1]}|${p.meta.code}|${first.name}|${second.name}|${name}|${data[0]}|${read(2)}|${Default().name}|${rows[0].name}|${rows[1].data[0]}|${sum}|${bytes[2]}|${BASE.name}§;}
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendConstantAggregatesComposition(t *testing.T) {
	checkTemplateOutput(t, templateSource(aggregateConstantsFixture), func(x int64) string {
		type packet struct {
			name string
			data [3]int64
			code uint8
		}
		base := packet{"\x00\xff", [3]int64{3, -7, 9}, 255}
		p := base
		p.data[1] += x
		p.name += strconv.FormatInt(x, 10)
		p.code += uint8(x)
		rows := [2]packet{base, {"second", base.data, base.code}}
		first, second := rows[0], rows[1]
		rows[0].name = "changed"
		rows[1].data[0] = x
		return fmt.Sprintf("%s|%d|%d|%s|%s|%s|%d|%d|%s|%s|%d|%d|3|local", p.name, p.data[1], p.code, first.name, second.name, base.name, base.data[0], base.data[2], base.name+"!", rows[0].name, rows[1].data[0], first.data[2]+second.data[2])
	}, false)
}

func TestCPPFrontendConstantAggregatesFreestanding(t *testing.T) {
	const source = `type Row={ready:boolean;data:[3]int64};
const TABLE:[2]Row=[{data:[3,-7,9],ready:true},{data:[5,8,2],ready:false}];
const SIZE:int64=len(TABLE[0].data);const LAST:int64=TABLE[1].data[2];
const OK:boolean=TABLE[0].ready;
type Bytes=[SIZE]uint8;
function Evaluate(x:int64):int64{staticAssert(OK&&LAST==2);let table=TABLE;const bytes:Bytes=[1,2,3];table[0].data[1]+=x;let total:int64=0;for(const row of table){for(const value of row.data){total+=value;}}return total+int64(bytes[2]);}
function result():int64{return Evaluate(5);}`
	opts := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true, FreestandingMaxArrayElements: 16, FreestandingMaxRecordFields: 16}
	cpp, err := sourcecompiler.Generate(context.Background(), opts, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 { return x + 23 })
}

func TestCPPFrontendConstantAggregatesLibrary(t *testing.T) {
	const source = `type Packet={name:string;values:[2]int64};
const DEFAULT:Packet={values:[-7,9],name:"\0\xff"};
export function Read():Packet{return DEFAULT;}
export function Update(x:int64,p:Packet=DEFAULT):Packet{p.values[0]+=x;p.name+=formatInteger(x);return p;}
export function Default(x:int64):Packet{return Update(x);}`
	data, d, err := invokeLibrary(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	a, err := kir.EmitLibrary(m, kir.BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	const client = `#include "library.hpp"
#include <iostream>
static void Print(const sample::types::functions::Read::Result& p){constexpr char h[]="0123456789abcdef";for(unsigned char c:p.name)std::cout<<h[c>>4]<<h[c&15];std::cout<<' '<<p.values[0]<<' '<<p.values[1]<<' ';}
int main(){std::int64_t x;while(std::cin>>x){auto p=sample::Read();auto saved=p;p.name="changed";p.values[0]=x;Print(saved);Print(sample::Default(x));Print(sample::Read());std::cout<<'\n';}}`
	dir := t.TempDir()
	for name, data := range map[string][]byte{"library.cpp": a.Source, "library.hpp": a.Header, "client.cpp": []byte(client)} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		fmt.Fprintf(&want, "00ff -7 9 %x %d 9 00ff -7 9 \n", []byte("\x00\xff"+strconv.FormatInt(x, 10)), x-7)
	}
	checkNativeLibraryClient(t, dir, input.String(), want.String())
}
