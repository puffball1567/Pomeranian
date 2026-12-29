package cppfrontendtest

import (
	"strings"
	"testing"
)

const immediateCapturesSource = `type Callback=(value:int64)=>int64;
function Inc(x:int64):int64{return x+1;}
function Double(x:int64):int64{return x*2;}
function Evaluate(x:int64):int64{
 const seed=x;const values=[seed,seed+1];const step=Inc;
 let total=((value:int64):int64=>seed+value)(2);
 total+=(():int64=>{let sum=0;for(const value of values){sum+=value;}return step(sum);})();
 total+=(():int64=>{const offset=3;return ((value:int64):int64=>seed+offset+value)(4);})();
 {const Inc=Double;total+=((value:int64):int64=>Inc(value))(seed);}
 const absent:Callback=null;total+=(():int64=>(absent??step)(seed))();
 const narrow:int8=int8(x);total+=int64((():int8=>narrow)());
 return total;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendImmediateCapturesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, immediateCapturesSource, func(x int64) int64 {
		seed := x
		values := [2]int64{seed, seed + 1}
		step := func(v int64) int64 { return v + 1 }
		total := func(value int64) int64 { return seed + value }(2)
		total += func() int64 {
			var sum int64
			for _, v := range values {
				sum += v
			}
			return step(sum)
		}()
		total += func() int64 { offset := int64(3); return func(value int64) int64 { return seed + offset + value }(4) }()
		total += seed * 2
		total += step(seed)
		total += int64(int8(x))
		return total
	})
}

func TestCPPFrontendImmediateCaptureRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let x=1;return (():int64=>x)();`,
		`let x=1;return (():int64=>{x=2;return x;})();`,
		`return (():int64=>x)();const x=1;`,
		`const x=1;return (():int64=>{x=2;return x;})();`,
		`const a=[1];return (():int64=>{a[0]=2;return a[0];})();`,
		`const x=1;let f=():int64=>x;return f();`,
		`const x=1;let f=[():int64=>x];return f[0]();`,
		`const x=1;return ((value:int64):int64=>x+value)();`,
		`const x=1;return ((value:int64):int64=>x+value)("bad");`,
		`const x=1;return (():int64=>Missing+x)();`,
		`const x=1;return (():int64=>{const f=():int64=>x;let copied=f;return copied();})();`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid immediate capture accepted: %s", body)
		}
	}
	for _, source := range []string{
		`function F(x:int64):int64{return (():int64=>x)();}function result():int64{return F(1);}`,
		`function F():(x:int64)=>int64{const outer=1;return (x:int64):int64=>outer+x;}function result():int64{return F()(1);}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "capture") {
			t.Fatalf("unsafe capture accepted: %v %s", err, diagnostic)
		}
	}
}

func TestCPPFrontendImmediateCaptureTraps(t *testing.T) {
	for _, body := range []string{
		`const a=[1];return ((index:int64):int64=>a[index])(1);`,
		`const x=1;return ((value:int64):int64=>x+value)(1/0);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`}`) })
	}
}
