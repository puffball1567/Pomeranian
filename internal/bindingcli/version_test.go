package bindingcli

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/buildinfo"
	"testing"
)

func TestVersionNeedsNoPlanOrClang(t *testing.T) {
	for _, name := range []string{"pomeranian-bindings", "hakuryu-bindings"} {
		var out, diag bytes.Buffer
		if err := RunNamed(context.Background(), name, []string{"-version"}, &out, &diag); err != nil || out.String() != name+" "+buildinfo.Version+"\n" || diag.Len() != 0 {
			t.Fatal(name, err, out.String(), diag.String())
		}
	}
	for _, args := range [][]string{{"-version", "extra"}, {"-version", "-plan", "missing.json"}} {
		var out bytes.Buffer
		if err := Run(context.Background(), args, &out, &out); err == nil || out.Len() != 0 {
			t.Fatal("mixed version invocation accepted", args, err)
		}
	}
}
