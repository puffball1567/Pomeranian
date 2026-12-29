package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const channelSource = `
type Pipe=Channel<int64>;
function Collect(pipe:Pipe):int64{
 let hash=0;
 while(true){const r=channelReceive(pipe);if(!r.ok){break;}hash=hash*3+r.value;}
 return hash;
}
function Copy(pipe:Pipe):Pipe{return pipe;}
function Evaluate(seed:int64):int64{
 const capacity=1+(seed<0?-seed:seed)%3;
 let pipe=new Channel<int64>(capacity);const alias=Copy(pipe);
 if(!channelHas(pipe)){return -1000000;}
 const job=startTask(Collect,pipe);
 if(!taskHas(job)){channelClose(pipe);return -1000001;}
 let count=seed%9;if(count<0){count=-count;}count+=1;
 for(let i=0;i<count;i++){if(!channelSend(alias,seed%23+i)){channelClose(alias);return -1000002;}}
 pipe=null;const closed=channelClose(alias);const duplicate=channelClose(alias);
 const failed=channelSend(alias,1000);
 const a=taskJoin(job);const b=taskJoin(job);const drained=channelReceive(alias);
 const absent:Channel<int64> = null;
 const noValue=channelReceive(absent);
 const good=closed&&!duplicate&&!failed&&a.ok&&b.ok&&!drained.ok&&!noValue.ok&&!channelHas(pipe)&&channelHas(alias)&&!channelClose(absent)&&!channelSend(absent,1);
 return a.value+b.value*2+(good?19:0);
}
function result():int64{return Evaluate(7);}`

func handwrittenChannels(seed int64) int64 {
	magnitude := seed
	if magnitude < 0 {
		magnitude = -magnitude
	}
	pipe := make(chan int64, 1+magnitude%3)
	done := make(chan int64, 1)
	go func() {
		var hash int64
		for value := range pipe {
			hash = hash*3 + value
		}
		done <- hash
	}()
	count := seed % 9
	if count < 0 {
		count = -count
	}
	count++
	for i := int64(0); i < count; i++ {
		pipe <- seed%23 + i
	}
	close(pipe)
	result := <-done
	return result*3 + 19
}

func channelNativeProgram(t *testing.T, source string) (kir.Module, []byte) {
	t.Helper()
	m := taskSourceModule(t, source)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	return m, cpp
}

func TestCPPFrontendChannelsDifferential(t *testing.T) {
	m, cpp := channelNativeProgram(t, channelSource)
	var evaluate string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" {
		t.Fatal("missing evaluator")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-999, -23, -1, 0, 1, 23, 999}
	rng := rand.New(rand.NewSource(719485))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(20001)-10000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenChannels(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	t.Logf("%d inputs per executed mode match handwritten Go buffered channels and goroutine FIFO/drain semantics", len(seeds))
}

const multipleChannelSource = `
function Produce(pipe:Channel<int64>):int64{for(let i:int64=1;i<=16;i++){if(!channelSend(pipe,i)){return -1;}}return 16;}
function result():int64{
 const pipe=new Channel<int64>(2);if(!channelHas(pipe)){return -1;}
 const a=startTask(Produce,pipe);const b=startTask(Produce,pipe);
 if(!taskHas(a)||!taskHas(b)){channelClose(pipe);return -2;}
 let sum=0;for(let i=0;i<32;i++){const r=channelReceive(pipe);if(!r.ok){channelClose(pipe);return -3;}sum+=r.value;}
 const x=taskJoin(a);const y=taskJoin(b);const closed=channelClose(pipe);const last=channelReceive(pipe);
 return sum+x.value+y.value+(closed&&!last.ok?7:0);
}`

func TestCPPFrontendChannelsMultipleProducers(t *testing.T) {
	m, cpp := channelNativeProgram(t, multipleChannelSource)
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<32;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, "", strings.Repeat("311\n", 32), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
}
