# C standard library streams and locales

`import c` can reach `<stdio.h>`, `<ctype.h>`, `<wctype.h>`, `<locale.h>` and
`<string.h>` through a project header that includes them, together with a
[contracts overlay](c-imports.md#declare-ownership) for the pointer
parameters. The calls are the C functions themselves; the import adds no
buffering, copying or state of its own.

## FILE streams

Declare `fopen` and `tmpfile` as allocators released by `fclose`, and
let the other stream functions borrow the stream:

```c
// stdio.contracts.h
// @allocator libc::file { alloc: fopen tmpfile, free: fclose }
// @contract fopen { borrows: $1 $2 }
// @contract fputs { borrows: $1 $2 }
// @contract fgetc { borrows: $1 }
// @contract fseek { borrows: $1 }
// @contract feof { borrows: $1 }
```

```ts
import c { hasFILE, tmpfile, fclose, fputs, fgetc, fseek, feof, SEEK_SET, EOF } from "cstdio";

function result(): int64 {
  let f = tmpfile();                 // FILE *f = tmpfile();
  if (!hasFILE(f)) { return -1; }    // if (f == NULL) ...
  fputs("hello", f);
  fseek(f, 1, SEEK_SET());           // fseek(f, 1, SEEK_SET);
  const c = fgetc(f);                // 'e'
  while (fgetc(f) != EOF()) {}
  const atEnd = feof(f) != 0;        // EOF indicator set
  fclose(f);                         // the handle is consumed
  return atEnd ? int64(c) : 0;
}
```

- A `FILE` is an owned handle. Using it after `fclose`, or closing it
  twice, is a compile error. Leaving a live stream unclosed, or replacing it
  with another stream, stops the program. A null result from `fopen` needs no
  release.
- Positions, EOF and error indicators and buffering are those of the C
  library: `fseek`, `ftell`, `rewind`, `ungetc`, `clearerr`, `feof`,
  `ferror` and `fflush` behave exactly as in C.
- `setvbuf` keeps a caller-supplied buffer after it returns, so its
  `char *` parameter is not importable. Select a buffering mode through a
  small C helper that passes a null buffer, for example
  `static inline int stream_buffering(FILE *f, int mode, size_t size) { return setvbuf(f, NULL, mode, size); }`.
- Variadic functions such as `printf` and `scanf` are not importable.
- A string argument with an embedded NUL stops the program before the call.

## Locales, classification and collation

`isalpha`, `toupper`, `iswalpha`, `towupper` and the other classification
functions take and return the C scalar types. `strcoll` borrows both strings.
`setlocale` returns `char *`, which the import refuses. Expose it as
`const char *` through a helper; the result then arrives as
`{present, value}`, copied before the next locale change:

```c
static inline const char *select_locale(int category, const char *name) { return setlocale(category, name); }
```

```ts
const chosen = select_locale(LC_COLLATE(), "en_US.UTF-8");
if (chosen.present) {
  const order = strcoll("a", "B");   // locale-dependent sign
}
```

`LC_CTYPE` and `LC_COLLATE` can be selected independently, as in C. Calling
a narrow classification function with a value that is neither `EOF` nor
representable as `unsigned char` is undefined in C and is not checked by
the import.

## Verification

`TestCPPFrontendCStdioStreams` and `TestCPPFrontendCLocaleText` compare the
Pomeranian programs in `internal/cppfrontendtest/testdata/c_stdio_streams`
and `internal/cppfrontendtest/testdata/c_locale_text` with handwritten C
references compiled by Clang. The comparisons cover several inputs, each
locale installed on the host and the O0, O2, GCC, ASan, LSan and Valgrind
builds after the Koichiro gate. The matching `...Rejections` tests check the
compile errors and the stops listed above.
