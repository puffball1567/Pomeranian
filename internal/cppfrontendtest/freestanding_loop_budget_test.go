package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const freestandingLoopBudgetSource = `function Evaluate(x:int64):int64{
 let total=x;
 for(let i=0;i<6;i++){
  if(i%2==0){continue;}
  let j=0;
  while(j<3){j=j+1;if(j==2){break;}total=total+i+j;}
 }
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingLoopBudget(t *testing.T) {
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxLoopIterations: 6}
	options.Emit = "kir"
	encoded, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingLoopBudgetSource))
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	forMarkers := 0
	var walk func([]kir.Statement)
	walk = func(body []kir.Statement) {
		for _, statement := range body {
			if statement.LoopBodyStart != 0 {
				forMarkers++
			}
			walk(statement.Body)
			walk(statement.Then)
			walk(statement.Else)
			for _, entry := range statement.Cases {
				walk(entry.Body)
			}
		}
	}
	for _, function := range module.Functions {
		walk(function.Body)
	}
	if forMarkers != 0 {
		t.Fatalf("instrumented KIR retained %d lowered-for markers", forMarkers)
	}
	options.Emit = "cpp"
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingLoopBudgetSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		total := x
		for i := int64(0); i < 6; i++ {
			if i%2 == 0 {
				continue
			}
			for j := int64(1); j < 3; j++ {
				if j == 2 {
					break
				}
				total += i + j
			}
		}
		return total
	})
}
