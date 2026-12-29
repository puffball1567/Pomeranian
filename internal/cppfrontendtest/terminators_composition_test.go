package cppfrontendtest

import (
	"fmt"
	"testing"
)

const optionalTerminatorBytesSource = `const WORD:string="A\x00\xff"
type Row={text:string
 count:int64}
function Evaluate(x:int64):string{
 const row:Row={text:WORD,count:x%31}
 const capture=(v:int64):string=>row.text+formatInteger(v)
 const values=map([row.count,int64(2)],capture)
 let text=values[0]
 text+=values[1]
 return text+§first
second:${row.count}§
}
function result():int64{return len(Evaluate(5))}`

func TestCPPFrontendOptionalTerminatorsBytes(t *testing.T) {
	checkTemplateOutput(t, templateSource(optionalTerminatorBytesSource), func(x int64) string {
		n := x % 31
		return fmt.Sprintf("A\x00\xff%dA\x00\xff2first\nsecond:%d", n, n)
	}, false)
}

func TestCPPFrontendOptionalTerminatorsNativeImports(t *testing.T) {
	source := `import cpp {Reset,Calls,Add,AppendText} from "demo"
function Evaluate(x:int64):string{
 Reset()
 const a=Add
 (uint64(x),1)
 const text=AppendText("a","b")
 return §${a}|${text}|${Calls()}§
}
function result():int64{return len(Evaluate(5))}`
	checkTemplateOutput(t, templateSource(source), func(x int64) string {
		return fmt.Sprintf("%d|ab|2", uint64(x)+1)
	}, true)
}
