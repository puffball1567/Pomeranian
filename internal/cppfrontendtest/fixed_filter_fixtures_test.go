package cppfrontendtest

import (
	"fmt"
	"strings"
)

const fixedFilterHelpers = `
export function Keep<T extends comparable>(v:T):boolean { return true; }
export function All<T extends comparable>(xs:[4]T):Array<T> { return filter(xs,Keep<T>); }
`

const fixedFilterBody = `
  const xs:[4]T = [a,b,b,a];
  const savedMask=mask; const choose=flag; const needle=a;
  const selected = filter(xs,(v:T,i:int64):boolean => (savedMask & (uint64(1)<<uint64(i))) != 0);
  const all = API.All(xs);
  const none = filter(xs,(v:T):boolean => false);
  const empty:[0]T = [];
  const singleton = filter([a],(v:T):boolean => choose);
  const same = filter(xs,(v:T):boolean => v==needle);
  const absent:(v:T)=>boolean = null;
  const fallback = filter(xs,(flag?API.Keep<T>:absent)??API.Keep<T>);
  const nested = filter(xs,(v:T):boolean => len(filter([v,needle],(w:T,i:int64):boolean => i==0))==1);
  const changed = arrayWrite(selected,0,b).value;
  const record = {rows:xs};
  const projected = filter(record.rows,(v:T,i:int64):boolean => i<2);
  return [selected,all,none,filter(empty,API.Keep<T>),singleton,same,fallback,nested,changed,projected];
`

func fixedFilterFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64,mask:uint64,flag:boolean):[10]Array<%s>{const a:%s=%s;const b:%s=%s;%s}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), strings.ReplaceAll(fixedFilterBody, "T", f.name))
	}
	main.WriteString(`function result():int64{const input:int64[3]=[20,21,22];const values=filter(input,(v:int64):boolean=>v!=21);return arrayRead(values,0).value+arrayRead(values,1).value;}`)
	return map[string]string{"core.kirsrc": fixedFilterHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}
