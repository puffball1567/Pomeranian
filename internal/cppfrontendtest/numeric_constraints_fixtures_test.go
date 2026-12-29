package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"slices"
	"strings"
)

const numericConstraintHelpers = `
export function Add<T extends number = int64>(a:T,b:T=a):T{return a+b;}
export function Contract<T extends number>(a:T,b:T,unit:T):T{return a*b-unit;}
export function Divide<T extends number>(a:T,b:T):T{if(b==b-b){return a;}return a/b;}
export function Lower<T extends ordered>(a:T,b:T):T{return a<=b?a:b;}
export function Equal<T extends comparable>(a:T,b:T):boolean{return a==b;}
export function Forward<T extends number,U extends number=T>(a:U,b:U):U{return Add<U>(a,b);}
export function FromInteger<T extends integer>(a:T,b:T):T{return Add<T>(a,b);}
export function Fold<T extends number>(seed:T,...values:Array<T>):T{let total=seed;for(const v of values){total+=v;}return total;}
export function Swap<T extends number>(values:[2]T):[2]T{return [values[1],values[0]];}
export function Calculate<T extends number>(a:T,b:T):[11]T{let sum=a;sum+=b;const difference=a-b;let product=sum;product*=difference;product=Divide(product,b);return [sum,difference,a*b,Divide(a,b),+a,-a,-(-a),product,Lower(a,b),Add(a),Fold(a,a,b,-a)];}
export function Floats<T extends floating = float64,U extends floating=T>(a:U,b:U):[4]U{return [a/b,(a+b)*(a-b),-a,Forward<U>(a,b)];}
`

func numericConstraintFamilies() []collectionFixture {
	var out []collectionFixture
	for _, f := range collectionFixtures() {
		if f.name != "boolean" && f.name != "string" {
			out = append(out, f)
		}
	}
	return out
}

func numericConstraintFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range numericConstraintFamilies() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64):{values:Array<%s>,flags:[3]boolean}{const a:%s=%s;const b:%s=%s;const v=API.Calculate(a,b);const f:(a:%s,b:%s)=>%s=API.Add;const pair=API.Swap([a,b]);return {values:[v[0],v[1],v[2],v[3],v[4],v[5],v[6],v[7],v[8],v[9],v[10],f(a,b),API.Forward<%s>(a,b),pair[0],API.Contract(a,b,%s(1))],flags:[API.Equal(a,b),a<b,a!=a]};}
`, f.name, f.name, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"), f.name, f.name, f.name, f.name, f.name)
		if f.name == "float32" || f.name == "float64" {
			fmt.Fprintf(&s, `function Float%s(x:uint64,y:uint64):[4]%s{const a:%s=%s;const b:%s=%s;return API.Floats<%s>(a,b);}
`, f.name, f.name, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"), f.name)
		}
	}
	s.WriteString(`function Legacy():int64{const f=API.Add;return f(20,22)+API.FromInteger(0,0);}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": numericConstraintHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

func numericConstraintInputs() [][2]uint64 {
	edges := []uint64{0x3f800400, 0x3f7ff800, 0x3ff0000002000000, 0x3feffffffc000000, 0, 1, 255, 128, 32768, 1 << 31, 1 << 63, ^uint64(0), 0x3f800000, 0xbf800000, 0x7f7fffff, 0x00800000, 0x80000000, 0x7f800000, 0xff800000, 0x7fc01234, 0x7f801234, 0x3ff0000000000000, 0xbff0000000000000, 0x7fefffffffffffff, 0x0010000000000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000001234, 0x7ff0000000001234}
	var rows [][2]uint64
	for _, a := range edges {
		for _, b := range edges {
			rows = append(rows, [2]uint64{a, b})
		}
	}
	rng := rand.New(rand.NewSource(793310))
	for i := 0; i < 256; i++ {
		rows = append(rows, [2]uint64{rng.Uint64(), rng.Uint64()})
	}
	return slices.DeleteFunc(rows, func(row [2]uint64) bool {
		x, y := row[0], row[1]
		return unrepresentableNumericConstraintDivision(int32(x), int32(y), math.MinInt32) ||
			unrepresentableNumericConstraintDivision(int64(x), int64(y), math.MinInt64)
	})
}

// Calculate divides both the input and the fixed-width product by b.
// Neither quotient can represent min / -1 at the promoted signed width.
func unrepresentableNumericConstraintDivision[T int32 | int64](a, b, min T) bool {
	return b == -1 && (a == min || (a+b)*(a-b) == min)
}

type testNumeric interface {
	fixedInteger | float32 | float64
}

func numericConstraintToken[T testNumeric](v T) collectionValue {
	// Arithmetic NaN payload/sign are not specified; all other bits, including
	// signed zeros, must match. Classification normalization is test-only.
	switch x := any(v).(type) {
	case float32:
		if math.IsNaN(float64(x)) {
			return collectionToken(math.Float32frombits(0x7fc00000))
		}
	case float64:
		if math.IsNaN(x) {
			return collectionToken(math.Float64frombits(0x7ff8000000000000))
		}
	}
	return collectionToken(v)
}

func handwrittenNumericConstraint[T testNumeric](out *strings.Builder, a, b T) {
	divide := func(x, y T) T {
		if y == T(y-y) {
			return x
		}
		return T(x / y)
	}
	sum, diff := T(a+b), T(a-b)
	product := T(sum * diff)
	product = divide(product, b)
	lower := b
	if a <= b {
		lower = a
	}
	total := a
	for _, v := range []T{a, b, -a} {
		total = T(total + v)
	}
	values := []collectionValue{}
	for _, v := range []T{sum, diff, T(a * b), divide(a, b), +a, -a, -(-a), product, lower, T(a + a), total, sum, sum, b, T(T(a*b) - T(1))} {
		values = append(values, numericConstraintToken(v))
	}
	writeCollection(out, values)
	for _, v := range []bool{a == b, a < b, a != a} {
		fmt.Fprint(out, collectionToken(v).token, " ")
	}
}

func handwrittenFloatingConstraint[T float32 | float64](out *strings.Builder, a, b T) {
	for _, v := range []T{T(a / b), T(T(a+b) * T(a-b)), -a, T(a + b)} {
		fmt.Fprint(out, numericConstraintToken(v).token, " ")
	}
}

func numericConstraintExpected(out *strings.Builder, row [2]uint64) {
	a, b := row[0], row[1]
	handwrittenNumericConstraint(out, int8(a), int8(b))
	handwrittenNumericConstraint(out, int16(a), int16(b))
	handwrittenNumericConstraint(out, int32(a), int32(b))
	handwrittenNumericConstraint(out, int64(a), int64(b))
	handwrittenNumericConstraint(out, uint8(a), uint8(b))
	handwrittenNumericConstraint(out, uint16(a), uint16(b))
	handwrittenNumericConstraint(out, uint32(a), uint32(b))
	handwrittenNumericConstraint(out, a, b)
	x, y := math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b))
	u, v := math.Float64frombits(a), math.Float64frombits(b)
	handwrittenNumericConstraint(out, x, y)
	handwrittenFloatingConstraint(out, x, y)
	handwrittenNumericConstraint(out, u, v)
	handwrittenFloatingConstraint(out, u, v)
	fmt.Fprintln(out, 42)
}
