package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

var channelDataRejections = []struct {
	source, diagnostic string
	frontend           bool
}{
	{`function result():int64{const c:Channel<[0]string>=null;return 0;}`, "Channel requires", true},
	{`function result():int64{const c:Channel<{x:Box<int64>}>=null;return 0;}`, "Channel requires", true},
	{`function result():int64{const c:Channel<[2]complex64>=null;return 0;}`, "Channel requires", true},
	{`function result():int64{const c:Channel<{x:Array<int64>}>=null;return 0;}`, "Channel requires", true},
	{`function result():int64{const c:Channel<{x:Channel<int64>}>=null;return 0;}`, "Channel aggregate", true},
	{`function result():int64{const c:Channel<{x:SharedBox<int64>}>=null;return 0;}`, "shared/weak aggregate", true},
	{`function result():int64{const c=new Channel<[2]int64>(1);const a:[3]int64=[1,2,3];channelSend(c,a);return 0;}`, "channel payload type mismatch", true},
	{`function result():int64{const c=new Channel<{x:int64}>(1);const data:{x:boolean}={x:true};channelSend(c,data);return 0;}`, "channel payload type mismatch", true},
	{`function result():int64{const c=new Channel<[2]int64>(1);const a={c};return 0;}`, "Channel aggregate", true},
	{`function Read(c:Channel<{x:int64}>):int64{const p=box(1);return channelReceive(c).value.x;}function result():int64{const c=new Channel<{x:int64}>(1);startTask(Read,c);return 0;}`, "task worker", false},
	{`function Read(c:Channel<[2]int64>):int64{if(false){const hidden:Task<int64>=null;}return channelReceive(c).value[0];}function result():int64{const c=new Channel<[2]int64>(1);startTask(Read,c);return 0;}`, "task worker", false},
}

func testChannelDataInputs(t *testing.T) {
	for i, c := range channelDataRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(c.source))
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), c.diagnostic) || !c.frontend && !strings.Contains(err.Error(), "KIR") {
				t.Fatalf("want %q, got %v", c.diagnostic, err)
			}
		})
	}
}

func channelDataCompilerCases(t *testing.T) []standardTextCompilerInput {
	d := writeSourceModules(t, channelDataFiles())
	cases := []standardTextCompilerInput{{d + "/main.kirsrc", false}}
	for _, c := range channelDataRejections {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": c.source})
		cases = append(cases, standardTextCompilerInput{d + "/main.kirsrc", c.frontend})
	}
	return cases
}

func testChannelDataProfile(t *testing.T) {
	checkConcurrencyDataProfile(t, `type P={items:[0]{value:float64},nested:{value:float32}};function Unused(c:Channel<P>):void{}function result():int64{return 0;}`)
}
