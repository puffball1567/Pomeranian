package kir

import (
	"fmt"
	"strings"
)

func isTextTransform(op string) bool {
	switch op {
	case "string-lower-ascii", "string-upper-ascii", "string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last":
		return true
	}
	return false
}

func moduleUsesTextTransforms(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || isTextTransform(e.Op) })
	}
	return found
}

func textCutType() Type {
	return RecordType([]RecordField{{"found", TypeBool}, {"before", TypeString}, {"after", TypeString}})
}

func validateTextTransform(e Expression) error {
	if !isTextTransform(e.Op) || e.Name != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || e.Value != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("text transform carries unrelated metadata")
	}
	arity, want := 2, TypeString
	if e.Op == "string-lower-ascii" || e.Op == "string-upper-ascii" {
		arity = 1
	}
	if e.Op == "string-cut" || e.Op == "string-cut-last" {
		want = textCutType()
	}
	if len(e.Arguments) != arity || e.Type != want {
		return fmt.Errorf("text transform arity/result mismatch")
	}
	for _, a := range e.Arguments {
		if a.Type != TypeString {
			return fmt.Errorf("text transform requires string operands")
		}
	}
	return nil
}

func emitCPPTextTransform(e Expression, args []string) string {
	if e.Op == "string-lower-ascii" || e.Op == "string-upper-ascii" {
		return fmt.Sprintf("kir_text_ascii_case(%s, %t)", args[0], e.Op == "string-upper-ascii")
	}
	var out strings.Builder
	out.WriteString(cppTextOperandPrefix(e, args))
	switch e.Op {
	case "string-strip-prefix":
		out.WriteString("return kir_text_0.starts_with(kir_text_1) ? kir_text_0.substr(kir_text_1.size()) : kir_text_0;")
	case "string-strip-suffix":
		out.WriteString("return kir_text_0.ends_with(kir_text_1) ? kir_text_0.substr(0, kir_text_0.size() - kir_text_1.size()) : kir_text_0;")
	case "string-cut", "string-cut-last":
		search := "find"
		if e.Op == "string-cut-last" {
			search = "rfind"
		}
		after, _, _ := RecordFieldInfo(e.Type, "after")
		before, _, _ := RecordFieldInfo(e.Type, "before")
		found, _, _ := RecordFieldInfo(e.Type, "found")
		fmt.Fprintf(&out, "const auto kir_cut_pos = kir_text_0.%s(kir_text_1); %s kir_cut_result{}; ", search, cppType(e.Type))
		fmt.Fprintf(&out, "if (kir_cut_pos == std::string::npos) { kir_cut_result.F%d = kir_text_0; return kir_cut_result; } ", before)
		fmt.Fprintf(&out, "kir_cut_result.F%d = true; kir_cut_result.F%d = kir_text_0.substr(0, kir_cut_pos); kir_cut_result.F%d = kir_text_0.substr(kir_cut_pos + kir_text_1.size()); return kir_cut_result;", found, before, after)
	}
	out.WriteString(" }())")
	return out.String()
}

const cppTextTransformsPrelude = `
[[maybe_unused]] static inline void kir_text_ascii_inplace(std::string& result, bool upper) noexcept {
  for (char& c : result) {
    const auto byte = static_cast<unsigned char>(c);
    if (upper) {
      if (byte >= 97 && byte <= 122) c = static_cast<char>(byte - 32);
    } else {
      if (byte >= 65 && byte <= 90) c = static_cast<char>(byte + 32);
    }
  }
}
[[maybe_unused]] static inline std::string kir_text_ascii_case(std::string result, bool upper) noexcept {
  kir_text_ascii_inplace(result, upper);
  return result;
}
`
