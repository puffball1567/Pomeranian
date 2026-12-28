package cppfrontendtest

import (
	"context"
	"math"
	"math/big"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendTemplateLiteralRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, expression := range []string{
		"§unterminated", "§${1", "§${}§", "§${/*empty*/}§", "§${1 2}§", "§${1;2}§",
		"§\\q§", "§\\xGG§", "§\\x0§", "§\\", "§${1/*unclosed}§",
		"§${[1,2]}§", "§${{value:1}}§", "§${(x:int64):int64=>x}§", "§${null}§", "§${Missing}§",
		"\"\\$\"", "\"\\§\"",
	} {
		source := templateSource("function result():int64{const s=" + expression + ";return len(s);}")
		out, diagnostic, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid template must be rejected with a diagnostic: %q (%v %s)", expression, err, diagnostic)
		}
	}
	maximum := strconv.FormatUint(math.MaxUint64, 10)
	overflow := new(big.Int).SetUint64(math.MaxUint64)
	overflow.Add(overflow, big.NewInt(1))
	for _, test := range []struct{ name, source, diagnostic string }{
		{"void interpolation", "function Ignore():void{}function result():int64{return len(§${Ignore()}§);}", "void call cannot be used"},
		{"integer overflow", "function result():int64{return len(§${" + overflow.String() + "}§);}", "integer literal exceeds uint64 magnitude"},
		{"tagged template", "function Tag():int64{return 1;}function result():int64{const s=Tag§hello§;return len(s);}", "expected ';'"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, templateSource(test.source))
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, test.diagnostic) {
				t.Fatalf("expected %q, got %v %s", test.diagnostic, err, diagnostic)
			}
		})
	}
	t.Run("maximum uint64", func(t *testing.T) {
		source := templateSource("function Evaluate(x:int64):string{return §${" + maximum + "}§;}function result():int64{return len(Evaluate(0));}")
		checkTemplateOutput(t, source, func(int64) string { return maximum }, false)
	})
	for _, source := range []string{
		"const SIZE:int64=§1§;function result():int64{return 0;}",
		"function result():string{return §text§;}",
		"function result():int64{const s=§${x}§;const x=1;return len(s);}",
	} {
		if out, diagnostic, err := invoke(t, frontend, templateSource(source)); err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatal("invalid template context accepted")
		}
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}
	if _, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(templateSource("function result():int64{return len(§text§);}"))); err == nil {
		t.Fatal("hosted template accepted in freestanding profile")
	}
}

func TestCPPFrontendTemplateLiteralLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, count := range []int{32, 33} {
		expression := strings.Repeat("§${", count) + "1" + strings.Repeat("}§", count)
		out, _, err := invoke(t, frontend, templateSource("function result():int64{return len("+expression+");}"))
		if (err == nil) != (count == 32) || (err != nil && len(out) != 0) {
			t.Fatalf("template nesting %d: %v", count, err)
		}
	}
	for _, text := range []string{strings.Repeat("a", 65537), strings.Repeat("${1}", 128)} {
		out, diagnostic, err := invoke(t, frontend, "function result():int64{return len(`"+text+"`);}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatal("oversized template accepted")
		}
	}
}

func TestCPPFrontendTemplateLiteralCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{templateSource(templateLiteralFixture), false},
		{templateSource("function result():int64{return len(§${§unfinished§);}"), true},
		{templateSource("function result():int64{return len(§large ${[1,2,3]}§);}"), true},
		{templateSource("function result():int64{return len(§${Unknown()}§);}"), true},
	})
}
