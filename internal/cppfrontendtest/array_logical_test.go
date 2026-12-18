package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const arrayLogicalSource = `type Flags=[2][2]boolean;
function Index(x:int64):int64{return x&1;}
function Crash():boolean{return 1/0==0;}
function Evaluate(x:int64):int64{
 let a:Flags=[[x<0,x==0],[x>0,false]];
 a[Index(x)][Index(x+1)]&&=x%3==0;
 a[Index(x+1)][Index(x)]||=x%5==0;
 let never=[false,true];never[0]&&=Crash();never[1]||=Crash();
 for(let i=0;i<3;a[0][Index(i)]||=i==1,++i){a[1][Index(i)]&&=i!=2;}
 let result=0;for(const [i,row] of a.entries()){for(const [j,flag] of row.entries()){if(flag){result+=1<<(i*2+j);}}}
 return result;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayLogicalDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayLogicalSource, func(x int64) int64 {
		a := [2][2]bool{{x < 0, x == 0}, {x > 0, false}}
		i, j := x&1, (x+1)&1
		if a[i][j] {
			a[i][j] = x%3 == 0
		}
		i, j = (x+1)&1, x&1
		if !a[i][j] {
			a[i][j] = x%5 == 0
		}
		for i := 0; i < 3; i++ {
			if a[1][i&1] {
				a[1][i&1] = i != 2
			}
			if !a[0][i&1] {
				a[0][i&1] = i == 1
			}
		}
		var result int64
		for i, row := range a {
			for j, flag := range row {
				if flag {
					result += 1 << uint(i*2+j)
				}
			}
		}
		return result
	})
}

func TestCPPFrontendArrayLogicalSingleEvaluation(t *testing.T) {
	frontend := buildFrontend(t)
	out, diagnostic, err := invoke(t, frontend, `function Index():int64{return 0;}function RHS():boolean{return true;}function result():int64{let a=[[false]];a[Index()][Index()]||=RHS();return a[0][0]?1:0;}`)
	if err != nil {
		t.Fatalf("%v %s", err, diagnostic)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	indexSymbol, rhsSymbol := "", ""
	for _, f := range m.Functions {
		if f.Name == "Index" {
			indexSymbol = f.Symbol
		}
		if f.Name == "RHS" {
			rhsSymbol = f.Symbol
		}
	}
	if indexSymbol == "" || rhsSymbol == "" {
		t.Fatal("missing source functions")
	}
	indexCalls, rhsCalls := 0, 0
	var expression func(kir.Expression)
	expression = func(e kir.Expression) {
		if e.Op == "call" && e.Target == indexSymbol {
			indexCalls++
		}
		if e.Op == "call" && e.Target == rhsSymbol {
			rhsCalls++
		}
		for _, a := range e.Arguments {
			expression(a)
		}
	}
	var statements func([]kir.Statement)
	statements = func(body []kir.Statement) {
		for _, s := range body {
			if s.Value != nil {
				expression(*s.Value)
			}
			if s.Condition != nil {
				expression(*s.Condition)
			}
			if s.Index != nil {
				expression(*s.Index)
			}
			for _, i := range s.Indices {
				expression(i)
			}
			statements(s.Body)
			statements(s.Then)
			statements(s.Else)
		}
	}
	for _, f := range m.Functions {
		statements(f.Body)
	}
	if indexCalls != 2 || rhsCalls != 1 {
		t.Fatalf("duplicated source evaluation: index=%d RHS=%d", indexCalls, rhsCalls)
	}
}

func TestCPPFrontendArrayLogicalRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`const a=[false];a[0]&&=true;`, `const a=[true];a[0]||=false;`,
		`let a=[false];a[0]&&=1;`, `let a=[1];a[0]||=false;`,
		`let a=[[true]];a[0]&&=[false];`, `let a=[false];a[1]&&=true;`,
		`let a=[true];a[-1]||=false;`, `let a=[false];a[true]&&=true;`,
		`let a=[[false]];a[0][1]||=true;`, `a[0]&&=true;let a=[false];`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid logical update accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendArrayLogicalTraps(t *testing.T) {
	for _, body := range []string{
		`let a=[true];a[0]&&=Crash();`, `let a=[false];a[0]||=Crash();`,
		`let a=[false];let i=1;a[i]&&=Crash();`, `let a=[[true]];let i=-1;a[0][i]||=false;`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, `function Crash():boolean{return 1/0==0;}function result():int64{`+body+`return 0;}`)
		})
	}
}
