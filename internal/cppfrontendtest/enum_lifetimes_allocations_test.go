package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func enumLifetimeAllocationSource() string {
	var b strings.Builder
	for _, p := range enumProfiles {
		fmt.Fprintf(&b, `type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;`, p.name, p.name, p.source)
		b.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function CreateS$N(n:uint64):SharedBox<E$N>{return sharedBox(enumFromValue<E$N>($T(n)));}
function CopyS$N(p:SharedBox<E$N>):SharedBox<E$N>{return p;}
function Watch$N(p:SharedBox<E$N>):WeakBox<E$N>{return weakBox(p);}
function ReadW$N(p:WeakBox<E$N>):uint64{return uint64(enumValue(weakRead(p).value));}
function LiveW$N(p:WeakBox<E$N>):boolean{return weakRead(p).ok;}
function CreateB$N(n:uint64):BoundedBox<E$N>{return tryBox(enumFromValue<E$N>($T(n)));}
function ReadB$N(p:BoundedBox<E$N>):uint64{return uint64(enumValue(boxReadChecked(p).value));}
function WriteB$N(p:BoundedBox<E$N>,n:uint64):boolean{return boxWriteChecked(p,enumFromValue<E$N>($T(n)));}
function MoveB$N(p:BoundedBox<E$N>):BoundedBox<E$N>{return p;}
function DropB$N(p:BoundedBox<E$N>):uint64{const owned=p;return uint64(enumValue(boxReadChecked(owned).value));}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}
func TestCPPFrontendEnumLifetimeAllocations(t *testing.T) {
	slots := uint32(2)
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumLifetimeAllocationSource()}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &slots})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var replacements []string
	for _, f := range m.Functions {
		replacements = append(replacements, "${"+f.Name+"}", f.Symbol)
	}
	var h strings.Builder
	h.WriteString(`
#include <cstdlib>
#include <cstdio>
static std::size_t allocations=0,releases=0;
static bool fail_allocation=false;
static constexpr bool check_counts=true;
static bool Counts(bool ok) noexcept{return !check_counts||ok;}
[[gnu::noinline]] void* operator new(std::size_t n){if(fail_allocation)throw std::bad_alloc();if(void* p=std::malloc(n?n:1)){++allocations;return p;}throw std::bad_alloc();}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)++releases;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)++releases;std::free(p);}
static std::size_t Live(){std::size_t n=0;for(const auto& slot:kir_box_slots)n+=slot.occupied.load()?1:0;return n;}
int main(){for(std::uint64_t n=0;n<128;++n){
`)
	for _, p := range enumProfiles {
		h.WriteString(strings.NewReplacer("$N", p.name).Replace(`{
 auto volatile makeS=${CreateS$N};auto volatile makeB=${CreateB$N};
 const auto before=allocations,freed=releases;
 auto p=makeS(n);if(!p||!Counts(allocations==before+1&&releases==freed))return 1;
 auto alias=${CopyS$N}(p);auto watch=${Watch$N}(p);auto weakAlias=watch;
 if(!${LiveW$N}(watch)||!Counts(allocations==before+1&&releases==freed))return 2;
 const auto expected=${ReadW$N}(watch);p={};if(!${LiveW$N}(watch)||${ReadW$N}(watch)!=expected)return 3;
 alias={};if(${LiveW$N}(watch)||${ReadW$N}(watch)!=0||!Counts(releases==freed))return 4;
 watch={};if(!Counts(releases==freed))return 5;weakAlias={};
 if(!Counts(allocations==before+1&&releases==freed+1))return 6;
 // Controlled allocator rejection is caught by shared creation, never fatal.
 if(check_counts){fail_allocation=true;auto absent=makeS(n);fail_allocation=false;if(absent||allocations!=before+1||releases!=freed+1)return 7;}
 const auto a=allocations,f=releases;{
 auto one=makeB(n),two=makeB(n+1),full=makeB(n+2);
 if(!one.has()||!two.has()||full.has()||${ReadB$N}(full)!=0||Live()!=2||!Counts(allocations==a&&releases==f))return 8;
 const auto initial=${ReadB$N}(one);if(!${WriteB$N}(one,n+2))return 9;
 auto moved=${MoveB$N}(std::move(one));if(one.has()||!moved.has()||Live()!=2)return 10;
 if(${DropB$N}(std::move(moved))!=static_cast<std::uint64_t>(static_cast<std::underlying_type_t<E$N>>(n+2)))return 11;
 if(Live()!=1){return 12;}
 auto reused=makeB(n);if(!reused.has()||${ReadB$N}(reused)!=initial||Live()!=2)return 13;
 }if(Live()!=0||!Counts(allocations==a&&releases==f))return 14;
}
`))
	}
	h.WriteString(`}std::puts("ok");}`)
	// The C++ payload spelling comes from the already checked native enum type.
	for _, p := range enumProfiles {
		replacements = append(replacements, "E"+p.name+">", "enum_fixture::"+p.name+">")
	}
	probe := strings.NewReplacer(replacements...).Replace(h.String())
	if strings.Contains(probe, "${") {
		t.Fatal("unresolved lifetime probe symbol")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan"}, "-Itestdata")
	vg := strings.Replace(probe, "check_counts=true", "check_counts=false", 1)
	checkMapNativeModes(t, enumMapKeyChecked(append(append([]byte(nil), cpp...), vg...)), "", "ok\n", []string{"valgrind"}, "-Itestdata")
	t.Log("1,024 lifecycles: one shared control-block allocation, allocation-free copies/weak reads, last-weak release, handled shared allocation rejection; zero heap allocation/release for bounded creation/exhaustion/write/move/reuse and zero slots at each scope exit")
}
