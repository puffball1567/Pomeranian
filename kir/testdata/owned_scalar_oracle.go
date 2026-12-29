// Handwritten Go oracle. No generated KIR or backend helpers are used here.
package main

import (
	"bufio"
	"fmt"
	"os"
)

type scalar interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func makeValue[T any](v T) *T { return &v }
func forward[T any](v *T) *T  { return v }
func inspect[T any](v *T) T   { return *v }

func scenario[T scalar](input, other T, branch bool) T {
	x := makeValue(input)
	first, second := inspect(x), inspect(x)
	x = makeValue(other)
	y := forward(x)
	transferred := inspect(y)
	x = makeValue(input)
	if branch {
		scratch := makeValue(first)
		y = scratch
	} else {
		scratch := makeValue(other)
		y = scratch
	}
	last := y
	return first ^ second ^ transferred ^ inspect(last) ^ inspect(x)
}

func booleanScenario(input, other, branch bool) bool {
	x := makeValue(input)
	first, second := inspect(x), inspect(x)
	x = makeValue(other)
	y := forward(x)
	transferred := inspect(y)
	x = makeValue(input)
	if branch {
		scratch := makeValue(first)
		y = scratch
	} else {
		scratch := makeValue(other)
		y = scratch
	}
	last := y
	return (((first != second) != transferred) != inspect(last)) != inspect(x)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	for {
		var kind string
		var input, other, branch uint64
		if _, err := fmt.Fscan(in, &kind, &input, &other, &branch); err != nil {
			return
		}
		var result uint64
		switch kind {
		case "i8":
			result = uint64(scenario(int8(input), int8(other), branch != 0))
		case "i16":
			result = uint64(scenario(int16(input), int16(other), branch != 0))
		case "i32":
			result = uint64(scenario(int32(input), int32(other), branch != 0))
		case "i64":
			result = uint64(scenario(int64(input), int64(other), branch != 0))
		case "u8":
			result = uint64(scenario(uint8(input), uint8(other), branch != 0))
		case "u16":
			result = uint64(scenario(uint16(input), uint16(other), branch != 0))
		case "u32":
			result = uint64(scenario(uint32(input), uint32(other), branch != 0))
		case "u64":
			result = scenario(input, other, branch != 0)
		case "bool":
			if booleanScenario(input != 0, other != 0, branch != 0) {
				result = 1
			}
		default:
			panic("unknown input kind")
		}
		fmt.Println(result)
	}
}
