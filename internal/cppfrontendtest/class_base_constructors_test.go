package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendClassBaseConstructors(t *testing.T) {
	checkClassLifetime(t, "testdata/class_base_constructors", 2, "scaled", 64)
}

// Omitted base initializers default-initialize the base as in C++.
func TestCPPFrontendClassBaseDefaultConstructors(t *testing.T) {
	checkClassLifetime(t, "testdata/class_base_default_constructors", 4, "base cleanup", 64)
}

func TestCPPFrontendClassBaseConstructorRejections(t *testing.T) {
	const base = "class A { readonly x:int64; constructor(n:int64){this.x=n;} } "
	const entry = "function result():int64{return 0;}"
	for _, tc := range []struct{ name, source, diagnostic string }{
		{"implicit without default", base + "class B extends A {}", "implicit base initialization requires a default constructor of A"},
		{"omitted without default", base + "class B extends A {constructor(n:int64){}}", "implicit base initialization requires a default constructor of A"},
		{"aggregate base without default", "class A {x:int64;} class B extends A {constructor(n:int64){}}", "implicit base initialization requires a default constructor of A"},
		{"partial default", "class A {x:int64; constructor(n:int64, m:int64=1){this.x=n+m;}} class B extends A {}", "implicit base initialization requires a default constructor of A"},
		{"ambiguous default", "class A {x:int64; constructor(n:int64=1){this.x=n;} constructor(s:string=\"\"){this.x=2;}} class B extends A {}", "ambiguous"},
		{"implicit arity", "class A {x:int64; constructor(){this.x=1;}} class B extends A {y:int64;} function r():int64{return new B().y;}", "argument"},
		{"late", base + "class B extends A {constructor(n:int64){const v=n;super(v);}}", "must begin with super"},
		{"duplicate", base + "class B extends A {constructor(n:int64){super(n);if(n>0){super(n);}}}", "exactly one super call"},
		{"receiver", base + "class B extends A {constructor(n:int64){super(this.x);}}", "super arguments cannot use this"},
		{"wrong arity", base + "class B extends A {constructor(){super();}}", "argument"},
		{"inherited readonly", base + "class B extends A {constructor(n:int64){super(n);this.x=1;}}", "cannot assign inherited readonly field"},
		{"readonly join", base + "class B extends A {y:int64;constructor(n:int64){super(n);if(n>0){this.x=1;this.y=1;}else{this.x=2;this.y=2;}}}", "cannot assign inherited readonly field"},
		{"partial cleanup", "class A {x:int64;destructor(){}} class B extends A {constructor(n:int64){super(n);throw n;}}", "escaping source errors require a private void function"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, diag, err := invoke(t, buildFrontend(t), tc.source+entry)
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("expected %q rejection, got %v: %s", tc.diagnostic, err, diag)
			}
		})
	}
}
