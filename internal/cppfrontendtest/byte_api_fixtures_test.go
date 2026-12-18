package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"path/filepath"
	"testing"
)

const byteAPIMain = `import * as Bytes from "./api.kirsrc";
function Run(text:string):{arrays:[6]Array<uint8>;texts:[7]string;metrics:[2]int64}{
 const method=text.toBytes();const module=Bytes.toBytes(text);
 const encode:(value:string)=>Array<uint8>=Bytes.toBytes;const decode:(value:Array<uint8>)=>string=Bytes.fromBytes;
 const copied=encode(text);let changed=copied;if(len(changed)>0){changed=arrayWrite(changed,0,42).value;}
 const empty="".toBytes();const fixed:[2]uint8=[0,255];
 return {arrays:[method,module,copied,changed,empty,text.toBytes().toByteString().toBytes()],
 texts:[method.toByteString(),Bytes.fromBytes(module),decode(copied),changed.toByteString(),fixed.toByteString(),empty.toByteString(),text["toBytes"]()["toByteString"]()],metrics:[len(method),len(copied)]};
}function result():int64{return 42;}`

func byteAPIFiles() map[string]string {
	return map[string]string{"left.kirsrc": `export {toBytes,fromBytes} from "std/text";`, "right.kirsrc": `export {toBytes,fromBytes} from "std/text";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": byteAPIMain}
}

func byteAPICPP(t *testing.T, source string, options sourcecompiler.Options) ([]byte, error) {
	t.Helper()
	dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
	options.Frontend = buildFrontend(t)
	options.SourceFile = filepath.Join(dir, "main.kirsrc")
	options.Emit = "cpp"
	return sourcecompiler.Generate(context.Background(), options, nil)
}
