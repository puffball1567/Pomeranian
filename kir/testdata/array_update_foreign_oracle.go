package main

import (
	"bufio"
	"fmt"
	"os"
)

var state, trace, count uint32

func record(a, b uint32)             { state = (state*33 + a) ^ b; trace = (trace*17+a)*17 + b; count++ }
func probe(tag, value uint32) uint32 { record(tag, 1); return value }
func evaluate(seed, mode uint32) uint32 {
	state, trace, count = seed, 0, 0
	a := [2]uint32{seed, seed ^ 85}
	switch mode {
	case 0:
		a[probe(3, seed&1)] += probe(4, seed|1)
	case 1:
		a[probe(3, seed&1)] -= probe(4, seed|1)
	case 2:
		a[probe(3, seed&1)] *= probe(4, seed|1)
	case 3:
		a[probe(3, seed&1)] /= probe(4, seed|1)
	case 4:
		a[probe(3, seed&1)] %= probe(4, seed|1)
	case 5:
		a[probe(3, seed&1)] &= probe(4, seed|1)
	case 6:
		a[probe(3, seed&1)] |= probe(4, seed|1)
	case 7:
		a[probe(3, seed&1)] ^= probe(4, seed|1)
	case 8:
		a[probe(3, seed&1)] &^= probe(4, seed|1)
	case 9:
		a[probe(3, seed&1)] <<= probe(4, (seed|1)&31)
	case 10:
		a[probe(3, seed&1)] >>= probe(4, (seed|1)&31)
	case 11:
		a[probe(3, seed&1)]++
	case 12:
		a[probe(3, seed&1)]--
	}
	record(a[0], a[1])
	return state
}
func report(v uint32) { fmt.Println(v, trace, count) }
func main() {
	report(evaluate(7, 2))
	in := bufio.NewReader(os.Stdin)
	for {
		var seed, mode uint32
		if _, err := fmt.Fscan(in, &seed, &mode); err != nil {
			return
		}
		report(evaluate(seed, mode))
	}
}
