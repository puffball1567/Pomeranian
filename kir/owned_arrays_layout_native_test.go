package kir

import "testing"

// Exercise the KIR backend independently of source parsing, including the two
// move directions, signed-minimum lengths and maximum unsigned lengths.
func TestOwnedArrayLayoutNativeSafety(t *testing.T) {
	m := ownedArrayModule()
	for _, item := range []struct{ op, symbol string }{
		{"dynamic-box-swap", "layout_swap"},
		{"dynamic-box-move", "layout_move"},
		{"dynamic-box-clear", "layout_clear"},
		{"dynamic-box-truncate", "layout_cut"},
		{"dynamic-box-truncate", "layout_cut_unsigned"},
	} {
		f := ownedArrayLayoutModule(item.op).Functions[3]
		f.Name, f.Symbol = item.symbol, item.symbol
		for i := 1; i < len(f.Body[0].Value.Arguments); i++ {
			typ := TypeI64
			if item.symbol == "layout_cut_unsigned" {
				typ = TypeU64
			}
			name := "a"
			if i == 2 {
				name = "b"
			}
			f.Parameters = append(f.Parameters, Value{Name: name, Type: typ})
			f.Body[0].Value.Arguments[i] = ownedVar(name, typ)
		}
		m.Functions = append(m.Functions, f)
	}
	cpp, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(`
#include <cstdio>
// Track the original allocation at every position, including duplicate values.
static int check_move(std::int64_t n, std::int64_t from, std::int64_t to) {
  std::vector<kir_owned_scalar<std::int64_t>> items;
  std::vector<kir_scalar_ref<std::int64_t>> identities;
  items.reserve(n + 5);
  for (std::int64_t i = 0; i < n; ++i) {
    items.emplace_back(i % 3);
    identities.push_back(items.back().borrow());
  }
  const auto cap = items.capacity();
  const bool valid = from >= 0 && from < n && to >= 0 && to < n;
  if (layout_move(items, from, to) != valid) return 12;
  if (items.capacity() != cap || items.size() != identities.size()) return 13;
  for (std::int64_t i = 0; i < n; ++i) {
    auto original = i;
    if (valid) {
      if (i == to) original = from;
      else if (from <= i && i < to) ++original;
      else if (to < i && i <= from) --original;
    }
    if (!items.at(i).borrow().same(identities.at(original))) return 14;
  }
  return 0;
}

int main(){
 for(std::int64_t n=0; n<=12; ++n)
  for(std::int64_t from=-1; from<=n; ++from)
   for(std::int64_t to=-1; to<=n; ++to)
    if(auto result=check_move(n,from,to)) return result;
 for(std::int64_t n=0;n<128;++n){
 std::vector<kir_owned_scalar<std::int64_t>> xs;
 for(std::int64_t i=0;i<5;++i)xs.emplace_back(n+i);
 if(!layout_swap(xs,0,4)||!layout_move(xs,4,1))return 1;
 if(xs.at(0).read()!=n+4||xs.at(1).read()!=n||xs.at(4).read()!=n+3)return 2;
 if(!layout_move(xs,1,4)||xs.at(4).read()!=n)return 3;
 if(!layout_swap(xs,2,2)||!layout_move(xs,1,1))return 4;
 if(layout_swap(xs,-1,0)||layout_move(xs,0,5))return 5;
 if(layout_cut(xs,std::numeric_limits<std::int64_t>::min()))return 6;
 if(layout_cut_unsigned(xs,std::numeric_limits<std::uint64_t>::max()))return 7;
 if(!layout_cut(xs,5)||xs.size()!=5)return 8;
 if(!layout_cut(xs,3)||xs.size()!=3)return 9;
 if(layout_clear(xs)!=3||layout_clear(xs)!=0||!xs.empty())return 10;
 if(!layout_cut_unsigned(xs,0)||layout_swap(xs,0,0)||layout_move(xs,0,0))return 11;
 }std::puts("ok");}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
`)...)
	runForeignNativeMatrix(t, cpp, "", []byte("ok\n"))
}
