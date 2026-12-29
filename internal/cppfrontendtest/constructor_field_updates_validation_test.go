package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorFieldUpdateRejections = []string{
	`if(n>0){this.x++;this.y=n;}`,
	`if(n>0){this.x++;}else{this.y=n;}`,
	`if(n>0){this.x++;this.y+=n;}else{this.y=n;}`,
	`if(n>0){this.x="bad";this.y=n;}else{this.y=n;}`,
	`if(n>0){this.x++;this.y=this.y+1;}else{this.y=n;}`,
	`if(n>0){this.x++;this.Read();this.y=n;}else{this.y=n;}`,
	`if(n>0){this.x++;while(n>0){this.y=n;break;}}else{this.y=n;}`,
	`if(n>0){this.x++;if(n>1){this.y=n;}}else{this.y=n;}`,
	`if(n>0){this.x++;this.y=n;const read=():int64=>this.x;this.y=read();}else{this.y=n;}`,
	`if(n>0){this.x++;const read=():int64=>n;this.y=read();}else{this.y=n;}`,
	`const outer=4;if(n>0){this.x++;outer++;this.y=n;}else{this.y=n;}`,
	`let outer=4;if(n>0){this.x++;outer++;this.y=n;}else{this.y=n;}`,
	`if(n>0){this.x++;const local=later;const later=n;this.y=local;}else{this.y=n;}`,
	`if(n>0){this.x++;const this=n;this.y=n;}else{this.y=n;}`,
	`if(n>0){this.x++;this.missing=n;this.y=n;}else{this.y=n;}`,
	`if(n>0){this.x++;this.y[0]=n;}else{this.y=n;}`,
	`if(n>0){this.x++;this.y=n;return 1;}else{this.y=n;}`,
	`if(n>0){this.x++;break;this.y=n;}else{this.y=n;}`,
}

func constructorFieldUpdateInvalidSource(body string) string {
	return `class A{x:int64=7;y:int64;constructor(n:int64){` + body + `}Read():int64{return this.x+this.y;}}function result():int64{return 0;}`
}

func TestCPPFrontendConstructorFieldUpdatesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, body := range constructorFieldUpdateRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, constructorFieldUpdateInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid mixed-field group must exit normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendConstructorFieldUpdatesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorFieldUpdatesSource}, {source: constructorFieldUpdatesFormerSource}}
	for _, body := range constructorFieldUpdateRejections {
		cases = append(cases, compilerMemoryCase{source: constructorFieldUpdateInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
