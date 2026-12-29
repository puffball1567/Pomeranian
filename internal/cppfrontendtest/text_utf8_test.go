package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCPPFrontendTextUTF8Transport(t *testing.T) {
	for name, files := range map[string]map[string]string{"matrix": textUTF8Files(), "shapes": {"main.kirsrc": textUTF8Shapes}, "effects": {"main.kirsrc": textUTF8Effects}} {
		t.Run(name, func(t *testing.T) {
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
			b, _, err := kir.Encode(m)
			if err != nil {
				t.Fatal(err)
			}
			m, err = kir.Decode(b)
			if err != nil {
				t.Fatal(err)
			}
			again, _, err := kir.Encode(m)
			if err != nil || !bytes.Equal(b, again) {
				t.Fatal("UTF-8 transport", err)
			}
			if _, err = kir.EmitCPP(m); err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestCPPFrontendTextUTF8(t *testing.T) {
	m := standardTextModule(t, textUTF8Files(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]kir.Function{}
	for _, f := range m.Functions {
		names[f.Name] = f
	}
	var h, input, want strings.Builder
	h.WriteString(`#include <iostream>
#include <string_view>
static void WriteText(const std::string& s){std::string out="h";constexpr std::string_view hex="0123456789abcdef";for(unsigned char c:s){out.push_back(hex.at(c>>4));out.push_back(hex.at(c&15));}out.push_back(' ');std::cout<<out;}
template<typename T>static void WritePoints(const T& ps){std::cout<<ps.size()<<' ';for(auto p:ps)std::cout<<p<<' ';}
` + utf8HexReaderCPP + `
int main(){unsigned mode=0;std::string text;std::size_t n=0;while(std::cin>>mode>>text>>n){std::vector<std::uint32_t> points;points.reserve(n);for(std::size_t i=0;i<n;++i){std::uint32_t p=0;std::cin>>p;points.push_back(p);}if(mode==0){const auto raw=ReadText(text);`)
	for _, name := range []string{"Run", "ReferenceCase"} {
		f := names[name]
		slot := func(n string) string { return collectionResultSlot(t, f.Result, n) }
		fmt.Fprintf(&h, "{const auto r=%s(raw,points);std::cout<<r.%s<<' '<<r.%s<<' '<<r.%s<<' '<<r.%s<<' ';WritePoints(r.%s);std::cout<<r.%s<<' ';WriteText(r.%s);}", f.Symbol, slot("valid"), slot("countOK"), slot("count"), slot("decodeOK"), slot("points"), slot("encodeOK"), slot("encoded"))
	}
	f := names["AllScalars"]
	slot := func(n string) string { return collectionResultSlot(t, f.Result, n) }
	fmt.Fprintf(&h, "}else{const auto r=%s(points);std::cout<<r.%s<<' '<<r.%s<<' '<<r.%s<<' '<<r.%s<<' ';WriteText(r.%s);WritePoints(r.%s);}std::cout<<'\\n';}}", f.Symbol, slot("encodeOK"), slot("decodeOK"), slot("countOK"), slot("count"), slot("bytes"), slot("points"))
	rows := utf8TextCases()
	for _, row := range rows {
		fmt.Fprint(&input, "0 ", collectionToken(row.text).token, " ")
		writeUTF8Points(&input, row.points)
		input.WriteByte('\n')
		utf8Expected(&want, row)
		utf8Expected(&want, row)
		want.WriteByte('\n')
	}
	var points []uint32
	scalarCount, blocks := 0, 0
	flush := func() {
		if len(points) == 0 {
			return
		}
		fmt.Fprint(&input, "1 h ")
		writeUTF8Points(&input, points)
		input.WriteByte('\n')
		ok, text := goUTF8Encode(points)
		if !ok {
			t.Fatal("invalid exhaustive scalar corpus")
		}
		d, decoded := goUTF8Decode(text)
		if !d || len(decoded) != len(points) {
			t.Fatal("Go scalar model")
		}
		fmt.Fprint(&want, "1 1 1 ", utf8.RuneCountInString(text), " ", collectionToken(text).token, " ")
		writeUTF8Points(&want, decoded)
		want.WriteByte('\n')
		blocks++
		points = nil
	}
	for p := uint32(0); p <= utf8.MaxRune; p++ {
		if !utf8.ValidRune(rune(p)) {
			continue
		}
		points = append(points, p)
		scalarCount++
		if len(points) == 4096 {
			flush()
		}
	}
	flush()
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d raw/point rows across method and std/text surfaces; %d Unicode scalar values in %d complete exact-output blocks", len(rows), scalarCount, blocks)
}
