package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func fieldExtractionPromotions() []string {
	return []string{
		strings.ReplaceAll(temporaryFieldHelpers, "export function", "function") + `function Take(p:Box<int64>):int64{const q=p;return boxRead(q);}function result():int64{return Take(Fresh(1,1).owner);}`,
		strings.ReplaceAll(temporaryFieldHelpers, "export function", "function") + `function result():int64{const p=Fresh(1,1).owner;return boxRead(p);}`,
	}
}
func testFieldExtractionPromotions(t *testing.T) {
	capacity := uint32(1)
	for i, source := range fieldExtractionPromotions() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: dir + "/main.kirsrc", Emit: "cpp", CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity}, nil)
			if err != nil || len(out) == 0 {
				t.Fatal("temporary field extraction rejected", err)
			}
		})
	}
}
