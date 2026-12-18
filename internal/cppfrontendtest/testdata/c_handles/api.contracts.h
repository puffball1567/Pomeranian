/* Ownership contracts kept apart from a header that cannot be edited. */
// @allocator test::node { alloc: node_create node_open, free: node_close }
// @contract node_open { borrows: $2 }
// @contract node_value { borrows: $1 }
// @contract node_set { borrows: $1 }
// @contract node_absorb { borrows: $1, moves: $2 }
// @contract node_measure { borrows: $1 $2 }
// @contract node_pair { borrows: $1 $2 $3 }
// @contract node_one { borrows: $1 $2 }
// @contract node_length { borrows: $1 }
// @contract node_borrowed { borrows: $1 }
// @contract pixels { borrows: $1 }
// @contract callback { borrows: $2 }
