package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

const nativeEnumLayoutSource = `type E=CppEnum<"native_enums.hpp","enum_fixture::U8",uint8>;function result():int64{return sizeOf<E>()+alignOf<E>()+40;}`

func TestCPPFrontendNativeEnumsLayoutOnly(t *testing.T) {
	nativeEnumCatalog(t)
	// No native import or enum-valued expression supplies hosted metadata here.
	b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp", Executable: true}, bytes.NewBufferString(nativeEnumLayoutSource))
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, b, "", "42\n", []string{"O2", "asan", "valgrind"}, "-Itestdata")
}
