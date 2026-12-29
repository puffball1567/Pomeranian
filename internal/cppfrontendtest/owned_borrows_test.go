package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const ownedBorrowSource = `
function read(p:Box<int64>):int64{return boxRead(p);}
function set(p:Box<int64>,n:int64):void{boxWrite(p,n);}
function forward(p:Box<int64>,n:int64):void{set(p,n);}
function add(p:Box<int64>,n:int64):int64{boxWrite(p,boxRead(p)+n);return read(p);}
function pair(a:Box<int64>,b:Box<int64>):int64{return read(a)+read(b);}
function updateFrom(a:Box<int64>,b:Box<int64>):void{boxWrite(b,read(a)+2);}
function even(p:Box<int64>,depth:int64):void{if(depth>0){odd(p,depth-1);return;}boxWrite(p,read(p)+3);}
function odd(p:Box<int64>,depth:int64):void{even(p,depth);}
function take(p:Box<int64>):Box<int64>{boxWrite(p,boxRead(p)+4);return p;}
function branch(p:Box<int64>,n:int64):int64{if(n<0){forward(p,n-2);return read(p);}set(p,n+2);return read(p);}
function Evaluate(seed:int64):int64{
 let p=box(seed);const before=pair(p,p);const added=add(p,7);forward(p,seed-3);even(p,3);
 let q:Box<int64>=box(0);updateFrom(p,q);const sum=pair(p,q);const chosen=branch(q,seed);
 {let p=box(seed+1);add(p,2);set(p,seed+4);}
 const moved=p;const received=take(moved);const after=read(received);
 p=box(seed+5);forward(p,seed+6);const last=read(p);
 return before+added+sum+chosen+after+last;
}
function result():int64{return Evaluate(7);}`

func handwrittenOwnedBorrow(seed int64) int64 {
	read := func(p *int64) int64 { return *p }
	set := func(p *int64, n int64) { *p = n }
	add := func(p *int64, n int64) int64 { *p += n; return *p }
	pair := func(a, b *int64) int64 { return *a + *b }
	value := seed
	p := &value
	before := pair(p, p)
	added := add(p, 7)
	set(p, seed-3)
	var even, odd func(*int64, int64)
	even = func(p *int64, depth int64) {
		if depth > 0 {
			odd(p, depth-1)
			return
		}
		*p += 3
	}
	odd = func(p *int64, depth int64) { even(p, depth) }
	even(p, 3)
	other := read(p) + 2
	q := &other
	sum := pair(p, q)
	if seed < 0 {
		set(q, seed-2)
	} else {
		set(q, seed+2)
	}
	chosen := read(q)
	scratch := seed + 1
	add(&scratch, 2)
	set(&scratch, seed+4)
	moved := p
	*moved += 4
	after := read(moved)
	replacement := seed + 5
	p = &replacement
	set(p, seed+6)
	return before + added + sum + chosen + after + read(p)
}

func TestCPPFrontendOwnedBorrowsDifferential(t *testing.T) {
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(ownedBorrowSource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var evaluate string
	for _, f := range kir.InferOwnership(m).Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
		for i, p := range f.Parameters {
			if !strings.HasPrefix(string(p.Type), "owned:") {
				continue
			}
			want := kir.OwnershipBorrowMut
			if f.Name == "read" || f.Name == "pair" || f.Name == "updateFrom" && i == 0 {
				want = kir.OwnershipBorrow
			}
			if f.Name == "take" {
				want = kir.OwnershipConsume
			}
			if p.Ownership != want {
				t.Fatalf("%s parameter %d: %s, want %s", f.Name, i, p.Ownership, want)
			}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil || evaluate == "" {
		t.Fatalf("emission: %v; evaluate=%q", err, evaluate)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t seed;while(std::cin>>seed){std::cout<<%s(seed)<<'\\n';}}\n", evaluate))...)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(77123))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenOwnedBorrow(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(m, "generated"); err == nil {
		t.Fatal("mutable owners must not silently lower to Go")
	}
}

func TestCPPFrontendOwnedBorrowsPayloadWidths(t *testing.T) {
	source := `function result():int64{
 let a:Box<int8> = box(0);let b:Box<uint8> = box(0);let c:Box<int16> = box(0);let d:Box<uint16> = box(0);
 let e:Box<int32> = box(0);let f:Box<uint32> = box(0);let g:Box<int64> = box(0);let h:Box<uint64> = box(0);let i=box(false);
 boxWrite(a,-128);boxWrite(b,255);boxWrite(c,-32768);boxWrite(d,65535);boxWrite(e,-2147483648);boxWrite(f,4294967295);
 boxWrite(g,-9223372036854775808);boxWrite(h,18446744073709551615);boxWrite(i,!boxRead(i));
 const flag=boxRead(i);return int64(boxRead(a))+int64(boxRead(b))+int64(boxRead(c))+int64(boxRead(d))+int64(boxRead(e))+int64(boxRead(f))+boxRead(g)+int64(boxRead(h))+(flag?17:0);}`
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<1024;i++)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	a, b, c, d := int8(-128), uint8(255), int16(-32768), uint16(65535)
	e, f, g, h := int32(-2147483648), uint32(4294967295), int64(-9223372036854775808), uint64(18446744073709551615)
	want := int64(a) + int64(b) + int64(c) + int64(d) + int64(e) + int64(f) + g + int64(h) + 17
	checkMapNativeModes(t, cpp, "", strings.Repeat(fmt.Sprintf("%d\n", want), 1024), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
