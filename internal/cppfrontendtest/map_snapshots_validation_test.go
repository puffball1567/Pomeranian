package cppfrontendtest

import (
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func mapSnapshotsRejections() []string {
	var sources []string
	for _, body := range []string{
		`mapKeys();`, `mapValues();`, `mapKeys(table,0);`, `mapValues(table,0);`, `mapKeys<int64>(table);`, `mapValues<string>(table);`,
		`mapKeys([1]);`, `mapValues("text");`, `mapKeys(1);`, `const xs:Array<int64> = [];mapValues(xs);`,
		`const wrong:Array<string> = mapKeys(table);`, `const wrong:Array<int64> = mapValues(table);`, `return mapKeys(table);`,
		`const f:(m:Map<int64,string>)=>Array<string> = (m:Map<int64,string>):Array<string> => mapKeys(m);`,
		`const x=mapValues(table)[0];`, `const bad=new Map<float64,string>();mapKeys(bad);`,
	} {
		sources = append(sources, `function result():int64{const table=new Map<int64,string>();`+body+`return 0;}`)
	}
	return sources
}

func testMapSnapshotsRejections(t *testing.T) {
	for i, source := range mapSnapshotsRejections() {
		out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid Map snapshot", i, err)
		}
	}
	for _, op := range []string{"mapKeys", "mapValues"} {
		for _, p := range mapSnapshotProfiles()[:12] {
			source := `function result():int64{const table=new Map<` + p.key.name + `,` + p.value.name + `>();return ` + op + `(table).length;}`
			out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Freestanding: true})
			if err == nil || len(out) != 0 {
				t.Fatal("snapshot escaped hosted profile", op, p.value.name, err)
			}
		}
	}
	const helpers = `function Input(owner:Box<int64>):Map<int64,int64>{let table=new Map<int64,int64>();return mapSet(table,7,boxRead(owner));}function Drop(owner:Box<int64>):int64{let taken=owner;return boxRead(taken);}function ConsumeMap(owner:Box<int64>):Map<int64,int64>{let taken=owner;let table=new Map<int64,int64>();return mapSet(table,7,boxRead(taken));}function Mutate(owner:Box<int64>):Map<int64,int64>{boxWrite(owner,2);return Input(owner);}`
	for _, test := range []struct{ body, want string }{
		{`return mapKeys(Input(owner)).length+Drop(owner);`, "incompatible within one expression"},
		{`const values=mapValues(ConsumeMap(owner));return values.length+boxRead(owner);`, "used after consume"},
		{`const view=boxRef(owner);const values=mapValues(Mutate(owner));return values.length+refRead(view).value;`, "live read-only reference"},
	} {
		out, err := generateCPPImport(t, helpers+`function result():int64{let owner:Box<int64>=box(1);`+test.body+`}`, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), test.want) {
			t.Fatalf("snapshot ownership: %s: got %v, want %q", test.body, err, test.want)
		}
	}
}

func testMapSnapshotsCompilerMemory(t *testing.T) {
	profiles := mapSnapshotProfiles()
	cases := []compilerMemoryCase{{mapSnapshotsSource(profiles[:30]), false}, {mapSnapshotsEffectsSource, false}}
	for _, source := range mapSnapshotsRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d raw compiler inputs: accepted Map/array boundaries and normal status-1 rejections", len(cases))
}
