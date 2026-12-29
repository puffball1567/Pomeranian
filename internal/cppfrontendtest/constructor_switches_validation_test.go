package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

var constructorSwitchRejections = []string{
	`switch(n){case 0:{this.x=n;this.y=n;}break;}`,
	`switch(n){case 0:{this.x=n;this.y=n;}break;default:{this.x=n;}}`,
	`switch(n){case 0:{this.x=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{this.x=n;}default:{this.y=this.x;}}`,
	`switch(this.x){default:{this.x=n;this.y=n;}}`,
	`switch(n){case this.x:{this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{this.x+=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{this.x=n;this.y="bad";}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{const read=():int64=>n;this.x=read();this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`let outer=4;switch(n){case 0:{outer++;this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{const v=later;const later=n;this.x=v;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:let v=n;this.x=v;this.y=n;break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{const this=n;this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{this.x=n;this.y=n;}break;case 0x0:{this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){default:{this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case "bad":{this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{if(n==0){break;}this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{this.x=n;this.y=n;}break;this.x=n;default:{this.x=n;this.y=n;}}`,
	`switch(n){case 0:{this.x=n;this.y=n;return;}default:{this.x=n;this.y=n;}break;}`,
	`switch(n){case 0:{this.x=n;this.y=n;continue;}default:{this.x=n;this.y=n;}}`,
}

func constructorSwitchInvalidSource(body string) string { return constructorBranchInvalidSource(body) }

func TestCPPFrontendConstructorSwitchesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, body := range constructorSwitchRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, constructorSwitchInvalidSource(body))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid switch initialization must reject normally: %v %s", err, diagnostic)
			}
		})
	}
}

func constructorSwitchExpansionBody(depth int) string {
	body := `this.x=n;this.y=n;`
	for i := 0; i < depth; i++ {
		body = `switch(n){case 0:default:{` + body + `}}`
	}
	return body
}

func constructorSwitchLimitBodies() (valid, invalid []string) {
	var accepted, oversized strings.Builder
	accepted.WriteString("switch(n){")
	for i := 0; i < 63; i++ {
		fmt.Fprintf(&accepted, "case %d:{this.x=n;this.y=n;}break;", i)
	}
	accepted.WriteString("default:{this.x=n;this.y=n;}}")
	oversized.WriteString("switch(n){")
	for i := 0; i < 64; i++ {
		fmt.Fprintf(&oversized, "case %d:{this.x=n;this.y=n;}break;", i)
	}
	oversized.WriteString("default:{this.x=n;this.y=n;}}")
	return []string{accepted.String(), constructorSwitchExpansionBody(3)}, []string{
		oversized.String(),
		`switch(n){case 0:{` + strings.Repeat("n;", 4097) + `this.x=n;this.y=n;}break;default:{this.x=n;this.y=n;}}`,
		constructorSwitchExpansionBody(14),
	}
}

func TestCPPFrontendConstructorSwitchesLimits(t *testing.T) {
	frontend := buildFrontend(t)
	valid, invalid := constructorSwitchLimitBodies()
	for _, body := range valid {
		if _, diag, err := invoke(t, frontend, constructorSwitchInvalidSource(body)); err != nil {
			t.Fatalf("bounded case expansion rejected: %v %s", err, diag)
		}
	}
	for _, body := range invalid {
		out, diag, err := invoke(t, frontend, constructorSwitchInvalidSource(body))
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("oversized initialization must reject normally: %v %s", err, diag)
		}
	}
}

func TestCPPFrontendConstructorSwitchesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorSwitchesSource}}
	for _, body := range constructorSwitchRejections {
		cases = append(cases, compilerMemoryCase{source: constructorSwitchInvalidSource(body), reject: true})
	}
	valid, invalid := constructorSwitchLimitBodies()
	for _, body := range valid {
		cases = append(cases, compilerMemoryCase{source: constructorSwitchInvalidSource(body)})
	}
	for _, body := range invalid {
		cases = append(cases, compilerMemoryCase{source: constructorSwitchInvalidSource(body), reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
