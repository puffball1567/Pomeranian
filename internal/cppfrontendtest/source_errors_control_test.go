package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func TestCPPFrontendSourceErrorsControlFlow(t *testing.T) {
	source := `function Evaluate(n:int64):int64{
 let score=0;
 for(let i:int64=0;i<8;i++){
  try{if(i==n%8){throw i;}if(i==2){continue;}if(i==6){break;}score+=i;}
  catch(error){score+=error*7;continue;}
  score+=100;
 }
 switch(n%3){case 0:try{throw 4;}catch(error){score+=error;break;}
 case 1:try{score+=1;break;}catch(error){score+=error;break;}
 default:score+=3;}
 return score;
 }function result():int64{return Evaluate(3);}`
	m, cpp := sourceErrorNative(t, source)
	var evaluate string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", evaluate))...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	for n := int64(-32); n <= 32; n++ {
		var score int64
		for i := int64(0); i < 8; i++ {
			if i == n%8 {
				score += i * 7
				continue
			}
			if i == 2 {
				continue
			}
			if i == 6 {
				break
			}
			score += i + 100
		}
		switch n % 3 {
		case 0:
			score += 4
		case 1:
			score++
		default:
			score += 3
		}
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, score)
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
