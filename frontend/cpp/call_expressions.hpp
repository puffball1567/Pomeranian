#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Both the parser's explicit builtin forms and the checker's lowered calls
// may appear where a call's result is intentionally discarded. Mere values,
// arithmetic expressions and field reads are not call statements.
inline bool call_expression(const Expression& value) {
  static constexpr const char* kinds[] = {
    "enum-or", "enum-and", "enum-xor", "enum-not", "enum-without", "enum-has-all", "enum-has-any",
    "channel-new", "channel-has", "channel-send", "channel-receive", "channel-close",
    "task-start", "task-has", "task-join",
    "shared-new", "shared-has", "shared-read", "shared-equal", "weak-new", "weak-read", "weak-equal",
    "bounded-new", "bounded-has", "bounded-read", "bounded-write",
    "call", "type-parameter-call", "member-call", "indirect-call", "optional-call", "discarded-owner-call", "convert", "owned-read", "owned-write", "ref-new", "ref-has", "ref-read", "ref-equal",
    "layout-size", "layout-align", "layout-offset", "bit-cast",
    "bytes-encode-le", "bytes-encode-be", "bytes-decode-le", "bytes-decode-be",
    "runtime-assert", "static-assert", "minmax", "bit-count", "bit-transform", "bit-shape", "float-classify", "float-to-integer", "float-math", "float-neighbor",
    "checked-add", "checked-sub", "checked-mul", "saturating-add", "saturating-sub", "saturating-mul",
    "integer-try-div", "integer-try-rem", "integer-try-neg", "integer-try-abs", "integer-saturating-neg", "integer-saturating-abs",
    "integer-compare", "integer-in-range", "integer-convert-checked", "integer-convert-saturating",
    "integer-midpoint", "integer-try-gcd", "integer-try-lcm",
    "integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned",
    "atomic-load", "atomic-store", "atomic-exchange", "atomic-fetch-add", "atomic-fetch-sub",
    "mmio-read", "mmio-write",
    "union-first", "union-second", "union-is-first", "union-read-first", "union-read-second",
    "atomic-fetch-and", "atomic-fetch-or", "atomic-fetch-xor", "atomic-always-lock-free", "atomic-required-alignment",
    "atomic-new", "atomic-has", "atomic-is-lock-free", "atomic-wait", "atomic-notify-one", "atomic-notify-all",
    "atomic-compare-exchange", "atomic-compare-exchange-weak", "atomic-thread-fence", "atomic-signal-fence",
    "atomic-compare-exchange-ref", "atomic-compare-exchange-weak-ref",
    "array-read", "array-write", "array-reversed", "array-with", "array-sorted", "array-len", "array-concat", "array-repeat", "array-slice", "array-splice",
    "array-fill-range", "array-copy-within",
    "array-chunks", "array-windows",
    "array-zip", "array-zip-exact", "array-unzip",
    "array-distinct", "array-distinctBy", "array-union", "array-intersection", "array-difference",
    "array-map", "array-filter", "array-partition", "array-groupBy", "array-flat", "array-flatMap", "array-reduce", "array-reduceRight", "array-every", "array-some",
    "array-findIndex", "array-findLastIndex", "array-countIf", "array-forEach", "array-toSortedBy", "array-toSorted",
    "array-find", "array-findLast", "array-findOr", "array-findLastOr",
    "array-index-of", "array-last-index-of", "array-includes-value",
    "dynamic-box-clone", "dynamic-box-clone-range", "dynamic-box-to-values", "dynamic-box-extract-if", "dynamic-box-remove-if", "dynamic-box-splice", "dynamic-box-extract-range", "dynamic-box-erase-range", "dynamic-box-rotate-at", "dynamic-box-fill", "dynamic-box-copy-within", "dynamic-box-reverse", "dynamic-box-equal", "dynamic-box-starts-with", "dynamic-box-ends-with", "dynamic-box-index-of", "dynamic-box-last-index-of", "dynamic-box-includes", "dynamic-box-at", "dynamic-box-find", "dynamic-box-find-last", "dynamic-box-find-or", "dynamic-box-find-last-or", "dynamic-box-for-each", "dynamic-box-map", "dynamic-box-flat-map", "dynamic-box-reduce", "dynamic-box-reduce-right", "dynamic-box-find-index", "dynamic-box-find-last-index", "dynamic-box-some", "dynamic-box-every", "dynamic-box-sort", "dynamic-box-sort-by", "dynamic-box-transform", "dynamic-box-retain", "dynamic-box-count-if", "dynamic-box-push", "dynamic-box-insert", "dynamic-box-transfer-range", "dynamic-box-read", "dynamic-box-write", "dynamic-box-replace", "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove", "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate", "dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange", "dynamic-box-swap-storage", "dynamic-box-empty", "dynamic-box-reserve", "dynamic-box-capacity",
    "dynamic-len", "dynamic-read", "dynamic-write", "dynamic-append", "dynamic-concat", "dynamic-reversed", "dynamic-sorted", "dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes", "dynamic-pop", "dynamic-shift", "dynamic-remove", "dynamic-splice", "dynamic-insert", "dynamic-insert-all",
    "dynamic-extract-range", "dynamic-erase-range", "dynamic-replace-range", "dynamic-exchange-range",
    "map-new", "map-entry-constructor", "map-len", "map-get", "map-get-or", "map-pick", "map-omit", "map-set", "map-delete", "map-take", "map-clear", "map-has", "map-keys", "map-values", "map-from-arrays", "map-merge", "map-entries", "map-pairs", "map-from-entries", "map-from-pairs",
    "map-insert-if-absent", "map-replace", "map-exchange", "map-filter", "map-partition",
    "string-from-integer", "string-parse-integer", "string-from-bytes", "string-to-bytes",
    "console-write", "console-write-values", "console-flush", "console-read-byte", "console-read-line",
    "console-read-bytes", "console-read-all-bytes", "console-read-all-text", "console-write-bytes",
    "string-len", "string-slice", "string-find", "string-find-last", "string-prefix", "string-suffix",
    "string-includes", "string-replace", "string-replace-all", "string-concat",
    "string-trim-ascii", "string-trim-ascii-start", "string-trim-ascii-end", "string-split", "string-split-n", "string-join",
    "string-lower-ascii", "string-upper-ascii", "string-strip-prefix", "string-strip-suffix", "string-cut", "string-cut-last",
    "string-hex-encode", "string-hex-decode",
    "string-utf8-valid", "string-utf8-count", "string-utf8-decode", "string-utf8-encode",
    "string-utf8-at", "string-utf8-slice",
    "string-utf8-index-of", "string-utf8-last-index-of",
    "string-utf8-split", "string-utf8-split-n",
    "string-utf8-replace", "string-utf8-replace-all",
    "string-base64-encode", "string-base64-decode", "string-base64-encode-url", "string-base64-decode-url",
    "string-repeat-bytes", "string-pad-start-bytes", "string-pad-end-bytes",
    "sequence-at", "sequence-read", "sequence-at-or", "sequence-read-or", "sequence-with", "sequence-write",
    "sequence-keys", "sequence-values", "sequence-entries"
  };
  for (const auto* kind : kinds) if (value.kind == kind) return true;
  return false;
}
}
