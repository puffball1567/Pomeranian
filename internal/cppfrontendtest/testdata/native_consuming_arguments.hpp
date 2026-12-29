#pragma once
// @koichiro
#include <cstdint>
#include <memory>
#include <utility>
namespace native_consume {
inline std::uint64_t live=0,created=0,released=0,moves=0;
inline void reset() noexcept{live=0;created=0;released=0;moves=0;}
inline std::uint64_t live_count() noexcept{return live;}
inline std::uint64_t created_count() noexcept{return created;}
inline std::uint64_t released_count() noexcept{return released;}
inline std::uint64_t move_count() noexcept{return moves;}
// @raii
template<class T> class Owner {
 std::unique_ptr<T> value;
public:
 explicit Owner(T input) noexcept:value(std::make_unique<T>(input)){++live;++created;}
 Owner(const Owner&)=delete;Owner& operator=(const Owner&)=delete;
 Owner(Owner&& other) noexcept:value(std::move(other.value)){++moves;}
 Owner& operator=(Owner&& other) noexcept{if(this!=&other){if(value){--live;++released;}value=std::move(other.value);++moves;}return *this;}
 ~Owner() noexcept{if(value){--live;++released;}}
 T read() const & noexcept{return *value;}
};
// @raii
template<class T> class Slot {
 Owner<T> value;
public:
 explicit Slot(Owner<T> input) noexcept:
   value(std::move(input)) // @move
 {}
 Slot(const Slot&)=delete;Slot& operator=(const Slot&)=delete;
 Slot(Slot&&) noexcept=default;Slot& operator=(Slot&&) noexcept=default;
 ~Slot() noexcept=default;
 T read() const & noexcept{return value.read();}
 T take_value(Owner<T> input) & noexcept{return input.read();}
 Owner<T> receive(Owner<T>&& input) const & noexcept{return input;}
 T inspect(const Owner<T>&& input) const & noexcept{return input.read();}
};
template<class T> Owner<T> make(T input) noexcept{return Owner<T>(input);}
template<class T> T take_value(Owner<T> input) noexcept{return input.read();}
template<class T> T take_rvalue(Owner<T>&& input) noexcept{return input.read();}
template<class T> T take_const_rvalue(const Owner<T>&& input) noexcept{return input.read();}
template<class T> Owner<T> relay_value(Owner<T> input) noexcept{return input;}
template<class T> Owner<T> relay_rvalue(Owner<T>&& input) noexcept{return input;}
template<class T> Owner<T> from_const_rvalue(const Owner<T>&& input) noexcept{return Owner<T>(input.read());}
template<class T> void sink(Owner<T> input) noexcept{(void)input;}
}
// @spatial
// @initcheck
// @koichiro
