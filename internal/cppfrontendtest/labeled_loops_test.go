package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const labeledForSource = `function Evaluate(x:int64):int64{
 const mode=int64(uint64(x)%uint64(5));let total=x;let posts=0;
 outer:for(let i=0;i<6;i++,posts++){
  let j=0;
  while(j<4){j++;
   switch((i+j+mode)%5){
    case 0:total+=1;continue outer;
    case 1:{for(let k=0;k<3;k++){if(k==1){total+=3;break outer;}total+=2;}}break;
    case 2:break;
    case 3:total+=4;break;
    default:total+=5;
   }
   total+=7;
  }
  total+=11;
 }
 // Reusing an inactive label and sharing a variable's spelling are legal.
 let outer=3;
 outer:while(outer>0){outer--;if(outer==2){continue outer;}total+=outer;break outer;}
 return total+posts*100+outer;
}function result():int64{return Evaluate(5);}`

func labeledForOracle(x int64) int64 {
	mode := int64(uint64(x) % 5)
	total, posts := x, int64(0)
outer:
	for i := int64(0); i < 6; func() { i++; posts++ }() {
		j := int64(0)
		for j < 4 {
			j++
			switch (i + j + mode) % 5 {
			case 0:
				total++
				continue outer
			case 1:
				for k := 0; k < 3; k++ {
					if k == 1 {
						total += 3
						break outer
					}
					total += 2
				}
			case 2:
			case 3:
				total += 4
			default:
				total += 5
			}
			total += 7
		}
		total += 11
	}
	outerValue := int64(3)
	for outerValue > 0 {
		outerValue--
		if outerValue == 2 {
			continue
		}
		total += outerValue
		break
	}
	return total + posts*100 + outerValue
}

const labeledWhileDoSource = `function Evaluate(x:int64):int64{
 let total=x;let i=0;const mode=int64(uint64(x)%uint64(4));
 first:while(i<5){i++;
  for(let j=0;j<4;j++){
   switch(j){case 0:total+=i;break;case 1:if(i==mode+1){continue first;}break;default:if(i==4){break first;}}
   total+=j;
  }
  total+=10;
 }
 let n=0;
 second:do{n++;
  for(let j=0;j<3;j++){
   if(j==1 && n==2){continue second;}
   if(j==2 && n==mode+1){break second;}
   total+=n+j;
  }
  total+=20;
 }while(n<4);
 return total+i*100+n*1000;
}function result():int64{return Evaluate(5);}`

func labeledWhileDoOracle(x int64) int64 {
	total, i := x, int64(0)
	mode := int64(uint64(x) % 4)
first:
	for i < 5 {
		i++
		for j := int64(0); j < 4; j++ {
			switch j {
			case 0:
				total += i
			case 1:
				if i == mode+1 {
					continue first
				}
			default:
				if i == 4 {
					break first
				}
			}
			total += j
		}
		total += 10
	}
	n := int64(0)
second:
	for first := true; first || n < 4; first = false {
		n++
		for j := int64(0); j < 3; j++ {
			if j == 1 && n == 2 {
				continue second
			}
			if j == 2 && n == mode+1 {
				break second
			}
			total += n + j
		}
		total += 20
	}
	return total + i*100 + n*1000
}

const labeledRangeSource = `function Evaluate(x:int64):int64{
 let total=x;let values=[{v:1},{v:2},{v:3},{v:4}];const mode=int64(uint64(x)%uint64(4));
 rows:for(const [index,{v}] of values.entries()){
  values[0].v=90;
  for(const item of [1,2,3]){
   switch(item){case 1:if(index==mode){continue rows;}break;case 2:if(index==3){break rows;}break;default:total+=v;}
   total+=index+item;
  }
  total+=10;
 }
 return total+values[0].v;
}function result():int64{return Evaluate(5);}`

func labeledRangeOracle(x int64) int64 {
	total := x
	values := [4]struct{ v int64 }{{1}, {2}, {3}, {4}}
	mode := int64(uint64(x) % 4)
rows:
	for index, row := range values {
		values[0].v = 90
		for _, item := range [3]int64{1, 2, 3} {
			switch item {
			case 1:
				if int64(index) == mode {
					continue rows
				}
			case 2:
				if index == 3 {
					break rows
				}
			default:
				total += row.v
			}
			total += int64(index) + item
		}
		total += 10
	}
	return total + values[0].v
}

func TestCPPFrontendLabeledLoopsDifferential(t *testing.T) {
	for _, test := range []struct {
		name, source string
		oracle       func(int64) int64
	}{{"for", labeledForSource, labeledForOracle}, {"while-do", labeledWhileDoSource, labeledWhileDoOracle}, {"range", labeledRangeSource, labeledRangeOracle}} {
		t.Run(test.name, func(t *testing.T) { checkScalarLoopDifferential(t, test.source, test.oracle) })
	}
}

func TestCPPFrontendLabeledLoopsFreestanding(t *testing.T) {
	options := sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true, FreestandingMaxLoopIterations: 6}
	data, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(labeledForSource))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil || m.Memory != "" {
		t.Fatalf("scalar labels added hosted memory: %v", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", labeledForOracle)
}
