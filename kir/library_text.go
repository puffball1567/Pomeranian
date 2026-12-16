package kir

import "fmt"

// A public by-value string is already private storage. For a single
// transformation of that parameter the public entry can operate on it
// directly. Keep the private function for internal calls and references.
func cppLibraryTextBody(f Function, functions map[string]Function) string {
	if len(f.Parameters) != 1 || f.Parameters[0].Type != TypeString || f.Result != TypeString ||
		f.Parameters[0].Ownership != OwnershipValue || !cppPlainTextFunction(f) {
		return ""
	}
	body := cppFuseTextTail(f.Body, functions)
	if len(body) != 1 || body[0].Op != "return" || body[0].Value == nil {
		return ""
	}
	op := cppTextExpression(*body[0].Value, functions)
	if len(op.Arguments) == 0 || op.Arguments[0].Op != "variable" || op.Arguments[0].Name != f.Parameters[0].Name {
		return ""
	}
	switch op.Op {
	case "string-lower-ascii", "string-upper-ascii":
		return fmt.Sprintf("::kir_text_ascii_inplace(p0, %t); return p0", op.Op == "string-upper-ascii")
	case "string-replace-all":
		if cppEraseByte(op) {
			return fmt.Sprintf("::std::erase(p0, '\\x%s'); return p0", op.Arguments[1].Value)
		}
		if call := cppByteReplacement(op, "p0"); call != "" {
			return "return ::" + call
		}
	}
	return ""
}
