package cppfrontendtest

import (
	"fmt"
	"io"
	"sync/atomic"
	"time"
)

type nativePhaseTiming struct {
	calls atomic.Uint64
	nanos atomic.Int64
}

func (p *nativePhaseTiming) record(start time.Time) {
	p.calls.Add(1)
	p.nanos.Add(time.Since(start).Nanoseconds())
}

var nativeTestTimings = struct {
	check, compile, execute nativePhaseTiming
}{}

func reportNativeTestTimings(w io.Writer) {
	for _, phase := range []struct {
		name  string
		value *nativePhaseTiming
	}{
		{"Koichiro", &nativeTestTimings.check},
		{"C++ compilation", &nativeTestTimings.compile},
		{"native execution", &nativeTestTimings.execute},
	} {
		if calls := phase.value.calls.Load(); calls != 0 {
			fmt.Fprintf(w, "Generated C++ matrix %s: %d calls, %s total\n",
				phase.name, calls, time.Duration(phase.value.nanos.Load()).Round(time.Millisecond))
		}
	}
}
