package cppbindings

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

func TestNativeClassTemplatePrelude(t *testing.T) {
	for _, x := range []struct {
		args []kir.ForeignTemplateArgument
		want string
	}{
		{nil, `CppObject<"owner.hpp","api::Cell",[]>`},
		{[]kir.ForeignTemplateArgument{{Kind: "type", Type: kir.ArrayType(2, kir.TypeString)}, {Kind: "constant", Type: kir.TypeU64, Value: "18446744073709551615"}, {Kind: "constant", Type: kir.TypeBool, Value: "false"}}, `CppObject<"owner.hpp","api::Cell",[string[2],CppValue<uint64,18446744073709551615>,CppValue<boolean,false>]>`},
	} {
		got, err := sourceType(kir.NativeObjectTemplateType("owner.hpp", "api::Cell", x.args))
		if err != nil || got != x.want {
			t.Fatal(got, err, x.want)
		}
	}
}
