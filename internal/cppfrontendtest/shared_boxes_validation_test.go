package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os/exec"
	"strings"
	"testing"
)

func sharedBoxRejections() []struct{ source, diagnostic string } {
	var cases []struct{ source, diagnostic string }
	for _, c := range []struct{ body, diagnostic string }{
		{`sharedBox();return 0;`, "incorrect argument count"},
		{`sharedBox(1,2);return 0;`, "incorrect argument count"},
		{`sharedBox("text");return 0;`, "SharedBox/WeakBox requires a concrete"},
		{`let p:SharedBox<SharedBox<int64> > = null;return 0;`, "SharedBox/WeakBox requires a concrete"},
		{`weakBox(sharedBox(1));return 0;`, "SharedBox variable"},
		{`weakBox(1);return 0;`, "SharedBox variable"},
		{`let p=sharedBox(1);weakRead(p);return 0;`, "matching handle type"},
		{`let p=sharedBox(1);const w=weakBox(p);sharedRead(w);return 0;`, "matching handle type"},
		{`let p=sharedBox(1);const q:SharedBox<uint8> = sharedBox(1);sharedEqual(p,q);return 0;`, "matching handle types"},
		{`let p=sharedBox(1);const q=p;const same=p==q;return 0;`, "sharedEqual/weakEqual"},
		{`const p=sharedBox(1);p=null;return 0;`, "assignment to const"},
		{`let p:{value:SharedBox<int64>}={value:sharedBox(1)};return 0;`, "shared/weak aggregate storage"},
		{`let p:[1]SharedBox<int64> = [sharedBox(1)];return 0;`, "concrete or generic value leaf"},
		{`let p:Array<SharedBox<int64> > = [];return 0;`, "Array requires"},
		{`let p=sharedBox(1);sharedWrite(p,2);return 0;`, "unknown function"},
		{`let p:WeakBox<int64> = null;const same=p==null;return 0;`, "null comparison requires"},
	} {
		cases = append(cases, struct{ source, diagnostic string }{`function result():int64{` + c.body + `}`, c.diagnostic})
	}
	cases = append(cases,
		struct{ source, diagnostic string }{`function id<T>(p:T):T{return p;}function result():int64{const p=id(sharedBox(1));return 0;}`, "shared/weak generic specialization"},
		struct{ source, diagnostic string }{`function id(p:SharedBox<int64>):SharedBox<int64>{return p;}function result():int64{const f=id;return 0;}`, "shared/weak function values"},
		struct{ source, diagnostic string }{`function result():int64{const p=sharedBox(1);const f=():int64=>sharedRead(p).value;return f();}`, "shared/weak captures"},
	)
	return cases
}

func TestCPPFrontendSharedBoxesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, c := range sharedBoxRejections() {
		out, diag, err := invoke(t, frontend, c.source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diag, c.diagnostic) {
			t.Fatalf("case %d accepted, crashed or wrong diagnostic: %v %s; need %q", i, err, diag, c.diagnostic)
		}
	}
	for _, source := range []string{
		`export function expose():SharedBox<int64>{return sharedBox(1);}`,
		`export function expose(p:WeakBox<int64>):int64{return weakRead(p).value;}`,
		`export c function expose(p:SharedBox<int64>):int64{return sharedRead(p).value;}`,
	} {
		out, diag, err := invokeLibrary(t, frontend, source)
		want := "public library"
		if strings.HasPrefix(source, "export c ") {
			want = "C ABI export parameter"
		}
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diag, want) {
			t.Fatal("undefined public shared ABI", err, diag)
		}
	}
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(sharedBoxSource)); err == nil || len(out) != 0 {
		t.Fatal("shared heap profile accepted as freestanding")
	}
}

func TestCPPFrontendSharedBoxesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{sharedBoxSource, false}, {`function result():int64{let p:SharedBox<boolean> = null;const w=weakBox(p);return weakRead(w).ok?1:0;}`, false}}
	for _, c := range sharedBoxRejections() {
		cases = append(cases, compilerMemoryCase{c.source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected source cases preserve output and normal rejection under compiler memory checks", len(cases))
}
