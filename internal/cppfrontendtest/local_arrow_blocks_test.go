package cppfrontendtest

import (
	"strings"
	"testing"
)

const localArrowBlocksSource = `type Callback=(value:int64)=>int64;
function Factory():Callback{return (value:int64):int64=>{
 let total=value;for(let i=0;i<3;i++){if(i==1){continue;}total+=i;}
 switch(value&3){case 0:total+=2;break;case 1:total+=3;break;default:total+=4;}
 const array=[total,value];const [first,second]=array;
 return first+second;
};}
function Evaluate(x:int64):int64{
 const F=100;
 const run=(F:int64):int64=>{
  let total=F;
  const pair=[1,2];for(const [index,value] of pair.entries()){total+=index+value;}
  let count=0;do{total++;count++;}while(count<2);
  while(count>0){total++;count--;}
  const nested=(value:int64):int64=>{if(value<0){return value-1;}else{return value+1;}};
  return total+nested(F);
 };
 const nothing=():void=>{let x=1;x++;return;};nothing();
 return run(x)+Factory()(x);
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendLocalArrowBlocksDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, localArrowBlocksSource, func(x int64) int64 {
		factory := func() func(int64) int64 {
			return func(value int64) int64 {
				total := value
				for i := 0; i < 3; i++ {
					if i == 1 {
						continue
					}
					total += int64(i)
				}
				switch value & 3 {
				case 0:
					total += 2
				case 1:
					total += 3
				default:
					total += 4
				}
				return total + value
			}
		}
		run := func(value int64) int64 {
			total := value
			for index, v := range [2]int64{1, 2} {
				total += int64(index) + v
			}
			total += 4
			nested := func(v int64) int64 {
				if v < 0 {
					return v - 1
				}
				return v + 1
			}
			return total + nested(value)
		}
		return run(x) + factory()(x)
	})
}

func TestCPPFrontendLocalArrowBlockRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let f=():int64=>{if(true){return outer;}return 0;};`,
		`let f=():int64=>{if(false){return 0;}else{return outer;}};`,
		`let f=():int64=>{let i=0;while(i<outer){i++;}return i;};`,
		`let f=():int64=>{outer=1;return 0;};`,
		`let f=():int64=>{array[0]=1;return 0;};`,
		`let f=():int64=>{array[0]+=1;return 0;};`,
		`let f=():int64=>{let a=[1];return a[outer];};`,
		`let f=():int64=>{switch(1){case outer:return 1;default:return 0;}};`,
		`let f=():int64=>{switch(1){case 1:return outer;default:return 0;}};`,
		`let f=():int64=>{for(const v of array){return v;}return 0;};`,
		`let f=():int64=>{return F(1);};let F=1;`,
		`let f=(x:int64):int64=>{let g=():int64=>{return x;};return g();};`,
	} {
		source := `function F(x:int64):int64{return x;}function result():int64{let outer=1;let array=[1];` + body + `return 0;}`
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "local arrow capture is not supported") {
			t.Fatalf("capture not rejected: %s: %v %s", body, err, diagnostic)
		}
	}
	for _, body := range []string{
		`let f=():int64=>{let x=1;};`,
		`let f=(x:int64):int64=>{if(x>0){return 1;}};`,
		`let f=():int64=>{return "bad";};`,
		`let f=():void=>{return 1;};`,
		`let f=():int64=>{break;return 0;};`,
		`let f=():int64=>{continue;return 0;};`,
		`let f=():int64=>{return x;let x=1;};`,
		`let f=():int64=>{const a=[1];a[0]=2;return 0;};`,
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid block arrow accepted: %s", body)
		}
	}
}

func TestCPPFrontendLocalArrowBlockTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function result():int64{let f=(index:int64):int64=>{let a=[1];return a[index];};return f(1);}`)
}
