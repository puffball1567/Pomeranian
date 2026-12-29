// @allocator fixture::source { alloc: open_source, free: close_source }
// @allocator fixture::view { alloc: open_view, free: close_view }
// @contract subscribe { borrows: $1 $2 $5 }
// @contract unsubscribe { borrows: $1 }
// @contract publish { borrows: $1 }
// @contract open_view { borrows: $1 }
// @contract read_view { borrows: $1 }
