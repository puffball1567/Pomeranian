package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const constructorAbandonedHooks = `function Finish(v:int64):void{}function Inspect(v:A):void{Finish(v.x+v.y+v.base);}`

func constructorAbandonedShapes() []string {
	bodies := []string{
		`if(n<=0){this.x=1;throw n;}else{this.x=40;}`,
		`if(n>0){this.x=40;}else{this.x=1;throw n;}`,
		`if(n<=0){this.y=10;throw n;}else{this.x=40;}`,
		`if(n<=0){const scoped=box(40);defer Finish(boxRead(scoped));this.x=boxRead(scoped);this.x+=2;throw n;}else{this.x=40;}`,
		`if(n<=0){this.base+=5;this.x=this.base;throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;this.y=2;Inspect(this);throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;this.y=2;switch(n){case 0:this.x++;break;default:this.x+=2;}throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;for(let i=0;i<2;i++){this.x++;}throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;try{throw n;}catch(inner){this.x+=inner;throw inner;}}else{this.x=40;}`,
		`if(n<=0){this.x=40;const read=():int64=>1;Finish(read());throw n;}else{const read=():int64=>40;this.x=read();}`,
		`if(n<=0){this.x=40;if(n<0){throw n;}else{throw n+1;}}else{this.x=40;}`,
		`if(n<=0){this.x=40;try{const p=box(n);throw boxRead(p);}catch(inner){Finish(inner);}throw n;}else{this.x=40;}`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, constructorAbandonedHooks+`class A{base:int64=7;x:int64;y:int64;constructor(n:int64){try{`+body+`this.y=2;this.x+=this.y;}catch(e){this.x=42;this.y=0;}}}function result():int64{return new A(1).x+new A(0).x+new A(-1).x-84;}`)
	}
	return append(sources,
		`class A{readonly x:int64;constructor(n:int64){try{if(n<=0){this.x=1;throw n;}else{this.x=42;}}catch(e){this.x=42;}}}function result():int64{return new A(1).x+new A(0).x-42;}`,
		`class A{x:[2]int64;constructor(n:int64){try{if(n<=0){this.x=[20,22];this.x[0]+=1;throw n;}else{this.x=[20,22];}}catch(e){this.x=[20,22];}}}function result():int64{return new A(0).x[0]+new A(1).x[1];}`)
}

func TestCPPFrontendConstructorAbandonedShapes(t *testing.T) {
	for i, source := range constructorAbandonedShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := classStaticSetterModule(t, source, false)
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
