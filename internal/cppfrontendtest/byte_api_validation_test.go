package cppfrontendtest

import (
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

func byteAPIBadSources() []string {
	var out []string
	for _, body := range []string{
		`return len("x".toBytes(1));`,
		`return len("x".toBytes<uint8>());`,
		`const a:Array<int8>=[1];return len(a.toByteString());`,
		`const a:[1]uint16=[1];return len(a.toByteString());`,
		`const a:Array<uint8>=[];return len(a.toByteString(1));`,
		`const a:Array<uint8>=[];return len(a.toByteString<uint8>());`,
		`const f="x".toBytes;return 0;`,
		`const a:Array<uint8>=[];const f=a.toByteString;return 0;`,
		`"x".toBytes?.();return 0;`,
		`const a:Array<uint8>=[];a.toByteString?.();return 0;`,
		`return len("x".toByteString());`,
		`const a:Array<uint8>=[];return len(a.toBytes());`,
		`const key="toBytes";return len("x"[key]());`,
		`const a:[0]uint8="".toBytes();return len(a);`,
	} {
		out = append(out, `function result():int64{`+body+`}`)
	}
	for _, body := range []string{
		`return len(toBytes(1));`,
		`return len(fromBytes("x"));`,
		`const a:[1]uint8=[1];return len(fromBytes(a));`,
		`const a:Array<int8>=[1];return len(fromBytes(a));`,
		`const f:(v:string)=>string=toBytes;return 0;`,
	} {
		out = append(out, `import {toBytes,fromBytes} from "std/text";function result():int64{`+body+`}`)
	}
	out = append(out,
		`function toBytes(this:int64):int64{return this;}function result():int64{return len("x".toBytes());}`,
		`function toByteString(this:Array<int64>):int64{return 0;}function result():int64{const a:Array<uint8>=[];return a.toByteString();}`,
		`const x="x".toBytes();function result():int64{return len(x);}`,
	)
	return out
}
func TestCPPFrontendByteAPIRejections(t *testing.T) {
	for i, s := range byteAPIBadSources() {
		b, err := byteAPICPP(t, s, sourcecompiler.Options{Emit: "cpp"})
		if err == nil || len(b) != 0 {
			t.Fatal("invalid byte API emitted C++", i, err)
		}
	}
	for _, s := range []string{
		`function result():int64{return len("".toBytes());}`,
		`function result():int64{const a:[0]uint8=[];return len(a.toByteString());}`,
		`import {toBytes} from "std/text";function result():int64{return len(toBytes(""));}`,
	} {
		if b, err := byteAPICPP(t, s, sourcecompiler.Options{Emit: "cpp", Freestanding: true}); err == nil || len(b) != 0 {
			t.Fatal("byte API bypassed hosted memory", err)
		}
	}
	testStandardTextRejections(t)
}
func TestCPPFrontendByteAPICompilerMemory(t *testing.T) {
	d := writeSourceModules(t, byteAPIFiles())
	cases := []standardTextCompilerInput{{filepath.Join(d, "main.kirsrc"), false}}
	for _, s := range byteAPIBadSources() {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": s})
		cases = append(cases, standardTextCompilerInput{filepath.Join(d, "main.kirsrc"), true})
	}
	checkFrontendModuleMemoryCases(t, cases)
	t.Logf("%d graphs: valid standard-module diamond and %d normal failures", len(cases), len(cases)-1)
}
