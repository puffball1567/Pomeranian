package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const recordLogicalSource = `type Callback=(v:int64)=>int64;
type Row={flag:boolean,other:boolean,callback:Callback};
function Index(x:int64):int64{return x&1;}
function Inc(v:int64):int64{return v+1;}
function Crash():boolean{return 1/0==0;}
function Bad():Callback{let x=1/0;return Inc;}
function Evaluate(x:int64):int64{
 let box={rows:[{flag:x<0,other:false,callback:Inc},{flag:x>0,other:true,callback:Inc}]};
 const original=box;
 box.rows[Index(x)].flag&&=x%3==0;
 box.rows[Index(x+1)].other||=x%5==0;
 let row:Row={flag:false,other:true,callback:null};
 row.flag&&=Crash();row.other||=Crash();row.callback??=null;row.callback??=Inc;row.callback??=Bad();
 for(let i=0;i<3;box.rows[Index(i)].flag||=i==1,++i){box.rows[Index(i)].other&&=i!=2;}
 const alter=(value:Row):Row=>{value.flag||=true;value.callback??=Inc;return value;};
 let score=0;for(const [i,r] of box.rows.entries()){if(r.flag){score+=1<<(i*2);}if(r.other){score+=1<<(i*2+1);}}
 return score+row.callback(x)+(alter(row).flag?32:0)+(original.rows[0].flag?64:0);
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordLogicalDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordLogicalSource, func(x int64) int64 {
		type row struct {
			flag, other bool
			callback    func(int64) int64
		}
		inc := func(v int64) int64 { return v + 1 }
		box := struct{ rows [2]row }{[2]row{{x < 0, false, inc}, {x > 0, true, inc}}}
		original := box
		i, j := x&1, (x+1)&1
		if box.rows[i].flag {
			box.rows[i].flag = x%3 == 0
		}
		if !box.rows[j].other {
			box.rows[j].other = x%5 == 0
		}
		r := row{false, true, nil}
		if r.callback == nil {
			r.callback = inc
		}
		for i := 0; i < 3; i++ {
			if box.rows[i&1].other {
				box.rows[i&1].other = i != 2
			}
			if !box.rows[i&1].flag {
				box.rows[i&1].flag = i == 1
			}
		}
		var score int64
		for i, r := range box.rows {
			if r.flag {
				score += 1 << uint(i*2)
			}
			if r.other {
				score += 1 << uint(i*2+1)
			}
		}
		if original.rows[0].flag {
			score += 64
		}
		return score + r.callback(x) + 32
	})
}

func TestCPPFrontendRecordLogicalRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`const p={flag:false};p.flag&&=true;return 0;`,
		`let p={flag:false};p.flag&&=1;return 0;`,
		`let p={flag:1};p.flag||=2;return 0;`,
		`let p={flag:false};p.flag??=true;return 0;`,
		`let p={f:Inc};p.f&&=Inc;return 0;`,
		`let p={f:Inc};p.f??=Wrong;return 0;`,
		`let p={f:Inc};p.f??=Missing;return 0;`,
		`p.flag||=true;let p={flag:false};return 0;`,
		`let p={flags:[false]};p.flags[1]||=true;return 0;`,
		`let p={flags:[false]};p.flags[true]||=true;return 0;`,
		`let p={flag:true};p.missing&&=false;return 0;`,
		`const p={flag:false};const f=():int64=>{p.flag||=true;return 0;};return f();`,
	} {
		source := `function Inc(v:int64):int64{return v+1;}function Wrong(v:boolean):int64{return 0;}function result():int64{` + body + `}`
		if out, diagnostic, err := invoke(t, frontend, source); err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid logical write accepted: %s", body)
		}
	}
}

func TestCPPFrontendRecordLogicalTraps(t *testing.T) {
	for _, body := range []string{
		`let p={flag:true};p.flag&&=1/0==0;return 0;`,
		`let p={flag:false};p.flag||=1/0==0;return 0;`,
		`let p={flags:[false]};let i=1;p.flags[i]&&=true;return 0;`,
		`let p={flags:[true]};let i=-1;p.flags[i]||=false;return 0;`,
		`let p:Row={f:null};p.f??=Bad();return 0;`,
	} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, `type Row={f:()=>int64};function Bad():()=>int64{let x=1/0;return Value;}function Value():int64{return 1;}function result():int64{`+body+`}`)
		})
	}
}

func TestCPPFrontendRecordLogicalSelectors(t *testing.T) {
	out, diagnostic, err := invoke(t, buildFrontend(t), `function First():int64{return 0;}function Second():int64{return 0;}function RHS():boolean{return true;}function result():int64{let p=[{flags:[false]}];p[First()].flags[Second()]||=RHS();return p[0].flags[0]?1:0;}`)
	if err != nil {
		t.Fatalf("%v %s", err, diagnostic)
	}
	m, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, f := range m.Functions {
		names[f.Symbol] = f.Name
	}
	found := false
	for _, f := range m.Functions {
		if f.Name != "result" {
			continue
		}
		for _, s := range f.Body {
			if s.Op != "block" {
				continue
			}
			if len(s.Body) != 3 {
				t.Fatal("selectors not staged before guard")
			}
			for i, name := range []string{"First", "Second"} {
				v := s.Body[i].Value
				if s.Body[i].Op != "declare" || v == nil || names[v.Target] != name {
					t.Fatal("selector order changed")
				}
			}
			guard := s.Body[2]
			if guard.Op != "if" || len(guard.Then) != 1 || len(guard.Else) != 0 {
				t.Fatal("missing lazy guard")
			}
			write := guard.Then[0]
			if write.Op != "value-set" || write.Value == nil || names[write.Value.Target] != "RHS" || len(write.Path) != 3 {
				t.Fatal("RHS not confined to guarded write")
			}
			for _, i := range []int{0, 2} {
				if write.Path[i].Index == nil || write.Path[i].Index.Op != "variable" {
					t.Fatal("selector call repeated in write")
				}
			}
			found = true
		}
	}
	if !found {
		t.Fatal("logical update not found")
	}
}
