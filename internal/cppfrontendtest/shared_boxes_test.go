package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const sharedBoxSource = `
type Owner=SharedBox<int64>;
type Observer=WeakBox<int64>;
function score(p:Owner):int64{const r=sharedRead(p);return r.value+(r.ok?1000:0);}
function observed(p:Observer):int64{const r=weakRead(p);return r.value+(r.ok?1000:0);}
function alias(p:Owner):Owner{return p;}
function replace(p:Owner,n:int64):Owner{p=sharedBox(n);return p;}
function dead(n:int64):Observer{const p=sharedBox(n);return weakBox(p);}
function Evaluate(seed:int64):int64{
 let a=sharedBox(seed);let b=alias(a);const w=weakBox(a);const same=w;
 const empty:Owner=null;const emptyWeak=weakBox(empty);const distinct=sharedBox(seed);
 const identity=sharedEqual(a,b)&&!sharedEqual(a,distinct)&&weakEqual(w,same)&&!weakEqual(w,emptyWeak);
 const copied=score(a)+score(b);const replacement=replace(a,seed+1);const isolation=score(a)+score(replacement);
 a=null;const live=observed(w);b=null;const expired=observed(w);
 const deadA=dead(seed);const deadB=dead(seed);const expiredIdentity=weakEqual(w,same)&&!weakEqual(deadA,deadB)&&!weakEqual(deadA,emptyWeak);
 let chosen:Owner=null;if(seed<0){chosen=alias(distinct);}else{chosen=alias(replacement);}
 const selected=seed<0?chosen:distinct;let scoped=0;{const copy=alias(chosen);scoped=score(copy);}
 const emptyOK=!sharedHas(a)&&a==null&&!(a!=null)&&sharedEqual(a,empty)&&!sharedRead(a).ok&&!weakRead(deadA).ok;
 sharedBox(seed+99);weakRead(dead(seed));
 return copied+isolation+live+expired+score(selected)+scoped+(identity?11:0)+(expiredIdentity?17:0)+(emptyOK?23:0);
}
function result():int64{return Evaluate(7);}`

// This oracle models logical strong-owner counts explicitly, independently of
// Go GC timing. A weak handle retains identity, not a logical strong owner.
func handwrittenSharedBox(seed int64) int64 {
	type allocation struct {
		value  int64
		strong int
	}
	create := func(v int64) *allocation { return &allocation{v, 1} }
	copyOwner := func(p *allocation) *allocation {
		if p != nil {
			p.strong++
		}
		return p
	}
	release := func(p *allocation) {
		if p != nil {
			p.strong--
		}
	}
	score := func(p *allocation) int64 {
		if p == nil || p.strong == 0 {
			return 0
		}
		return p.value + 1000
	}
	a := create(seed)
	b := copyOwner(a)
	w, same := a, a
	var empty *allocation
	emptyWeak := empty
	distinct := create(seed)
	identity := a == b && a != distinct && w == same && w != emptyWeak
	copied := score(a) + score(b)
	// replace receives an ordinary value copy when it rebinds its parameter.
	parameter := copyOwner(a)
	replacement := create(seed + 1)
	release(parameter)
	isolation := score(a) + score(replacement)
	release(a)
	a = nil
	live := score(w)
	release(b)
	b = nil
	expired := score(w)
	deadA, deadB := create(seed), create(seed)
	release(deadA)
	release(deadB)
	expiredIdentity := w == same && deadA != deadB && deadA != emptyWeak
	var chosen *allocation
	if seed < 0 {
		chosen = copyOwner(distinct)
	} else {
		chosen = copyOwner(replacement)
	}
	selected := copyOwner(distinct)
	if seed < 0 {
		release(selected)
		selected = copyOwner(chosen)
	}
	scratch := copyOwner(chosen)
	scoped := score(scratch)
	release(scratch)
	emptyOK := a == nil && a == empty && score(a) == 0 && score(deadA) == 0
	release(create(seed + 99))
	discardedWeak := create(seed)
	release(discardedWeak)
	result := copied + isolation + live + expired + score(selected) + scoped
	if identity {
		result += 11
	}
	if expiredIdentity {
		result += 17
	}
	if emptyOK {
		result += 23
	}
	release(selected)
	release(chosen)
	release(replacement)
	release(distinct)
	if w.strong != 0 || deadA.strong != 0 || deadB.strong != 0 || discardedWeak.strong != 0 || replacement.strong != 0 || distinct.strong != 0 {
		panic("oracle leaked a logical strong owner")
	}
	return result
}

func sharedSourceModule(t *testing.T, source string) kir.Module {
	t.Helper()
	data, diag, err := invoke(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("shared control-block memory requires hosted metadata")
	}
	return m
}

func TestCPPFrontendSharedBoxesDifferential(t *testing.T) {
	m := sharedSourceModule(t, sharedBoxSource)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	evaluate := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" {
		t.Fatal("missing Evaluate")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(761902))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenSharedBox(seed))
	}
	modes := []string{"O0", "O2", "gcc", "asan", "valgrind"}
	checkMapNativeModes(t, cpp, input.String(), want.String(), modes)
	t.Logf("%d seeds x five modes = %d matches to a handwritten Go strong/weak lifetime model", len(seeds), len(seeds)*len(modes))
}

func TestCPPFrontendSharedBoxesPayloadWidths(t *testing.T) {
	types := []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64", "boolean"}
	values := []string{"-128", "255", "-32768", "65535", "-2147483648", "4294967295", "-9223372036854775808", "18446744073709551615", "true"}
	var source strings.Builder
	source.WriteString("function result():int64{let sum:int64=0;")
	var expected int64
	oracle := []int64{-128, 255, -32768, 65535, -2147483648, 4294967295, -9223372036854775808, -1, 17}
	for i, typ := range types {
		fmt.Fprintf(&source, "{let p:SharedBox<%s> = sharedBox(%s);const alias=p;const w=weakBox(p);const value=weakRead(w);p=null;const live=weakRead(w);", typ, values[i])
		if typ == "boolean" {
			source.WriteString("sum+=(value.value?17:0)+(live.ok?3:0);")
		} else {
			source.WriteString("sum+=int64(value.value)+(live.ok?3:0);")
		}
		source.WriteString("sharedRead(alias);}")
		expected += oracle[i] + 3
	}
	source.WriteString("return sum;}")
	m := sharedSourceModule(t, source.String())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<128;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat(fmt.Sprintln(expected), 128), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Log("all nine payload widths, extrema and shared aliases: 128 repetitions x five modes = 640 results")
}
