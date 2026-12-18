package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTasksNativeWorkerBoundary(t *testing.T) {
	catalog := writeOutCatalog(t, []outBinding{{Name: "Native", Parameters: []kir.Value{{Name: "n", Type: kir.TypeI64}}, Result: kir.TypeI64,
		Contract: kir.ForeignCPP{Header: "task_boundary.hpp", Symbol: "native_work", Effects: "pure", NoThrow: true, Safety: "trusted", TrustReason: "A catalog scalar contract is not a task-worker concurrency proof."}}})
	for _, body := range []string{
		`function Work(n:int64):int64{return Native(n);}`,
		`function Hidden(n:int64):int64{return Native(n);}function Work(n:int64):int64{if(n<0){return Hidden(n);}return n;}`,
	} {
		source := `import cpp {Native} from "output";` + body + `function result():int64{const t=startTask(Work,1);return taskJoin(t).value;}`
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", CPPBindings: catalog}, strings.NewReader(source))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "task worker") {
			t.Fatalf("trusted native operation leaked into worker closure: %v %s", err, out)
		}
	}
}
