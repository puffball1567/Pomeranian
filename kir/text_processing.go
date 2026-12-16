package kir

import (
	"fmt"
	"strings"
)

func checkedByteStringResultType() Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: TypeString}})
}

func isTextProcessing(op string) bool {
	switch op {
	case "string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end", "string-split", "string-split-n", "string-join":
		return true
	}
	return false
}

func moduleUsesTextProcessing(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || isTextProcessing(e.Op)
		})
	}
	return found
}

func validateTextProcessing(e Expression) error {
	if !isTextProcessing(e.Op) || e.Name != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || e.Value != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("text operation carries unrelated metadata")
	}
	trim := strings.HasPrefix(e.Op, "string-trim-ascii")
	want, arity := TypeString, 2
	if trim {
		arity = 1
	}
	if e.Op == "string-split" || e.Op == "string-split-n" {
		want = DynamicArrayType(TypeString)
	}
	if e.Op == "string-split-n" {
		arity = 3
	}
	if len(e.Arguments) != arity || e.Type != want {
		return fmt.Errorf("text operation arity/result mismatch")
	}
	input := e.Arguments[0].Type
	if e.Op == "string-join" {
		_, fixed, fixedOK := ArrayInfo(input)
		dynamic, dynamicOK := DynamicArrayInfo(input)
		if (!fixedOK || fixed != TypeString) && (!dynamicOK || dynamic != TypeString) {
			return fmt.Errorf("join requires a fixed or owning string array")
		}
	} else if input != TypeString {
		return fmt.Errorf("text operation requires a string receiver")
	}
	if !trim && e.Arguments[1].Type != TypeString {
		return fmt.Errorf("text separator must be a string")
	}
	if arity == 3 && e.Arguments[2].Type != TypeI64 {
		return fmt.Errorf("splitN limit must be int64")
	}
	return nil
}

func cppTextOperandPrefix(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	for i, arg := range args {
		binding := cppStringOperandBinding(e, i)
		if e.Op == "string-join" && i == 0 {
			binding = "const auto&"
			for _, later := range e.Arguments[1:] {
				if !cppReadOnlyOperand(later) {
					binding = "const auto"
					break
				}
			}
		}
		fmt.Fprintf(&out, "%s kir_text_%d = %s; ", binding, i, arg)
	}
	return out.String()
}

func emitCPPTextProcessing(e Expression, args []string) string {
	var out strings.Builder
	out.WriteString(cppTextOperandPrefix(e, args))
	switch e.Op {
	case "string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end":
		fmt.Fprintf(&out, "return kir_text_trim_ascii(kir_text_0, %t, %t);", e.Op != "string-trim-ascii-end", e.Op != "string-trim-ascii-start")
	case "string-split":
		out.WriteString("return kir_text_split(kir_text_0, kir_text_1, -1);")
	case "string-split-n":
		out.WriteString("return kir_text_split(kir_text_0, kir_text_1, kir_text_2);")
	case "string-join":
		out.WriteString("return kir_text_join(kir_text_0, kir_text_1);")
	}
	out.WriteString(" }())")
	return out.String()
}

const cppTextProcessingPrelude = `
[[maybe_unused]] static inline std::string kir_text_trim_ascii(const std::string& text, bool leading, bool trailing) noexcept {
  const auto first = leading ? text.find_first_not_of(" \t\n\v\f\r") : 0;
  if (first == std::string::npos) return {};
  const auto last = trailing ? text.find_last_not_of(" \t\n\v\f\r") : text.size() - 1;
  if (last == std::string::npos) return {};
  return text.substr(first, last - first + 1);
}
template <typename Range> static inline std::string kir_text_join(const Range& parts, const std::string& separator) noexcept {
  std::string text;
  if (parts.empty()) return text;
  const auto gaps = parts.size() - 1;
  if (gaps && separator.size() > text.max_size() / gaps) kir_trap();
  auto size = gaps * separator.size();
  for (const auto& part : parts) {
    if (part.size() > text.max_size() - size) kir_trap();
    size += part.size();
  }
  text.reserve(size);
  bool first = true;
  for (const auto& part : parts) {
    if (!first) text.append(separator);
    text.append(part);
    first = false;
  }
  return text;
}
`

const cppTextSplitPrelude = `
#include <vector>
[[maybe_unused]] static inline std::vector<std::string> kir_text_split(const std::string& text, const std::string& separator, std::int64_t limit) noexcept {
  std::vector<std::string> parts;
  if (limit == 0) return parts;
  if (separator.empty()) {
    for (std::size_t i = 0; i < text.size(); ++i) {
      if (limit > 0 && parts.size() == static_cast<std::uint64_t>(limit) - 1) {
        parts.push_back(text.substr(i)); return parts;
      }
      parts.push_back(text.substr(i, 1));
    }
    return parts;
  }
  std::size_t cursor = 0;
  while (true) {
    if (limit > 0 && parts.size() == static_cast<std::uint64_t>(limit) - 1) {
      parts.push_back(text.substr(cursor)); return parts;
    }
    const auto next = separator.size() == 1 ? text.find(separator.front(), cursor)
                                            : text.find(separator, cursor);
    if (next == std::string::npos) { parts.push_back(text.substr(cursor)); return parts; }
    parts.push_back(text.substr(cursor, next - cursor));
    cursor = next + separator.size();
  }
}
`
