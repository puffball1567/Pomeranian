// Koichiro contracts for the C stream functions imported by main.pome.
// @allocator libc::file { alloc: fopen tmpfile, free: fclose }
// @contract fopen { borrows: $1 $2 }
// @contract remove { borrows: $1 }
// @contract fputc { borrows: $2 }
// @contract fputs { borrows: $1 $2 }
// @contract fgetc { borrows: $1 }
// @contract ungetc { borrows: $2 }
// @contract fseek { borrows: $1 }
// @contract ftell { borrows: $1 }
// @contract rewind { borrows: $1 }
// @contract feof { borrows: $1 }
// @contract ferror { borrows: $1 }
// @contract clearerr { borrows: $1 }
// @contract fflush { borrows: $1 }
// @contract stream_buffering { borrows: $1 }
