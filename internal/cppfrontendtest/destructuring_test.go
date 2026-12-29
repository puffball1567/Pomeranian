package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const destructuringSource = `type Row=[3]int64;
function Make(x:int64):Row{return [x,x+1,x+2];}
function Evaluate(x:int64):int64{
 let [a,,c]=Make(x),extra=a+c;[a,c]=[c,a];
 let [row]=[Make(x),Make(x+3)];row[1]+=5;
 const [narrow]:[1]int8=[7];const [flag,,]=[true,false];
 const []:[0]boolean=[];let total=0;
 for(let [i,end]=[0,3];i<end;[i,end]=[i+1,end]){if(i==1){continue;}total+=i;}
 return a+c+extra+row[1]+int64(narrow)+(flag?1:0)+total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendDestructuringDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, destructuringSource, func(x int64) int64 {
		makeRow := func(x int64) [3]int64 { return [3]int64{x, x + 1, x + 2} }
		snapshot := makeRow(x)
		a, c := snapshot[0], snapshot[2]
		extra := a + c
		a, c = c, a
		rows := [2][3]int64{makeRow(x), makeRow(x + 3)}
		row := rows[0]
		row[1] += 5
		var total int64
		for i, end := int64(0), int64(3); i < end; i++ {
			if i == 1 {
				continue
			}
			total += i
		}
		return a + c + extra + row[1] + 7 + 1 + total
	})
}

func TestCPPFrontendDestructuringScopeAndCopies(t *testing.T) {
	source := `function Evaluate(x:int64):int64{
 let original=[[x,x+1],[x+2,x+3]];let [a,b]=original;[a,b]=[b,a];a[0]+=5;
 let total=0;for(const row of original){const [first,second,]=row;total+=first+second;}
 let same=0;[same,same]=[x,x+1];let outer=x;{let [outer]=[x+7];total+=outer;}
 let i:int64=0;while(i<2){let [a,b]=[i,x];total+=a+b;i++;}
 return total+original[0][0]+a[0]+b[0]+same+outer;
 }function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		original := [2][2]int64{{x, x + 1}, {x + 2, x + 3}}
		a, b := original[0], original[1]
		a, b = b, a
		a[0] += 5
		var total int64
		for _, row := range original {
			first, second := row[0], row[1]
			total += first + second
		}
		same := x + 1
		outer := x
		{
			outer := x + 7
			total += outer
		}
		for i := int64(0); i < 2; i++ {
			a, b := i, x
			total += a + b
		}
		return total + original[0][0] + a[0] + b[0] + same + outer
	})
}

func TestCPPFrontendDestructuringSingleEvaluation(t *testing.T) {
	frontend := buildFrontend(t)
	out, diagnostic, err := invoke(t, frontend, `function Values():[2]int64{return [1,2];}function result():int64{let [a,b]=Values();return a+b;}`)
	if err != nil {
		t.Fatalf("%v %s", err, diagnostic)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Values" {
			symbol = f.Symbol
		}
	}
	if symbol == "" || strings.Count(string(out), `"target":"`+symbol+`"`) != 1 || strings.Contains(string(out), "array-pattern") {
		t.Fatal("destructuring did not lower to one checked source evaluation")
	}
}

func TestCPPFrontendDestructuringRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let [a,b]=[1];`, `let [a,,]=[1];`, `const []=1;`, `let [a]=true;`,
		`let [a,a]=[1,2];`, `let a=0;let [a]=[1];`, `let [a,b]=[a,1];`,
		`let a=9;{let [a]=[a];}`, `const [a]=[1];a=2;`,
		`const [row]=[[1]];row[0]=2;`, `let [a]:[1]int8=[128];`,
		`[a]=[1];`, `const a=1;[a]=[2];`, `let a=false;[a]=["bad"];`,
		`let [[a]]=[1];`, `let [a=1]=[2];`, `let [...a,b]=[1];`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid destructuring accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendDestructuringTraps(t *testing.T) {
	for _, body := range []string{`const [a]=[int64(1),Crash()];`, `const []=[Crash()];`, `let a:int64=0;[a]=[Crash()];`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{`+body+`return 0;}`)
		})
	}
}
