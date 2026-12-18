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

const ownedRecordSource = `
type Resource={owner:Box<int64>,extra:Box<int64>,flag:Box<boolean>,tag:int64,label:string,data:[2]int64};
function read(p:Box<int64>):int64{return boxRead(p);}
function pack(p:Box<int64>,n:int64):Resource{const extra=box(n+1);return {label:"0123456789abcdef0123456789abcdef0123456789abcdef\0z",tag:n,extra:extra,owner:p,flag:box(n%2==0),data:[n,n+2]};}
function inspect(r:Resource):int64{const yes=boxRead(r.flag);return read(r.owner)+boxRead(r.extra)*3+r.tag*5+len(r.label)+r.data[1]+(yes?17:0);}
function transfer(r:Resource):Resource{return r;}
function forward(r:Resource):Resource{return transfer(r);}
function drain(r:Resource):int64{const taken=r;return inspect(taken);}
function replace(r:Resource):Resource{r=pack(box(7),8);return r;}
function choose(n:int64,r:Resource):Resource{if(n<0){return r;}return pack(box(n+4),n+5);}
function early(n:int64):int64{const a=pack(box(n),n);if(n<0){const b=a;return inspect(b);}const b=a;return inspect(b)+1;}
function Evaluate(seed:int64):int64{
 const owner=box(seed);let a=pack(owner,seed+1);const repeated=inspect(a)+inspect(a);
 const moved=forward(a);a=pack(box(seed+3),seed+4);const b=a;a=pack(box(seed+5),seed+6);
 let score=drain(moved)+repeated+inspect(b)+inspect(a);
 {const a=pack(box(seed+7),seed+8);score+=inspect(a);}
 const selected=choose(seed,pack(box(seed+9),seed+10));score+=inspect(selected)+early(seed);
 const replaced=replace(pack(box(seed),seed));score+=inspect(replaced);
 return score+boxRead(pack(box(seed+11),seed+12).owner);
}
function result():int64{return Evaluate(7);}`

type handwrittenOwnedRecord struct {
	owner, extra *int64
	flag         *bool
	tag          int64
	label        string
	data         [2]int64
}

func handwrittenPack(owner *int64, n int64) handwrittenOwnedRecord {
	extra, flag := n+1, n%2 == 0
	return handwrittenOwnedRecord{owner, &extra, &flag, n, strings.Repeat("0123456789abcdef", 3) + "\x00z", [2]int64{n, n + 2}}
}
func handwrittenInspect(r handwrittenOwnedRecord) int64 {
	var flag int64
	if *r.flag {
		flag = 17
	}
	return *r.owner + *r.extra*3 + r.tag*5 + int64(len(r.label)) + r.data[1] + flag
}
func handwrittenOwnedRecordEvaluation(seed int64) int64 {
	makeOwner := func(n int64) *int64 { return &n }
	a := handwrittenPack(makeOwner(seed), seed+1)
	repeated := handwrittenInspect(a) + handwrittenInspect(a)
	moved := a
	a = handwrittenPack(makeOwner(seed+3), seed+4)
	b := a
	a = handwrittenPack(makeOwner(seed+5), seed+6)
	score := handwrittenInspect(moved) + repeated + handwrittenInspect(b) + handwrittenInspect(a)
	score += handwrittenInspect(handwrittenPack(makeOwner(seed+7), seed+8))
	selected := handwrittenPack(makeOwner(seed+9), seed+10)
	early := handwrittenInspect(handwrittenPack(makeOwner(seed), seed))
	if seed >= 0 {
		selected = handwrittenPack(makeOwner(seed+4), seed+5)
		early++
	}
	score += handwrittenInspect(selected) + early + handwrittenInspect(handwrittenPack(makeOwner(7), 8))
	return score + *handwrittenPack(makeOwner(seed+11), seed+12).owner
}

func TestCPPFrontendOwnedRecordsDifferential(t *testing.T) {
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(ownedRecordSource))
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
		if f.Name == "inspect" && f.Parameters[0].Ownership != kir.OwnershipBorrow ||
			(f.Name == "transfer" || f.Name == "forward" || f.Name == "drain" || f.Name == "replace" || f.Name == "pack") && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatalf("incorrect aggregate ownership inference: %+v", f)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil || evaluate == "" {
		t.Fatalf("C++ emission: %v; evaluate=%q", err, evaluate)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t seed;while(std::cin>>seed){std::cout<<%s(seed)<<'\\n';}}\n", evaluate))...)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(27904))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenOwnedRecordEvaluation(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(m, "generated"); err == nil {
		t.Fatal("owning record output requires the C++ backend")
	}
}
