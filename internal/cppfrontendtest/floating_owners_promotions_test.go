package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"testing"
)

func floatingOwnerPromotions() []string {
	return []string{
		`function result():int64{const x:Box<float64> = box(1.0);return 0;}`,
		`function result():int64{const r:Ref<float64> =null;return 0;}`,
		`function result():int64{let p:SharedBox<float64> = null;return 0;}`,
		`function result():int64{switch(0){default:{let p:SharedBox<float64>=null;}}return 0;}`,
	}
}
func testFloatingOwnerPromotions(t *testing.T) {
	capacity := uint32(1)
	for i, source := range floatingOwnerPromotions() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), SourceFile: dir + "/main.kirsrc", Emit: "cpp", BoxSlots: &capacity}, nil)
			if err != nil || len(out) == 0 {
				t.Fatal("floating owner promotion", err)
			}
		})
	}
}
