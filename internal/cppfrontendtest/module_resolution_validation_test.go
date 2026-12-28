package cppfrontendtest

import "testing"

func TestCPPFrontendModuleResolutionRejections(t *testing.T) {
	for _, source := range []string{
		`type A=int64[N];const N:int64=len(V);const V:A=[1];`,
		`const A:int64[N]=[1];const N:int64=len(A);`,
		`type A=B;type B=A;`,
		`type A={rows:B[N]};type B={back:A};const N:int64=1;`,
		`type A=int64[N];const N:int64=false?len(V):1;const V:A=[1];`,
		`type A=int64[MISSING];`, `const A:int64[MISSING]=[1];`,
		`type A=Missing;`, `const A:Missing=1;`,
		`const A:int64[N]=[1];const N:boolean=true;`,
		`const A:int64[N]=[1];const N:string="1";`,
		`const A:int64[N]=[1];const N:int64=-1;`,
		`const A:int64[N]=[1];const N:uint64=18446744073709551615;`,
		`const A:int64[N]=[1];const N:int64=4097;`,
		`type A=int64[N][N];const N:int64=65;const V:A=[];`,
		`const A:int64[N]=[1,2];const N:int64=1;`,
		`type A=int64[N];const A:int64=1;const N:int64=1;`,
		`const N:int64=1;const N:int64=2;`, `type A=int64;type A=uint64;`,
		`type A=int64[N];const N:int64=len([1]);function len(a:int64[1]):int64{return 2;}`,
		`type A=int64[N];const N:int64=F();function F():int64{return 1;}`,
		`type A=int64[N];function F():void{const N=1;}`,
		`type A=int64[N];const N:int64=1;const V:A=["bad"];`,
		`type A=int64[N];const N:int64=1;export const V:A=[1];`,
	} {
		out, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid module accepted: %s", source)
		}
	}
}

func TestCPPFrontendModuleResolutionBoundaries(t *testing.T) {
	for _, source := range []string{
		`type A=int64[N];const N:int64=0;const V:A=[];`,
		`type A=uint8[N];const N:uint16=4096;const V:A=repeat(uint8(7),4096);`,
		`type A=int64[N];const N:uint8=uint8(255)+uint8(2);const V:A=[1];`,
		`type F=(value:int64[N])=>int64[N];const N:int64=1;function Use(f:F):int64[N]{return f([1]);}`,
		`type R={COUNT:int64[N]};const N:int64=1;const COUNT:R={COUNT:[7]};`,
		`const A:[N]{label:string}=[{label:"; type X = Missing; const FAKE:Missing=0;"}];const N:int64=1;`,
	} {
		if _, d, err := invoke(t, buildFrontend(t), source+`function result():int64{return 0;}`); err != nil {
			t.Fatalf("valid module rejected: %v %s", err, d)
		}
	}
}

func TestCPPFrontendModuleResolutionCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{templateSource(moduleResolutionSource), false},
		{`type A=int64[N];const N:int64=len(V);const V:A=[1];function result():int64{return 0;}`, true},
		{`type A=int64[MISSING];function result():int64{return 0;}`, true},
		{`const A:int64[N]=[1];const N:int64=4097;function result():int64{return 0;}`, true},
	})
}
