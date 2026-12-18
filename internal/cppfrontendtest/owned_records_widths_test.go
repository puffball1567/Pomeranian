package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendOwnedRecordsPayloadWidths(t *testing.T) {
	source := `function result():int64{const r:{a:Box<int8>,b:Box<uint8>,c:Box<int16>,d:Box<uint16>,e:Box<int32>,f:Box<uint32>,g:Box<int64>,h:Box<uint64>,i:Box<boolean>}={a:box(-128),b:box(255),c:box(-32768),d:box(65535),e:box(-2147483648),f:box(4294967295),g:box(19),h:box(18446744073709551615),i:box(true)};const flag=boxRead(r.i);return int64(boxRead(r.a))+int64(boxRead(r.b))+int64(boxRead(r.c))+int64(boxRead(r.d))+int64(boxRead(r.e))+int64(boxRead(r.f))+boxRead(r.g)+int64(boxRead(r.h))+(flag?17:0);}`
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir"}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	a, b, c, d := int8(-128), uint8(255), int16(-32768), uint16(65535)
	e, f, g, h := int32(-2147483648), uint32(4294967295), int64(19), uint64(18446744073709551615)
	want := int64(a) + int64(b) + int64(c) + int64(d) + int64(e) + int64(f) + g + int64(h) + 17
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
