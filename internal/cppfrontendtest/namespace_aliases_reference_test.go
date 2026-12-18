package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const namespaceAliasesReference = `
namespace Point=Tree::Left::Deep;
namespace NSRoot=Tree;
namespace Branch=NSRoot::Left;
namespace Mirror=Point;
namespace Values {using Count=std::uint64_t;static constexpr Count Bias=31;static Count inc(Count x){return x+Bias;}}
namespace Package {namespace Numbers=Values;}
namespace External=Package::Numbers;
namespace ExternalAgain=External;
static std::array<std::uint64_t,14> aliasReference(std::uint64_t x,std::uint64_t y){return {NSRoot::Step(x),Branch::Step(x),Point::Mix(x,y),NSRoot::Right::Evaluate(x,y),Branch::Evaluate(x,y),Mirror::Default(x),Point::Capture(x),Point::Shadow(x),Mirror::Identity(y),Mirror::Work(x,y),Point::Sum(x&15),ExternalAgain::inc(External::Count(x)),External::Bias,1};}
`

func TestCPPFrontendNamespaceAliasesReference(t *testing.T) {
	m := standardTextModule(t, namespaceAliasFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluator")
	}
	hash := uint64(1469598103934665603)
	for seed := uint64(0); seed < 1024; seed++ {
		for _, v := range handwrittenNamespaceAliases(seed*classOperatorMix, ^seed) {
			hash = (hash ^ v) * 1099511628211
		}
	}
	probe := fmt.Sprintf(`%s
%s
int main(){std::uint64_t hash=UINT64_C(1469598103934665603);for(std::uint64_t seed=0;seed<1024;++seed){const auto x=seed*UINT64_C(11400714819323198485),y=~seed;const auto actual=%s(x,y),expected=aliasReference(x,y);if(actual!=expected)return 1;const auto base=reference(x,y);for(std::size_t i=0;i<base.size();++i)if(expected[i]!=base[i])return 3;for(auto v:actual)hash=(hash^v)*UINT64_C(1099511628211);}if(hash!=UINT64_C(%d))return 2;std::cout<<"ok\n";}`, nestedNamespacesReference, namespaceAliasesReference, symbol, hash)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, probe...)), "", "ok\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	t.Logf("1,024 evaluations / 14,336 complete values match C++ namespace aliases and Go checksum %d", hash)
}
