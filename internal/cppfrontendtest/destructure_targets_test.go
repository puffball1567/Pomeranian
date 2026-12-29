package cppfrontendtest

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

const destructureTargetsSource = `
function Plus(x:int64):int64{return x+3;}
function Evaluate(x:int64):int64 {
 let box={point:{x,y:x+1},rows:[[x+2,x+3],[x+4,x+5]],tail:[x,x],extra:{y:x,z:x},callback:Plus};
 let index:int64=0;
 [index,box.rows[index][1],box.point.x]=[int64(1),x+4,x+5];
 [box.rows[0][0],box.rows[0][1]]=[box.rows[0][1],box.rows[0][0]];
 ({x:box["point"]["y"],inner:[box.rows[1][0],box.rows[0][0]]}={x:x+6,inner:[x+7,x+8]});
 [box.point.x,...box.tail]=[x+9,x+10,x+11];
 ({x:box.point.y,...box.extra}={x:x+12,y:x+13,z:x+14});
 [box.callback]=[(v:int64):int64=>v+7];
 [box.point.x,box.point.x]=[x+15,x+16];
 let total=0;
 for(let i:int64=0;i<3;[i,box.point.y]=[i+1,box.point.y+1]){if(i==1){continue;}total+=i;}
 return total+index+box.point.x+box.point.y+box.rows[0][0]+box.rows[0][1]+box.rows[1][0]+box.rows[1][1]+box.tail[0]+box.tail[1]+box.extra.y+box.extra.z+box.callback(x);
}
function result():int64{return Evaluate(5);}`

func destructureTargetsOracle(x int64) int64 {
	type point struct{ x, y int64 }
	type remainder struct{ y, z int64 }
	box := struct {
		point    point
		rows     [2][2]int64
		tail     [2]int64
		extra    remainder
		callback func(int64) int64
	}{point{x, x + 1}, [2][2]int64{{x + 2, x + 3}, {x + 4, x + 5}}, [2]int64{x, x}, remainder{x, x}, func(v int64) int64 { return v + 3 }}
	// Snapshot the source, then evaluate and assign each target left to right.
	values := [3]int64{1, x + 4, x + 5}
	index := values[0]
	box.rows[index][1] = values[1]
	box.point.x = values[2]
	row := [2]int64{box.rows[0][1], box.rows[0][0]}
	box.rows[0][0], box.rows[0][1] = row[0], row[1]
	box.point.y, box.rows[1][0], box.rows[0][0] = x+6, x+7, x+8
	box.point.x, box.tail = x+9, [2]int64{x + 10, x + 11}
	box.point.y, box.extra = x+12, remainder{x + 13, x + 14}
	box.callback = func(v int64) int64 { return v + 7 }
	box.point.x = x + 15
	box.point.x = x + 16
	var total int64
	for i := int64(0); i < 3; {
		if i != 1 {
			total += i
		}
		i++
		box.point.y++
	}
	return total + index + box.point.x + box.point.y + box.rows[0][0] + box.rows[0][1] + box.rows[1][0] + box.rows[1][1] + box.tail[0] + box.tail[1] + box.extra.y + box.extra.z + box.callback(x)
}

func TestCPPFrontendDestructureTargetsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, destructureTargetsSource, destructureTargetsOracle)
}

func TestCPPFrontendDestructureTargetsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, destructureTargetsSource, destructureTargetsOracle)
}

const destructureTargetsIteration = `function Evaluate(x:int64):int64{
 let boxes=[{x},{x:x+1}];let values=[int64(0),int64(0)];
 for(const [i,{x:value}] of boxes.entries()){[boxes[i].x,values[i]]=[value+2,value+3];}
 return boxes[0].x+boxes[1].x+values[0]+values[1];
}function result():int64{return Evaluate(5);}`

func destructureTargetsIterationOracle(x int64) int64 {
	boxes := [2]struct{ x int64 }{{x}, {x + 1}}
	var values [2]int64
	for i, box := range boxes {
		boxes[i].x = box.x + 2
		values[i] = box.x + 3
	}
	return boxes[0].x + boxes[1].x + values[0] + values[1]
}

func TestCPPFrontendDestructureTargetsIteration(t *testing.T) {
	checkScalarLoopDifferential(t, destructureTargetsIteration, destructureTargetsIterationOracle)
}

func TestCPPFrontendDestructureTargetsFreestanding(t *testing.T) {
	cpp, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
		Frontend: buildFrontend(t), Emit: "cpp", Freestanding: true,
		FreestandingMaxArrayElements: 16, FreestandingMaxRecordFields: 16,
	}, strings.NewReader(destructureTargetsIteration))
	if err != nil {
		t.Fatal(err)
	}
	checkFreestandingDifferential(t, cpp, "source_fn_0", destructureTargetsIterationOracle)
}

const destructureTargetsStrings = `
function Evaluate(x:int64):string {
 let empty:[0]string=[];
 let box={text:formatInteger(x),words:["a\0\xff","b"],rest:{tail:"old"},empty};
 const saved=box;
 [box.words[1],box.text]=[box.text,box.words[1]];
 [box.words[0],...box.empty]=["new\0"];
 ({head:box.text,...box.rest}={head:box.words[1]+"!",tail:box.words[0]+"?"});
 return box.text+"|"+box.words[0]+"|"+box.words[1]+"|"+box.rest.tail+"|"+saved.text+"|"+saved.words[0]+"|"+saved.words[1]+"|"+formatInteger(len(box.empty));
}
function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendDestructureTargetsStrings(t *testing.T) {
	checkTemplateOutput(t, destructureTargetsStrings, func(x int64) string {
		text := strconv.FormatInt(x, 10)
		return text + "!|new\x00|" + text + "|new\x00?|" + text + "|a\x00\xff|b|0"
	}, false)
}
