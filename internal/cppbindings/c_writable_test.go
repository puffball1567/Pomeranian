package cppbindings

import (
	"strings"
	"testing"
)

func TestCWritableBufferContract(t *testing.T) {
	failure := int64(-1)
	buffer := CBuffer{Pointer: "dst", Count: "n", Writable: true, InvalidResult: &failure}
	validate := func(buffers []CBuffer, callbacks []CCallback) error {
		header := CHeader{Name: "io", Header: "io.h", TrustReason: "The function never retains dst and honors n.",
			Functions: []CFunction{{Name: "fill", Buffers: buffers, Callbacks: callbacks}}}
		return ValidateCHeaders([]CHeader{header})
	}
	if err := validate([]CBuffer{buffer}, nil); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		change func(*CBuffer)
		want   string
	}{
		{"missing count", func(b *CBuffer) { b.Count = "" }, "counted writable"},
		{"missing error", func(b *CBuffer) { b.InvalidResult = nil }, "explicit invalidResult"},
		{"optional", func(b *CBuffer) { b.Nullable = true }, "non-nullable"},
		{"read only", func(b *CBuffer) { b.Writable = false }, "requires writable"},
		{"conflicting errors", func(b *CBuffer) { b.Layout = &CBufferLayout{} }, "without layout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := buffer
			tt.change(&b)
			if err := validate([]CBuffer{b}, nil); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("wanted %s, got %v", tt.want, err)
			}
		})
	}
	if err := validate([]CBuffer{buffer, {Pointer: "src", Count: "m"}}, nil); err == nil {
		t.Fatal("accepted second buffer")
	}
	if err := validate([]CBuffer{buffer}, []CCallback{{Pointer: "callback", Lifetime: "call"}}); err == nil {
		t.Fatal("accepted callback")
	}
	buffer.CountUnit = "bytes"
	buffer.InvalidResult = nil
	buffer.Layout = &CBufferLayout{Width: "width", Height: "height", Stride: "stride", BytesPerUnit: 4, InvalidResult: &failure}
	if err := validate([]CBuffer{buffer}, nil); err != nil {
		t.Fatal(err)
	}
}
