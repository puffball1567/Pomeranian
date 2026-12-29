package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendClassConstructorDelegation(t *testing.T) {
	checkClassLifetime(t, "testdata/class_constructor_delegation", 3, "counter cleanup", 64)
}

func TestCPPFrontendClassConstructorDelegationValues(t *testing.T) {
	checkClassLifetime(t, "testdata/class_constructor_delegation_values", 0, "packet target", 64)
}

// Move-only members stay in the object completed by the target constructor.
func TestCPPFrontendClassConstructorDelegationOwners(t *testing.T) {
	checkClassLifetime(t, "testdata/class_constructor_delegation_owners", 0, "delegating body", 64)
}

func TestCPPFrontendClassConstructorDelegationRejections(t *testing.T) {
	const base = "class Base { x:int64; constructor(n:int64){this.x=n;} } "
	const entry = "function result():int64{return 0;}"
	for _, tc := range []struct{ name, source, diagnostic string }{
		{"self", "class A {constructor(){this();}}", "cyclic constructor delegation"},
		{"cycle", "class A {constructor(n:int64){this(true);} constructor(b:boolean){this(int64(1));}}", "cyclic constructor delegation"},
		{"default cycle", "class A {constructor(n:int64=1){this();}}", "cyclic constructor delegation"},
		{"wrong arity", "class A {constructor(n:int64){this(n,n);}}", "argument"},
		{"receiver", "class A {x:int64; constructor(n:int64){this.x=n;} constructor(){this(this.x);}}", "this arguments cannot use the constructor receiver"},
		{"late", "class A {constructor(n:int64){} constructor(){const n:int64=1;this(n);}}", "exactly one leading this call"},
		{"duplicate", "class A {constructor(n:int64){} constructor(){this(1);if(true){this(2);}}}", "exactly one leading this call"},
		{"mixed", base + "class A extends Base {constructor(n:int64){super(n);} constructor(){this(1);super(2);}}", "cannot combine super(...) and this(...)"},
		{"mixed reverse", base + "class A extends Base {constructor(n:int64){super(n);this();} constructor(){super(1);}}", "cannot combine super(...) and this(...)"},
		{"readonly", "class A {constructor(n:int64){this.x=n;} constructor(){this(1);this.x=2;} readonly x:int64;}", "cannot assign readonly field after constructor delegation"},
		{"nested owning field", "type Fields={owner:Box<int64>}; class A {data:Fields; constructor(n:int64){this.data={owner:box(n)};} constructor(){this(1);}}", "nested owning record storage is not supported yet"},
		{"destructible member", "class Ticket {id:int64; destructor(){}} class A {ticket:Ticket; constructor(n:int64){this.ticket=new Ticket(n);} constructor(){this(1);}}", "class with destructor cannot be copied"},
		{"readonly aggregate", "class A {readonly data:{label:string}; constructor(s:string){this.data={label:s};} constructor(){this(\"seed\");this.data.label=\"change\";}}", "cannot assign readonly field after constructor delegation"},
		{"parameter property", "class A {constructor(public n:int64){this(true);} constructor(b:boolean){this.n=0;}}", "delegating constructor cannot declare parameter properties"},
		{"escaping error", "class A {x:int64; constructor(n:int64){this.x=n;} constructor(){this(1);throw 2;} destructor(){}}", "escaping source errors require a private void function"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, diag, err := invoke(t, buildFrontend(t), tc.source+entry)
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.diagnostic) {
				t.Fatalf("expected %q rejection, got %v: %s", tc.diagnostic, err, diag)
			}
		})
	}
}
