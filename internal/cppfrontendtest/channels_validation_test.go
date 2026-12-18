package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os/exec"
	"strings"
	"testing"
)

func channelTypeRejections() []string {
	var sources []string
	for _, body := range []string{
		`const c=new Channel<int64>();return 0;`,
		`const c=new Channel<int64>(1,2);return 0;`,
		`const c=new Channel<int64>(true);return 0;`,
		`const c=new Channel<int64>(uint64(2));return 0;`,
		`const c=new Channel<string>(1);return 0;`,
		`const c:Channel<Channel<int64> > = null;return 0;`,
		`const c:Channel<Box<int64> > = null;return 0;`,
		`channelReceive();return 0;`, `channelReceive(1);return 0;`,
		`channelClose(1);return 0;`, `channelHas(1);return 0;`,
		`const c=new Channel<int64>(1);channelSend(c,true);return 0;`,
		`const c=new Channel<int64>(1);channelSend(c);return 0;`,
		`const c=new Channel<int64>(1);channelSend(c,1,2);return 0;`,
		`const c=new Channel<int64>(1);const a=[c];return 0;`,
		`const c=new Channel<int64>(1);const a={c};return 0;`,
		`const c=new Channel<int64>(1);const f=():boolean=>channelHas(c);return f()?1:0;`,
		`const c=new Channel<int64>(1);return c==null?1:0;`,
		`const c=new Channel<int64>(1);c=null;return 0;`,
	} {
		sources = append(sources, `function result():int64{`+body+`}`)
	}
	return sources
}

func TestCPPFrontendChannelsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range channelTypeRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
	for _, source := range []string{
		`export function Read(c:Channel<int64>):boolean{return channelHas(c);}`,
		`export function Make():Channel<int64>{return new Channel<int64>(1);}`,
		`export c function Read(c:Channel<int64>):boolean{return channelHas(c);}`,
		`export function Read(f:(c:Channel<int64>)=>boolean):boolean{return false;}`,
	} {
		if out, diag, err := invokeLibrary(t, frontend, source); err == nil || len(out) != 0 || diag == "" {
			t.Fatal("public channel ABI accepted", err, diag)
		}
	}
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(channelSource)); err == nil || len(out) != 0 {
		t.Fatal("channel accepted in freestanding profile")
	}
	source := `function id<T>(value:T):T{return value;}function result():int64{const c=new Channel<int64>(1);const d=id(c);return 0;}`
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(source)); err == nil || len(out) != 0 {
		t.Fatal("generic channel accepted")
	}
}

func TestCPPFrontendChannelsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{channelSource, false}, {channelCloseSource, false}}
	for _, source := range channelTypeRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected frontend cases under compiler memory checks", len(cases))
}
