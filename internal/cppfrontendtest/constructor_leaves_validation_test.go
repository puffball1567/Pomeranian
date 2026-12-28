package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorLeafRejections = []string{
	`if(n>0){const v=this.y;this.x=v;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const v=this;this.x=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const v=this.Read();this.x=v;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){this.x=n;this.y=this.x;}else{this.y=this.x;this.x=n;}`,
	`if(n>0){const v=n;v+=1;this.x=v;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){let v=n;const v=n+1;this.x=v;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const v=v+1;this.x=v;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){n+=1;this.x=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`let outer=n;if(n>0){outer+=1;this.x=outer;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const v=outer;this.x=v;this.y=n;}else{this.x=n;this.y=n;}let outer=n;`,
	`if(n>0){let v=n;const f=():int64=>v;this.x=f();this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const f=():int64=>n;this.x=f();this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const this=1;this.x=n;this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){let rows=[n];rows[0]="bad";this.x=rows[0];this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){let v=n;while(v>0){this.x=v;v--;}this.y=n;}else{this.x=n;this.y=n;}`,
	`if(n>0){const v=n;this.x=v;this.y=n;}else{const v=n;this.x=v;}`,
	`if(n>0){const v=n;this.x=v;this.y=n;}else{this.x=n;this.y=n;}return;this.x=1;`,
}

func TestCPPFrontendConstructorLeavesRejections(t *testing.T) {
	for i, body := range constructorLeafRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), constructorBranchInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid leaf must exit normally with a diagnostic: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendConstructorLeavesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorLeavesSource}}
	for _, body := range constructorLeafRejections {
		cases = append(cases, compilerMemoryCase{source: constructorBranchInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
