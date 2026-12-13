package cppfrontendtest

import (
	"testing"
)

func TestCPPFrontendClassInheritance(t *testing.T) {
	// All 64 Scaled instances and the 32 Plain instances reach base cleanup.
	checkClassLifetime(t, "testdata/class_inheritance", 2, "base", 96)
}

func TestCPPFrontendClassInheritanceRejections(t *testing.T) {
	const base = "class A {x:int64;virtual read(n:int64):int64{return this.x+n;} fixed():int64{return 1;}} "
	const derived = base + "class B extends A {y:int64;override read(n:int64):int64{return this.y+n;}} "
	const entry = "function result():int64{"
	const view = derived + entry + "let b=new B(1,2);const a:CppRef<A> = b;"
	const end = "function result():int64{return 0;}"
	for name, source := range map[string]string{
		"unknown base":       "class B extends Missing {x:int64;}" + end,
		"self":               "class B extends B {x:int64;}" + end,
		"second level":       derived + "class C extends B {}" + end,
		"shadow field":       base + "class B extends A {x:int64;}" + end,
		"field hides method": base + "class B extends A {fixed:int64;}" + end,
		"nonvirtual":         base + "class B extends A {override fixed():int64{return 2;}}" + end,
		"missing override":   base + "class B extends A {read(n:int64):int64{return n;}}" + end,
		"unknown override":   base + "class B extends A {override absent():int64{return 1;}}" + end,
		"return type":        base + "class B extends A {override read(n:int64):boolean{return true;}}" + end,
		"argument type":      base + "class B extends A {override read(n:boolean):int64{return 1;}}" + end,
		"arity":              base + "class B extends A {override read():int64{return 1;}}" + end,
		"unrelated layout":   derived + "class C {x:int64;y:int64;}" + entry + "const c=new C(1,2);const a:CppRef<A> = c;return a.x;}",
		"downcast":           derived + entry + "const a=new A(1);const b:CppRef<B> = a;return b.y;}",
		"mutable view":       derived + entry + "let b=new B(1,2);let a:CppRef<A> = b;return a.x;}",
		"parameter":          derived + "function read(b:B):int64{const a:CppRef<A> = b;return a.x;}" + end,
		"readonly base":      "class A {readonly x:int64;}class B extends A {}" + entry + "let b=new B(1);b.x=2;return b.x;}",
		"derived only":       view + "return a.y;}",
		"copy":               view + "const c=a;return c.x;}",
		"write":              view + "a.x=3;return a.x;}",
		"argument escape":    derived + "function get(a:A):int64{return a.x;}" + entry + "const b=new B(1,2);const a:CppRef<A> = b;return get(a);}",
		"return escape":      derived + "function get():A{const b=new B(1,2);const a:CppRef<A> = b;return a;}" + end,
		"expired":            derived + entry + "{const b=new B(1,2);const a:CppRef<A> = b;}return a.x;}",
		"slicing":            derived + entry + "const b=new B(1,2);const a:A=b;return a.x;}",
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, buildFrontend(t), source)
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatalf("expected rejection, got %s %s", out, diag)
			}
		})
	}
}
