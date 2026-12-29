package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const taskSource = `
type Job=Task<int64>;
function Work(n:int64):int64{let value=n%127;for(let i=0;i<7;i++){value=value*3+i;}return value;}
function Other(n:int64):int64{return Work(n)-7;}
function Copy(job:Job):Job{return job;}
function Read(job:Job):int64{const r=taskJoin(job);return r.value+(r.ok?10000:0);}
function Rebind(job:Job,n:int64):Job{job=startTask(Other,n);return job;}
function Dead(n:int64):void{const ignored=startTask(Work,n);}
function Evaluate(seed:int64):int64{
 let input=seed%1001;let a=startTask(Work,input);const saved=Copy(a);const b=startTask(Other,input+1);
 input=999;const first=Read(a);a=null;const repeated=Read(saved)+Read(saved);
 const replacement=Rebind(saved,seed%1001);const isolated=Read(saved)+Read(replacement);
 let chosen:Job=null;if(seed<0){chosen=saved;}else{chosen=b;}
 const selected=seed<0?b:saved;const empty:Job=null;
 const absent=taskJoin(empty);const present=taskHas(saved)&&taskHas(b)&&!taskHas(a)&&!taskHas(empty)&&!absent.ok;
 {const scoped=startTask(Work,seed);}Dead(seed);startTask(Work,seed+2);
 return first+repeated+Read(b)+isolated+Read(chosen)*3+Read(selected)*5+(present?23:0)+input;
}
function result():int64{return Evaluate(5);}`

func handwrittenTaskWork(n int64) int64 {
	value := n % 127
	for i := int64(0); i < 7; i++ {
		value = value*3 + i
	}
	return value
}

// Publication through closing done is an independent Go synchronization model;
// repeated reads observe the same result, never goroutine scheduling order.
type handwrittenScalarTask struct {
	done  chan struct{}
	value int64
}

func handwrittenStartTask(f func(int64) int64, n int64) *handwrittenScalarTask {
	job := &handwrittenScalarTask{done: make(chan struct{})}
	go func() { job.value = f(n); close(job.done) }()
	return job
}
func handwrittenJoinTask(job *handwrittenScalarTask) int64 {
	if job == nil {
		return 0
	}
	<-job.done
	return job.value + 10000
}
func handwrittenTasks(seed int64) int64 {
	other := func(n int64) int64 { return handwrittenTaskWork(n) - 7 }
	input := seed % 1001
	a := handwrittenStartTask(handwrittenTaskWork, input)
	saved := a
	b := handwrittenStartTask(other, input+1)
	input = 999
	first := handwrittenJoinTask(a)
	a = nil
	repeated := handwrittenJoinTask(saved) + handwrittenJoinTask(saved)
	replacement := handwrittenStartTask(other, seed%1001)
	isolated := handwrittenJoinTask(saved) + handwrittenJoinTask(replacement)
	chosen := b
	if seed < 0 {
		chosen = saved
	}
	selected := saved
	if seed < 0 {
		selected = b
	}
	for _, n := range []int64{seed, seed, seed + 2} {
		handwrittenJoinTask(handwrittenStartTask(handwrittenTaskWork, n))
	}
	return first + repeated + handwrittenJoinTask(b) + isolated + handwrittenJoinTask(chosen)*3 + handwrittenJoinTask(selected)*5 + 23 + input
}

func taskSourceModule(t *testing.T, source string) kir.Module {
	t.Helper()
	data, diag, err := invoke(t, buildFrontend(t), source)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("task allocation/thread metadata must select hosted memory")
	}
	return m
}

func TestCPPFrontendTasksDifferential(t *testing.T) {
	m := taskSourceModule(t, taskSource)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	evaluate := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" {
		t.Fatal("missing Evaluate")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(205983))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(20001)-10000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintln(&want, handwrittenTasks(seed))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind", "tsan"}, "-pthread")
	t.Logf("%d inputs per executed native mode match handwritten Go goroutines with synchronized result publication; see mode pass/skip results", len(seeds))
}

func TestCPPFrontendTasksScalarWidths(t *testing.T) {
	var source strings.Builder
	types := []string{"int8", "uint8", "int16", "uint16", "int32", "uint32", "int64", "uint64", "boolean"}
	values := []string{"-128", "255", "-32768", "65535", "-2147483648", "4294967295", "-9223372036854775808", "18446744073709551615", "true"}
	for i, typ := range types {
		fmt.Fprintf(&source, "function F%d(n:%s):%s{return n;}", i, typ, typ)
	}
	source.WriteString("function result():int64{let total:int64=0;")
	for i, typ := range types {
		fmt.Fprintf(&source, "{const job:Task<%s> = startTask(F%d,%s);const r=taskJoin(job);total+=r.ok?3:0;", typ, i, values[i])
		if typ == "boolean" {
			source.WriteString("total+=r.value?17:0;")
		} else {
			source.WriteString("total+=int64(r.value);")
		}
		source.WriteString("}")
	}
	source.WriteString("return total;}")
	m := taskSourceModule(t, source.String())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int i=0;i<16;++i)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	checkNativeOwnerProgram(t, cpp)
	valuesGo := []int64{-128, 255, -32768, 65535, -2147483648, 4294967295, -9223372036854775808, -1, 17}
	total := int64(27)
	for _, v := range valuesGo {
		total += v
	}
	checkMapNativeModes(t, cpp, "", strings.Repeat(fmt.Sprintln(total), 16), []string{"O0", "O2", "gcc", "asan", "valgrind", "tsan"}, "-pthread")
}
