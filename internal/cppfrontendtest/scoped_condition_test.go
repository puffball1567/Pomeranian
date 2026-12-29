package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const scopedConditionSource = `function Choose(x:int64):int64{
 if(const {a,b}={a:x,b:x+1};a<0){return b;}
 else if(const [first,last]=[a,b];first==0){return last+2;}
 else{return a+b;}
}
function Evaluate(x:int64):int64{
 let total:int64=0;
 if(const p={x,row:[x+1]};p.x<0){const get=():int64=>p.row[0];total+=get();}
 else{total+=p.x;}
 switch(let flag=x<0,n=x;flag){case true:n+=2;total+=n;break;default:total+=n+1;}
 for(let i=0;i<3;i++){
  if(const n=i;n==1){continue;}else{total+=n;}
  switch(const mode=i;mode){case 2:break;default:total++;}
 }
 let value=x;if(const value=3;value){total+=value;}total+=value;
 if(const n:uint8=255;n+1==256){total+=7;}
 return total+Choose(x);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendScopedConditionDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, scopedConditionSource, func(x int64) int64 {
		choose := func(x int64) int64 {
			a, b := x, x+1
			if a < 0 {
				return b
			} else if first, last := a, b; first == 0 {
				return last + 2
			}
			return a + b
		}
		var total int64
		if x < 0 {
			row := [1]int64{x + 1}
			get := func() int64 { return row[0] }
			total += get()
		} else {
			total += x
		}
		flag, n := x < 0, x
		switch flag {
		case true:
			n += 2
			total += n
		default:
			total += n + 1
		}
		for i := int64(0); i < 3; i++ {
			if n := i; n == 1 {
				continue
			} else {
				total += n
			}
			switch mode := i; mode {
			case 2:
			default:
				total++
			}
		}
		value := x
		{
			value := int64(3)
			total += value
		}
		total += value
		n8 := uint8(255)
		if int32(n8)+1 == 256 {
			total += 7
		}
		return total + choose(x)
	})
}

func TestCPPFrontendScopedConditionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`if(let x=[1];x){}`, `if(let x=1 true){}`, `if(const x=1;){}`,
		`if(let x=1;true){}let y=x;`, `switch(let x=1;x){default:break;}let y=x;`,
		`if(const x=1;true){x=2;}`, `switch(const x=1;x){default:x=2;}`,
		`if(let x=x;true){}`, `if(let x=1,x=2;true){}`, `let x=1;if(let x=x;true){}`,
		`switch(let x=[1];x){default:break;}`, `if(const {x}={y:1};true){}`,
		`if(let a=1;true){}else if(const b=a;false){}else{let c=b;}let z=b;`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid scoped initializer: %s", body)
		}
	}
}

func TestCPPFrontendScopedConditionSingleEvaluation(t *testing.T) {
	frontend := buildFrontend(t)
	for _, statement := range []string{`if(const x=Value();x>0){return x;}else{return 0;}`, `switch(const x=Value();x){case 1:return x;default:return 0;}`} {
		out, d, e := invoke(t, frontend, `function Value():int64{return 1;}function result():int64{`+statement+`}`)
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		m, e := kir.Decode(out)
		if e != nil {
			t.Fatal(e)
		}
		symbol := ""
		for _, f := range m.Functions {
			if f.Name == "Value" {
				symbol = f.Symbol
			}
		}
		if symbol == "" || strings.Count(string(out), `"target":"`+symbol+`"`) != 1 {
			t.Fatal("initializer must evaluate once")
		}
	}
}

func TestCPPFrontendScopedConditionTraps(t *testing.T) {
	for _, body := range []string{`if(const x=1/0;false){}`, `switch(const x=1/0;0){}`, `if(const a=1;false){}else if(const b=1/0;false){}`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
