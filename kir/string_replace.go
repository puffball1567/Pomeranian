package kir

import "fmt"

// Pass the array extent to preserve embedded zero bytes in the literal.
func cppByteReplacement(e Expression, input string) string {
	if e.Op != "string-replace-all" || len(e.Arguments) != 3 ||
		e.Arguments[1].Op != "string-literal" || len(e.Arguments[1].Value) != 2 ||
		e.Arguments[2].Op != "string-literal" || e.Arguments[2].Value == "" {
		return ""
	}
	return fmt.Sprintf("kir_string_replace_byte(%s, '\\x%s', %s)", input, e.Arguments[1].Value, cppQuotedBytes(e.Arguments[2].Value))
}

// Inspect the same split/join rewrites as the emitter. They can introduce
// replacement operations even when the source never calls replaceAll.
func cppReplacementHelpers(m Module, functions map[string]Function, utf8 bool) string {
	erase, replace := false, utf8 // UTF-8 replacement uses kir_string_replace_nonempty.
	for _, f := range m.Functions {
		walkStatementExpressions(cppFuseTextTail(f.Body, functions), func(e Expression) {
			if erase && replace {
				return
			}
			op := cppTextExpression(e, functions)
			if cppEraseByte(op) {
				erase = true
			} else if op.Op == "string-replace" || op.Op == "string-replace-all" {
				replace = true
			}
		})
	}
	var helpers string
	if erase {
		helpers = cppStringErasePrelude
	}
	if replace {
		helpers += cppStringReplacePrelude
	}
	return helpers
}

const cppStringErasePrelude = `
#include <utility>
[[maybe_unused]] static inline std::string kir_string_erase_byte(std::string text, char byte) noexcept {
  std::erase(text, byte);
  // Transfer the owned buffer into the result without borrowing the argument.
  return std::string{std::move(text)};
}
`

// Replacement scans only the original input, never newly inserted bytes.
const cppStringReplacePrelude = `
template<std::size_t N>
static inline std::string kir_string_replace_byte(const std::string& text, char byte,
    const char (&replacement)[N]) noexcept {
  std::string result;
  result.reserve(text.size());
  std::size_t start = 0;
  for (;;) {
    const auto next = text.find(byte, start);
    result.append(text, start, next - start);
    if (next == std::string::npos) return result;
    result.append(replacement, N - 1);
    start = next + 1;
  }
}
static inline void kir_string_replace_nonempty(std::string& result, const std::string& text,
    const std::string& needle, const std::string& replacement, bool all) noexcept {
  std::size_t cursor = 0;
  while (true) {
    const auto match = needle.size() == 1 ? text.find(needle.front(), cursor)
                                          : text.find(needle, cursor);
    if (match == std::string::npos) { result.append(text, cursor, std::string::npos); return; }
    result.append(text, cursor, match - cursor);
    result += replacement;
    cursor = match + needle.size();
    if (!all) { result.append(text, cursor, std::string::npos); return; }
  }
}
[[maybe_unused]] static inline std::string kir_string_replace(const std::string& text, const std::string& needle, const std::string& replacement, bool all) noexcept {
  std::string result;
  if (needle.empty()) {
    result += replacement;
    if (!all) { result += text; return result; }
    for (char byte : text) { result += byte; result += replacement; }
  } else {
    if (replacement.size() >= needle.size()) result.reserve(text.size());
    kir_string_replace_nonempty(result, text, needle, replacement, all);
  }
  return result;
}
`
