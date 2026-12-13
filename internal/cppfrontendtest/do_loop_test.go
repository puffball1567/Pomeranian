package cppfrontendtest

import (
	"strings"
	"testing"
)

const doLoopSource = `function Evaluate(x:int64):int64 {
 const limit=x&15;
 let i=0;let total=x;
 do {
  i++;
  if(i==2){continue;}
  if(i>=8){break;}
  let j=0;
  do {
   j++;
   if(j==2){continue;}
   if(j==4){break;}
   total+=x+i+j;
  } while(j<3);
  for(let k=0;k<2;k++) {
   let n=0;
   do {n++;if(n==1){continue;}total+=k+n;} while(n<2);
  }
  if(x==7 && i==3){return total;}
 } while(Below(i,limit));
 return total+i;
}
function Below(i:int64,limit:int64):boolean{return i<limit;}
function result():int64{return Evaluate(5);}`

func doLoopOracle(x int64) int64 {
	limit := x & 15
	i, total := int64(0), x
	for {
		i++
		if i != 2 {
			if i >= 8 {
				break
			}
			for j := int64(1); j <= 3; j++ {
				if j != 2 {
					total += x + i + j
				}
			}
			for k := int64(0); k < 2; k++ {
				total += k + 2
			}
			if x == 7 && i == 3 {
				return total
			}
		}
		if !(i < limit) {
			break
		}
	}
	return total + i
}

func TestCPPFrontendDoLoopDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, doLoopSource, doLoopOracle)
}

func TestCPPFrontendDoLoopRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`do {} while([1]);return 0;`,
		`do {} while(true) return 0;`,
		`do {} (false);return 0;`,
		`do return 0; while(false);`,
		`do {let x=1;} while(x<2);return 0;`,
		`do {let x=1;} while(false);return x;`,
		`do {const x=1;x++;} while(false);return 0;`,
		`do {continue;let x=1;} while(false);return 0;`,
		`do {break;return 0;} while(false);return 0;`,
		`do {} while(false);break;return 0;`,
		`let do=1;return do;`,
		`do {} while(false);`,
		strings.Repeat("do {", 70) + strings.Repeat("} while(false);", 70) + "return 0;",
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid do loop accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendDoLoopConditionExecutes(t *testing.T) {
	for _, body := range []string{
		`let i=0;do {i++;} while(Crash());`,
		`do {continue;} while(Crash());`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"return 0;}function Crash():boolean{return 1/0==0;}")
		})
	}
}
