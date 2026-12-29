package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const channelCloseSource = `
function Send(pipe:Channel<int64>):int64{return channelSend(pipe,2)?99:3;}
function Receive(pipe:Channel<int64>):int64{const r=channelReceive(pipe);return r.ok?99:r.value+7;}
function result():int64{
 const full=new Channel<int64>(1);const empty=new Channel<int64>(1);
 if(!channelHas(full)||!channelHas(empty)){return -1;}
 channelSend(full,1);
 const writer=startTask(Send,full);const reader=startTask(Receive,empty);
 channelClose(full);channelClose(empty);
 const w=taskJoin(writer);const r=taskJoin(reader);
 const retained=channelReceive(full);const drained=channelReceive(full);
 return w.value+r.value+retained.value+(w.ok&&r.ok&&retained.ok&&!drained.ok?17:0);
}`

func TestCPPFrontendChannelsCloseWaiters(t *testing.T) {
	m, cpp := channelNativeProgram(t, channelCloseSource)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<64;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("28\n", 64), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}

func TestCPPFrontendChannelsScalarWidths(t *testing.T) {
	types := []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64", "boolean"}
	values := []string{"-128", "255", "-32768", "65535", "-2147483648", "4294967295", "-9223372036854775808", "18446744073709551615", "true"}
	var source strings.Builder
	source.WriteString("function result():int64{let good=0;")
	for i, typ := range types {
		fmt.Fprintf(&source, "{const pipe=new Channel<%s>(1);const sent=channelSend(pipe,%s);const closed=channelClose(pipe);const r=channelReceive(pipe);const drained=channelReceive(pipe);if(sent&&closed&&r.ok&&!drained.ok&&r.value==%s){good+=1;}}", typ, values[i], values[i])
	}
	source.WriteString("return good;}")
	m, cpp := channelNativeProgram(t, source.String())
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<16;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("9\n", 16), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}

func TestCPPFrontendChannelsCapacityAndCleanup(t *testing.T) {
	m, cpp := channelNativeProgram(t, `function result():int64{let total=0;for(let i:int64=0;i<128;i++){const a=new Channel<int64>(2);const b=a;channelSend(b,i);const c=new Channel<int64>(0);const d=new Channel<int64>(-1);const e=new Channel<int64>(65537);const f=new Channel<int64>(65536);if(channelHas(a)&&channelHas(b)&&channelHas(f)&&!channelHas(c)&&!channelHas(d)&&!channelHas(e)){total+=1;}}return total;}`)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "128\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-pthread")
}

func TestCPPFrontendChannelsAllocationFailure(t *testing.T) {
	_, cpp := channelNativeProgram(t, `function result():int64{const c=new Channel<int64>(2);return channelHas(c)?1:0;}`)
	cpp = append(cpp, []byte(`
#include <cstdlib>
#include <cstdio>
static int fail_after=-1;
[[gnu::noinline]] void* operator new(std::size_t size){
 if(fail_after==0)throw std::bad_alloc();
 if(fail_after>0)--fail_after;
 if(void* p=std::malloc(size?size:1))return p;
 throw std::bad_alloc();
}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept{std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept{::operator delete(p);}
int main(){for(int i=0;i<128;++i){for(int stage=0;stage<2;++stage){
 fail_after=stage;auto empty=kir_channel_new<std::int64_t>(2);fail_after=-1;if(empty)return 1;
}}std::puts("ok");}
`)...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", "ok\n", []string{"O0", "O2", "gcc"}, "-pthread")
}
