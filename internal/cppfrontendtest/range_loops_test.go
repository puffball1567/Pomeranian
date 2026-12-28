package cppfrontendtest

import "testing"

const rangeLoopsSource = `type Row=[3]int64;
function Make(x:int64):Row{return [x,x+1,x+2];}
function Evaluate(x:int64):int64{
 let a=Make(x);let total=0;
 for(let value of a){a[1]=99;value+=2;total+=value;}
 for(const row of [a,Make(x)]){
  for(const value of row){if(value==99){continue;}total+=value;}
 }
 const empty:[0]int64=[];for(const value of empty){total+=value;}
 for(const flag of [true,false,true]){if(!flag){continue;}total+=3;}
 return total+a[1];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRangeLoopsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, rangeLoopsSource, func(x int64) int64 {
		makeRow := func(x int64) [3]int64 { return [3]int64{x, x + 1, x + 2} }
		a := makeRow(x)
		var total int64
		for _, value := range a {
			a[1] = 99
			value += 2
			total += value
		}
		for _, row := range [2][3]int64{a, makeRow(x)} {
			for _, value := range row {
				if value == 99 {
					continue
				}
				total += value
			}
		}
		for _, value := range [0]int64{} {
			total += value
		}
		for _, flag := range [3]bool{true, false, true} {
			if !flag {
				continue
			}
			total += 3
		}
		return total + a[1]
	})
}

func TestCPPFrontendRangeControlDifferential(t *testing.T) {
	source := `function First(a:[2]int8):int64{for(const value of a){return int64(value);}return 0;}
 function Evaluate(x:int64):int64{
 let a=[[x,x+1],[x+2,x+3]];let total:int64=0;let value:int64=7;
 for(let row of a){row[0]+=5;for(const value of row){total+=value;break;}}
 for(const value of [value,x]){if(value==7){continue;}total+=value;}
 for(let i=0;i<3;i++){for(const n of [1,2]){if(n==1){continue;}total+=n;}if(i==1){break;}}
 return total+value+First([int8(x),int8(x+1)])+a[0][0];
 }function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		a := [2][2]int64{{x, x + 1}, {x + 2, x + 3}}
		var total int64
		value := int64(7)
		for _, row := range a {
			row[0] += 5
			for _, value := range row {
				total += value
				break
			}
		}
		for _, value := range [2]int64{value, x} {
			if value == 7 {
				continue
			}
			total += value
		}
		for i := 0; i < 3; i++ {
			for _, n := range [2]int64{1, 2} {
				if n == 1 {
					continue
				}
				total += n
			}
			if i == 1 {
				break
			}
		}
		return total + value + int64(int8(x)) + a[0][0]
	})
}

func TestCPPFrontendRangeRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`for(const x of 1){}`, `for(let x of true){}`, `for(const x of []){}`,
		`for(const x of [1]){x++;}`, `for(const row of [[1]]){row[0]=2;}`,
		`for(const x of [1]){}return x;`, `for(const x of [1]){let x=2;}`,
		`for(x of [1]){}`, `for(const x in [1]){}`, `for(const x of Missing()){}`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid range accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendRangeSourceTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{for(const n of [int64(1),Crash()]){break;}return 0;}`)
}
