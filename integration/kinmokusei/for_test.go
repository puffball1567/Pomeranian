package kirbridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestBridgeForPostEdges(t *testing.T) {
	value := kir.Expression{Op: "constant", Type: kir.TypeU32, Value: "7"}
	post := []kir.Statement{{Op: "assign", Name: "outer", Type: kir.TypeU32, Value: &value}}
	jump := kir.Statement{Op: "continue"}
	stop := kir.Statement{Op: "break"}
	ret := kir.Statement{Op: "return", Value: &value}
	seq := kir.Statement{Op: "block", Body: []kir.Statement{post[0], jump}}
	for _, tc := range []struct {
		name       string
		body, want []kir.Statement
		falls      bool
	}{
		{"empty", nil, []kir.Statement{}, true},
		{"continue", []kir.Statement{jump}, []kir.Statement{seq}, false},
		{"break", []kir.Statement{stop}, []kir.Statement{stop}, false},
		{"return", []kir.Statement{ret}, []kir.Statement{ret}, false},
		{"block", []kir.Statement{{Op: "block", Body: []kir.Statement{jump}}}, []kir.Statement{{Op: "block", Body: []kir.Statement{seq}}}, false},
		{"one arm", []kir.Statement{{Op: "if", Then: []kir.Statement{jump}}}, []kir.Statement{{Op: "if", Then: []kir.Statement{seq}, Else: []kir.Statement{}}}, true},
		{"two jumps", []kir.Statement{{Op: "if", Then: []kir.Statement{jump}, Else: []kir.Statement{stop}}}, []kir.Statement{{Op: "if", Then: []kir.Statement{seq}, Else: []kir.Statement{stop}}}, false},
		{"return or continue", []kir.Statement{{Op: "if", Then: []kir.Statement{ret}, Else: []kir.Statement{jump}}}, []kir.Statement{{Op: "if", Then: []kir.Statement{ret}, Else: []kir.Statement{seq}}}, false},
		{"inner loop", []kir.Statement{{Op: "while", Body: []kir.Statement{jump}}}, []kir.Statement{{Op: "while", Body: []kir.Statement{jump}}}, true},
		{"nested normalized for", []kir.Statement{{Op: "block", Body: []kir.Statement{{Op: "while", Body: []kir.Statement{seq}}}}}, []kir.Statement{{Op: "block", Body: []kir.Statement{{Op: "while", Body: []kir.Statement{seq}}}}}, true},
		{"retain unreachable", []kir.Statement{stop, post[0]}, []kir.Statement{stop, post[0]}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, _ := json.Marshal(tc.body)
			got, falls := sequenceForPost(tc.body, post)
			if falls != tc.falls || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v / %v; want %+v / %v", got, falls, tc.want, tc.falls)
			}
			after, _ := json.Marshal(tc.body)
			if string(before) != string(after) {
				t.Fatal("rewrote caller's nested statement slices")
			}
		})
	}
	if got, falls := sequenceForPost([]kir.Statement{jump}, nil); falls || len(got) != 1 || got[0].Op != "continue" {
		t.Fatal("absent post added work on a continue edge")
	}
}

func TestBridgeForBoundaries(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"initializer escape", "for(let i:uint32=0;i<3;i++){}return i;", "frontend:"},
		{"body escape", "for(;;){let x:uint32=1;break;}return x;", "frontend:"},
		{"body binding in post", "for(;false;x++){let x:uint32=0;}return 0;", "frontend:"},
		{"integer condition", "for(;1;){}return 0;", "frontend:"},
		{"constant post update", "for(const i:uint32=0;i<3;i++){}return 0;", "frontend:"},
		{"default machine integer", "for(let i=0;i<3;i++){}return 0;", "unsupported scalar type"},
		{"after continue", "for(let i:uint32=0;i<3;i++){continue;i++;}return 0;", "follows return or loop jump"},
		{"after break", "for(let i:uint32=0;i<3;i++){break;i++;}return 0;", "follows return or loop jump"},
		{"after return", "for(let i:uint32=0;i<3;i++){return i;i++;}return 0;", "return must be final"},
		{"labeled loop", "outer:for(let i:uint32=0;i<3;i++){continue outer;}return 0;", "statement"},
		{"slice initializer", "for(let a:uint32[]=[];false;){}return 0;", "only fixed-length scalar arrays are connected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input.km")
			source := "function Next(i:uint32):uint32{return i+1;}function result():uint32{" + tc.body + "}"
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			m, err := CheckAndLower([]string{path}, "result")
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(m.Functions) != 0 {
				t.Fatalf("got %v, want %q and no partial module", err, tc.want)
			}
		})
	}
}
