package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/koichirogate"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const stringsMemorySource = `function Copy(s:string,expand:boolean):string{
 if(expand){return s+"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";}
 return slice(s,0,len(s));
}
function Through(s:string,copy:(text:string,expand:boolean)=>string):string{return copy(s,false);}
function Select(s:string):string{switch(s){case "":return "empty";default:{const copy=s+"!";return slice(copy,0,len(s));}}}
function result():int64{
 let text="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef";
 let total=0;
 for(let i=0;i<512;i++){
   const snapshot=text;
	 const capturedDefault=(s:string=snapshot):string=>s+snapshot;
	 assert(len(capturedDefault())==128);assert(len(capturedDefault("!"))==65);
	 const defaultText=(s:string="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"):string=>s;
	 assert(defaultText()==snapshot);assert(defaultText(text)==snapshot);
	 stringToBytes<64>(snapshot);parseInteger<uint64>("ffffffffffffffff",16);
	 const consume=(s:string):void=>stringToBytes<64>(s);consume(snapshot);
	 assert(indexOf([snapshot,text],text)==0);assert(lastIndexOf([snapshot,text],text)==1);assert(includes([snapshot,text],text));
	 assert(lastIndexOf(text,"0123")==48);
	 {let count=0;for(const [index,value] of text.entries()){assert(value==snapshot[index]);count++;}assert(count==64);}
   {const nested=Copy(snapshot,i%2==0);total+=len(nested);text=slice(nested,0,len(snapshot));}
   assert(text==snapshot);
	 assert(text<=snapshot);assert(text>=snapshot);assert(text<text+"!");assert(text+"!">text);
   const bytes=stringToBytes<64>(text);text=stringFromBytes(bytes);assert(text==snapshot);
   const expanded=replaceAll(text,"","!");
   text=replaceAll(expanded,"!","");assert(text==snapshot);
   text=replace(replace(text,"0123","xxxx"),"xxxx","0123");assert(text==snapshot);
   const callbacks=[Copy];text=Through(text,callbacks[0]);assert(text==snapshot);
   const suffix="!";const append=(s:string):string=>s+suffix;
   text=slice(append(text),0,64);assert(text==snapshot);
   let bundle={name:text,rows:[text,text]};const saved=bundle;
   bundle.name="changed";bundle.rows[0]="updated";
   assert(saved.name==snapshot);assert(saved.rows[0]==snapshot);
   bundle.rows[1]+=bundle.rows[1];bundle.name+=snapshot;
   assert(len(bundle.rows[1])==128);assert(saved.rows[1]==snapshot);
   const decimal=formatInteger(uint64(18446744073709551615));
	 const binary=formatInteger(uint64(18446744073709551615),2);assert(len(binary)==64);
	 const roundtrip=parseInteger<uint64>(binary,2);assert(roundtrip.ok);assert(roundtrip.value==uint64(18446744073709551615));
   const number=parseInteger<uint64>(decimal);assert(number.ok);assert(number.value==uint64(18446744073709551615));
   text=Select(text);switch(text){case snapshot:{const temporary=text+text;assert(len(temporary)==128);}break;default:trap();}
   const copied=map(saved.rows,(s:string):string=>s+"!");
	 const sorted=toSorted([copied[1],snapshot,copied[0]]);
	 const decorated=map(copied,(s:string):string=>s+snapshot);
	 const flattened=flatMap(copied,(s:string):[2]string=>[s,s+snapshot]);
	 const spread=[snapshot,...copied,...flattened];
	 const originalRecord={"text":snapshot,"rows":copied};
	 const deepCopy=flat([[copied]],2);assert(deepCopy==copied);
	 let mergedRecord={...originalRecord,text:snapshot+snapshot};
	 mergedRecord["rows"][0]="changed";assert(originalRecord["rows"][0]==copied[0]);assert(len(mergedRecord["text"])==128);
	 assert(len(spread)==7);assert(spread[0]==snapshot);assert(spread[4]==decorated[0]);
	 assert(len(flattened)==4);assert(flattened[0]==copied[0]);assert(flattened[1]==decorated[0]);
	 const keyed=toSortedBy([copied[1],snapshot,copied[0]],(s:string):string=>s+snapshot);
	 assert(keyed[0]==copied[1]);assert(keyed[1]==copied[0]);assert(keyed[2]==snapshot);
	 forEach(decorated,(s:string):void=>assert(len(s)==len(snapshot)*2+1));
	 assert(sorted[0]==snapshot);assert(sorted[1]==copied[0]);assert(sorted[2]==copied[1]);
	 forEach(copied,(s:string):void=>assert(len(s)==65));
   text=slice(copied[1],0,64);assert(text==snapshot);
 }
 return total;
}`

func TestCPPFrontendStringsGeneratedMemory(t *testing.T) {
	checkGeneratedStringsMemory(t, stringsMemorySource, "49152\n")
}

func checkGeneratedStringsMemory(t *testing.T, input, want string) {
	t.Helper()
	data, d, e := invoke(t, buildFrontend(t), input)
	if e != nil {
		t.Fatalf("frontend: %v %s", e, d)
	}
	m, e := kir.Decode(data)
	if e != nil {
		t.Fatal(e)
	}
	code, e := kir.EmitExecutable(m, kir.BackendCPP)
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "strings.cpp")
	if e = koichirogate.WriteImplementation(source, code); e != nil {
		t.Fatal(e)
	}
	checkNativeOwnerKoichiro(t, source)
	run := func(command string, args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		return exec.CommandContext(ctx, command, args...).CombinedOutput()
	}
	for _, mode := range []string{"asan-O0", "asan-O2", "valgrind", "lsan"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ASAN_OPTIONS", "detect_leaks=0:halt_on_error=1")
			t.Setenv("UBSAN_OPTIONS", "halt_on_error=1")
			t.Setenv("LSAN_OPTIONS", "exitcode=23")
			binary := filepath.Join(dir, mode)
			flags := []string{"-std=c++20", "-fno-pie", "-no-pie", "-gdwarf-4"}
			if strings.HasPrefix(mode, "asan") {
				flags = append(flags, "-"+strings.TrimPrefix(mode, "asan-"), "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			} else {
				flags = append(flags, "-O1")
			}
			if mode == "lsan" {
				requireLSanRuntime(t)
				flags = append(flags, "-fsanitize=leak")
			}
			flags = append(flags, source, "-o", binary)
			if out, e := run("clang++", flags...); e != nil {
				t.Fatalf("build: %v %s", e, out)
			}
			var out []byte
			var err error
			if mode == "valgrind" {
				out, err = run("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", binary)
			} else {
				out, err = run(binary)
			}
			if err != nil || string(out) != want {
				t.Fatalf("string lifetime workload: %v %s", err, out)
			}
		})
	}
}
