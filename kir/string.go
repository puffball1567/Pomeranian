package kir

import (
	"encoding/hex"
	"fmt"
	"strings"
)

func moduleUsesStrings(m Module) bool {
	found := false
	var visit func([]Statement)
	visit = func(body []Statement) {
		for _, s := range body {
			found = found || typeUsesStrings(s.Type)
			for _, nested := range statementBodies(s) {
				visit(nested)
			}
		}
	}
	for _, f := range m.Functions {
		found = found || typeUsesStrings(f.Result)
		for _, p := range f.Parameters {
			found = found || typeUsesStrings(p.Type)
		}
		visit(f.Body)
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || typeUsesStrings(e.Type)
			for _, typ := range e.TypeArguments {
				found = found || typeUsesStrings(typ)
			}
		})
	}
	return found
}

func validateStringExpression(e Expression) error {
	if e.Name != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("string operation carries unrelated metadata")
	}
	if e.Op == "string-literal" {
		data, err := hex.DecodeString(e.Value)
		if err != nil || len(data) > 65536 || hex.EncodeToString(data) != e.Value || e.Type != TypeString || len(e.Arguments) != 0 {
			return fmt.Errorf("string literal requires canonical hex bytes, at most 65536 bytes")
		}
		return nil
	}
	if e.Op == "string-from-bytes" || e.Op == "string-to-bytes" {
		return validateStringBytes(e)
	}
	if isStringSearch(e.Op) {
		return validateStringSearch(e)
	}
	arity := 2
	want := TypeBool
	switch e.Op {
	case "string-replace", "string-replace-all":
		arity = 3
		want = TypeString
	case "string-concat":
		want = TypeString
	case "string-len":
		arity = 1
		want = TypeI64
	case "string-index":
		want = TypeU8
	case "string-slice":
		arity = 3
		want = TypeString
	}
	if e.Value != "" || len(e.Arguments) != arity || e.Type != want || e.Arguments[0].Type != TypeString {
		return fmt.Errorf("string operation arity/result mismatch")
	}
	for i := 1; i < arity; i++ {
		if e.Op == "string-index" || e.Op == "string-slice" {
			bits, _ := integerTypeWidth(e.Arguments[i].Type)
			if bits == 0 {
				return fmt.Errorf("string offsets must be fixed-width integers")
			}
		} else if e.Arguments[i].Type != TypeString {
			return fmt.Errorf("string operands must match")
		}
	}
	return nil
}

func emitCPPString(e Expression, args []string) string {
	if isStringSearch(e.Op) {
		return emitCPPStringSearch(e, args)
	}
	if e.Op == "string-from-bytes" || e.Op == "string-to-bytes" {
		return emitCPPStringBytes(e, args[0])
	}
	if cppEraseByte(e) {
		return fmt.Sprintf("kir_string_erase_byte(%s, '\\x%s')", args[0], e.Arguments[1].Value)
	}
	if e.Op == "string-replace-all" {
		if call := cppByteReplacement(e, args[0]); call != "" {
			return call
		}
	}
	if e.Op == "string-concat" {
		return cppConcatStrings(e, args)
	}
	if e.Op == "string-literal" {
		return fmt.Sprintf("std::string(%s, %d)", cppQuotedBytes(e.Value), len(e.Value)/2)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, a := range args {
		fmt.Fprintf(&out, "%s kir_text_%d = %s; ", cppStringOperandBinding(e, i), i, a)
	}
	var value string
	switch e.Op {
	case "string-less":
		value = "kir_text_0.compare(kir_text_1) < 0"
	case "string-less-equal":
		value = "kir_text_0.compare(kir_text_1) <= 0"
	case "string-greater":
		value = "kir_text_0.compare(kir_text_1) > 0"
	case "string-greater-equal":
		value = "kir_text_0.compare(kir_text_1) >= 0"
	case "string-replace", "string-replace-all":
		value = fmt.Sprintf("kir_string_replace(kir_text_0, kir_text_1, kir_text_2, %t)", e.Op == "string-replace-all")
	case "string-len":
		value = "kir_string_size(kir_text_0)"
	case "string-index":
		value = "kir_string_byte(kir_text_0, kir_text_1)"
	case "string-slice":
		value = "kir_string_slice(kir_text_0, kir_text_1, kir_text_2)"
	case "string-equal":
		value = "kir_text_0 == kir_text_1"
	case "string-not-equal":
		value = "kir_text_0 != kir_text_1"
	}
	out.WriteString("return " + value + "; }())")
	return out.String()
}

const cppStringPrelude = `
#include <string>

[[maybe_unused]] static inline std::int64_t kir_string_size(const std::string& text) noexcept {
  if (text.size() > static_cast<std::uint64_t>(INT64_MAX)) kir_trap();
  return static_cast<std::int64_t>(text.size());
}
template <typename I> static inline std::uint8_t kir_string_byte(const std::string& text, I index) noexcept {
  const auto offset = kir_shift_count(index);
  if (offset >= text.size()) kir_trap();
  return static_cast<std::uint8_t>(static_cast<unsigned char>(text[static_cast<std::size_t>(offset)]));
}
template <typename I, typename J> static inline std::string kir_string_slice(const std::string& text, I first, J last) noexcept {
  const auto begin = kir_shift_count(first); const auto end = kir_shift_count(last);
  if (begin > end || end > text.size()) kir_trap();
  return std::string(text, static_cast<std::size_t>(begin), static_cast<std::size_t>(end - begin));
}
`

func cppQuotedBytes(hexBytes string) string {
	var literal strings.Builder
	literal.WriteByte('"')
	for i := 0; i < len(hexBytes); i += 2 {
		literal.WriteString("\\x" + hexBytes[i:i+2])
	}
	literal.WriteByte('"')
	return literal.String()
}
