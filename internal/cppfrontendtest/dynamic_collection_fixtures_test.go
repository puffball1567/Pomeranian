package cppfrontendtest

import (
	"encoding/hex"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

type collectionValue struct {
	token string
	value any
}

func collectionToken(value any) collectionValue {
	var token string
	switch v := value.(type) {
	case int8:
		token = strconv.FormatUint(uint64(v), 10)
	case int16:
		token = strconv.FormatUint(uint64(v), 10)
	case int32:
		token = strconv.FormatUint(uint64(v), 10)
	case int64:
		token = strconv.FormatUint(uint64(v), 10)
	case uint8:
		token = strconv.FormatUint(uint64(v), 10)
	case uint16:
		token = strconv.FormatUint(uint64(v), 10)
	case uint32:
		token = strconv.FormatUint(uint64(v), 10)
	case uint64:
		token = strconv.FormatUint(v, 10)
	case float32:
		token = strconv.FormatUint(uint64(math.Float32bits(v)), 10)
	case float64:
		token = strconv.FormatUint(math.Float64bits(v), 10)
	case bool:
		token = "0"
		if v {
			token = "1"
		}
	case string:
		token = "h" + hex.EncodeToString([]byte(v))
	default:
		panic("unsupported collection test value")
	}
	return collectionValue{token, value}
}

type collectionFixture struct {
	name, cpp string
	items     []string
	needle    string
	values    func(uint64) []collectionValue
	find      func(uint64, bool) collectionValue
}

func collectionIntegerFixture[T fixedInteger](name, cpp string) collectionFixture {
	return collectionFixture{name: name, cpp: cpp, items: []string{name + "(seed)", name + "(0)", name + "(seed)", name + "(-1)", name + "(1)"}, needle: name + "(missing?seed+uint64(17):seed)",
		values: func(seed uint64) []collectionValue {
			all := ^uint64(0)
			return []collectionValue{collectionToken(T(seed)), collectionToken(T(0)), collectionToken(T(seed)), collectionToken(T(all)), collectionToken(T(1))}
		},
		find: func(seed uint64, missing bool) collectionValue {
			if missing {
				seed += 17
			}
			return collectionToken(T(seed))
		},
	}
}

const collectionTextSuffix = "\x00🐱long-owned-string-012345678901234567890123456789"

func collectionFixtures() []collectionFixture {
	return []collectionFixture{
		collectionIntegerFixture[int8]("int8", "std::int8_t"), collectionIntegerFixture[int16]("int16", "std::int16_t"), collectionIntegerFixture[int32]("int32", "std::int32_t"), collectionIntegerFixture[int64]("int64", "std::int64_t"),
		collectionIntegerFixture[uint8]("uint8", "std::uint8_t"), collectionIntegerFixture[uint16]("uint16", "std::uint16_t"), collectionIntegerFixture[uint32]("uint32", "std::uint32_t"), collectionIntegerFixture[uint64]("uint64", "std::uint64_t"),
		{name: "boolean", cpp: "bool", items: []string{"(seed&1)!=0", "false", "(seed&1)!=0", "true", "false"}, needle: "missing?((seed&1)==0):((seed&1)!=0)",
			values: func(seed uint64) []collectionValue {
				v := seed&1 != 0
				return []collectionValue{collectionToken(v), collectionToken(false), collectionToken(v), collectionToken(true), collectionToken(false)}
			}, find: func(seed uint64, missing bool) collectionValue { return collectionToken((seed&1 != 0) != missing) }},
		{name: "float32", cpp: "float", items: []string{"bitCast<float32>(uint32(seed))", "-0.0", "bitCast<float32>(uint32(seed))", "0.0", "1.0"}, needle: "bitCast<float32>(missing?(uint32(seed)^uint32(8388608)):uint32(seed))",
			values: func(seed uint64) []collectionValue {
				v := math.Float32frombits(uint32(seed))
				return []collectionValue{collectionToken(v), collectionToken(math.Float32frombits(1 << 31)), collectionToken(v), collectionToken(float32(0)), collectionToken(float32(1))}
			}, find: func(seed uint64, missing bool) collectionValue {
				v := uint32(seed)
				if missing {
					v ^= 1 << 23
				}
				return collectionToken(math.Float32frombits(v))
			}},
		{name: "float64", cpp: "double", items: []string{"bitCast<float64>(seed)", "-0.0", "bitCast<float64>(seed)", "0.0", "1.0"}, needle: "bitCast<float64>(missing?(seed^uint64(4503599627370496)):seed)",
			values: func(seed uint64) []collectionValue {
				v := math.Float64frombits(seed)
				return []collectionValue{collectionToken(v), collectionToken(math.Copysign(0, -1)), collectionToken(v), collectionToken(float64(0)), collectionToken(float64(1))}
			}, find: func(seed uint64, missing bool) collectionValue {
				if missing {
					seed ^= 1 << 52
				}
				return collectionToken(math.Float64frombits(seed))
			}},
		{name: "string", cpp: "std::string", items: []string{`formatInteger(seed)+"\0🐱long-owned-string-012345678901234567890123456789"`, `""`, `formatInteger(seed)+"\0🐱long-owned-string-012345678901234567890123456789"`, `"🐱"`, `"tail-owned-string-012345678901234567890123456789"`}, needle: `missing?"missing-owned-string-012345678901234567890123456789":formatInteger(seed)+"\0🐱long-owned-string-012345678901234567890123456789"`,
			values: func(seed uint64) []collectionValue {
				v := strconv.FormatUint(seed, 10) + collectionTextSuffix
				return []collectionValue{collectionToken(v), collectionToken(""), collectionToken(v), collectionToken("🐱"), collectionToken("tail-owned-string-012345678901234567890123456789")}
			}, find: func(seed uint64, missing bool) collectionValue {
				if missing {
					return collectionToken("missing-owned-string-012345678901234567890123456789")
				}
				return collectionToken(strconv.FormatUint(seed, 10) + collectionTextSuffix)
			}},
	}
}

func dynamicCollectionSource() string {
	var source strings.Builder
	source.WriteString(`
function Reverse<T>(values:Array<T>):Array<T>{return toReversed(values);}
function Part<T>(values:Array<T>,start:int64,end:int64):Array<T>{return slice(values,start,end);}
function Rest<T>(values:Array<T>,start:int64):Array<T>{return slice(values,start);}
function Clone<T>(values:Array<T>):Array<T>{return toReversed(toReversed(slice(values)));}
function Changed<T>(values:Array<T>,needle:T):Array<T>{const copied=slice(values);return arrayWrite(copied,0,needle).value;}
function Length<T>(values:Array<T>):int64{return values.length;}
function Find<T extends comparable>(values:Array<T>,needle:T,start:int64):[6]int64 {
 return [indexOf(values,needle),lastIndexOf(values,needle),includes(values,needle)?1:0,indexOf(values,needle,start),lastIndexOf(values,needle,start),includes(values,needle,start)?1:0];
}
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&source, "function Make%s(seed:uint64,n:uint32):Array<%s>{let values:Array<%s> = [];", f.name, f.name, f.name)
		for i, item := range f.items {
			fmt.Fprintf(&source, "if(n>%d){values=append(values,%s);}", i, item)
		}
		source.WriteString("return values;}\n")
		fmt.Fprintf(&source, "function Needle%s(seed:uint64,missing:boolean):%s{return %s;}\n", f.name, f.name, f.needle)
	}
	source.WriteString(dynamicCollectionEffectsSource)
	return source.String()
}

const dynamicCollectionEffectsSource = `
function TraceValues(count:Box<int64>):Array<int64>{boxWrite(count,boxRead(count)*10+1);return [3,1,3];}
function TraceNeedle(count:Box<int64>):int64{boxWrite(count,boxRead(count)*10+2);return 3;}
function TraceStart(count:Box<int64>):int64{boxWrite(count,boxRead(count)*10+3);return -2;}
function TraceEnd(count:Box<int64>):int64{boxWrite(count,boxRead(count)*10+4);return 99;}
function Grouped(flag:boolean,value:int64):int64{return flag?(value):((value+1));}
function OnceSlice():int64{let count:Box<int64>=box(0);const values=slice(TraceValues(count),TraceStart(count),TraceEnd(count));return boxRead(count)*100+values.length*10+arrayRead(values,0).value;}
function OnceSearch():int64{let count:Box<int64>=box(0);const found=indexOf(TraceValues(count),TraceNeedle(count),TraceStart(count));return boxRead(count)*10+found;}
function OnceReverse():int64{let count:Box<int64>=box(0);const values=toReversed(TraceValues(count));return Grouped(true,boxRead(count)*100+values.length*10+arrayRead(values,0).value);}
function LiteralReverse():Array<int64>{return toReversed([1,2,3]);}
function LiteralSlice():Array<int64>{return slice([1,2,3],-2);}
function LiteralEmpty():Array<int64>{return slice([]);}
function Discard<T extends comparable>(values:Array<T>,needle:T):void{toReversed(values);slice(values);slice(values,-1);indexOf(values,needle);lastIndexOf(values,needle);includes(values,needle);len(values);}
function result():int64{return OnceSlice();}`

type collectionInput struct {
	seed       uint64
	n          uint32
	start, end int64
	missing    bool
}

func collectionInputs() []collectionInput {
	positions := []int64{math.MinInt64, -7, -6, -5, -1, 0, 1, 4, 5, 6, 7, math.MaxInt64}
	explicit := floatingClassificationInputs()[:16]
	var values []collectionInput
	for n := uint32(0); n <= 5; n++ {
		for i, start := range positions {
			for j, end := range positions {
				values = append(values, collectionInput{explicit[(i+j+int(n))%16].wide, n, start, end, (i+j)%2 != 0})
			}
		}
	}
	for i, v := range explicit {
		values = append(values, collectionInput{v.wide, 5, -5, math.MaxInt64, i%2 != 0}, collectionInput{uint64(v.narrow), 5, -5, math.MaxInt64, i%2 != 0})
	}
	rng := rand.New(rand.NewSource(512783))
	for i := 0; i < 128; i++ {
		values = append(values, collectionInput{rng.Uint64(), uint32(rng.Intn(6)), int64(rng.Intn(17) - 8), int64(rng.Intn(17) - 8), rng.Intn(2) != 0})
	}
	return values
}

// The reference uses copied Go slices and signed comparisons before addition,
// independently of C++ unsigned-magnitude boundary arithmetic.
func collectionOffset(length int, index int64) int {
	if index < 0 {
		if index < -int64(length) {
			return 0
		}
		return length + int(index)
	}
	if index >= int64(length) {
		return length
	}
	return int(index)
}
func collectionSlice(values []collectionValue, start, end int64) []collectionValue {
	a, b := collectionOffset(len(values), start), collectionOffset(len(values), end)
	if a >= b {
		return nil
	}
	return append([]collectionValue(nil), values[a:b]...)
}
func collectionFind(values []collectionValue, needle collectionValue, start int64, reverse bool) int64 {
	if reverse {
		position := start
		if position < 0 {
			if position < -int64(len(values)) {
				return -1
			}
			position += int64(len(values))
		}
		if position >= int64(len(values)) {
			position = int64(len(values)) - 1
		}
		for i := position; i >= 0; i-- {
			if values[i].value == needle.value {
				return i
			}
		}
		return -1
	}
	for i := collectionOffset(len(values), start); i < len(values); i++ {
		if values[i].value == needle.value {
			return int64(i)
		}
	}
	return -1
}
func writeCollection(out *strings.Builder, values []collectionValue) {
	fmt.Fprint(out, len(values), " ")
	for _, v := range values {
		fmt.Fprint(out, v.token, " ")
	}
}
func collectionEffectExpected() [3]int64 {
	var count int64
	values := func() []int64 { count = count*10 + 1; return []int64{3, 1, 3} }
	start := func() int64 { count = count*10 + 3; return -2 }
	end := func() int64 { count = count*10 + 4; return 99 }
	needle := func() int64 { count = count*10 + 2; return 3 }
	xs := values()
	first, last := start(), end()
	part := append([]int64(nil), xs[collectionOffset(len(xs), first):collectionOffset(len(xs), last)]...)
	sliced := count*100 + int64(len(part))*10 + part[0]
	count = 0
	xs = values()
	find, from := needle(), start()
	var found int64 = -1
	for i := collectionOffset(len(xs), from); i < len(xs); i++ {
		if xs[i] == find {
			found = int64(i)
			break
		}
	}
	searched := count*10 + found
	count = 0
	xs = values()
	reversed := append([]int64(nil), xs...)
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	return [3]int64{sliced, searched, count*100 + int64(len(reversed))*10 + reversed[0]}
}
func collectionExpected(row collectionInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		needle := f.find(row.seed, row.missing)
		reversed := append([]collectionValue(nil), values...)
		for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
			reversed[i], reversed[j] = reversed[j], reversed[i]
		}
		changed := append([]collectionValue(nil), values...)
		if len(changed) != 0 {
			changed[0] = needle
		}
		for _, v := range [][]collectionValue{values, reversed, collectionSlice(values, row.start, row.end), append([]collectionValue(nil), values...), collectionSlice(values, row.start, math.MaxInt64), changed, values} {
			writeCollection(&out, v)
		}
		a, b := collectionFind(values, needle, 0, false), collectionFind(values, needle, math.MaxInt64, true)
		c, d := collectionFind(values, needle, row.start, false), collectionFind(values, needle, row.start, true)
		p, q := 0, 0
		if a >= 0 {
			p = 1
		}
		if c >= 0 {
			q = 1
		}
		fmt.Fprint(&out, len(values), " ", a, " ", b, " ", p, " ", c, " ", d, " ", q, " ")
	}
	trace := collectionEffectExpected()
	fmt.Fprintln(&out, trace[0], trace[1], trace[2], 3, 2, 0)
	return out.String()
}
