package cppfrontendtest

import "testing"

const forSource = `function Evaluate(x:int64):int64 {
 let n=x;if(n<0){n=0;}else if(n>12){n=12;}
 let total=x;let visits=0;
 for(let i=0;i<n;i+=1) {
  if(i==2){continue;}if(i==7){break;}
  for(let j=0;j<4;j++) {
   if(j==1){continue;}if(j==3){break;}
   total+=x+i+j;
  }
  visits++;
  if(x==7 && i==1){return total+visits;}
 }
 return total+visits;
}
function result():int64{return Evaluate(5);}`

func forOracle(x int64) int64 {
	n := x
	if n < 0 {
		n = 0
	} else if n > 12 {
		n = 12
	}
	total := x
	var visits int64
	for i := int64(0); i < n; i++ {
		if i == 2 {
			continue
		}
		if i == 7 {
			break
		}
		for j := int64(0); j < 4; j++ {
			if j == 1 {
				continue
			}
			if j == 3 {
				break
			}
			total += x + i + j
		}
		visits++
		if x == 7 && i == 1 {
			return total + visits
		}
	}
	return total + visits
}

func TestCPPFrontendForDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, forSource, forOracle)
}

func TestCPPFrontendForRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`for(let i=0;i<1;i++){}return i;`,
		`for(let i=i;i<1;i++){}return 0;`,
		`for(let i=0;"x";i++){}return 0;`,
		`for(const i=0;i<1;i++){}return 0;`,
		`for(let i=0;i<1;let j=0){}return 0;`,
		`let i=true;i++;return 0;`,
		`const i=0;i+=1;return i;`,
		`for(;;){break;}`, `for(;;){continue;return 1;}return 0;`,
		`for(let i=0;i<1;j++){let j=0;}return 0;`,
		`for(let i=0;i<1;i="bad"){}return 0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid for accepted: %s: %v", body, err)
		}
	}
}
