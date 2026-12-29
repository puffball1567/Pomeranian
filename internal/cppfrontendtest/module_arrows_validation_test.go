package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func moduleArrowBadSources() []string {
	return []string{
		`const F=<T>(v:T):T=>v+v;function result():int64{return 0;}`,
		`const F=<T>(v:T):boolean=>v==v;function result():int64{return 0;}`,
		`const F=<T,T>(v:T):T=>v;function result():int64{return 0;}`,
		`const F=<T=string,U>(v:T):T=>v;function result():int64{return 0;}`,
		`const F=<T extends integer>(v:T):T=>v;function result():boolean{return F(true);}`,
		`const F=<T>(v:T):T=>v;function result():int64{return F<boolean>("invalid");}`,
		`const F=<T>(v:T):T=>v;function result():int64{return F<int64,boolean>(1);}`,
		`const F=<T>(v:T=1):T=>v;function result():int64{return 0;}`,
		`const F=<T>(v:T):T=>v;function result():int64{const bad:(v:int64)=>boolean=F;return 0;}`,
		`const F=<T>(v:T):T=>v;function result():int64{F=(v:int64):int64=>v;return 0;}`,
		`const F=<T>(v:T):T=>v;function Bad(v:T):T{return v;}function result():int64{return 0;}`,
		`function result():int64{const local=<T>(v:T):T=>v;return local(1);}`,
		`function result():int64{const F:(xs:Array<int64>)=>Array<int64>=(...xs:Array<int64>):Array<int64>=>xs;return 0;}`,
		`const F=<T>(this:T):T=>this;function result():int64{return 0;}`,
		`export c const F=<T>(v:T):T=>v;function result():int64{return 0;}`,
		`const F=<T>(v:T):T=>v;function F(v:int64):int64{return v;}function result():int64{return 0;}`,
		`const F=<T extends comparable>(v:T):(v:T)=>T=>{const saved=v;return (x:T):T=>saved;};function result():int64{return 0;}`,
		`const F=<T extends comparable>(v:T):T=>{let saved=v;return ((x:T):T=>saved)(v);};function result():int64{return 0;}`,
		`const F=<T extends comparable>(v:T):T=>{const owner=box(1);return ((x:T):T=>boxRead(owner)==1?x:v)(v);};function result():int64{return 0;}`,
	}
}
func TestCPPFrontendModuleArrowsRejections(t *testing.T) {
	for i, s := range moduleArrowBadSources() {
		b, err := generateCPPImport(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid module arrow emitted C++", i, err)
		}
	}
	for _, source := range []string{`export default <T>(v:T):T=>v;export default <U>(v:U):U=>v;`, `export default <T extends missing>(v:T):T=>v;`, `export default function<T,T>(v:T):T{return v;}`} {
		files := map[string]string{"core.kirsrc": source, "main.kirsrc": `import Default from "./core.kirsrc";function result():int64{return 0;}`}
		d := writeSourceModules(t, files)
		b, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: filepath.Join(d, "main.kirsrc"), Emit: "cpp"}, nil)
		if err == nil || len(b) != 0 {
			t.Fatal("invalid default arrow emitted C++", err)
		}
	}
}
func TestCPPFrontendModuleArrowsCompilerMemory(t *testing.T) {
	d := writeSourceModules(t, moduleArrowFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range moduleArrowBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	for _, source := range []string{`export default <T>(v:T):T=>v;export default <U>(v:U):U=>v;`, `export default <T extends missing>(v:T):T=>v;`, `export default function<T,T>(v:T):T{return v;}`} {
		d := writeSourceModules(t, map[string]string{"core.kirsrc": source, "main.kirsrc": `import Default from "./core.kirsrc";function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d module graphs: one valid five-module graph, %d normal rejections", len(cases), len(cases)-1)
}
