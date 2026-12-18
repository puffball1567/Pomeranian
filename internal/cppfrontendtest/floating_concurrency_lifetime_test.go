package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
)

func testFloatingConcurrencyLifetime(t *testing.T) {
	t.Run("FinalTask", func(t *testing.T) {
		m := standardTextModule(t, map[string]string{"main.kirsrc": `function result():int64{const t:Task<float64>=null;return 0;}`}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		h := `
#include <atomic>
#include <bit>
#include <cstdio>
#include <thread>
static std::atomic<bool> gate{false};
static std::atomic<int> completed{0};
static std::atomic<std::uint64_t> observedWide{0};
static std::atomic<std::uint32_t> observedNarrow{0};
static double Wide(double value) noexcept{while(!gate.load(std::memory_order_acquire)){std::this_thread::yield();}observedWide.store(std::bit_cast<std::uint64_t>(value));completed.fetch_add(1,std::memory_order_release);return value;}
static float Narrow(float value) noexcept{while(!gate.load(std::memory_order_acquire)){std::this_thread::yield();}observedNarrow.store(std::bit_cast<std::uint32_t>(value));completed.fetch_add(1,std::memory_order_release);return value;}
int main(){for(std::uint64_t i=1;i<=32;++i){gate.store(false,std::memory_order_release);const auto x=UINT64_C(0x7ff0000000000000)|i;const auto y=UINT32_C(0x7f800000)|static_cast<std::uint32_t>(i);{
 auto a=kir_start_task(Wide,std::bit_cast<double>(x));auto b=kir_start_task(Narrow,std::bit_cast<float>(y));
 if(!a.valid()||!b.valid()){gate.store(true,std::memory_order_release);return 1;}
 auto c=a;auto d=b;a={};b={};gate.store(true,std::memory_order_release);
 }if(completed.load(std::memory_order_acquire)!=static_cast<int>(2*i)||observedWide.load()!=x||observedNarrow.load()!=y){return 2;}}
 std::puts("ok");}
`
		checkMapNativeModes(t, append(cpp, []byte(h)...), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	})
	t.Run("Close", func(t *testing.T) {
		const body = `function Send$W(pipe:Channel<$F>):$F{return channelSend(pipe,$F(2))?$F(99):$F(0.5);}
function Read$W(pipe:Channel<$F>):$F{const r=channelReceive(pipe);return r.ok?$F(99):$F(0.25);}
function Close$W():[4]uint64{
 const full=new Channel<$F>(1);const empty=new Channel<$F>(1);channelSend(full,$F(1.5));
 const writer=startTask(Send$W,full);const reader=startTask(Read$W,empty);
 channelClose(full);channelClose(empty);const w=taskJoin(writer);const r=taskJoin(reader);const retained=channelReceive(full);const drained=channelReceive(full);
 return [uint64(bitCast<$B>(w.value)),uint64(bitCast<$B>(r.value)),uint64(bitCast<$B>(retained.value)),w.ok&&r.ok&&retained.ok&&!drained.ok?31:0];}`
		source := strings.NewReplacer("$W", "64", "$F", "float64", "$B", "uint64").Replace(body) + strings.NewReplacer("$W", "32", "$F", "float32", "$B", "uint32").Replace(body) + `function result():int64{return 0;}`
		m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		symbols := map[string]string{}
		for _, f := range m.Functions {
			symbols[f.Name] = f.Symbol
		}
		h := fmt.Sprintf(`
#include <iostream>
int main(){for(int i=0;i<16;++i){for(auto v:%s()){std::cout<<v<<' ';}for(auto v:%s()){std::cout<<v<<' ';}std::cout<<0<<'\n';}}`, symbols["Close64"], symbols["Close32"])
		want := fmt.Sprintln(math.Float64bits(0.5), math.Float64bits(0.25), math.Float64bits(1.5), 31, uint64(math.Float32bits(0.5)), uint64(math.Float32bits(0.25)), uint64(math.Float32bits(1.5)), 31, 0)
		checkMapNativeModes(t, append(cpp, []byte(h)...), "", strings.Repeat(want, 16), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	})
}
