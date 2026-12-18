package sourcecli

import (
	"bytes"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBoundedBoxCapacityFlag(t *testing.T) {
	for _, name := range []string{"pomec", "pomeranian", "hakuryu", "kir-source"} {
		for _, n := range []string{"-1", "-2", "4097"} {
			var out, diag bytes.Buffer
			err := Run(name, []string{"-frontend", "unused", "-box-slots", n}, strings.NewReader(""), &out, &diag)
			if err == nil || out.Len() != 0 || !strings.Contains(err.Error(), "box-slots") {
				t.Fatalf("invalid capacity %s: %v", n, err)
			}
		}
		frontend := filepath.Join(t.TempDir(), "frontend")
		script := `#!/bin/sh
echo '{"version":2,"name":"profile","entry":"result","functions":[{"name":"result","symbol":"result","result":"i64","exportC":true,"body":[{"op":"return","value":{"op":"constant","type":"i64","value":"0"}}]}]}'
`
		if err := os.WriteFile(frontend, []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		checker := filepath.Join(t.TempDir(), "checker")
		// The option test supplies a passing report and the static-control
		// findings. The public native matrix uses the real checker.
		const reports = `#!/bin/sh
findings='[]'
status=0
case "$2" in
  */koichiro-positive.cpp)
    findings='[{"code":"DOUBLE_FREE"},{"code":"UNVALIDATED_INDEX"},{"code":"USE_OF_UNINITIALIZED"},{"code":"UNUSED_MUST_USE"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateMinimum\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateOrder\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateStrictOrder\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateMaintained\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateRelationStart\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateFreshMinimum\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateNarrowMinimum\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateWideUnsigned\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateEqualLeft\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateEqualRight\u0027"},{"code":"INVARIANT_NOT_MAINTAINED","message":"\u0027gateDefaultMinimum\u0027"}]'
    status=1 ;;
esac
printf '{"version":1,"tool":"koichiro","findings":%s,"coverage":{"red":0,"unsafeVouches":[]},"scope":[{"file":"%s","functions":1,"axes":{"ownership":{"mode":"file","checked":1},"bounds":{"mode":"file","checked":1},"initialisation":{"mode":"file","checked":1}}}]}\n' "$findings" "$2"
exit "$status"
`
		if err := os.WriteFile(checker, []byte(reports), 0700); err != nil {
			t.Fatal(err)
		}
		for _, n := range []string{"0", "3", "4096"} {
			var out, diag bytes.Buffer
			err := Run(name, []string{"-frontend", frontend, "-koichiro", checker, "-emit", "kir", "-box-slots", n}, strings.NewReader("function result():int64{return 0;}"), &out, &diag)
			m, decodeErr := kir.Decode(out.Bytes())
			if err != nil || decodeErr != nil || m.BoxSlots == nil || strconv.FormatUint(uint64(*m.BoxSlots), 10) != n {
				t.Fatalf("capacity %s did not reach output: %v %s", n, err, out.String())
			}
		}
	}
}
