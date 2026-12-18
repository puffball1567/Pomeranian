package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// An opt-in timing probe, not a performance threshold for correctness CI.
// Compare release builds and validate every checksum before reporting medians.
func TestCPPFrontendRuntimeProbe(t *testing.T) {
	dir := os.Getenv("KIR_RUNTIME_PROBE_DIR")
	if dir == "" {
		t.Skip("set KIR_RUNTIME_PROBE_DIR to a disposable output directory")
	}
	baseline := os.Getenv("KIR_RUNTIME_PROBE_BASELINE")
	if baseline != "" {
		var err error
		baseline, err = filepath.Abs(baseline)
		if err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(baseline); err != nil || !info.Mode().IsRegular() {
			t.Fatalf("baseline must be an existing reference executable: %s", baseline)
		}
		outputDir, err := filepath.Abs(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"generated", "native", "go"} {
			if baseline == filepath.Join(outputDir, name) {
				t.Fatal("baseline executable must be outside the output build paths")
			}
		}
	}
	data, diagnostic, err := invoke(t, buildFrontend(t), runtimeProbeSource)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	code, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, fn := range m.Functions {
		symbols[fn.Name] = fn.Symbol
	}
	driver, err := os.ReadFile("testdata/runtime_probe_driver.hpp")
	if err != nil {
		t.Fatal(err)
	}
	driverText := strings.NewReplacer("PROBE_INTEGER", symbols["EvaluateInteger"], "PROBE_TEXT", symbols["EvaluateText"]).Replace(string(driver))
	code = append(code, []byte(driverText)...)
	generated := filepath.Join(dir, "generated.cpp")
	if err := os.WriteFile(generated, code, 0600); err != nil {
		t.Fatal(err)
	}
	check := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", "testdata/runtime_probe_native.cpp", "--", "-std=c++20", "-Itestdata")
	if out, err := check.CombinedOutput(); err != nil {
		t.Fatalf("native reference static check: %v %s", err, out)
	}
	for _, name := range []string{"generated", "native", "go"} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		var cmd *exec.Cmd
		if name == "go" {
			cmd = exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", filepath.Join(dir, name), "testdata/runtime_probe_reference.go")
		} else {
			source := generated
			if name == "native" {
				source = "testdata/runtime_probe_native.cpp"
			}
			cmd = exec.CommandContext(ctx, "clang++", "-std=c++20", "-O2", source, "-o", filepath.Join(dir, name))
		}
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("build %s: %v %s", name, err, out)
		}
	}
	cases := []struct {
		name, kind string
		iterations int
		length     int
	}{
		{"integer", "integer", 30000000, 0},
		{"text32", "text", 300000, 32},
		{"text4096", "text", 100000, 4096},
	}
	var report strings.Builder
	fmt.Fprintln(&report, "case,variant,iterations,bytes,checksum,median_ms,min_ms,max_ms")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			names := []string{"generated", "native", "go1", "go12"}
			if baseline != "" {
				names = append([]string{"baseline"}, names...)
			}
			samples := map[string][]float64{}
			var expected string
			// One discarded warm-up per variant, then seven rotated repetitions.
			for repetition := -1; repetition < 7; repetition++ {
				for j := 0; j < len(names); j++ {
					name := names[(j+repetition+len(names))%len(names)]
					binary, procs := name, "1"
					if name == "go1" || name == "go12" {
						binary = "go"
					}
					if name == "go12" {
						procs = "12"
					}
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					executable := filepath.Join(dir, binary)
					if name == "baseline" {
						executable = baseline
					}
					cmd := exec.CommandContext(ctx, executable, c.kind, strconv.Itoa(c.iterations), "123456789", strconv.Itoa(c.length))
					cmd.Env = append(os.Environ(), "GOMAXPROCS="+procs, "GOGC=100")
					out, err := cmd.CombinedOutput()
					cancel()
					if err != nil {
						t.Fatalf("run %s: %v %s", name, err, out)
					}
					parts := strings.Fields(string(out))
					if len(parts) != 2 {
						t.Fatalf("invalid measurement %s: %s", name, out)
					}
					if expected == "" {
						expected = parts[0]
					} else if parts[0] != expected {
						t.Fatalf("checksum mismatch %s: got %s want %s", name, parts[0], expected)
					}
					ns, err := strconv.ParseUint(parts[1], 10, 64)
					if err != nil || ns == 0 {
						t.Fatalf("invalid duration %s", parts[1])
					}
					if repetition >= 0 {
						samples[name] = append(samples[name], float64(ns)/1e6)
					}
				}
			}
			for _, name := range names {
				s := samples[name]
				sort.Float64s(s)
				fmt.Fprintf(&report, "%s,%s,%d,%d,%s,%.3f,%.3f,%.3f\n", c.name, name, c.iterations, c.length, expected, s[3], s[0], s[6])
				t.Logf("%s: median %.3f ms (min %.3f, max %.3f), checksum %s", name, s[3], s[0], s[6], expected)
			}
		})
	}
	if err := os.WriteFile(filepath.Join(dir, "results.csv"), []byte(report.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

const runtimeProbeSource = `function EvaluateInteger(n:int64,seed:uint64):uint64{
 let x=seed;let sum:uint64=0;
 for(let i=0;i<n;i++){
  x^=x<<13;x^=x>>7;x^=x<<17;
  if((x&uint64(7))==uint64(0)){sum+=x*uint64(3);}else{sum^=x+uint64(i);}
 }
 return sum^x;
}
class Packet{
 data:string;size:uint64;rows:[4]uint64;
 constructor(s:string,x:uint64){
  if((x&uint64(1))==uint64(0)){const adjusted=x+uint64(17);this.data=s+"!";this.size=uint64(len(this.data));this.rows=[x,this.size,adjusted,this.size^x];}
  else{const adjusted=x+uint64(17);this.data=s+"??";this.size=uint64(len(this.data));this.rows=[x,this.size,adjusted,this.size^x];}
 }
}
function EvaluateText(n:int64,seed:uint64,s:string):uint64{
 let x=seed;let sum:uint64=0;
 for(let i=0;i<n;i++){
  x^=x<<13;x^=x>>7;x^=x<<17;
  const p=new Packet(s,x);let copy=p;copy.data+="?";copy.rows[0]^=x;
  const index=int64(x%p.size);const slot=int64(x&uint64(3));
  sum+=uint64(p.data[index])+uint64(copy.data[len(copy.data)-1])+p.size+uint64(len(copy.data))+p.rows[slot]+copy.rows[0];
 }
 return sum^x;
}
function result():uint64{return EvaluateInteger(5,uint64(123456789));}`
