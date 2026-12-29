package cppbindings

import "testing"

func TestComputedNoexceptSuffix(t *testing.T) {
	for _, tc := range []struct {
		suffix string
		ok     bool
	}{
		{`noexcept(noexcept(other(1)) && ('(' != ')'))`, true},
		{`noexcept(sizeof("\")") > 1)`, true},
		{`noexcept(policy) __attribute__((stdcall))`, false},
		{`noexcept(policy`, false},
		{`noexcept()`, false},
		{`noexcept(false)`, false},
		{`noexcept(0)`, false},
	} {
		if got := computedNoexceptSuffix(tc.suffix); got != tc.ok {
			t.Errorf("computedNoexceptSuffix(%q) = %t, want %t", tc.suffix, got, tc.ok)
		}
	}
}

func TestDiscoveryMemberExceptionSpecifications(t *testing.T) {
	for _, tc := range []struct {
		spelling, result, qualifier string
		readonly                    bool
	}{
		{"long (long) const & noexcept(policy)", "long", "&", true},
		{"void () && noexcept(policy)", "void", "&&", false},
	} {
		// A computed specification is recorded as potentially throwing.
		result, nothrow, readonly, qualifier, err := discoveryMemberType(tc.spelling)
		if err != nil || nothrow || result != tc.result || readonly != tc.readonly || qualifier != tc.qualifier {
			t.Errorf("wrong member signature for %q: %q, %t, %t, %q, %v", tc.spelling, result, nothrow, readonly, qualifier, err)
		}
	}
	for spelling, want := range map[string]bool{
		"void ()": false, "void () noexcept": true, "void () const noexcept(true)": true,
		"void () & noexcept(false)": false, "void () && noexcept(0)": false,
	} {
		if _, nothrow, _, _, err := discoveryMemberType(spelling); err != nil || nothrow != want {
			t.Errorf("exception specification of %q = %t, %v; want %t", spelling, nothrow, err, want)
		}
	}
	if _, _, _, _, err := discoveryMemberType("void () volatile & noexcept(policy)"); err == nil {
		t.Error("accepted an unsupported volatile receiver")
	}
}

func TestDiscoveryFunctionShapeWithNestedArrows(t *testing.T) {
	for _, test := range []struct {
		spelling, result, suffix string
	}{
		{"auto () -> long", "long", ""},
		{"long () const & noexcept([]() -> bool { return true; }())", "long", "const & noexcept([]() -> bool { return true; }())"},
		{"auto () noexcept(sizeof(\"( -> \") != 0) -> long", "long", "noexcept(sizeof(\"( -> \") != 0)"},
		{"auto () noexcept([]() -> bool { return true; }()) -> long", "long", "noexcept([]() -> bool { return true; }())"},
	} {
		result, suffix, err := discoveryFunctionShape(test.spelling)
		if err != nil || result != test.result || suffix != test.suffix {
			t.Errorf("discoveryFunctionShape(%q) = %q, %q, %v", test.spelling, result, suffix, err)
		}
	}
}
