package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type aggregateConstantCase struct{ typ, expression, inspect, want string }

func aggregateConstantCases() []aggregateConstantCase {
	show := func(values []int64) string {
		parts := make([]string, len(values))
		for i, v := range values {
			parts[i] = strconv.FormatInt(v, 10)
		}
		return strings.Join(parts, ",")
	}
	input := [3]int64{3, -7, 2}
	sorted, reversed, updated := input, input, input
	slices.Sort(sorted[:])
	slices.Reverse(reversed[:])
	updated[2] = 99
	repeated := [3]int64{}
	for i := range repeated {
		repeated[i] = -7
	}
	var flattened, deep []int64
	for _, row := range [2][2]int64{{3, -7}, {2, 9}} {
		flattened = append(flattened, row[:]...)
	}
	for _, plane := range [2][1][2]int64{{{3, -7}}, {{2, 9}}} {
		for _, row := range plane {
			deep = append(deep, row[:]...)
		}
	}
	flags := [3]bool{true, false, true}
	slices.SortFunc(flags[:], func(a, b bool) int {
		if a == b {
			return 0
		}
		if !a {
			return -1
		}
		return 1
	})
	texts := [3]string{"\xff", "\x00", "a"}
	slices.Sort(texts[:])
	grid := [2][2]uint8{{255, 0}, {128, 1}}
	record := struct {
		z string
		a [2]int64
	}{"\x00\xff", [2]int64{3, -7}}
	merged := struct {
		a int64
		z string
	}{z: "a"}
	merged = struct {
		a int64
		z string
	}{3, "b"}
	merged.a = 9
	one := int64(1)
	items := [2]struct{ v string }{}
	for i := range items {
		items[i].v = "\xff"
	}
	empty := [0]int64{}
	slices.Sort(empty[:])
	selected := [2]int64{7, 8}
	if false {
		selected[one+9] = 0
	}
	cases := []aggregateConstantCase{
		{"[3]int64", "[3,-7,2]", "§${$V[0]},${$V[1]},${$V[2]}§", show(input[:])},
		{"[3]int64", "toSorted([3,-7,2])", "§${$V[0]},${$V[1]},${$V[2]}§", show(sorted[:])},
		{"[3]int64", "toReversed([3,-7,2])", "§${$V[0]},${$V[1]},${$V[2]}§", show(reversed[:])},
		{"[3]int64", "withElement([3,-7,2],ONE+1,99)", "§${$V[0]},${$V[1]},${$V[2]}§", show(updated[:])},
		{"[3]int64", "concat([3],[-7],[2])", "§${$V[0]},${$V[1]},${$V[2]}§", show(append(append([]int64{3}, -7), 2))},
		{"[3]int64", "[...[3,-7],2]", "§${$V[0]},${$V[1]},${$V[2]}§", show(append([]int64{3, -7}, 2))},
		{"[3]int64", "repeat(-7,3)", "§${$V[0]},${$V[1]},${$V[2]}§", show(repeated[:])},
		{"[2]int64", "slice([3,-7,2],1,3)", "§${$V[0]},${$V[1]}§", show(input[1:3])},
		{"int32[4]", "flat([[3,-7],[2,9]])", "§${$V[0]},${$V[1]},${$V[2]},${$V[3]}§", show(flattened)},
		{"int32[4]", "flat([[[3,-7]],[[2,9]]],2)", "§${$V[0]},${$V[1]},${$V[2]},${$V[3]}§", show(deep)},
		{"[3]boolean", "toSorted([true,false,true])", "§${$V[0]},${$V[1]},${$V[2]}§", fmt.Sprintf("%t,%t,%t", flags[0], flags[1], flags[2])},
		{"[3]string", `toSorted(["\xff","\0","a"])`, "§${$V[0]}|${$V[1]}|${$V[2]}§", strings.Join(texts[:], "|")},
		{"[2][2]uint8", "[[255,0],[128,1]]", "§${$V[0][0]},${$V[1][0]}§", fmt.Sprintf("%d,%d", grid[0][0], grid[1][0])},
		{"{z:string;a:[2]int64}", `{z:"\0\xff",a:[3,-7]}`, "§${$V.z}|${$V.a[1]}§", fmt.Sprintf("%s|%d", record.z, record.a[1])},
		{"{z:string;a:int64}", `{z:"a",...{a:int64(3),z:"b"},a:int64(9)}`, "§${$V.z}|${$V.a}§", fmt.Sprintf("%s|%d", merged.z, merged.a)},
		{"{ONE:int64}", `{ONE}`, "§${$V.ONE}§", strconv.FormatInt(struct{ ONE int64 }{one}.ONE, 10)},
		{"[2]{v:string}", `repeat({v:"\xff"},2)`, "§${$V[0].v}|${$V[1].v}§", items[0].v + "|" + items[1].v},
		{"[0]int64", "[]", "§${len($V)}§", strconv.Itoa(len([0]int64{}))},
		{"[0]int64", "toSorted([])", "§${len($V)}§", strconv.Itoa(len(empty))},
		{"{}", "{}", "§${$V=={}}§", strconv.FormatBool(struct{}{} == struct{}{})},
		{"[2]int64", "false?withElement([1,2],ONE+9,0):[7,8]", "§${$V[0]},${$V[1]}§", show(selected[:])},
	}
	for _, c := range []struct {
		expression string
		want       bool
	}{
		{`({b:2,a:1})==({a:1,b:2})`, struct{ a, b int64 }{b: 2, a: 1} == struct{ a, b int64 }{a: 1, b: 2}},
		{`({a:[1,2]})!=({a:[1,3]})`, struct{ a [2]int64 }{[2]int64{1, 2}} != struct{ a [2]int64 }{[2]int64{1, 3}}},
		{`["\x00","\xff"]==["\x00","\xff"]`, [2]string{"\x00", "\xff"} == [2]string{"\x00", "\xff"}},
		{`[[1,2],[3,4]]==[[1,2],[3,4]]`, [2][2]int64{{1, 2}, {3, 4}} == [2][2]int64{{1, 2}, {3, 4}}},
		{`includes([{a:1},{a:2}],{a:2})`, slices.Contains([]struct{ a int64 }{{1}, {2}}, struct{ a int64 }{2})},
		{`includes([[1,2],[3,4]],[3,2])`, slices.Contains([][2]int64{{1, 2}, {3, 4}}, [2]int64{3, 2})},
		{`false&&[1][ONE+9]==1`, false && [1]int64{1}[one+9] == 1},
		{`true||[1][ONE+9]==1`, true || [1]int64{1}[one+9] == 1},
	} {
		cases = append(cases, aggregateConstantCase{"boolean", c.expression, "§${$V}§", strconv.FormatBool(c.want)})
	}
	for _, c := range []struct {
		expression string
		want       int64
	}{
		{`len([1,2,3])`, int64(len([3]int64{}))},
		{`[{v:7},{v:9}][ONE].v`, [2]struct{ v int64 }{{7}, {9}}[one].v},
		{`indexOf([3,1,3],3)`, int64(slices.Index([]int64{3, 1, 3}, 3))}, {`lastIndexOf([3,1,3],3)`, func() int64 {
			a := [3]int64{3, 1, 3}
			for i := len(a) - 1; i >= 0; i-- {
				if a[i] == 3 {
					return int64(i)
				}
			}
			return -1
		}()},
		{`indexOf(["x","y"],"z")`, int64(slices.Index([]string{"x", "y"}, "z"))},
		{`indexOf([{b:2,a:1}],{a:1,b:2})`, int64(slices.Index([]struct{ a, b int64 }{{b: 2, a: 1}}, struct{ a, b int64 }{a: 1, b: 2}))},
	} {
		cases = append(cases, aggregateConstantCase{"int64", c.expression, "§${$V}§", strconv.FormatInt(c.want, 10)})
	}
	for _, width := range []int{8, 16, 32, 64} {
		min := int64(-1) << (width - 1)
		max := uint64(1)<<(width-1) - 1
		umax := ^uint64(0) >> (64 - width)
		signedValues := []int64{int64(max), 0, min}
		unsignedValues := []uint64{umax, 1, 0}
		slices.Sort(signedValues)
		slices.Sort(unsignedValues)
		cases = append(cases,
			aggregateConstantCase{fmt.Sprintf("[3]int%d", width), fmt.Sprintf("toSorted([%d,0,%d])", max, min), "§${$V[0]},${$V[1]},${$V[2]}§", show(signedValues)},
			aggregateConstantCase{fmt.Sprintf("[3]uint%d", width), fmt.Sprintf("toSorted([%d,1,0])", umax), "§${$V[0]},${$V[1]},${$V[2]}§", fmt.Sprintf("%d,%d,%d", unsignedValues[0], unsignedValues[1], unsignedValues[2])})
	}
	return cases
}

func TestCPPFrontendConstantAggregatesDifferential(t *testing.T) {
	checkAggregateConstantCases(t, aggregateConstantCases())
}

func checkAggregateConstantCases(t *testing.T, cases []aggregateConstantCase) {
	t.Helper()
	if len(cases) > 201 {
		t.Fatal("cases exceed differential input range")
	}
	var source strings.Builder
	source.WriteString("const ONE:int64=1;")
	for i, c := range cases {
		fmt.Fprintf(&source, "const C%d:%s=%s;const R%d:string=%s;", i, c.typ, c.expression, i, strings.ReplaceAll(c.inspect, "$V", fmt.Sprintf("C%d", i)))
	}
	source.WriteString("function Evaluate(x:int64):string{switch(x){")
	for i, c := range cases {
		fmt.Fprintf(&source, "case %d:{const live:%s=%s;assert(live==C%d);return R%d;}", i-100, c.typ, c.expression, i, i)
	}
	source.WriteString(`default:return "default";}}function result():int64{return len(Evaluate(0));}`)
	text := templateSource(source.String())
	data, d, err := invoke(t, buildFrontend(t), text)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, d)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Functions) != 2 {
		t.Fatal("constants introduced runtime functions")
	}
	for _, branch := range m.Functions[0].Body[0].Cases {
		body := branch.Body
		if len(body) == 1 && body[0].Op == "block" {
			body = body[0].Body
		}
		last := body[len(body)-1]
		if last.Value == nil || last.Value.Op != "string-literal" {
			t.Fatalf("aggregate inspection was not folded: %+v", last)
		}
	}
	checkTemplateOutput(t, text, func(x int64) string {
		if x >= -100 && x < int64(len(cases))-100 {
			return cases[x+100].want
		}
		return "default"
	}, false)
	t.Logf("%d distinct aggregate expressions compare folded, runtime and independent Go results", len(cases))
}
