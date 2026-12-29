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

const ownedValuesSource = `
type Owner=Box<int64>;type Tiny=Box<int8>;type Flag=Box<boolean>;
function make(n:int64):Owner{return box(n);}
function peek(p:Owner):int64{return boxRead(p);}
function give(p:Owner):Owner{return p;}
function forward(p:Owner):Owner{return give(p);}
function drain(p:Owner):int64{const q=p;return peek(q);}
function twice(a:Owner,b:Owner):int64{return peek(a)+peek(b);}
function sink(p:Owner):void{const q=p;peek(q);}
function replace(p:Owner):Owner{p=box(7);return p;}
function choose(n:int64,p:Owner):Owner{if(n<0){return p;}return box(peek(p)+2);}
function early(n:int64):int64{const p=make(n);if(n<0){const q=p;return peek(q);}const q=p;return peek(q)+1;}
function Evaluate(seed:int64):int64{
 let p=make(seed);const repeated=twice(p,p);const moved=forward(p);
 const consumed=drain(moved);p=box(seed+1);const q=p;p=box(seed+2);
 let score=consumed+repeated+peek(q)+peek(p);
 {const q=make(seed+3);score+=peek(q);{const q=make(seed+4);score+=peek(q);}}
 const selected=choose(seed,make(seed+5));score+=peek(selected)+early(seed);
 const replaced=replace(make(seed));score+=peek(replaced);
 sink(make(seed+6));score+=peek(box(seed+7));
 const a:Tiny=box(-128);const b:Box<uint8> = box(255);
 const c:Box<int16> = box(-32768);const d:Box<uint16> = box(65535);
 const e:Box<int32> = box(-2147483648);const f:Box<uint32> = box(4294967295);
 const g:Box<uint64> = box(18446744073709551615);const flag:Flag=box(seed%2==0);
 const yes=boxRead(flag);
 return score+int64(boxRead(a))+int64(boxRead(b))+int64(boxRead(c))+int64(boxRead(d))
 +int64(boxRead(e))+int64(boxRead(f))+int64(boxRead(g))+(yes?17:0);
}
function result():int64{return Evaluate(7);}`

// Independent Go pointers model the values and branch results, not the
// compiler's move/borrow analysis or generated RAII implementation.
func handwrittenOwnedEvaluation(seed int64) int64 {
	makeOwner := func(n int64) *int64 { return &n }
	p := makeOwner(seed)
	repeated := *p + *p
	consumed := *p
	p = makeOwner(seed + 1)
	q := p
	p = makeOwner(seed + 2)
	score := consumed + repeated + *q + *p
	score += *makeOwner(seed + 3) + *makeOwner(seed + 4)
	selected := seed + 5
	early := seed
	if seed >= 0 {
		selected += 2
		early++
	}
	score += selected + early + 7 + *makeOwner(seed + 7)
	var flag int64
	if seed%2 == 0 {
		flag = 17
	}
	a, b := int8(-128), uint8(255)
	c, d := int16(-32768), uint16(65535)
	e, f, g := int32(-2147483648), uint32(4294967295), uint64(18446744073709551615)
	return score + int64(a) + int64(b) + int64(c) + int64(d) + int64(e) + int64(f) + int64(g) + flag
}

func TestCPPFrontendOwnedValuesDifferential(t *testing.T) {
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(ownedValuesSource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("Box allocation did not select hosted memory")
	}
	inferred := kir.InferOwnership(m)
	var evaluate string
	for _, f := range inferred.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
		want := kir.OwnershipMode("")
		switch f.Name {
		case "peek", "twice":
			want = kir.OwnershipBorrow
		case "give", "forward", "drain", "sink", "replace":
			want = kir.OwnershipConsume
		}
		if want != "" {
			for _, p := range f.Parameters {
				if p.Ownership != want {
					t.Fatalf("%s.%s ownership=%s, want %s", f.Name, p.Name, p.Ownership, want)
				}
			}
		}
	}
	if evaluate == "" {
		t.Fatal("missing evaluation function")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t seed;while(std::cin>>seed){std::cout<<%s(seed)<<'\\n';}}\n", evaluate))...)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(76143))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenOwnedEvaluation(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendOwnedValuesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	cases := []struct{ source, diagnostic string }{
		{`type Bad=Box<Array<string>>;function result():int64{return 0;}`, "Box requires a concrete fixed-width integer"},
		{`type Bad=Box<Box<int64> >;function result():int64{return 0;}`, "Box requires a concrete fixed-width integer"},
		{`function bad<T>(x:Box<T>):int64{return 0;}function result():int64{return 0;}`, "concrete fixed-width"},
		{`function result():int64{const x=box();return 0;}`, "exactly one argument"},
		{`function result():int64{const x=box(1,2);return 0;}`, "exactly one argument"},
		{`function result():int64{return boxRead(1);}`, "requires a Box"},
		{`function result():int64{const x:Box<uint8> = box(256);return 0;}`, "out of range"},
		{`function result():int64{const x:Box<int64> = box(true);return 0;}`, "contextual Box type"},
		{`function result():int64{const x=box<int64>(1);return 0;}`, "not type arguments"},
		{`type Bad=Array<Array<Box<int64>>>;function result():int64{return 0;}`, "Array requires"},
		{`type Bad=[2]Box<int64>;function result():int64{return 0;}`, "array requires"},
		{`type Bad=(x:Box<int64>)=>int64;function result():int64{return 0;}`, "ownership signature"},
		{`type Box=int64;function result():int64{return 0;}`, "invalid type alias name"},
		{`function peek(x:Box<int64>):int64{return boxRead(x);}function result():int64{const f=peek;return 0;}`, "ownership signature"},
		{`function result():int64{let a=box(1);const b=a;return boxRead(a);}`, "used after consume"},
		{`function take(x:Box<int64>):int64{const y=x;return boxRead(y);}function result():int64{const a:Box<int64>=box(1);take(a);return boxRead(a);}`, "used after consume"},
		{`function result():int64{let a=box(1);a=a;return 0;}`, "using itself"},
		{`function result():int64{let a=box(1);if(true){const b=a;}return boxRead(a);}`, "used after consume"},
		{`function result():int64{const a:Box<int64>=box(1);const b:Box<int64> = true?a:a;return boxRead(a);}`, "used after consume"},
		{`function result():int64{let a=box(1);while(false){const moved=a;}return 0;}`, "ownership backedges"},
		{`function id<T>(x:T):T{return x;}function result():int64{const a=box(1);const b=id(a);return 0;}`, "owned scalar generic specialization"},
		{`function take(x:Box<int64>):int64{const y=x;return boxRead(y);}function result():int64{const a:Box<int64>=box(1);return take(a)+boxRead(a);}`, "incompatible within one expression"},
	}
	for i, c := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(c.source))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) {
				t.Fatalf("rejection=%v, want %q; output=%s", err, c.diagnostic, out)
			}
		})
	}
}
