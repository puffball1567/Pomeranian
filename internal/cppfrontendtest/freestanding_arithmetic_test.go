package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

const freestandingArithmeticSource = `function Evaluate(x:int64):int64{
 const a=int8(x);const b=x<0?int8(-7):int8(7);
 const added=checkedAdd(a,b);const subtracted=checkedSub(a,b);const multiplied=checkedMul(a,b);
 assert(added.value==int8(a+b));
 return int64(added.value)+int64(subtracted.value)+int64(multiplied.value)+
  int64(saturatingAdd(a,b))+int64(saturatingSub(a,b))+int64(saturatingMul(a,b))+
  (added.overflow?1:0)+(subtracted.overflow?2:0)+(multiplied.overflow?4:0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFreestandingArithmetic(t *testing.T) {
	frontend := buildFrontend(t)
	withoutRecordCap := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}
	if output, err := sourcecompiler.Generate(context.Background(), withoutRecordCap, strings.NewReader(freestandingArithmeticSource)); err == nil || len(output) != 0 {
		t.Fatalf("checked result accepted without a record cap: %v", err)
	}
	options := sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true, FreestandingMaxRecordFields: 2}
	cpp, err := sourcecompiler.Generate(context.Background(), options, strings.NewReader(freestandingArithmeticSource))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", func(x int64) int64 {
		a, b := int8(x), int8(7)
		if x < 0 {
			b = -7
		}
		add, sub, mul := int16(a)+int16(b), int16(a)-int16(b), int16(a)*int16(b)
		clamp := func(value int16) int64 {
			if value < -128 {
				return -128
			}
			if value > 127 {
				return 127
			}
			return int64(value)
		}
		result := int64(int8(add)) + int64(int8(sub)) + int64(int8(mul)) + clamp(add) + clamp(sub) + clamp(mul)
		if add < -128 || add > 127 {
			result++
		}
		if sub < -128 || sub > 127 {
			result += 2
		}
		if mul < -128 || mul > 127 {
			result += 4
		}
		return result
	})
}
