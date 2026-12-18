package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGuardedCalls(t *testing.T) {
	if !t.Run("Transport", testGuardedCallsTransport) || !t.Run("Rejections", testGuardedCallsRejections) || !t.Run("Modules", testGuardedCallsModules) {
		return
	}
	ok := t.Run("Differential", testGuardedCallsDifferential)
	ok = t.Run("OwnershipAndErrors", testGuardedCallsOwnership) && ok
	ok = t.Run("Library", testGuardedCallsLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testGuardedCallsCompilerMemory)
	}
}

func testGuardedCallsTransport(t *testing.T) {
	for _, source := range []string{guardedCallsSource(), guardedCallsOwnershipSource} {
		m := floatingClassificationModule(t, source)
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		m, err = kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]string{
		{`a?Hit(1):Hit(2);`, `if(a){Hit(1);}else{Hit(2);}`},
		{`a&&Hit(1);`, `if(a){Hit(1);}`},
		{`a||Hit(1);`, `if(a){}else{Hit(1);}`},
		{`a?(b&&Hit(1)):(b?Hit(2):Text(3));`, `if(a){if(b){Hit(1);}}else{if(b){Hit(2);}else{Text(3);}}`},
		{`a&&Condition(b,1)&&Hit(2);`, `if(a&&Condition(b,1)){Hit(2);}`},
		{`const zero=0;const flags=[a,b];flags[((i:int64):int64=>i+zero)(0)]?Hit(1):Hit(2);`, `const zero=0;const flags=[a,b];if(flags[((i:int64):int64=>i+zero)(0)]){Hit(1);}else{Hit(2);}`},
		{`const action=(flag:boolean):void=>flag?Hit(1):Text(2);action(a);`, `const action=(flag:boolean):void=>{if(flag){Hit(1);}else{Text(2);}};action(a);`},
	} {
		var encoded [2][]byte
		for i, body := range pair {
			source := guardedCallsCore + `function Test(a:boolean,b:boolean):void{` + body + `}function result():int64{return 0;}`
			m := floatingClassificationModule(t, source)
			data, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			encoded[i] = data
		}
		if !bytes.Equal(encoded[0], encoded[1]) {
			t.Fatal("conditional-call sugar differs from explicit if KIR", pair[0])
		}
	}
	data, diag, err := invokeLibrary(t, buildFrontend(t), guardedCallsLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "guard_api"); err != nil {
		t.Fatal(err)
	}
}

func testGuardedCallsDifferential(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, guardedCallsSource())
	var harness strings.Builder
	harness.WriteString("\n#include <iostream>\nint main(){std::int64_t x;bool a,b;while(std::cin>>x>>a>>b){")
	for _, name := range []string{"Ternary", "Logical", "Nested", "Chain", "Arrows", "Prefixes", "Actions", "Newlines"} {
		fmt.Fprintf(&harness, "std::cout<<%s(x,a,b)<<' ';", symbols[name])
	}
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "std::cout<<%s(static_cast<std::uint64_t>(x),a)<<' ';", symbols["Generic"+f.name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := guardedCallInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.x, boolDigit(row.a), boolDigit(row.b))
		for _, trace := range guardedCallExpected(row) {
			fmt.Fprintf(&want, "%d ", trace)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct input tuples × eight control/callback contexts and twelve concrete generic payload families; exact once-only/lazy call traces", len(rows))
}
