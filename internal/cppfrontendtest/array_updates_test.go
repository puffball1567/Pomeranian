package cppfrontendtest

import (
	"fmt"
	"testing"
)

const arrayUpdatesSource = `function Index(x:int64):int64{return x&1;}
function Evaluate(x:int64):int64{
 let a:[2]int64=[x,x+1];
 for(let i=0;i<4;a[Index(i)]++,++i){a[Index(i)]+=3;--a[Index(i)];}
 return a[0]+a[1];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayUpdatesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayUpdatesSource, func(x int64) int64 {
		a := [2]int64{x, x + 1}
		for i := 0; i < 4; i++ {
			a[i&1] += 3
			a[i&1]--
			a[i&1]++
		}
		return a[0] + a[1]
	})
}

func arrayUpdateWidth[T fixedInteger](t *testing.T, name string) {
	source := fmt.Sprintf(`function Evaluate(x:int64):int64{
  let a:[1]%s=[%s(x)];
  a[0]+=3;a[0]*=5;a[0]-=7;a[0]/=3;a[0]%%=11;
  a[0]^=5;a[0]|=2;a[0]&=31;a[0]<<=uint8(2);a[0]>>=uint64(1);
  ++a[0];a[0]++;--a[0];a[0]--;
  return int64(a[0]);
 }function result():int64{return Evaluate(5);}`, name, name)
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		a := [1]T{T(x)}
		a[0] += 3
		a[0] *= 5
		a[0] -= 7
		a[0] /= 3
		a[0] %= 11
		a[0] ^= 5
		a[0] |= 2
		a[0] &= 31
		a[0] <<= uint8(2)
		a[0] >>= uint64(1)
		a[0]++
		a[0]++
		a[0]--
		a[0]--
		return int64(a[0])
	})
}

func TestCPPFrontendArrayUpdateWidths(t *testing.T) {
	t.Run("int8", func(t *testing.T) { arrayUpdateWidth[int8](t, "int8") })
	t.Run("int16", func(t *testing.T) { arrayUpdateWidth[int16](t, "int16") })
	t.Run("int32", func(t *testing.T) { arrayUpdateWidth[int32](t, "int32") })
	t.Run("int64", func(t *testing.T) { arrayUpdateWidth[int64](t, "int64") })
	t.Run("uint8", func(t *testing.T) { arrayUpdateWidth[uint8](t, "uint8") })
	t.Run("uint16", func(t *testing.T) { arrayUpdateWidth[uint16](t, "uint16") })
	t.Run("uint32", func(t *testing.T) { arrayUpdateWidth[uint32](t, "uint32") })
	t.Run("uint64", func(t *testing.T) { arrayUpdateWidth[uint64](t, "uint64") })
}

func TestCPPFrontendArrayUpdateRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`const a=[1];++a[0];`, `let a=[true];a[0]++;`,
		`let a=[1];a[0]+="text";`, `let a:[1]int8=[1];a[0]+=[1];`,
		`let a=[1];a[0]<<=false;`, `let a=[1];a[0]<<=-1;`,
		`let a=[1];a[1]++;`, `let a=[1];--a[-1];`,
		`let a=[1];a[true]+=1;`, `++a[0];let a=[1];`,
		`let a=[1];let x=a[0]++;`, `let a=[1];a[0]||=false;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"return 0;}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid array update accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendArrayUpdateTraps(t *testing.T) {
	for _, body := range []string{`let a=[1];let i=1;a[i]++;`, `let a=[1];a[0]/=0;`, `let a=[1];let n=-1;a[0]<<=n;`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, "function result():int64{"+body+"return 0;}") })
	}
}
