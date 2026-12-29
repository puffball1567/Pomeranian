package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func ownerTemporaryPromotions() []string {
	return []string{
		fieldArgumentPrelude + `function result():int64{let p:Box<int64>=box(1);return View(p,boxRead(Fresh().left)+Step(1,2));}`,
		ownerArgumentPrelude + `function result():int64{return Take(box(1),Step(1,2));}`,
		ownerArgumentPrelude + `function result():int64{let p:Box<int64>=box(1);return View(p,boxRead(box(2))+Step(1,3));}`,
		boundedSnapshotPrelude + `function result():int64{return Probe(tryBox(1),Step(1,2));}`,
		boundedSnapshotPrelude + `function result():int64{let p:Box<int64>=box(1);return Borrow(p,boxRead(box(2))+Step(1,3));}`,
		boundedSnapshotPrelude + `function result():int64{let p:Box<int64>=box(1);return Borrow(p,boxReadChecked(Pass(tryBox(2))).value);}`,
		strings.ReplaceAll(ownerFactoryHelpers, "export function", "function") + `function result():int64{let p:Box<int64>=box(1);return Observe(p,boxReadChecked(Pass<int64>(tryBox(2),1,0)).value);}`,
		strings.ReplaceAll(ownerFactoryHelpers, "export function", "function") + `function result():int64{let p:Box<int64>=box(1);return Observe(p,boxReadChecked(FromBox(box(2),1,0)).value);}`,
		strings.ReplaceAll(nativeFactoryHelpers, "export function", "function") + `function result():int64{let p=Create(1);return Observe(p,boxReadChecked(ReadPool(Create(boxRead(box(2))),1,0)).value);}`,
		nativeControlPreludeSource + `function Bad():int64{while(false){Add(Create(1),boxRead(box(2)));}return 0;}function result():int64{return Bad();}`,
		strings.ReplaceAll(nativeSelectionHelpers, "export function", "function") + `function result():int64{let a=Make(1,1);let b=Make(2,2);return Mix(true?a:b,boxRead(box(2))+Step(3,4));}`,
		strings.ReplaceAll(nativeSelectionHelpers, "export function", "function") + `function result():int64{return Mix(Make(1,1),boxRead(box(2))+Step(2,2));}`,
		strings.ReplaceAll(nativeArgumentHelpers, "export function", "function") + `function result():int64{return MutArg(Make(1,1),2,boxRead(box(3)));}`,
		strings.ReplaceAll(nativeArgumentHelpers, "export function", "function") + `function FromBox(p:Box<int64>):Counter{return Create(boxRead(p));}function result():int64{return ReadArg(FromBox(box(1)),2,3);}`,
		genericOwnerPrelude + `function result():int64{return Read<int64>(box(1),Step(1,2));}`,
	}
}
func testOwnerTemporaryPromotions(t *testing.T) {
	capacity := uint32(1)
	for i, source := range ownerTemporaryPromotions() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: dir + "/main.kirsrc", Emit: "cpp", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity}, nil)
			if err != nil || len(out) == 0 {
				t.Fatal("formerly restricted independent owner argument", err)
			}
		})
	}
}
