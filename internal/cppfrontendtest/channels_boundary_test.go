package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendChannelsWorkerBoundary(t *testing.T) {
	catalog := writeOutCatalog(t, []outBinding{{Name: "Native", Parameters: []kir.Value{{Name: "n", Type: kir.TypeI64}}, Result: kir.TypeI64, Contract: kir.ForeignCPP{Header: "channel_boundary.hpp", Symbol: "native_work", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "A scalar native contract does not establish thread safety."}}})
	for _, body := range []string{
		`function Worker(c:Channel<int64>):int64{const r=channelReceive(c);return Native(r.value);}`,
		`function Hidden(n:int64):int64{return Native(n);}function Worker(c:Channel<int64>):int64{return Hidden(1);}`,
		`function Worker(c:Channel<int64>):int64{const box=sharedBox(1);return sharedRead(box).value;}`,
		`function Worker(c:Channel<int64>):int64{const child=startTask(Worker,c);return taskJoin(child).value;}`,
	} {
		source := `import cpp {Native} from "output";` + body + `function result():int64{const c=new Channel<int64>(1);const t=startTask(Worker,c);channelClose(c);return taskJoin(t).value;}`
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", CPPBindings: catalog}, strings.NewReader(source))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "task worker") {
			t.Fatalf("unverified worker graph accepted or wrong rejection: %v %s", err, out)
		}
	}
}
