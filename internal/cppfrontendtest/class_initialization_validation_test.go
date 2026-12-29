package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorBranchRejections = []string{
	`if(n>0){this.x=n;}`,
	`if(n>0){this.x=n;}else{this.y=n;}`,
	`if(n>0){this.x=n;this.y=n;}else{this.x=n;}`,
	`if(n>0){this.x=this.y;this.x=n+1;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.y=this.x;this.x=n;}else{this.x=n;this.y=n;}`,
	`if(this.x>0){this.x=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x+=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x=v;const v=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x=n;return;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x="x";this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x=n;this.missing=n;}else{this.x=n;this.missing=n;}`,
	`if(n>0){if(n>1){this.x=n;this.y=n;}}else{this.x=n;this.y=n;}`,
	`while(n>0){if(n>1){this.x=n;this.y=n;}else{this.x=n;this.y=n;}n--;}`,
	`if(n>0){this.x=n;this.y=n;}else{this.y=n;this.x=missing;}`,
	`{this.y=this.x;this.x=n;}`,
	`if(n>0){this.x=n;this.y=n;}else{this.x=n;this.y=this.Read();}`,
}

func constructorBranchInvalidSource(body string) string {
	return `class A{x:int64;y:int64;constructor(n:int64){` + body + `}Read():int64{return this.x+this.y;}}function result():int64{return 0;}`
}

func TestCPPFrontendClassInitializationRejections(t *testing.T) {
	for i, body := range constructorBranchRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), constructorBranchInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid initialization must exit normally with a diagnostic: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassInitializationCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorBranchesSource}}
	for _, body := range constructorBranchRejections {
		cases = append(cases, compilerMemoryCase{source: constructorBranchInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
