package cppfrontendtest

import "testing"

const recordQuotedSource = `type Row={"value":int64;'items':[2]int64};
function Read({"value":v,"items":[first,...tail]}:Row):int64{return v+first+tail[0];}
function Make(v:int64):{"value":int64}{return {"value":v};}
function Evaluate(x:int64):int64{
 const base:Row={"\x76alue":x,'items':[x+1,x+2]};
 let item={...base,"value":x+3};item["value"]++;
 const {"value":v,'items':items}=item;
 let value:int64=0;let rows:int64[2]=[0,0];({"value":value,"items":rows}=item);
 const {"value":discarded,...rest}=item;assert(rest.items==items);
 const nested={"child":Make(x)};assert(nested.child.value==x);
 const mapped=map([base,item],(r:Row):int64=>Read(r));
 const saved=item;item.items[0]=9;assert(saved.items[0]==x+1);
 return mapped[0]+mapped[1]+v+value+rows[1]+discarded+nested.child.value;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordQuotedDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordQuotedSource, func(x int64) int64 {
		type row struct {
			value int64
			items [2]int64
		}
		read := func(r row) int64 { return r.value + r.items[0] + r.items[1] }
		base := row{x, [2]int64{x + 1, x + 2}}
		item := base
		item.value = x + 3
		item.value++
		v, value, rows, discarded := item.value, item.value, item.items, item.value
		return read(base) + read(item) + v + value + rows[1] + discarded + x
	})
}

func TestCPPFrontendRecordQuotedRejections(t *testing.T) {
	for _, source := range []string{
		`function result():int64{const value=1;const r={"value"};return 0;}`,
		`function result():int64{const r={value:1,"value":2};return 0;}`,
		`function result():int64{const r={"value":1,"\x76alue":2};return 0;}`,
		`function result():int64{const r={"bad-key":1};return 0;}`,
		`function result():int64{const r={"value\0":1};return 0;}`,
		`function result():int64{const {"value"}={value:1};return 0;}`,
		`function result():int64{const {"value":a,value:a}={value:1};return 0;}`,
		`function result():int64{const r:{"value":int64,value:int64}={value:1};return 0;}`,
		`type R={"value":int64;"\x76alue":int64};function result():int64{return 0;}`,
		`type R={"bad-key":int64};function result():int64{return 0;}`,
	} {
		out, d, e := invoke(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid quoted field accepted: %s", source)
		}
	}
}
