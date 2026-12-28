package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const recordsSource = `type RecordBox={point:Point; values:[2]int64; step:(v:int64)=>int64; flag:boolean; small:uint8;};
type Point={x:int64,y:int64};
type Optional={callback:(v:int64)=>int64};
function Inc(v:int64):int64{return v+1;}
function Make(x:int64):Point{return {y:x+2,x:x};}
function Move(p:Point):Point{return {x:p.x+3,y:p.y+4};}
function Evaluate(x:int64):int64{
 const p=Make(x);let copy=p;copy=Move(copy);
 const box:RecordBox={small:7,flag:x<0,step:Inc,values:[x,x+1],point:p};
 let rows:[2]Point=[p,Move(copy)];rows[0]=Move(p);
 const chosen:Point=box.flag?rows[0]:rows[1];
 const inferred={right:copy,left:p};
 box.step(x);box.step?.(x);
 const captured=():int64=>p.x+box.values[1];
 const methods={entries:Inc};methods.entries(x);
 const absent:Optional={callback:null};absent.callback?.(1/0);
 const callbacks=[{step:Inc}];callbacks[0].step?.(x);
 let total=chosen.x+chosen.y+inferred.left.x+inferred.right.y+box.step(box.point.x)+int64(box.small)+captured();
 for(const row of rows){total+=row.x+row.y;}
 const empty={};const emptyCopy=empty;
 return total;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordsSource, func(x int64) int64 {
		type point struct{ x, y int64 }
		makePoint := func(x int64) point { return point{y: x + 2, x: x} }
		move := func(p point) point { return point{x: p.x + 3, y: p.y + 4} }
		p := makePoint(x)
		copy := move(p)
		box := struct {
			point  point
			values [2]int64
			step   func(int64) int64
			flag   bool
			small  uint8
		}{p, [2]int64{x, x + 1}, func(v int64) int64 { return v + 1 }, x < 0, 7}
		rows := [2]point{p, move(copy)}
		rows[0] = move(p)
		chosen := rows[1]
		if box.flag {
			chosen = rows[0]
		}
		captured := func() int64 { return p.x + box.values[1] }
		total := chosen.x + chosen.y + p.x + copy.y + box.step(box.point.x) + int64(box.small) + captured()
		for _, row := range rows {
			total += row.x + row.y
		}
		return total
	})
}

func TestCPPFrontendRecordRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let p:Point={x:1};return 0;`,
		`let p:Point={x:1,y:2,z:3};return 0;`,
		`let p={x:1,x:2};return 0;`,
		`let p:Point={x:"bad",y:2};return 0;`,
		`let p={x:1};return p.missing;`,
		`return 1.x;`,
		`const p={x:1};p.x=2;return 0;`,
		`let p={x:1};return p<p?1:0;`,
		`let p=[{x:1}];return p<p?1:0;`,
		`let p={x:1};switch(p){default:return 0;}`,
		`let p={x:null};return 0;`,
		`let p={small:uint8(1)};p={small:256};return 0;`,
		`let p={f:Inc};return p.f("bad");`,
		`let p={f:Inc};return p.f();`,
		`let p={x:1};p.x();return 0;`,
	} {
		source := `type Point={x:int64,y:int64};function Inc(v:int64):int64{return v+1;}function result():int64{` + body + `}`
		if out, diagnostic, err := invoke(t, frontend, source); err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid record accepted: %s", body)
		}
	}
	for _, prefix := range []string{
		`type A={x:A};`, `type A={x:B};type B={y:A};`,
		`type A={x:void};`, `type A={_:int64};`,
		`type A={a:[4096]int64,b:int64};`,
		`type A=[4096]B;type B={a:int64,b:int64};`,
	} {
		if out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{return 0;}`); err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid record type accepted: %s", prefix)
		}
	}
}

func TestCPPFrontendRecordTraps(t *testing.T) {
	for _, body := range []string{
		`const p={values:[1]};let i=1;return p.values[i];`,
		`const p={x:1/0,y:2};return p.y;`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`}`) })
	}
}

func TestCPPFrontendRecordLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, count := range []int{64, 65} {
		var fields []string
		for i := 0; i < count; i++ {
			fields = append(fields, fmt.Sprintf("f%d:int64", i))
		}
		source := "type Wide={" + strings.Join(fields, ",") + "};function result():int64{return 0;}"
		out, diagnostic, err := invoke(t, frontend, source)
		if count == 64 && err != nil || count == 65 && (err == nil || len(out) != 0 || diagnostic == "") {
			t.Fatalf("record field boundary %d: %v %s", count, err, diagnostic)
		}
	}
	for _, source := range []string{
		`type Shape={left:[2048]int64,right:[2048]int64};function result():int64{return 0;}`,
		`type Empty={};type Rows=[4096]Empty;function result():int64{return 0;}`,
	} {
		if _, diagnostic, err := invoke(t, frontend, source); err != nil {
			t.Fatalf("valid storage boundary: %v %s", err, diagnostic)
		}
	}
	var source strings.Builder
	source.WriteString("type R0={x:int64};")
	for i := 1; i < 32; i++ {
		fmt.Fprintf(&source, "type R%d={x:R%d};", i, i-1)
	}
	source.WriteString("function result():int64{return 0;}")
	if _, diagnostic, err := invoke(t, frontend, source.String()); err != nil {
		t.Fatalf("compact nested record rejected: %v %s", err, diagnostic)
	}
	// A deep, narrow type no longer grows through repeated JSON escaping.
	// Exercise the byte limit independently of the 4096 storage-unit limit.
	for _, rows := range []int{32, 64} {
		source.Reset()
		source.WriteString("type Row = {")
		for i := 0; i < 64; i++ {
			fmt.Fprintf(&source, "f%02d: int64_t;", i)
		}
		source.WriteString("}; type Table = {")
		for i := 0; i < rows; i++ {
			fmt.Fprintf(&source, "r%02d: Row;", i)
		}
		source.WriteString("}; function result(): int64_t { return 0; }")
		out, diagnostic, err := invoke(t, frontend, source.String())
		if rows == 32 && err != nil || rows == 64 && (err == nil || len(out) != 0 || !strings.Contains(diagnostic, "encoding limit")) {
			t.Fatalf("record encoding boundary at %d rows: %v %s", rows, err, diagnostic)
		}
	}
}
