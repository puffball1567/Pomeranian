package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"path/filepath"
	"testing"
)

var classDiscoveryRejections = []string{
	`const c=Create(1);Add(c,2);return 0;`,
	`const c=Create(1);return int64(MutableRead(c));`,
	`let c=Create(1);const moved=c;return int64(Read(c));`,
	`let c=Create(1);const a=[c];return 0;`,
	`let c=Create(1);const a={c};return 0;`,
	`const method=Read;return 0;`,
	`let c=Create(1);const fn=():uint64=>Read(c);return int64(fn());`,
	`let c:Counter;return 0;`,
}

const classDiscoveryImports = `import cpp {Create,Read,MutableRead,Add} from "objects";type Counter=CppObject<"discovered_counter.hpp","discovered_objects::Counter">;`

func TestCPPFrontendClassDiscoveryRejections(t *testing.T) {
	catalog := classDiscoveryCatalog(t)
	for i, body := range classDiscoveryRejections {
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), CPPBindings: catalog, Emit: "cpp"}, bytes.NewBufferString(classDiscoveryImports+`function result():int64{`+body+`}`))
		if err == nil || len(b) != 0 {
			t.Fatal("invalid discovered owner flow accepted", i, err)
		}
	}
}

func TestCPPFrontendClassDiscoveryCompilerMemory(t *testing.T) {
	file, err := os.Open(classDiscoveryCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := cppbindings.Decode(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := catalog.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "classes.prelude")
	if err = os.WriteFile(path, prelude, 0600); err != nil {
		t.Fatal(err)
	}
	cases := []compilerMemoryCase{{classDiscoverySource, false}, {classDiscoveryImports + `function result():int64{return int64(Read(true));}`, true}, {classDiscoveryImports + `function result():int64{Create(1,2);return 0;}`, true}}
	checkFrontendCompilerMemoryMode(t, cases, false, "--cpp-prelude", path)
}
