package cppfrontendtest

import "testing"

const indexedRangeSource = `type Row=[3]int64;
function Make(x:int64):Row{return [x,x+1,x+2];}
function Evaluate(x:int64):int64{
 let a=Make(x);let total=0;
 for(let [index,value] of a.entries()){a[1]=99;total+=index*value;index+=10;value+=3;total+=index+value;}
 for(const [i,row] of [a,Make(x)].entries()){
  for(const [j,value,] of row.entries()){if(j==1){continue;}total+=i+j+value;}
 }
 const empty:[0]boolean=[];for(const [i,value] of empty.entries()){total+=i;}
 for(const [i,flag] of [true,false,true].entries()){if(flag){total+=i;}}
 return total+a[1];
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendIndexedRangeDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, indexedRangeSource, func(x int64) int64 {
		makeRow := func(x int64) [3]int64 { return [3]int64{x, x + 1, x + 2} }
		a := makeRow(x)
		var total int64
		for i, value := range a {
			a[1] = 99
			index := int64(i)
			total += index * value
			index += 10
			value += 3
			total += index + value
		}
		for i, row := range [2][3]int64{a, makeRow(x)} {
			for j, value := range row {
				if j == 1 {
					continue
				}
				total += int64(i+j) + value
			}
		}
		for i, flag := range [3]bool{true, false, true} {
			if flag {
				total += int64(i)
			}
		}
		return total + a[1]
	})
}

func TestCPPFrontendIndexedRangeControl(t *testing.T) {
	source := `function First(x:int64):int64{for(const [i,n] of [x,x+1].entries()){return i+n;}return 0;}
 function Evaluate(x:int64):int64{
 let index:int64=7;let value=x;let total:int64=0;
 for(const [index,value] of [index,value].entries()){total+=index+value;}
 for(let [i,row] of [[x,x+1],[x+2,x+3]].entries()){row[0]+=5;total+=row[0]+i;break;}
 for(const [i,n] of (x<0?[x,x+1]:[x+2,x+3]).entries()){
  if(i==0){continue;}for(const v of [n,n+1]){total+=v;break;}
 }
 return total+index+value+First(x);
 }function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		index := int64(7)
		value := x
		var total int64
		for i, v := range [2]int64{index, value} {
			total += int64(i) + v
		}
		for i, row := range [2][2]int64{{x, x + 1}, {x + 2, x + 3}} {
			row[0] += 5
			total += row[0] + int64(i)
			break
		}
		selected := [2]int64{x + 2, x + 3}
		if x < 0 {
			selected = [2]int64{x, x + 1}
		}
		for i, n := range selected {
			if i == 0 {
				continue
			}
			for _, v := range [2]int64{n, n + 1} {
				total += v
				break
			}
		}
		return total + index + value + x
	})
}

func TestCPPFrontendIndexedRangeRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`for(const [i,v] of [1]){}`, `for(const [i,v] of [1].keys()){}`,
		`for(const [i,v] of 1.entries()){}`, `for(const [i,v] of [1].entries(1)){}`,
		`for(const [i,v] of [1].entries()){i++;}`, `for(const [i,v] of [1].entries()){v++;}`,
		`for(const [i,row] of [[1]].entries()){row[0]=2;}`,
		`for(let [i,i] of [1].entries()){}`, `for(const [i,v] of [1].entries()){let i=1;}`,
		`for(const [i] of [1].entries()){}`, `for(const [,v] of [1].entries()){}`,
		`for(const [i,v,extra] of [1].entries()){}`, `let e=[1].entries(1);`,
		`for(const [i,v] of [1].entries()){}let n=i;`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid indexed range accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendIndexedRangeTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{for(const [i,v] of [int64(1),Crash()].entries()){break;}return 0;}`)
}
