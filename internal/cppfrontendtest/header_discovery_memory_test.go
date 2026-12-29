package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendHeaderDiscoveryCompilerMemory(t *testing.T) {
	file, err := os.Open(discoverHeaderCatalog(t))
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
	path := filepath.Join(t.TempDir(), "imports.prelude")
	if err = os.WriteFile(path, prelude, 0600); err != nil {
		t.Fatal(err)
	}
	cases := []compilerMemoryCase{
		{headerDiscoverySource, false},
		{`import cpp {Missing} from "discovered";function result():int64{return 0;}`, true},
		{`import cpp {Mix} from "discovered";function result():int64{return int64(Mix("incompatible",1));}`, true},
		{`import cpp {Mix} from "discovered";function result():int64{return int64(Mix(1));}`, true},
	}
	checkFrontendCompilerMemoryMode(t, cases, false, "--cpp-prelude", path)
	t.Log("four discovered-prelude success/rejection inputs: instrumented compiler output and diagnostics equal ordinary baseline")
}
