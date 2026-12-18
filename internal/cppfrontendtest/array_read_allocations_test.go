package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const arrayReadAllocationSource = `
function Slice(input:[4]string):[2]string{return slice(input,1,3);}
function Repeat(input:string):[4]string{return repeat(input,4);}
function Join(left:[2]string,right:[2]string):[4]string{return concat(left,right);}
function Fixed(input:[2][2]string):[4]string{return flat(input);}
function Dynamic(input:Array<Array<string>>):Array<string>{return flat(input);}
function ZeroSlice(input:[4]string):[0]string{return slice(input,0,0);}
function ZeroRepeat(input:string):[0]string{return repeat(input,0);}
function result():int64{return 42;}`

func testArrayReadAllocations(t *testing.T) {
	m := floatingClassificationModule(t, arrayReadAllocationSource)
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
#include <new>
static std::size_t allocations=0,releases=0;
static constexpr bool enforce_budget=true;
void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
void operator delete(void* p) noexcept{if(p)++releases;std::free(p);}
// @frees(p)
void operator delete(void* p,std::size_t) noexcept{::operator delete(p);}
int main(){
 std::array<std::size_t,8> observed{};
 const std::array<std::size_t,8> budgets{2,4,4,4,5,0,0,0};
 const auto check=[&](std::size_t index,std::size_t before){const auto count=allocations-before;observed[index]=count;return !enforce_budget||count<=budgets[index];};
 for(int cycle=0;cycle<64;++cycle){
  const std::array<std::string,4> data{std::string(96,'a'),std::string(97,'b'),std::string(98,'c'),std::string(99,'d')};
  const auto live=allocations-releases;
  {auto input=data;const auto before=allocations;const auto value=%s(std::move(input));if(!check(0,before)||value[0]!=data[1]||value[1]!=data[2])return 1;}
  {auto input=data[0];const auto before=allocations;const auto value=%s(std::move(input));if(!check(1,before))return 2;for(const auto& text:value)if(text!=data[0])return 3;}
  {std::array<std::string,2> left{data[0],data[1]},right{data[2],data[3]};const auto before=allocations;const auto value=%s(std::move(left),std::move(right));if(!check(2,before)||value!=data)return 4;}
  {std::array<std::array<std::string,2>,2> input{{{data[0],data[1]},{data[2],data[3]}}};const auto before=allocations;const auto value=%s(std::move(input));if(!check(3,before)||value!=data)return 5;}
  {std::vector<std::vector<std::string>> input{{data[0],data[1]},{},{data[2]}};const auto before=allocations;const auto value=%s(std::move(input));if(!check(4,before)||value.size()!=3||value[0]!=data[0]||value[1]!=data[1]||value[2]!=data[2])return 6;}
  {std::vector<std::vector<std::string>> input(2);const auto before=allocations;const auto value=%s(std::move(input));if(!check(5,before)||!value.empty())return 7;}
  {auto input=data;const auto before=allocations;const auto value=%s(std::move(input));if(!check(6,before)||!value.empty())return 8;}
  {auto input=data[0];const auto before=allocations;const auto value=%s(std::move(input));if(!check(7,before)||!value.empty())return 9;}
  if(allocations-releases!=live)return 10;
 }
 for(auto count:observed){std::printf("%%zu ",count);}std::puts("");
}
`, names["Slice"], names["Repeat"], names["Join"], names["Fixed"], names["Dynamic"], names["Dynamic"], names["ZeroSlice"], names["ZeroRepeat"])
	checkMapNativeModes(t, append(cpp, []byte(h)...), "", "2 4 4 4 5 0 0 0 \n", []string{"O0", "O2", "gcc"})
	t.Log("64 cycles per native mode: long-string slice/repeat/concat/fixed-flat/dynamic-flat require 2/4/4/4/5 allocations; empty transforms require zero; live allocations return to the input baseline after every cycle. Allocator interposition is separate from sanitizer/Valgrind value tests")
}
