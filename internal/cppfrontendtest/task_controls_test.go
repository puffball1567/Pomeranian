package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendTaskControlsDifferential(t *testing.T) {
	dir := filepath.Join("testdata", "task_controls")
	source, err := os.ReadFile(filepath.Join(dir, "main.pome"))
	if err != nil {
		t.Fatal(err)
	}
	module := taskSourceModule(t, string(source))
	if !module.RequiresNativeThreads() {
		t.Fatal("task control lost thread requirement")
	}
	checkDecisionModule(t, dir, module, []string{"-pthread"}, "clang++", "g++")
}

func TestCPPFrontendTaskControlsRejections(t *testing.T) {
	const prefix = `function Work(x:int64):int64{return x;}
function Bad(x:int64):int64{const hidden=box(x);return boxRead(hidden);}
function result():int64{let job:Task<int64>=null;`
	for _, tc := range []struct{ name, body, want string }{
		{"worker in label", `switch(int64(0)){case taskJoin(startTask(Bad,1)).value:break;}`, "task worker"},
		{"worker in subject", `switch(taskJoin(startTask(Bad,1)).value){case 1:break;}`, "task worker"},
		{"worker in loop", `while(false){job=startTask(Bad,1);}`, "task worker"},
		{"worker in case", `switch(1){case 0:job=startTask(Bad,1);}`, "task worker"},
		{"case scope", `switch(1){case 0:{const local=startTask(Work,1);}case 1:job=local;}`, "unknown value"},
		{"wrong result", `while(false){const wrong:Task<boolean>=startTask(Work,1);}`, "contextual Task"},
		{"handle condition", `while(job){break;}`, "condition requires"},
		{"handle subject", `switch(job){default:break;}`, "switch"},
		{"handle storage", `while(false){const obj={job};}`, "Task aggregate storage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(prefix+tc.body+"return 0;}"))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q with no output, got %v (%d bytes)", tc.want, err, len(out))
			}
		})
	}
}
