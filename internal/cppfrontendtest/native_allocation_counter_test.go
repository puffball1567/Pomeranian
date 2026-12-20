package cppfrontendtest

// Keep allocation and release interposed as a pair, including nothrow new
// used by Box. Inlining just the release can make GCC see new paired with free.
const nativeAllocationCounterCPP = `
// Sample the counters at each boundary, including under -O2.
static volatile std::size_t allocations=0,releases=0;
[[gnu::noinline]] void* operator new(std::size_t size){if(void* p=std::malloc(size?size:1)){allocations=allocations+1;return p;}throw std::bad_alloc();}
[[gnu::noinline]] void* operator new(std::size_t size,const std::nothrow_t&) noexcept {if(void* p=std::malloc(size?size:1)){allocations=allocations+1;return p;}return nullptr;}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p) noexcept {if(p)releases=releases+1;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,std::size_t) noexcept {if(p)releases=releases+1;std::free(p);}
// @frees(p)
[[gnu::noinline]] void operator delete(void* p,const std::nothrow_t&) noexcept {if(p)releases=releases+1;std::free(p);}
`
