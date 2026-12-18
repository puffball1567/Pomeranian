package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeMemberTemplateReference(t *testing.T) {
	raw, err := generateCPPImport(t, nativeMemberTemplateSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeMemberTemplateCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Evaluate_int64" {
			fn = f
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	var actual []string
	for i := 0; i < 9; i++ {
		actual = append(actual, fmt.Sprintf("static_cast<std::uint64_t>(r.%s[%d])", collectionResultSlot(t, fn.Result, "values"), i))
	}
	actual = append(actual, "r."+collectionResultSlot(t, fn.Result, "tag"))
	for i := 0; i < 4; i++ {
		actual = append(actual, fmt.Sprintf("r.%s[%d]", collectionResultSlot(t, fn.Result, "state"), i))
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range []uint64{seed, 0, seed, ^uint64(0), seed, seed, seed, 1, seed, 9223372036854775806, 0, 4, 4} {
			hash = (hash ^ v) * 1099511628211
		}
	}
	reference := `
#include <iostream>
using Owner=member_templates::Owner<std::int64_t>;
// These by-value helpers preserve the source language's existing consuming
// receiver boundary. Explicit member specialization itself adds no move.
// @moves(input)
static Owner consume_receiver(Owner input) noexcept{return std::move(input).consume_clone<std::int64_t>();}
// @moves(input)
static std::uint64_t consume_tag(Owner input) noexcept{return std::move(input).tag<UINT64_MAX,true,INT64_MIN>();}
static std::array<std::uint64_t,14> reference(std::int64_t seed){member_templates::reset();std::array<std::uint64_t,14> out{};
 {Owner a(seed);out[0]=static_cast<std::uint64_t>(a.read<std::int64_t>());a.write<std::int64_t>(0);out[1]=static_cast<std::uint64_t>(a.exchange<std::int64_t>(seed));
 out[2]=static_cast<std::uint64_t>(a.select<std::int64_t,UINT64_MAX,true,INT64_MIN>(-1));out[3]=static_cast<std::uint64_t>(a.select<std::int64_t,UINT64_MAX,false,INT64_MIN>(-1));
 auto b=a.clone<std::int64_t>();out[4]=static_cast<std::uint64_t>(b.read<std::int64_t>());
 auto c=consume_receiver(std::move(b));out[5]=static_cast<std::uint64_t>(c.read<std::int64_t>());
 a.copy_from<std::int64_t>(c);out[6]=static_cast<std::uint64_t>(a.read<std::int64_t>());Owner d(1);out[7]=static_cast<std::uint64_t>(a.consume_argument<std::int64_t>(std::move(d)));out[8]=static_cast<std::uint64_t>(a.defaults<std::int64_t>(1));out[9]=consume_tag(std::move(c));}
 out[10]=member_templates::live_count();out[11]=member_templates::created_count();out[12]=member_templates::released_count();out[13]=member_templates::move_count();return out;}
`
	probe := fmt.Sprintf(`%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto expected=reference(static_cast<std::int64_t>(seed));const auto r=%s(seed);const auto actual=std::array<std::uint64_t,14>{%s};if(actual!=expected||actual[13]!=3){return 1;}for(std::size_t i=0;i<13;++i){hash=(hash^actual.at(i))*UINT64_C(1099511628211);}}if(hash!=UINT64_C(%d)){return 2;}std::cout<<"ok\n";}
`, reference, fn.Symbol, strings.Join(actual, ","), hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
	t.Logf("1,024 evaluations / 13,312 Go-modeled payload/tag/lifetime values; direct C++ with the same consuming receiver boundaries matches all values and three native moves; Go checksum %d", hash)
}
