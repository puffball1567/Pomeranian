package cppfrontendtest

import "testing"

const boundCapturesSource = `type Callback=(value:int64)=>int64;
function Inc(value:int64):int64{return value+1;}
function Evaluate(x:int64):int64{
 const base=x;const values=[base,base+1];const step=Inc;
 const add:Callback=(value:int64):int64=>base+value;
 let total=add(1)+add(2);
 {const base=999;total+=add(3);}
 const sum=():int64=>{let sum=0;for(const value of values){sum+=value;}return step(sum);};
 total+=sum();
 const nested=():int64=>{const offset=4;const inner=(value:int64):int64=>base+offset+value;return inner(5);};
 total+=nested();
 const discard=(value:int64):void=>{let copy=base+value;};discard(x);discard?.(x);
 for(const value of values){const perIteration=():int64=>value+1;total+=perIteration();}
 return total;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendBoundCapturesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, boundCapturesSource, func(x int64) int64 {
		base := x
		values := [2]int64{base, base + 1}
		step := func(value int64) int64 { return value + 1 }
		add := func(value int64) int64 { return base + value }
		total := add(1) + add(2) + add(3)
		sum := func() int64 {
			var sum int64
			for _, value := range values {
				sum += value
			}
			return step(sum)
		}
		total += sum()
		nested := func() int64 {
			offset := int64(4)
			inner := func(value int64) int64 { return base + offset + value }
			return inner(5)
		}
		total += nested()
		for _, value := range values {
			perIteration := func() int64 { return value + 1 }
			total += perIteration()
		}
		return total
	})
}

func TestCPPFrontendBoundCaptureRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `type Callback=(value:int64)=>int64;function Apply(f:Callback):int64{return f(1);}`
	for _, body := range []string{
		`let base=1;const f=():int64=>base;return f();`,
		`const f=():int64=>base;const base=1;return f();`,
		`const base=1;const f=():int64=>{base=2;return base;};return f();`,
		`const values=[1];const f=():int64=>{values[0]=2;return 0;};return f();`,
		`const base=1;const f=(x:int64):int64=>base+x;return Apply(f);`,
		`const base=1;const f=():int64=>base;let array=[f];return 0;`,
		`const base=1;const f:Callback=():int64=>base;return 0;`,
		`const base=1;const f=(x:int64):int64=>base+x;return f();`,
		`const base=1;const f=(x:int64):int64=>base+x;return f("text");`,
		`const base=1;const f=():int64=>base;f=null;return 0;`,
		`const base=1;const f=():int64=>f()+base;return f();`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid bound capture accepted: %s", body)
		}
	}
	source := `function Factory():()=>int64{const base=1;const f=():int64=>base;return f;}function result():int64{return Factory()();}`
	if out, diagnostic, err := invoke(t, frontend, source); err == nil || len(out) != 0 || diagnostic == "" {
		t.Fatal("escaping bound capture accepted")
	}
}

func TestCPPFrontendBoundCaptureTraps(t *testing.T) {
	for _, body := range []string{
		`const values=[1];const f=(i:int64):int64=>values[i];return f(1);`,
		`const base=1;const f=(v:int64):int64=>base+v;return f(1/0);`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`}`) })
	}
}
