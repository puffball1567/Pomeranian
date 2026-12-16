package cppfrontendtest

import "testing"

func TestCPPFrontendAliasParameters(t *testing.T) {
	checkDecisionConditionMatrix(t, "alias_parameters", "clang++", "g++")
}

func TestCPPFrontendAliasParameterRejections(t *testing.T) {
	frontend := buildFrontend(t)
	const signatures = `
function Write(v: CppRef<int64_t>): int64_t { v++; return v; }
function Store(p: CppPtr<int64_t>): int64_t { p[0]++; return p[0]; }
`
	const setup = `function result():int64_t {let x=1; const y=2; const ptr:CppPtr<int64_t>=addressOf(x); `
	for name, stmt := range map[string]string{
		"temporary":            "return Write(x+1);",
		"const root":           "return Write(y);",
		"const address":        "return Store(addressOf(y));",
		"wrong width":          "let z:int32_t=1;return Write(z);",
		"pointer as reference": "return Write(ptr);",
		"scalar as pointer":    "return Store(x);",
		"nested address":       "return Store(addressOf(ptr));",
		"past end":             "return Write(ptr[1]);",
		"address of temporary": "return Store(addressOf(x+1));",
		"function value":       "const f=Write;return f(x);",
		"const local pointer":  "const p:CppPtr<int64_t>=addressOf(y);return Store(p);",
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, signatures+setup+stmt+"}")
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatalf("expected rejected argument: %v %s", err, diag)
			}
		})
	}
	for name, fn := range map[string]string{
		"const ref write":  "function F(a:CppRef<const int64_t>):void{a++;}",
		"const ptr write":  "function F(a:CppPtr<const int64_t>):void{a[0]=3;}",
		"const forwarding": "function F(a:CppPtr<const int64_t>):int64_t{return Store(a);}",
		"const projection": "function F(a:CppPtr<const int64_t>):int64_t{return Write(a[0]);}",
		"const address":    "function F(a:CppRef<const int64_t>):int64_t{return Store(addressOf(a));}",
		"default":          "function F(a:CppRef<int64_t>=1):int64_t{return a;}",
		"pointer escape":   "function F(p:CppPtr<int64_t>):int64_t{return p;}",
		"pointer rebind":   "function F(p:CppPtr<int64_t>):void{p=1;}",
		"owner":            "function F(p:CppPtr<Box<int64_t>>):void{}",
		"public":           "export function F(a:CppRef<int64_t>):int64_t{return a;}",
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, signatures+fn+" function result():int64_t{return 0;}")
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatalf("expected rejected signature or use: %v %s", err, diag)
			}
		})
	}
}
