package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

func constructorSwitchEffectShapes() []string {
	return []string{
		`class A{x:int64;constructor(n:int64){if(n>0){let total=38;switch(n){case 1:total+=4;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{base:int64=40;x:int64;constructor(n:int64){if(n>0){switch(n){case 1:if(n==1){this.base++;break;}this.base+=9;default:this.base++;}this.x=this.base+1;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{x:int64;constructor(n:int64){if(n>0){let total=38;let i=0;while(i<3){i++;switch(i){case 1:total++;continue;case 2:total+=2;break;default:total++;}}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{x:int64;constructor(n:int64){if(n>0){let total=39;switch(n){case 0:total+=9;break;default:total++;case 2:total+=2;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(3).x;}`,
		`function Case(p:Box<int64>,value:int64):int64{boxWrite(p,boxRead(p)+1);return value;}class A{x:int64;constructor(n:int64){if(n>0){let p:Box<int64>=box(0);switch(n){case Case(p,0):break;case Case(p,1):break;default:boxWrite(p,100);}this.x=40+boxRead(p);}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{x:int64;constructor(n:int64){if(n>0){let total=0;switch("a\0"){case "a\0":{const n=42;total=n;}break;default:total=1;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{x:int64;constructor(n:int64){if(n>0){let total=40;outer:for(let i=0;i<4;i++){switch(i){case 0:total++;continue outer;case 1:total++;break outer;default:total+=10;}}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`function Finish(v:int64):void{}class A{x:int64;constructor(n:int64){if(n>0){let total=40;let i=0;do{defer Finish(i);switch(i){case 0:total++;break;default:total++;}i++;}while(i<2);this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{x:int64;constructor(n:int64){if(n>0){let total=40;for(let i=0;i<2;i++){switch(i){case 0:switch(n){case 1:total++;break;default:total+=10;}break;default:total++;}}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class H{static set increment(p:Box<int64>){boxWrite(p,boxRead(p)+1);}}class A{x:int64;constructor(n:int64){if(n>0){let p:Box<int64>=box(41);switch(n){case 1:H.increment=p;break;default:boxWrite(p,0);}this.x=boxRead(p);}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{rows:[2]int64=[20,21];x:int64;constructor(n:int64){if(n>0){switch(n){case 1:this.rows[1]++;break;default:this.rows[0]++;}this.x=this.rows[0]+this.rows[1];}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class A{x:int64;constructor(n:int64){if(n>0){let total=40;switch(n){case 1:break;default:total=0;}switch(n){case 1:total+=2;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
	}
}
func constructorSwitchEffectRejections() []string {
	bodies := []string{
		`if(n>0){let total=0;while(total<1){switch(n){default:this.x=42;}total++;}this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case 1:this.x=42;}this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case 1:continue;default:break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){let total=0;switch(n){case 1:total=this.x;break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(this.x){case 1:break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case this.x:break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case 1:{const total=42;}break;}this.x=total;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case 1:break absent;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){while(n>0){switch(n){case 1:continue absent;default:break;}break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){let total=40;switch(n){case 1:total+=2;break;case 1:total++;}this.x=total;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case "bad":break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case 1:defer Finish(n);break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){let total=40;switch(n){case 1:total=value;const value=42;}this.x=total;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){switch(n){case 1:Inspect(this);break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){while(n>0){switch(n){default:this.x+=1;}break;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
	}
	var result []string
	for _, body := range bodies {
		result = append(result, `function Finish(v:int64):void{}function Inspect(v:A):void{}class A{x:int64;y:int64;constructor(n:int64){`+body+`}}function result():int64{return 42;}`)
	}
	return append(result, `class A{readonly base:int64=40;x:int64;constructor(n:int64){if(n>0){switch(n){case 1:this.base++;}this.x=42;}else{this.x=42;}}}function result():int64{let a=new A(1);switch(1){case 1:a.base++;}return a.x;}`)
}
func TestCPPFrontendConstructorSwitchEffectsShapes(t *testing.T) {
	for _, source := range constructorSwitchEffectShapes() {
		m := classStaticSetterModule(t, source, false)
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
func TestCPPFrontendConstructorSwitchEffectsRejections(t *testing.T) {
	for i, source := range constructorSwitchEffectRejections() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		e, ok := err.(*exec.ExitError)
		if !ok || e.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
}
func TestCPPFrontendConstructorSwitchEffectsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorSwitchEffectsSource(false)}}
	for _, s := range constructorSwitchEffectShapes() {
		cases = append(cases, compilerMemoryCase{source: s})
	}
	for _, s := range constructorSwitchEffectRejections() {
		cases = append(cases, compilerMemoryCase{source: s, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d constructor-switch inputs preserve output/diagnostics under ASan/UBSan and Valgrind", len(cases))
}
func TestCPPFrontendConstructorSwitchEffectsOwnershipRejection(t *testing.T) {
	s := `class H{static set take(p:Box<int64>){const owned=p;}}class A{x:int64;constructor(n:int64){if(n>0){const p:Box<int64>=box(42);switch(n){default:H.take=p;break;}this.x=boxRead(p);}else{this.x=42;}}}function result():int64{return new A(1).x;}`
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(s))
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "after consume") {
		t.Fatal("constructor switch reused consumed owner", err)
	}
}
