# Generic type boundaries and greater-than operators

Pomeranian accepts type-closing angles without separating them from assignment,
arrow syntax or another type-closing angle. Existing type and ownership rules
still apply; this syntax does not add nested dynamic arrays or generic aliases.

```ts
function identity<T>(value: T): T { return value; }

function sample(): int64 {
  const items:Array<int64>=[10, 20];
  const build=(n:int64):Array<int64>=>[n, n+1];
  const copied=identity<Array<int64>>(items);
  const next=build(arrayRead(copied, 0).value);
  return arrayRead(next, 1).value;
}
```

The following boundaries have the same meaning with no gap, whitespace,
comments or line breaks between the type closer and the following punctuation:

| Boundary | Example | Meaning |
| --- | --- | --- |
| Type then assignment | `const xs:Array<int64>=[1,2];` | An ordinary typed declaration. |
| Arrow result type then arrow | `(n:int64):Array<int64>=>[n]` | An expression-body arrow with a dynamic-array result. |
| Function-value type then assignment | `const f:(n:int64)=>Array<int64>=(n:int64):Array<int64>=>[n];` | A checked function value, not a comparison. |
| Nested type argument closers | `identity<Array<int64>>(xs)` | One concrete `Array<int64>` type argument. |

The same type reader is used by aliases, fields, parameters, results and
explicit call type arguments. Compact `Map`, `Box`, `Ref`, `SharedBox` and
`WeakBox` declarations retain their existing concrete payload and lifetime
restrictions. Class and source-module lowering preserve these boundaries.
Module-local aliases remain local; this change does not introduce type
export/import support.

## Value expressions retain their operators

In value expressions, `>=`, `>>` and `>>=` retain comparison, right shift and
right-shift assignment semantics. This includes scalar variables, fixed-array
elements, record fields and mixed field/index paths. Existing integer widths,
shift-count checks, arithmetic right shifts and expression precedence remain
unchanged. The syntax adds neither JavaScript's `>>>` nor implicit coercion.

Operators must occupy consecutive source bytes. `x > = y`, `x > > y`,
`x >> = y` and comment/newline-separated equivalents are not alternative
spellings of `>=`, `>>` or `>>=`. Whitespace surrounding an entire operator
remains permitted. Strings, comments and raw template text are not rewritten;
interpolated value expressions use ordinary operator parsing.

Constant expressions use the same operator reader. Right shift and comparison
continue to work in module constants, fixed-array extents and supported
angle-delimited constant extents, for example
`stringToBytes<8>>1>("abcd")`. Parentheses remain useful for clarity:
`stringToBytes<(8 >> 1)>("abcd")`. This is not a general expansion of the
constant evaluator or native C++ template-argument grammar.

## Frontend implementation boundary

The lexer emits individual greater-than tokens with their original byte offsets
and line-break metadata. Type readers consume these directly. The shared value
operator reader reconstructs adjacent `>=`, `>>` and `>>=` only in value
contexts; it does not mutate token arrays or invalidate prepass indices.
Already complete compiler-generated operator tokens remain valid. Source
adjacency is tested using offset differences, without wrapping an offset sum.

KIR receives the existing normalized types and operators. No KIR version,
backend operation, native ABI, resource-management policy or allocation behavior
is introduced by this syntax change. Unsupported types and malformed
boundaries remain ordinary compile-time diagnostics, not runtime tests.

Verification is implemented by `TestCPPFrontendTypeDelimiters`, including
compact/trivia-separated KIR equivalence, a handwritten C++ comparison for
shifts across all eight integer types, original diagnostic offsets and
compiler/generated-program memory checks. The comparison covers counts
through the promoted width minus one. See the dated executed results in
[the verification record](koichiro-compiler-verification.md).
