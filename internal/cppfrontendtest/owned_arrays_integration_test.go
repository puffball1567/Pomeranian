package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"testing"
)

func ownedArrayModuleFiles() map[string]string {
	return map[string]string{"owners.kirsrc": `export type Item=Box<int64>;export type Owners=Array<Item>;export function Make(n:int64):Owners{return [box(n)];}export function Change(xs:Owners):boolean{return arrayBoxWrite(xs,0,arrayBoxRead(xs,0).value+2);}export function Give(xs:Owners):Owners{return xs;}`,
		"api.kirsrc":  `export * from "./owners.kirsrc";`,
		"main.kirsrc": `import {Item,Owners,Make,Change,Give} from "./api.kirsrc";function result():int64{let xs:Owners=Make(40);const ok=Change(xs);const replacement:Item=box(42);arrayBoxReplace(xs,0,replacement);const ys=Give(xs);return ok?arrayBoxRead(ys,0).value:0;}`}
}
func TestCPPFrontendOwnedArrayModules(t *testing.T) {
	files := ownedArrayModuleFiles()
	dir := writeSourceModules(t, files)
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "cpp", Executable: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendOwnedArrayAllocations(t *testing.T) {
	source := ownedArrayAllocationSource
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range m.Functions {
		names[f.Name] = f.Symbol
	}
	h := fmt.Sprintf(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
[[gnu::noinline]] void* operator new(std::size_t n){if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t n,const std::nothrow_t&) noexcept {if(void* p=std::malloc(n?n:1)){++allocations;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)++releases;std::free(p);}
int main(){for(std::int64_t n=0;n<128;++n){const auto initial=allocations,freed=releases;{
 auto xs=%s(n);const auto before=allocations,beforeFree=releases;
 if(before-initial!=4)return 1;
 if(%s(xs,n)!=64*n+2016)return 2;
 auto moved=%s(std::move(xs));auto reversed=%s(std::move(moved));
 if(%s(reversed,2)!=n+63)return 3;
 if(allocations!=before||releases!=beforeFree)return 4;
 if(!%s(reversed,n+42))return 5;
 if(allocations!=before+1||releases!=beforeFree+1)return 6;
 if(%s(reversed,n))return 7;
 if(allocations!=before+2||releases!=beforeFree+2)return 8;
 }if(allocations-initial!=releases-freed)return 9;}
 std::puts("ok");}
`, names["Make"], names["Exercise"], names["Pass"], names["Reverse"], names["Read"], names["Replace"], names["Invalid"])
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h)...)), "", "ok\n", []string{"O0", "O2", "gcc"})
	t.Log("128 lifecycles × 64 payload writes/reads: no extra allocation or release during borrowing, whole-vector movement and reversal; replacement allocates one Box and frees one; all allocations balance")
}

const ownedArrayAllocationSource = `function Make(n:int64):Array<Box<int64>>{return [box(n),box(n+1),box(n+2)];}
 function Read(xs:Array<Box<int64>>,i:int64):int64{return arrayBoxRead(xs,i).value;}
 function Exercise(xs:Array<Box<int64>>,n:int64):int64{let sum=0;for(let i=0;i<64;i++){arrayBoxWrite(xs,0,n+i);sum+=arrayBoxRead(xs,0).value;}return sum;}
 function Pass(xs:Array<Box<int64>>):Array<Box<int64>>{return xs;}
 function Reverse(xs:Array<Box<int64>>):Array<Box<int64>>{return toReversed(xs);}
 function Replace(xs:Array<Box<int64>>,n:int64):boolean{return arrayBoxReplace(xs,0,box(n));}
 function Invalid(xs:Array<Box<int64>>,n:int64):boolean{return arrayBoxReplace(xs,-1,box(n));}
 function result():int64{return 0;}`
