package cppfrontendtest

import "testing"

const switchSource = `function Evaluate(x:int64):int64{
 let total=x;
 for(let i=0;i<6;++i){
  switch((x+i)&7){
   case 0:total+=3;
   case 1:total+=5;break;
   case 2:continue;
   default:total+=7;
   case 3:{const delta=i+2;total+=delta;}break;
   case 4:
    switch(i&1){case 0:total+=11;break;default:total-=13;}
    break;
   case 5:if(x==1){return total;}total+=17;break;
  }
  total+=i;
 }
 return total;
}
function result():int64{return Evaluate(5);}`

func switchOracle(x int64) int64 {
	total := x
	for i := int64(0); i < 6; i++ {
		switch (x + i) & 7 {
		case 0:
			total += 3
			fallthrough
		case 1:
			total += 5
		case 2:
			continue
		default:
			total += 7
			fallthrough
		case 3:
			total += i + 2
		case 4:
			if i&1 == 0 {
				total += 11
			} else {
				total -= 13
			}
		case 5:
			if x == 1 {
				return total
			}
			total += 17
		}
		total += i
	}
	return total
}
func TestCPPFrontendSwitchDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, switchSource, switchOracle)
}

func TestCPPFrontendSwitchRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`switch(1){case 1:break;case 0x1:break;}return 0;`,
		`switch(0){case -0:break;case 0:break;}return 0;`,
		`switch(1){default:break;default:break;}return 0;`,
		`switch(1){case true:break;case 1:break;}return 0;`,
		`switch(true){case 1:break;case true:break;}return 0;`,
		`switch(uint8(1)){case 2147483648:break;}return 0;`,
		`switch(1){case 1:let x=1;break;}return 0;`,
		`switch(1){case 1:{let x=1;}case 2:return x;}return 0;`,
		`switch(1){case 1:continue;}return 0;`,
		`switch(1){case 1:break;return 0;}return 0;`,
		`switch(1){case 1:return 1;}`, `switch(1){default:break;}`,
		`switch(1){default:return 1;}return 0;`,
		`switch(1){case 1 return 1;}return 0;`,
		`switch(1){let x=0;}return 0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid switch accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendSwitchTraps(t *testing.T) {
	for _, body := range []string{`switch(Crash()){default:break;}`, `switch(int64(1)){case Crash():break;}`, `switch(1){case 1:Crash();break;}`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"return 0;}function Crash():int64{return 1/0;}")
		})
	}
}
