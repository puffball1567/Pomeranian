package cppfrontendtest

const nativeControlHelpers = `
import cpp {Create,Read,Add} from "counter";
import cpp {Live,Created,Released} from "native_stats";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
export function Cycle(c:Counter,count:int64,key:int64,trace:Box<int64>):Counter{
 let i=0;while(i<count){const old=c;c=Create(Read(old)+i+1);const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow);if(i%2==0){i++;continue;}Add(c,i);i++;if(key%3==0){break;}}return c;
}
export function ForCycle(c:Counter,n:int64,count:int64,trace:Box<int64>):Counter{
 for(let i=0;i<count;i++){const old=c;c=Create(Read(old)+2);{const scratch=Create(n+i+200);const delta=Read(scratch)%5;Add(c,delta);const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow);}
 switch(i%2){case 0:continue;default:{Add(c,3);}break;}}return c;
}
export function DoCycle(c:Counter,count:int64):Counter{let i=0;do{const old=c;c=Create(Read(old)+3);i++;if(i<count){continue;}}while(i<count);return c;}
export function Pick(a:Counter,b:Counter,key:int64):Counter{switch(key%3){case 0:return a;default:return b;}}
function Label(c:Counter,trace:Box<int64>):int64{const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow+8);const observed=Read(c);return observed%2==0?1:2;}
export function SwitchCycle(c:Counter,n:int64,key:int64,trace:Box<int64>):Counter{
 switch(key%3){case 0:{const old=c;Read(old);const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow);}
 case Label(c,trace):{c=Create(n+70);const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow);}break;
 default:{c=Create(n+80);const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow);}}
 return c;
}
export function Probe(c:Counter,trace:Box<int64>):boolean{const previousTrace=boxRead(trace);const liveNow=Live();boxWrite(trace,previousTrace*17+liveNow);return Read(c)>0;}
export function Stop(c:Counter,count:int64,flag:boolean):int64{let i=0;while(i<count){if(flag){const moved=c;return Read(moved)+11;}i++;}return Read(c)+12;}
export function ConsumeBreak(n:int64,count:int64):int64{let c=Create(n);let i=0;let seen=-1;while(i<count){const moved=c;seen=Read(moved);break;}return seen;}
`
const nativeControlMain = `
import cpp {Create,Read,Add} from "counter";
import cpp {Live,Created,Released} from "native_stats";
import {Cycle,ForCycle,DoCycle,Pick,SwitchCycle,Probe,Stop,ConsumeBreak} from "./controls.kirsrc";
function EvaluateNativeControl(seed:int64):string{
 const before=Created();const freed=Released();const n=seed%1000;const rem=seed%4;const count=rem<0?-rem:rem;const flag=seed%2==0;let trace:Box<int64>=box(0);
 let inputR=Create(n);const r=Cycle(inputR,count,seed,trace);let inputS=Create(n+20);const s=ForCycle(inputS,n,count,trace);let inputD=Create(n+40);const d=DoCycle(inputD,count);
 let left=Create(n+50);let right=Create(n+60);const picked=Pick(left,right,seed);let switchInput=Create(n+60);const switched=SwitchCycle(switchInput,n,seed,trace);
 let stopInput=Create(n+90);const stopped=Stop(stopInput,count,flag);const broken=ConsumeBreak(n+100,count);
 let tries=0;{let gate=Create(count);while(Probe(gate,trace)){Add(gate,-1);tries++;}}
 const liveAfterGuard=Live();
 const callback=(v:int64):int64=>{let c=Create(v);for(let i=0;i<3;i++){const old=c;c=Create(Read(old)+1);if(i%2==0){continue;}}return Read(c);};
 const values:[17]int64=[Read(r),Read(s),Read(d),Read(picked),Read(switched),stopped,broken,count,tries,boxRead(trace),liveAfterGuard,callback(n),callback(-n),Created()-before,Released()-freed,Live(),Read(r)+Read(s)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|native\0"+formatInteger(count);
}function result():int64{return 0;}`

func nativeControlFiles() map[string]string {
	return map[string]string{"main.kirsrc": nativeControlMain, "controls.kirsrc": nativeControlHelpers}
}
