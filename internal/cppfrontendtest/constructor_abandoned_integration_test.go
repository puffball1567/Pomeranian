package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"testing"
)

func TestCPPFrontendConstructorAbandonedCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/constructor-abandoned/main.kirsrc"}, nil, &out, &diag); err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendConstructorAbandonedLibrary(t *testing.T) {
	checkConstructorTryFieldsLibrary(t, `
import {Check} from "./errors.kirsrc";
class A{
 value:uint64;
 constructor(n:uint64){
  const code=int64(n%uint64(97))-48;
  try{
   if(code>=0){this.value=n+1;}
   else{this.value=n+99;Check(code);throw code;}
  }catch(error){this.value=n+uint64(error)+2;}
 }
}
export function Run(n:uint64):uint64{return new A(n).value;}
export c function adjusted(n:uint64):uint64{return Run(n);}
`)
}
