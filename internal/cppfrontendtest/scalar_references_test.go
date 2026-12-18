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

const scalarReferenceSource = `
type View=Ref<int64>;
function read(r:View):int64{const found=refRead(r);if(!found.ok){return -11;}return found.value;}
function inspect(r:View):{ok:boolean,value:int64}{return refRead(r);}
function same(a:View,b:View):boolean{return refEqual(a,b);}
function forward(r:View):int64{return read(r);}
function observe(p:Box<int64>):int64{const r=boxRef(p);return forward(r);}
function updateOther(r:View,p:Box<int64>):int64{const n=read(r);boxWrite(p,n+4);return boxRead(p);}
function early(p:Box<int64>,n:int64):int64{const r=boxRef(p);if(n<0){return read(r)+1;}return read(r)+2;}
function Evaluate(seed:int64):int64{
 let p=box(seed);const q=box(seed);let score=read(boxRef(p));
 {
  const r=boxRef(p);const copy=r;const other=boxRef(q);const empty:View=null;
  score+=read(r)+forward(copy)+read(empty);
  score+=same(r,copy)?17:0;score+=same(r,other)?0:19;score+=same(empty,null)?23:0;
  score+=(r!=null)?29:0;score+=(null==empty)?31:0;
  const missing=inspect(empty);score+=missing.ok?41:43;score+=missing.value;
  const found=inspect(r);score+=found.ok?47:53;score+=found.value;
  {const r=boxRef(q);score+=read(r);}
  let spare=box(seed-1);const updated=updateOther(r,spare);score+=updated+boxRead(spare);
  if(refHas(r)){score+=early(p,seed);}else{score-=999;}
 }
 boxWrite(p,seed+7);score+=observe(p);
 const moved=p;score+=read(boxRef(moved));p=box(seed+9);boxWrite(p,seed+10);
 return score+observe(p);
}
function result():int64{return Evaluate(7);}`

func handwrittenScalarReference(seed int64) int64 {
	read := func(p *int64) int64 {
		if p == nil {
			return -11
		}
		return *p
	}
	inspect := func(p *int64) (bool, int64) {
		if p == nil {
			return false, 0
		}
		return true, *p
	}
	value, other := seed, seed
	p, q := &value, &other
	score := read(p)
	{
		r, copy, otherRef := p, p, q
		var empty *int64
		score += read(r) + read(copy) + read(empty)
		if r == copy {
			score += 17
		}
		if r != otherRef {
			score += 19
		}
		if empty == nil {
			score += 23
		}
		if r != nil {
			score += 29
		}
		if empty == nil {
			score += 31
		}
		ok, n := inspect(empty)
		if ok {
			score += 41
		} else {
			score += 43
		}
		score += n
		ok, n = inspect(r)
		if ok {
			score += 47
		} else {
			score += 53
		}
		score += n
		{
			r := q
			score += read(r)
		}
		spare := seed - 1
		spare = read(r) + 4
		score += spare + spare
		if r != nil {
			if seed < 0 {
				score += read(p) + 1
			} else {
				score += read(p) + 2
			}
		} else {
			score -= 999
		}
	}
	*p = seed + 7
	score += read(p)
	moved := p
	score += read(moved)
	replacement := seed + 9
	p = &replacement
	*p = seed + 10
	return score + read(p)
}

func TestCPPFrontendScalarReferencesDifferential(t *testing.T) {
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(scalarReferenceSource))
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
		for _, p := range f.Parameters {
			if strings.HasPrefix(string(p.Type), "ref:") && p.Ownership != kir.OwnershipValue {
				t.Fatalf("reference descriptor must be copied, not consumed: %+v", f)
			}
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil || evaluate == "" {
		t.Fatalf("emission: %v, entry=%q", err, evaluate)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t seed;while(std::cin>>seed){std::cout<<%s(seed)<<'\\n';}}\n", evaluate))...)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(58716))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenScalarReference(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(m, "generated"); err == nil {
		t.Fatal("references must not silently lower to Go")
	}
}

func TestCPPFrontendScalarReferencesPayloadWidths(t *testing.T) {
	source := `function result():int64{
 const a:Box<int8> = box(-128);const b:Box<uint8> = box(255);const c:Box<int16> = box(-32768);const d:Box<uint16> = box(65535);
 const e:Box<int32> = box(-2147483648);const f:Box<uint32> = box(4294967295);const g:Box<int64> = box(-9223372036854775808);const h:Box<uint64> = box(18446744073709551615);const i=box(true);
 const ra=boxRef(a);const rb=boxRef(b);const rc=boxRef(c);const rd=boxRef(d);const re=boxRef(e);const rf=boxRef(f);const rg=boxRef(g);const rh=boxRef(h);const ri=boxRef(i);
 const none:Ref<boolean> = null;const absent=refRead(none);const yes=refRead(ri);
 return int64(refRead(ra).value)+int64(refRead(rb).value)+int64(refRead(rc).value)+int64(refRead(rd).value)+int64(refRead(re).value)+int64(refRead(rf).value)+refRead(rg).value+int64(refRead(rh).value)+(yes.value?17:0)+(absent.ok?100:3)+(absent.value?100:5);}`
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
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<512;i++)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	a, b, c, d := int8(-128), uint8(255), int16(-32768), uint16(65535)
	e, f, g, h := int32(-2147483648), uint32(4294967295), int64(-9223372036854775808), uint64(18446744073709551615)
	want := int64(a) + int64(b) + int64(c) + int64(d) + int64(e) + int64(f) + g + int64(h) + 17 + 3 + 5
	checkMapNativeModes(t, cpp, "", strings.Repeat(fmt.Sprintf("%d\n", want), 512), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
