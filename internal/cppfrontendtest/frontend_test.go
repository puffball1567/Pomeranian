package cppfrontendtest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/bootstrap"
	"github.com/puffball1567/pomeranian/kir"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func buildFrontend(t *testing.T, flags ...string) string {
	t.Helper()
	frontendBuildMu.Lock()
	defer frontendBuildMu.Unlock()
	compiler, err := exec.LookPath("clang++")
	if err != nil {
		t.Skip("clang++ unavailable")
	}
	files, err := filepath.Glob("../../frontend/cpp/*.cpp")
	if err != nil {
		t.Fatal(err)
	}
	key := compiler + "\x00" + strings.Join(flags, "\x00")
	if binary, ok := frontendBuilds[key]; ok {
		return binary
	}
	if bundle := os.Getenv("KIR_CPP_FRONTEND_SNAPSHOT_BUNDLE"); bundle != "" {
		if profile := frontendSnapshotProfile(flags); profile != "" {
			binary, err := readFrontendSnapshot(filepath.Join(bundle, profile), "../../frontend/cpp", compiler, flags...)
			if err != nil {
				t.Fatalf("frontend snapshot %s: %v", profile, err)
			}
			frontendBuilds[key] = binary
			return binary
		}
	}
	if snapshot := os.Getenv("KIR_CPP_FRONTEND_SNAPSHOT"); snapshot != "" && len(flags) == 0 {
		binary, err := readFrontendSnapshot(snapshot, "../../frontend/cpp", compiler)
		if err != nil {
			t.Fatal("frontend snapshot: ", err)
		}
		frontendBuilds[key] = binary
		return binary
	}
	binary := filepath.Join(frontendBuildDir, fmt.Sprintf("frontend-%x", sha256.Sum256([]byte(key))))
	args := frontendBaseFlags()
	args = append(args, flags...)
	// The complete frontend inventory is compiled with debug information.
	// Allow slow shared hosts enough build time without changing the separate
	// execution deadlines for the compiler or generated programs.
	budget := 20 * time.Minute
	for _, flag := range flags {
		if strings.HasPrefix(flag, "-fsanitize=") {
			budget = 40 * time.Minute
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()
	// TestMain has checked the complete source set. Keep link-only flags
	// out of individual compilation commands under -Werror.
	var log bytes.Buffer
	var progress io.Writer = &log
	if testing.Verbose() {
		progress = io.MultiWriter(&log, os.Stderr)
	}
	compileFlags := slices.DeleteFunc(slices.Clone(args), func(flag string) bool { return flag == "-no-pie" })
	opts := bootstrap.Options{CXX: compiler, Jobs: min(4, runtime.GOMAXPROCS(0))}
	scratch := t.TempDir()
	objects, err := bootstrap.CompileVerifiedObjects(ctx, opts, ".", scratch, files, compileFlags, progress)
	if err != nil {
		t.Fatalf("compile frontend objects: %v\n%s", err, log.String())
	}
	args = append(args, objects...)
	args = append(args, "-o", binary)
	if out, err := exec.CommandContext(ctx, compiler, args...).CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			t.Fatalf("frontend build exceeded %s deadline: %v\n%s", budget, ctx.Err(), out)
		}
		t.Fatalf("compile: %v\n%s", err, out)
	}
	frontendBuilds[key] = binary
	if output := os.Getenv("KIR_CPP_FRONTEND_SNAPSHOT_OUT"); output != "" && len(flags) == 0 {
		if err := writeFrontendSnapshot(output, "../../frontend/cpp", compiler, binary); err != nil {
			t.Fatal("export frontend snapshot: ", err)
		}
	}
	return binary
}

func invoke(t *testing.T, binary, source string, args ...string) ([]byte, string, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Stdin = strings.NewReader(source)
	var out, diagnostic bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &diagnostic
	err := cmd.Run()
	return out.Bytes(), diagnostic.String(), err
}

func TestCPPFrontendPipeline(t *testing.T) {
	binary := buildFrontend(t)
	for _, tc := range []struct{ name, source, want string }{
		{"array conditional lazy", `function Crash():[1]int64{return [int64(1)/0];}function result():int64{const a:[1]int64=true?[7]:Crash();return a[0];}`, "7\n"},
		{"array boolean", `function result():boolean{let a:[2]boolean=[true,false];a[1]=a[0];return a[1];}`, "true\n"},
		{"array empty", `function result():int64{const a:[0]int64=[];return len(a);}`, "0\n"},
		{"array narrow", `function result():int64{let a:[2]int8=[-128,127];a[0]=3;return int64(a[0])+int64(a[1]);}`, "130\n"},
		{"array returned index", `const Make=(x:int64=7):[2]int64=>[x,9];const result=():int64=>Make()[0];`, "7\n"},
		{"array conditional", `function result():int64{const a:[2]int64=true?[3,4]:[5,6];return a[0];}`, "3\n"},
		{"alias unsigned maximum", `type U=uint64;const result=():U=>18446744073709551615;`, "18446744073709551615\n"},
		{"alias narrowing", `type Byte=uint8;const result=():Byte=>Byte(258);`, "2\n"},
		{"alias transparent types", `type A=int16;type B=int16;function F(x:A):B{return x;}const result=():int64=>int64(F(int16(-7)));`, "-7\n"},
		{"arrow mutual recursion", `const Even=(n:int64):boolean=>n===0?true:Odd(n-1);const Odd=(n:int64):boolean=>n===0?false:Even(n-1);const result=():boolean=>Even(6);`, "true\n"},
		{"arrow typed minimum", `const Small=():int8=>-128;const result=():int64=>int64(Small());`, "-128\n"},
		{"arrow void call", `function Empty():void{}const V=():void=>Empty();const result=():int64=>{V();return 42;};`, "42\n"},
		{"arrow lazy branch", `const Crash=():int64=>1/0;const result=():int64=>true?7:Crash();`, "7\n"},
		{"arrow default call", `const Base=():int64=>8;const F=(x:int64=Base()):int64=>x+1;const result=():int64=>F();`, "9\n"},
		{"defaults all omitted", `function F(x:uint8=7,y:uint8=x+1):uint8{return x+y;}function result():uint8{return F();}`, "15\n"},
		{"defaults supplied skips trap", `function F(x:int64=Crash()):int64{return x;}function Crash():int64{return 1/0;}function result():int64{return F(42);}`, "42\n"},
		{"defaults boolean void", `function V(ok:boolean=true):void{if(ok){return;}let x=1/0;}function result():int64{V();return 5;}`, "5\n"},
		{"defaults recursive", `function F(n:int64,step:int64=2):int64{if(n<=0){return 0;}return step+F(n-1);}function result():int64{return F(4);}`, "8\n"},
		{"defaults body scope", `function F(x:int64=7):int64{{let x=2;}return x;}function result():int64{return F();}`, "7\n"},
		{"logical assignment lazy", `function result():boolean{let a=false,b=true;a&&=Crash();b||=Crash();return !a&&b;}function Crash():boolean{return 1/0===0;}`, "true\n"},
		{"strict equality precedence", `function result():boolean{return 1+2===3&&4!==5||false;}`, "true\n"},
		{"logical assignment scope", `function result():boolean{let a=false;{let a=true;a&&=false;}a||=true;return a;}`, "true\n"},
		{"logical assignment for initializer", `function result():boolean{let a=false;for(a||=true;false;a&&=false){}return a;}`, "true\n"},
		{"minmax shadow", `function min(x:int64):int64{return x+10;}function result():int64{return min(2);}`, "12\n"},
		{"minmax contextual width", `function result():uint8{return min(255,max(1,250));}`, "250\n"},
		{"minmax unsigned boundary", `function result():uint64{return max(18446744073709551615,uint64(0));}`, "18446744073709551615\n"},
		{"minmax conditional skips trap", `function result():int64{return min(true?7:Crash(),false?Crash():max(2,3));}function Crash():int64{return 1/0;}`, "3\n"},
		{"precedence", `function result():int64{return 2+3*4-1;}`, "13\n"},
		{"calls", `function result():int64{return add(20,22);}function add(x:int64,y:int64):int64{return x+y;}`, "42\n"},
		{"unary", `/* source */ function result():int64{return -(2+3)*-4;}`, "20\n"},
		{"explicit modular addition", `function result():int64{return add(9223372036854775807);}function add(x:int64):int64{return int64(uint64(x)+1u);}`, "-9223372036854775808\n"},
		{"names", `function result():int64{return alignas(21);}function alignas(thread_local:int64):int64{return thread_local*2;}`, "42\n"},
		{"minimum literal", `function result():int64{return -9223372036854775808;}`, "-9223372036854775808\n"},
		{"inferred locals", `function result():int64{let x=20;const flag=true;x=x+2;if(flag){return x*2;}else{return 0;}}`, "44\n"},
		{"else if", `function result():int64{const x=2;if(x==1){return 10;}else if(x==2){return 20;}else{return 30;}}`, "20\n"},
		{"shadowed locals", `function result():int64{let x=10;let y=0;{const x=true;if(x){y=32;}}return x+y;}`, "42\n"},
		{"boolean entry", `function result():boolean{return select(true,4);}function select(flag:boolean,x:int64):boolean{flag=!flag;return flag || x==4;}`, "true\n"},
		{"parameter shadow", `function result():int64{return read(7);}function read(x:int64):int64{{let x=3;x=x+1;}return x;}`, "7\n"},
		{"sibling scopes", `function result():int64{let out=0;{const x=10;out=x;}{const x=32;out=out+x;}return out;}`, "42\n"},
		{"for body shadow", `function result():int64{let n=0;for(let i=0;i<3;i++){const i=99;n+=i;continue;}return n;}`, "297\n"},
		{"for break skips update", `function result():int64{let i=0;let updates=0;for(;i<4;updates++){i++;if(i==2){continue;}if(i==3){break;}}return updates;}`, "2\n"},
		{"for zero trip", `function result():int64{let i=0;for(;false;i++){}return i;}`, "0\n"},
		{"for omitted clauses", `function result():int64{let i=3;for(;;){i--;if(i==0){break;}}let n=2;n*=4;n-=1;return n;}`, "7\n"},
		{"integer associativity", `function result():int64{return 64/4/2+3*5%4;}`, "11\n"},
		{"short circuit traps", `function result():boolean{let n=-1;return (false && 1/0==0) || (true || 1<<n==0);}`, "true\n"},
		{"division and comments", `function result():int64{return 12/* divide *//3%/* remainder */3;}`, "1\n"},
		{"void fallthrough", `function result():int64{Empty();Branch(false);return 42;}function Empty():void{}function Branch(x:boolean):void{if(x){return;}Empty();}`, "42\n"},
		{"void early return", `function result():int64{Guard(true);return 7;}function Guard(ok:boolean):void{if(ok){return;}Crash();}function Crash():int64{return 1/0;}`, "7\n"},
		{"call update skipped by break", `function result():int64{for(;true;Crash()){break;}return 9;}function Crash():void{let x=1/0;}`, "9\n"},
		{"void loop returns", `function result():int64{Walk();return 11;}function Walk():void{while(true){{return;}}}`, "11\n"},
		{"conditional lazy arguments", `function result():int64{return Sum(true?7:Crash(),false?Crash():8);}function Sum(a:int64,b:int64):int64{return a+b;}function Crash():int64{return 1/0;}`, "15\n"},
		{"conditional associativity", `function result():int64{return false?1:true?2:3;}`, "2\n"},
		{"conditional middle nesting", `function result():int64{return true?false?1:2:3;}`, "2\n"},
		{"conditional boolean", `function result():boolean{return true || false ? true : false;}`, "true\n"},
		{"conditional unary precedence", `function result():int64{return -(false?1:7)+(true?2:3)*4;}`, "1\n"},
		{"conditional loop clauses", `function result():int64{let n=0;for(let i=true?0:8;i<3?true:false;i+=i<2?1:2){n+=i;}return n;}`, "3\n"},
		{"do once", `function result():int64{let n=0;do {n++;} while(false);return n;}`, "1\n"},
		{"do continue tests false", `function result():int64{let n=0;do {n++;continue;} while(false);return n;}`, "1\n"},
		{"do break skips initial condition", `function result():int64{do {break;} while(1/0==0);return 7;}`, "7\n"},
		{"do return skips condition", `function result():int64{do {return 9;} while(1/0==0);return 0;}`, "9\n"},
		{"do body shadow", `function result():int64{let i=0;let n=0;do {i++;{const i=true;if(i){n+=2;}}} while(i<3);return n;}`, "6\n"},
		{"do in while", `function result():int64{let i=0;let n=0;while(i<3){i++;do {n++;break;} while(true);continue;}return n;}`, "3\n"},
		{"do void return", `function result():int64{Finish();return 11;}function Finish():void{do {return;} while(1/0==0);}`, "11\n"},
		{"uint64 maximum", `function result():uint64{return 18446744073709551615;}`, "18446744073709551615\n"},
		{"literal narrowing", `function result():int8{return int8(128);}`, "-128\n"},
		{"uint64 constructor", `function result():uint64{return uint64(18446744073709551615);}`, "18446744073709551615\n"},
		{"typed helper parameters", `function result():int16{return Add(12,30);}function Add(x:int16,y:int16):int16{return x+y;}`, "42\n"},
		{"typed conditional", `function result():uint16{let x:uint16=65535;return true?x:0;}`, "65535\n"},
		{"typed constant expression", `function result():int32{let x:int32=1+2*3;return x;}`, "7\n"},
		{"small integer loops", `function result():uint8{let n:uint8=0;for(let i:uint8=0;i<3;i++){n+=2;}return n;}`, "6\n"},
		{"wide shift count", `function result():uint8{let x:uint8=255;return uint8(x<<31);}`, "0\n"},
		{"radix arithmetic", `function result():int64{return 0x10+0b10+0o10+1_000;}`, "1026\n"},
		{"negative hex minimum", `function result():int64{return -0x8000_0000_0000_0000;}`, "-9223372036854775808\n"},
		{"hex uint64 maximum", `function result():uint64{return 0xFFFF_FFFF_FFFF_FFFF;}`, "18446744073709551615\n"},
		{"decimal leading zeroes", `function result():int64{return 0010+0008;}`, "18\n"},
		{"typed binary updates", `function result():uint8{let x:uint8=0b1111_1111;++x;return x;}`, "0\n"},
		{"prefix for initializer", `function result():int64{let x=0;for(++x;x<4;++x){if(x==2){continue;}}return x;}`, "4\n"},
		{"declaration order", `function result():int64{let x=1,y=x+2;return x*10+y;}`, "13\n"},
		{"mixed const declarations", `function result():int64{const a:uint8=255,b:uint8=a+1,flag=b==0;return flag?int64(a):0;}`, "255\n"},
		{"ordered update calls", `function result():int64{for(let i=0;i<2;++i,Guard(i)){}return 7;}function Guard(x:int64):void{if(x>0){return;}let bad=1/0;}`, "7\n"},
		{"ordered initializer calls", `function result():int64{let i=0;for(i=1,Guard(i);i<2;++i){}return i;}function Guard(x:int64):void{if(x==1){return;}let bad=1/0;}`, "2\n"},
		{"break skips update list", `function result():int64{let i=0,j=0;for(;true;++i,++j){break;}return i+j;}`, "0\n"},
		{"nested declaration lists", `function result():int64{let x=2,y=x;{let x=5,y=x+1;}return x+y;}`, "4\n"},
		{"switch all paths return", `function result():int64{switch(1){case 0:return 3;default:return 7;}}`, "7\n"},
		{"switch grouped labels", `function result():int64{switch(1){case 0:case 1:return 9;default:return 3;}}`, "9\n"},
		{"switch lazy labels", `function result():int64{switch(int64(1)){case 1:return 7;case Crash():return 3;default:return 0;}}function Crash():int64{return 1/0;}`, "7\n"},
		{"switch fallthrough skips label", `function result():int64{let n=0;switch(int64(1)){case 1:n=3;case Crash():n+=4;}return n;}function Crash():int64{return 1/0;}`, "7\n"},
		{"switch boolean", `function result():int64{switch(true){case false:return 3;default:return 8;}}`, "8\n"},
		{"switch promoted lazy label", `function result():int64_t{switch(uint8_t(1)){case 1:return 7;case int32_t(Crash()):return 3;default:return 0;}}function Crash():int64{return 1/0;}`, "7\n"},
		{"empty switch subject", `function result():int64{switch(7){}return 2;}`, "2\n"},
		{"switch loop break", `function result():int64{let n=0;switch(1){case 1:while(true){++n;break;}++n;break;default:--n;}return n;}`, "2\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, diagnostic, err := invoke(t, binary, tc.source)
			if err != nil {
				t.Fatalf("parse: %v %s", err, diagnostic)
			}
			m, err := kir.Decode(data)
			if err != nil {
				t.Fatalf("invalid KIR: %v\n%s", err, data)
			}
			code, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			path := filepath.Join(dir, "program.cpp")
			program := filepath.Join(dir, "program")
			if err := os.WriteFile(path, code, 0600); err != nil {
				t.Fatal(err)
			}
			if out, err := exec.Command("clang++", "-std=c++20", "-O2", path, "-o", program).CombinedOutput(); err != nil {
				t.Fatalf("backend compile: %v %s", err, out)
			}
			if out, err := exec.Command(program).CombinedOutput(); err != nil || string(out) != tc.want {
				t.Fatalf("result: %v %q want %q", err, out, tc.want)
			}
		})
	}
}

func TestCPPFrontendDiagnostics(t *testing.T) {
	binary := buildFrontend(t)
	for _, source := range []string{
		"", "/*", `function result():int64{return missing;}`,
		`function result():int64{return 9223372036854775808;}`,
		`function result():int64{return absent();}`,
		`function result():int64{return f(1);}function f():int64{return 1;}`,
		`function result(x:int64):int64{return x;}`,
		`function result():int64{return 1;}function result():int64{return 2;}`,
		`function result():int64{return 1;}function f(x:int64,x:int64):int64{return x;}`,
		`function result():int64{return 1>>>2;}`,
		`function result():int64{return 1;} garbage`,
		`function result():int64{return ` + strings.Repeat("(", 200) + `1` + strings.Repeat(")", 200) + `;}`,
	} {
		out, diagnostic, err := invoke(t, binary, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid input accepted or partial output: %v %s %s", err, out, diagnostic)
		}
	}
}

func TestCPPFrontendSanitizers(t *testing.T) {
	t.Setenv("ASAN_OPTIONS", "detect_leaks=0:halt_on_error=1")
	t.Setenv("UBSAN_OPTIONS", "halt_on_error=1")
	binary := buildFrontend(t, "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie")
	for i, source := range append(append([]string{`function result():int64{return (1+2)*3;}`}, frontendMemorySources...), `function result():int64{return `+strings.Repeat("-", 200)+`1;}`, "/*") {
		out, diagnostic, err := invoke(t, binary, source)
		if strings.Contains(diagnostic, "Sanitizer") || strings.Contains(diagnostic, "runtime error:") {
			t.Fatal(diagnostic)
		}
		if i < len(frontendMemorySources)+1 && err != nil || i >= len(frontendMemorySources)+1 && (err == nil || len(out) != 0 || diagnostic == "") {
			t.Fatalf("unexpected exit: %v %s", err, diagnostic)
		}
	}
	if _, err := exec.LookPath("valgrind"); err != nil {
		t.Skip("Valgrind unavailable")
	}
	plain := buildFrontend(t)
	checkLibraryMemory(t, binary)
	checkTargetWidthMemory(t, binary)
	for _, model := range []string{"ilp32", "lp64", "llp64"} {
		cmd := exec.Command("valgrind", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", plain, "--data-model", model)
		cmd.Stdin = strings.NewReader(dataModelSource)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("data model Valgrind: %v %s", err, out)
		}
	}
	for _, bits := range []string{"32", "64"} {
		cmd := exec.Command("valgrind", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", plain, "--pointer-bits", bits)
		cmd.Stdin = strings.NewReader(targetWidthSource)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("target Valgrind: %v %s", err, out)
		}
	}
	cmd := exec.Command("valgrind", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", plain, "--library")
	cmd.Stdin = strings.NewReader(memoryLibrarySource)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("library Valgrind: %v %s", err, out)
	}
	for _, source := range frontendMemorySources {
		cmd := exec.Command("valgrind", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", plain)
		cmd.Stdin = strings.NewReader(source)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Valgrind: %v %s", err, out)
		}
	}
}
