# Pomeranian language server

Configure a Language Server Protocol client for `.pome` files with
`pomec lsp --stdio`. The command uses the checked frontend next to the compiler
executable. Development builds can select it with `-frontend <path>`.

The server reports syntax and type diagnostics for standalone buffers as they
are opened and edited, including unsaved changes. Clients send complete document
text. Ranges use UTF-16 positions. Closing a document clears its diagnostics.
The server does not create build artifacts or execute the program.

Project imports, completion, hover, and navigation are outside the initial
editor support. Use `pomec check` for whole-project checks, including Koichiro
and native toolchain verification.

The development bundle was checked on Linux x86-64. A stdio client exercised
initialization, syntax diagnostics after a supplementary Unicode character
in a CRLF buffer, diagnostic clearing after an unsaved edit, document close
and shutdown. The frontend also accepted empty buffers and standalone
functions without exports, and rejected an invalid return type.
