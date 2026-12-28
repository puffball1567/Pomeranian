package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func handwrittenIdentity[T any](value T) T      { return value }
func handwrittenFirst[T, U any](first T, _ U) T { return first }
func handwrittenChoose[T any](first T, _ T) T   { return first }
func handwrittenAdd[T interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}](left, right T) T {
	return left + right
}

func handwrittenDynamicArrayGenericResult() int64 {
	original := []int64{20, 22}
	copied := oracleIdentityDynamicArray(original)
	extended := oracleAppendDynamicArray(copied, int64(20))
	flags := oracleIdentityDynamicArray([]bool{true, false})
	value, ok := oracleAtDynamicArray(extended, 2)
	fallbackValue, fallbackOK := oracleAtDynamicArray(extended, 9)
	updated, writeOK := oracleWriteDynamicArray(extended, 1, int64(24))
	updatedValue, updatedOK := oracleAtDynamicArray(updated, 1)
	if !fallbackOK {
		fallbackValue = 42
	}
	if len(original) == 2 && len(extended) == 3 && ok && value == 20 && fallbackValue == 42 && writeOK && updatedOK && updatedValue == 24 && original[1] == 22 && flags[0] {
		return 42
	}
	return 0
}

func oracleIdentityDynamicArray[T any](items []T) []T {
	return append([]T(nil), items...)
}

func oracleAppendDynamicArray[T any](items []T, value T) []T {
	result := oracleIdentityDynamicArray(items)
	return append(result, value)
}

func oracleWriteDynamicArray[T any](items []T, index int64, value T) ([]T, bool) {
	result := oracleIdentityDynamicArray(items)
	if index < 0 || index >= int64(len(result)) {
		return result, false
	}
	result[index] = value
	return result, true
}

func oracleAtDynamicArray[T any](items []T, index int64) (T, bool) {
	var zero T
	if index < 0 || index >= int64(len(items)) {
		return zero, false
	}
	return items[index], true
}

func TestCPPFrontendPortableGenericsDifferential(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function identity<T>(value:T):T{return value;}
function first<T,U>(value:T,ignored:U):T{return value;}
function forward<T>(value:T):T{return identity(value);}
function choose<T>(value:T,ignored:T):T{return value;}
function addOne(value:int64):int64{return identity<int64>(value)+1;}
function flip(value:boolean):boolean{return identity<boolean>(!value);}
function result():int64{return first(choose(addOne(40),1),flip(false))+1;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var identity, first, addOne, result string
	for _, fn := range module.Functions {
		switch fn.Name {
		case "identity":
			identity = fn.Symbol
			if len(fn.TypeParameters) != 1 || fn.TypeParameters[0].Name != "T" || fn.TypeParameters[0].Constraint != "any" {
				t.Fatalf("generic declaration was not preserved in KIR: %+v", fn.TypeParameters)
			}
		case "addOne":
			addOne = fn.Symbol
		case "first":
			first = fn.Symbol
			if len(fn.TypeParameters) != 2 || fn.TypeParameters[0].Name != "T" || fn.TypeParameters[1].Name != "U" {
				t.Fatalf("multi-parameter generic declaration was not preserved in KIR: %+v", fn.TypeParameters)
			}
		case "result":
			result = fn.Symbol
		}
	}
	if identity == "" || first == "" || addOne == "" || result == "" || strings.Count(string(data), `"target": "`+identity+`"`) != 3 {
		t.Fatal("generic function or its explicit call sites are missing from KIR")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", result)
	// This test's handwritten Go oracle instantiates the same generic function
	// at int64 and bool; output comparison checks the generated C++ program.
	want := handwrittenFirst[int64, bool](handwrittenChoose[int64](handwrittenIdentity[int64](40)+1, 1), handwrittenIdentity[bool](!false)) + 1
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendPortableGenericsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function marker<T>(value:int64):int64{return value;}function result():int64{return marker(1);}`,
		`function identity<T>(value:T):T{return value;}function result():int64{return identity<int64,boolean>(1);}`,
		`function identity<T>(value:T):T{return value;}function result():int64{return identity<boolean>("wrong");}`,
		`function choose<T>(value:T,ignored:T):T{return value;}function result():int64{return choose(1,true);}`,
		`function choose<T>(value:T,ignored:T):T{return value;}function result():int64{return choose<int64>(1,"wrong");}`,
		`function add<T extends integer>(left:T,right:T):T{return left+right;}function result():int64{return add<boolean>(true,false)?1:0;}`,
		`function add<T extends string>(left:T,right:T):T{return left;}function result():int64{return 0;}`,
		`function signedAdd<T extends signedInteger>(left:T,right:T):T{return left+right;}function result():int64{return signedAdd<uint32>(1,2);}`,
		`function unsignedAdd<T extends unsignedInteger>(left:T,right:T):T{return left+right;}function result():int64{return unsignedAdd<int32>(1,2);}`,
		`function signedAdd<T extends signedInteger>(left:T,right:T):T{return left+right;}function relay<U extends integer>(left:U,right:U):U{return signedAdd(left,right);}function result():int64{return 0;}`,
		`function equal<T>(left:T,right:T):boolean{return left==right;}function result():int64{return equal(true,true)?1:0;}`,
		`function equal<T extends comparable>(left:T,right:T):boolean{return left==right;}function result():int64{const values:Array<int64> = [];return equal(values,values)?1:0;}`,
		`function sum<T extends integer>(left:T,right:T):T{return left+right;}function relay<U extends comparable>(value:U):U{return sum(value,value);}function result():int64{return 0;}`,
		`function first<T,U>(value:T,ignored:U):T{return value;}function result():int64{return first<int64,boolean>(1,"wrong");}`,
		`function identity<T>(value:T):T{return value;}function result():int64{const f:(value:int64)=>boolean=identity;return f(1)?1:0;}`,
		`function first<T>(values:[2]T):T{return values[0];}function result():int64{return first([20,22,33]);}`,
		`function choose<T>(left:[2]T,right:[2]T):T{return left[0];}function result():int64{return choose([1,2],[true,false])?1:0;}`,
		`export function identity<T>(value:T):T{return value;}function result():int64{return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("unsupported generic form accepted: %s: %v", source, err)
		}
	}
}

func TestCPPFrontendGenericDynamicArrayParameters(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function identityItems<T>(items:Array<T>):Array<T>{return items;}
function appendOne<T>(items:Array<T>,value:T):Array<T>{return append(items,value);}
function atOr<T>(items:Array<T>,index:int64,fallback:T):T{const found=arrayRead(items,index);if(found.ok){return found.value;}return fallback;}
function setAt<T>(items:Array<T>,index:int64,value:T):Array<T>{const written=arrayWrite(items,index,value);if(written.ok){return written.value;}return items;}
function result():int64{const original:Array<int64> = [20,22];const copied=identityItems(original);const extended=appendOne(copied,20);const updated=setAt(extended,1,24);const flags:Array<boolean> = [true,false];const copiedFlags=identityItems(flags);if(len(original)==2&&len(extended)==3&&atOr(extended,2,42)==20&&atOr(extended,9,42)==42&&atOr(updated,1,-1)==24&&atOr(original,1,-1)==22&&atOr(copiedFlags,0,false)){return 42;}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", module.Entry)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", fmt.Sprintf("%d\n", handwrittenDynamicArrayGenericResult()), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(module, "generated"); err == nil {
		t.Fatal("owning dynamic-array KIR unexpectedly accepted Go output")
	}
}

func TestCPPFrontendGenericDynamicArrayRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function choose<T>(left:Array<T>,right:Array<T>):Array<T>{return left;}function result():int64{const left:Array<int64> = [1];const right:Array<boolean> = [true];const chosen=choose(left,right);return 0;}`,
		`function identity<T>(items:Array<T>):Array<T>{return items;}function result():int64{const flags:Array<boolean> = [true];const copy=identity<int64>(flags);return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Errorf("unsupported generic dynamic-array form accepted: %s: %v", source, err)
		}
	}
}

func TestCPPFrontendFixedArrayGenericParameters(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function at<T>(values:[2]T,index:int64):T{return values[index];}
function corner<T>(values:[2][2]T):T{return values[1][0];}
function result():int64{const values:[2]int64=[20,22];const matrix:[2][2]int64=[[3,4],[5,6]];if(at(values,1)==22&&corner(matrix)==5&&at<int64>(values,0)==20){return 42;}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", module.Entry)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	goSource, err := kir.EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	assertGeneratedGoMatchesFixedArrayGenericOracle(t, goSource)
}

func TestCPPFrontendPortableIntegerGenerics(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function add<T extends integer>(left:T,right:T):T{return left+right;}
function twice<T extends integer>(value:T):T{return add(value,value);}
function shift<T extends integer>(value:T,count:int64):T{return value<<count;}
function atLeast<T extends integer>(left:T,right:T):boolean{return left>=right;}
function result():int64{const total:int64=add<int64>(20,22)+twice(1)+shift(1,0);if(atLeast(total,int64(45))){return total;}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	result := ""
	for _, fn := range module.Functions {
		switch fn.Name {
		case "add":
			if len(fn.TypeParameters) != 1 || fn.TypeParameters[0].Constraint != "integer" {
				t.Fatalf("integer constraint was not preserved in KIR: %+v", fn.TypeParameters)
			}
		case "result":
			result = fn.Symbol
		}
	}
	if result == "" {
		t.Fatal("generic result function is absent from KIR")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	want := handwrittenAdd[int64](20, 22) + handwrittenAdd[int64](1, 1) + (int64(1) << 0)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", result)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
	goSource, err := kir.EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	assertGeneratedGoMatchesIntegerOracle(t, goSource)
}

func TestCPPFrontendSignedUnsignedIntegerGenerics(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function signedAdd<T extends signedInteger>(left:T,right:T):T{return left+right;}
function signedTwice<T extends signedInteger>(value:T):T{return signedAdd(value,value);}
function unsignedAdd<T extends unsignedInteger>(left:T,right:T):T{return left+right;}
function integerSum<T extends integer>(left:T,right:T):T{return left+right;}
function signedForward<T extends signedInteger>(left:T,right:T):T{return integerSum(left,right);}
function result():uint64{const signed:int32=signedTwice(signedAdd<int32>(20,21));const unsigned:uint32=unsignedAdd<uint32>(20,22);const forwarded:int64=signedForward(int64(0),int64(1));if(signed==82&&unsigned==42&&forwarded==1){return uint64(unsigned);}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	wantConstraints := map[string]string{"signedAdd": "signedInteger", "unsignedAdd": "unsignedInteger", "integerSum": "integer"}
	for _, fn := range module.Functions {
		if want, ok := wantConstraints[fn.Name]; ok && (len(fn.TypeParameters) != 1 || fn.TypeParameters[0].Constraint != want) {
			t.Fatalf("%s constraint was not preserved in KIR: %+v", fn.Name, fn.TypeParameters)
		}
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cpp), "kir_signed_integer T") || !strings.Contains(string(cpp), "kir_unsigned_integer T") {
		t.Fatalf("C++ concepts were not preserved:\n%s", cpp)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", module.Entry)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	goSource, err := kir.EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(goSource), "~int8 | ~int16 | ~int32 | ~int64") || !strings.Contains(string(goSource), "~uint8 | ~uint16 | ~uint32 | ~uint64") {
		t.Fatalf("Go integer type sets were not preserved:\n%s", goSource)
	}
	assertGeneratedGoMatchesSignedUnsignedOracle(t, goSource)
}

func TestCPPFrontendPortableComparableGenerics(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `type Pair={x:int64,y:int64};type Packet={pair:Pair,values:[2]uint8};
function equal<T extends comparable>(left:T,right:T):boolean{return left==right;}
function different<T extends comparable>(left:T,right:T):boolean{return left!=right;}
function equalIntegers<T extends integer>(left:T,right:T):boolean{return equal(left,right);}
function result():int64{const pair:Pair={x:20,y:22};const packet:Packet={pair:pair,values:[1,2]};const changed:Packet={pair:pair,values:[1,3]};if(equal(pair,pair)&&!different(pair,pair)&&equal(packet,packet)&&different(packet,changed)&&equal(true,true)&&equalIntegers(int64(2),int64(2))){return 42;}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	var result string
	for _, fn := range module.Functions {
		if fn.Name == "equal" && (len(fn.TypeParameters) != 1 || fn.TypeParameters[0].Constraint != "comparable") {
			t.Fatalf("comparable constraint was not preserved in KIR: %+v", fn.TypeParameters)
		}
		if fn.Name == "result" {
			result = fn.Symbol
		}
	}
	if result == "" {
		t.Fatal("comparable result function is absent from KIR")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", result)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	goSource, err := kir.EmitGo(module, "generated")
	if err != nil {
		t.Fatal(err)
	}
	assertGeneratedGoMatchesComparableOracle(t, goSource)
}

func TestCPPFrontendComparableFloatGenericsCPPOnly(t *testing.T) {
	dir := writeSourceModules(t, map[string]string{
		"main.kirsrc": `function equal<T extends comparable>(left:T,right:T):boolean{return left==right;}
function different<T extends comparable>(left:T,right:T):boolean{return left!=right;}
function result():int64{if(equal<float64>(1.25,1.25)&&different<float64>(1.25,2.5)){return 42;}return 0;}`,
	})
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", module.Entry)
	checkMapNativeModes(t, append(cpp, []byte(harness)...), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	if _, err := kir.EmitGo(module, "generated"); err == nil || !strings.Contains(err.Error(), "floating-point KIR currently requires C++ output") {
		t.Fatalf("floating-point comparable generic was accepted by the unsupported Go emitter: %v", err)
	}
}

func assertGeneratedGoMatchesIntegerOracle(t *testing.T, source []byte) {
	t.Helper()
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":       []byte("module generated\n\ngo 1.23\n"),
		"generated.go": source,
		"generated_test.go": []byte(`package generated
import "testing"
func handwrittenAdd[T interface{ ~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 }](left, right T) T { return left + right }
func TestMatchesHandwrittenGo(t *testing.T) {
  total := handwrittenAdd[int64](20, 22) + handwrittenAdd[int64](1, 1) + (int64(1) << 0)
  want := int64(0)
  if total >= handwrittenAdd[int64](22, 22)+(int64(1)<<0) { want = total }
  if got := result(); got != want { t.Fatalf("generated Go = %d, handwritten Go = %d", got, want) }
}
`),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, ".gocache"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Go differs from handwritten integer generic: %v\n%s\n%s", err, output, source)
	}
}

func assertGeneratedGoMatchesSignedUnsignedOracle(t *testing.T, source []byte) {
	t.Helper()
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":       []byte("module generated\n\ngo 1.23\n"),
		"generated.go": source,
		"generated_test.go": []byte(`package generated
import "testing"
type signedIntegers interface { ~int8 | ~int16 | ~int32 | ~int64 }
type unsignedIntegers interface { ~uint8 | ~uint16 | ~uint32 | ~uint64 }
func handwrittenSignedAdd[T signedIntegers](left, right T) T { return left + right }
func handwrittenUnsignedAdd[T unsignedIntegers](left, right T) T { return left + right }
func handwrittenIntegerSum[T interface { ~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 }](left, right T) T { return left + right }
func handwrittenResult() uint64 {
  signed := handwrittenSignedAdd[int32](20, 21)
  signed *= 2
  forwarded := handwrittenIntegerSum[int64](0, 1)
  unsigned := handwrittenUnsignedAdd[uint32](20, 22)
  if signed == 82 && forwarded == 1 && unsigned == 42 { return uint64(unsigned) }
  return 0
}
func TestMatchesHandwrittenGo(t *testing.T) {
  if got, want := result(), handwrittenResult(); got != want { t.Fatalf("generated Go = %d, handwritten Go = %d", got, want) }
}
`),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, ".gocache"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Go differs from handwritten signed/unsigned generic: %v\n%s\n%s", err, output, source)
	}
}

func assertGeneratedGoMatchesComparableOracle(t *testing.T, source []byte) {
	t.Helper()
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":       []byte("module generated\n\ngo 1.23\n"),
		"generated.go": source,
		"generated_test.go": []byte(`package generated
import "testing"
type handwrittenPair struct { F0 int64; F1 int64 }
func handwrittenEqual[T comparable](left, right T) bool { return left == right }
func handwrittenDifferent[T comparable](left, right T) bool { return left != right }
func handwrittenResult() int64 {
  pair := handwrittenPair{F0: 20, F1: 22}
  if handwrittenEqual(pair, pair) && !handwrittenDifferent(pair, pair) && handwrittenEqual(true, true) && handwrittenEqual(int64(2), int64(2)) { return 42 }
  return 0
}
func TestMatchesHandwrittenGo(t *testing.T) {
  if got, want := result(), handwrittenResult(); got != want { t.Fatalf("generated Go = %d, handwritten Go = %d", got, want) }
}
`),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, ".gocache"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Go differs from handwritten comparable generic: %v\n%s\n%s", err, output, source)
	}
}

func assertGeneratedGoMatchesFixedArrayGenericOracle(t *testing.T, source []byte) {
	t.Helper()
	dir := t.TempDir()
	files := map[string][]byte{
		"go.mod":       []byte("module generated\n\ngo 1.23\n"),
		"generated.go": source,
		"generated_test.go": []byte(`package generated
import "testing"
func handwrittenAt[T any](values [2]T, index int64) T { return values[index] }
func handwrittenCorner[T any](values [2][2]T) T { return values[1][0] }
func handwrittenResult() int64 {
  values := [2]int64{20, 22}
  matrix := [2][2]int64{{3, 4}, {5, 6}}
  if handwrittenAt(values, 1) == 22 && handwrittenCorner(matrix) == 5 && handwrittenAt[int64](values, 0) == 20 { return 42 }
  return 0
}
func TestMatchesHandwrittenGo(t *testing.T) {
  if got, want := result(), handwrittenResult(); got != want { t.Fatalf("generated Go = %d, handwritten Go = %d", got, want) }
}
`),
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	command := exec.Command("go", "test", "./...")
	command.Dir = dir
	command.Env = append(os.Environ(), "GOCACHE="+filepath.Join(dir, ".gocache"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("generated Go differs from handwritten fixed-array generic: %v\n%s\n%s", err, output, source)
	}
}
