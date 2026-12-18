package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const freestandingCallsSource = `function Leaf(x:int64):int64{return x*3+1;}
function Middle(x:int64):int64{return Leaf(x)+2;}
function Evaluate(x:int64):int64{return Middle(x)-5;}
function result():int64{return Evaluate(42);}`

func TestCPPFrontendFreestandingCallDepth(t *testing.T) {
	frontend := buildFrontend(t)
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxCallDepth: 3}
	if out, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingCallsSource)); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "source call depth 4") {
		t.Fatalf("over-depth source accepted: %v", err)
	}
	for _, source := range []string{
		`function Recur(n:int64):int64{if(n<=0){return 0;}return Recur(n-1);}function result():int64{return Recur(3);}`,
		`function Left(n:int64):int64{if(n<=0){return 0;}return Right(n-1);}function Right(n:int64):int64{if(n<=0){return 0;}return Left(n-1);}function result():int64{return Left(3);}`,
	} {
		options.FreestandingMaxCallDepth = 8
		if out, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(source)); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "recursive") {
			t.Fatalf("recursive source accepted: %v", err)
		}
	}
	options.FreestandingMaxCallDepth = 4
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingCallsSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_2", func(x int64) int64 {
		leaf := func(x int64) int64 { return x*3 + 1 }
		middle := func(x int64) int64 { return leaf(x) + 2 }
		return middle(x) - 5
	})
}
