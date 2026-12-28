package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func temporaryFieldPromotions() []string {
	return []string{
		fieldArgumentPrelude + `function Generic<T>(p:Box<int64>,n:T):T{boxRead(p);return n;}` + `function result():int64{return Add(Fresh().left,Step(1,2));}`,
		fieldArgumentPrelude + `function Generic<T>(p:Box<int64>,n:T):T{boxRead(p);return n;}` + `function result():int64{return View(Fresh().left,Step(1,2));}`,
		fieldArgumentPrelude + `function Generic<T>(p:Box<int64>,n:T):T{boxRead(p);return n;}` + `function result():int64{let r=Fresh();let s=Fresh();return View((true?r:s).left,Step(1,2));}`,
		fieldArgumentPrelude + `function Generic<T>(p:Box<int64>,n:T):T{boxRead(p);return n;}` + `function result():int64{let r=Fresh();return Generic<int64>(Fresh().left,Step(1,2));}`,
		genericOwnerPrelude + `function result():int64{return Read<int64>(Fresh().owner,Step(1,2));}`,
		boundedSnapshotPrelude + `function result():int64{return Borrow(Fresh().owner,boxReadChecked(tryBox(2)).value);}`,
		strings.ReplaceAll(ownerFactoryHelpers, "export function", "function") + `function result():int64{let p:Box<int64>=box(1);return Observe(p,boxReadChecked(FromBox(Fresh(2).owner,1,0)).value);}`,
		mutableOwnerFieldPrelude + `function result():int64{Add(Fresh().owner,4);return 0;}`,
		mutableOwnerFieldPrelude + `function result():int64{let r=Fresh();let s=Fresh();Add((true?r:s).owner,4);return 0;}`,
	}
}
func testTemporaryFieldPromotions(t *testing.T) {
	capacity := uint32(1)
	for i, source := range temporaryFieldPromotions() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: dir + "/main.kirsrc", Emit: "cpp", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity}, nil)
			if err != nil || len(out) == 0 {
				t.Fatal("temporary field borrow rejected", err)
			}
		})
	}
}
