package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorContinuationRejections = []string{
	`if(n<0){this.x=n;this.y=n;return;}else{this.x=n;}`,
	`if(n>=0){this.y=n;}else{this.x=n;this.y=n;return;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{this.x=this.y;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{const hidden=n;this.x=hidden;this.y=n;}this.x=hidden;`,
	`const outer=7;if(n<0){this.x=n;this.y=n;return;}else{const seed=outer;const outer=n;this.x=seed;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{const seed=n;seed++;this.x=seed;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{const this=n;this.x=n;this.y=n;}`,
	`let outer=0;if(n<0){this.x=n;this.y=n;return;}else{outer+=n;this.x=outer;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{this.x="bad";this.y=n;}`,
	`if(this.x<0){this.x=n;this.y=n;return;}else{this.x=n;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return 1;}else{this.x=n;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;break;}else{this.x=n;this.y=n;}`,
	`if(n>=0){this.x=n;this.y=n;}else{this.x=n;this.y=n;continue;}`,
	`if([n]){this.x=n;this.y=n;}else{this.x=n;this.y=n;return;}`,
	`if(n<0){this.x=n;this.y=n;return;this.x=3;}else{this.x=n;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{this.x=n;this.missing=n;this.y=n;}`,
	`if(n<0){this.x=n;return;}else{this.x=n;this.y=n;}`,
	`if(n<0){this.x=n;this.y=n;return;}else{while(n>0){this.x=n;n--;}this.y=n;}`,
}

func TestCPPFrontendConstructorContinuationsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, body := range constructorContinuationRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, constructorBranchInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid continuation must exit normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendConstructorContinuationsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorContinuationsSource}}
	for _, body := range constructorContinuationRejections {
		cases = append(cases, compilerMemoryCase{source: constructorBranchInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
