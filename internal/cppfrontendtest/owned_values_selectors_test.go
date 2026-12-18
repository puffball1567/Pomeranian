package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedArraySelectorSource = `function result():int64{let xs:[2][2]int64=[[1,2],[3,4]];xs[0][boxRead(box(1))]=9;return xs[0][1];}`
const ownedMixedSelectorSource = `function result():int64{let r:{rows:[2][2]int64}={rows:[[1,2],[3,4]]};r.rows[0][boxRead(box(1))]=9;return r.rows[0][1];}`

func TestCPPFrontendOwnedValuesSelectorTemporaries(t *testing.T) {
	for i, source := range []string{ownedArraySelectorSource, ownedMixedSelectorSource} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
			if err != nil {
				t.Fatal(err)
			}
			m, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if m.Memory != kir.MemoryHosted {
				t.Fatal("owner used only in a selector must still select hosted memory")
			}
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
			values := [2][2]int64{{1, 2}, {3, 4}}
			index := int64(1)
			values[0][*(&index)] = 9
			checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", values[0][1]), []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
