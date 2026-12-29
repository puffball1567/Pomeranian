// @koichiro file
// @spatial file
// @initcheck file
#include "atomic_operations.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "shared_atomics.hpp"
#include "strings.hpp"
#include <stdexcept>

namespace source_frontend {
std::string atomic_operation(std::string_view name) {
  if (name == "atomicLoad") return "atomic-load";
  if (name == "atomicStore") return "atomic-store";
  if (name == "atomicExchange") return "atomic-exchange";
  if (name == "atomicFetchAdd") return "atomic-fetch-add";
  if (name == "atomicFetchSub") return "atomic-fetch-sub";
  if (name == "atomicFetchAnd") return "atomic-fetch-and";
  if (name == "atomicFetchOr") return "atomic-fetch-or";
  if (name == "atomicFetchXor") return "atomic-fetch-xor";
  if (name == "atomicHas") return "atomic-has";
  if (name == "atomicWait") return "atomic-wait";
  if (name == "atomicNotifyOne") return "atomic-notify-one";
  if (name == "atomicNotifyAll") return "atomic-notify-all";
  if (name == "atomicCompareExchange") return "atomic-compare-exchange";
  if (name == "atomicCompareExchangeWeak") return "atomic-compare-exchange-weak";
  if (name == "atomicCompareExchangeRef") return "atomic-compare-exchange-ref";
  if (name == "atomicCompareExchangeWeakRef") return "atomic-compare-exchange-weak-ref";
  if (name == "atomicThreadFence") return "atomic-thread-fence";
  if (name == "atomicSignalFence") return "atomic-signal-fence";
  if (name == "atomicIsAlwaysLockFree") return "atomic-always-lock-free";
  if (name == "atomicIsLockFree") return "atomic-is-lock-free";
  if (name == "atomicIsLockFreeChecked") return "atomic-is-lock-free-checked";
  if (name == "atomicRequiredAlignment") return "atomic-required-alignment";
  return {};
}

bool atomic_query(std::string_view operation) {
  return operation == "atomic-always-lock-free" || operation == "atomic-required-alignment";
}

bool atomic_payload(const std::string& type) {
  return type == "bool" || (integer_type(type) && !integer_parameter_type(type));
}

namespace {
std::string atomic_order(const Expression& expression) {
  if (expression.kind == "string-literal") {
    for (const auto* order : {"relaxed", "consume", "acquire", "release", "acq_rel", "seq_cst"}) {
      if (expression.text == string_literal_hex(std::string("\"") + order + "\"")) return order;
    }
  }
  throw std::runtime_error("atomic memory order requires a relaxed, consume, acquire, release, acq_rel or seq_cst string literal");
}

std::string default_failure_order(const std::string& success) {
  if (success == "release") return "relaxed";
  if (success == "acq_rel") return "acquire";
  return success;
}
}

void check_atomic_operation(Expression& value, const std::string& operation, const checking::Scope& scope,
                            const std::function<void(Expression&, const std::string&)>& check) {
  const bool load = operation == "atomic-load";
  const bool store = operation == "atomic-store";
  const bool wait = operation == "atomic-wait";
  const bool notification = operation == "atomic-notify-one" || operation == "atomic-notify-all";
  const bool presence = operation == "atomic-has";
  // atomicIsLockFree has the std::atomic<T>::is_lock_free shape. The checked
  // adapter reports an empty Atomic handle as {ok: false, value: false}.
  const bool checked_lock_free = operation == "atomic-is-lock-free-checked";
  const bool lock_free = operation == "atomic-is-lock-free" || checked_lock_free;
  const bool compare_exchange = operation.starts_with("atomic-compare-exchange");
  const bool compare_ref = operation == "atomic-compare-exchange-ref" || operation == "atomic-compare-exchange-weak-ref";
  const bool fence = operation == "atomic-thread-fence" || operation == "atomic-signal-fence";
  const auto count = value.arguments.size();
  if (atomic_query(operation)) {
    if (count != 0 || value.type_arguments.size() != 1 || !atomic_payload(value.type_arguments.front()))
      throw std::runtime_error("atomic trait requires one fixed-width integer or boolean type and no value arguments");
    value.kind = operation;
    value.text.clear();
    value.type = operation == "atomic-always-lock-free" ? "bool" : "i64";
    return;
  }
  if (!value.type_arguments.empty()) throw std::runtime_error("atomic operations use the storage type without type arguments");
  if (fence) {
    if (count != 1) throw std::runtime_error("atomic fence requires exactly one memory order");
    value.text = atomic_order(value.arguments.front());
    value.arguments.clear();
    value.kind = operation;
    value.type = "void";
    return;
  }
  if (compare_exchange && (count < 3 || count > 5))
    throw std::runtime_error("atomic compare-exchange requires storage, expected, desired and up to two memory orders");
  if ((notification || presence) && count != 1)
    throw std::runtime_error("atomic presence and notification require one Atomic handle");
  if (lock_free && count != 1)
    throw std::runtime_error(checked_lock_free ? "atomicIsLockFreeChecked requires exactly one Atomic handle and no memory order"
                                               : "atomicIsLockFree requires exactly one storage binding and no memory order");
  const auto operands = compare_exchange ? 3U : load ? 1U : 2U;
  if (!compare_exchange && !notification && !presence && !lock_free && count != operands && count != operands + 1)
    throw std::runtime_error("atomic operation has the wrong storage, value or memory-order arguments");
  auto& storage = value.arguments.front();
  const auto binding = scope.find(storage.text);
  if (storage.kind != "name" || binding == scope.end() || !binding->second.initialized || binding->second.snapshot_only)
    throw std::runtime_error("atomic storage requires an initialized mutable scalar binding");
  check(storage, {});
  const auto shared = shared_atomic_element(storage.type);
  if (compare_ref) {
    const auto& expected = value.arguments.at(1);
    const auto target = scope.find(expected.text);
    if (!shared.empty() || expected.kind != "name" || target == scope.end() || !target->second.initialized ||
        target->second.constant || target->second.snapshot_only || target->second.symbol == storage.text)
      throw std::runtime_error("atomic compare-exchange reference requires distinct mutable scalar storage and expected bindings");
  }
  if (shared.empty() && (wait || notification || presence))
    throw std::runtime_error("atomic wait, notification and presence require an Atomic handle");
  if (shared.empty() && binding->second.constant)
    throw std::runtime_error("atomic storage requires an initialized mutable scalar binding");
  const auto type = shared.empty() ? storage.type : shared;
  if (!atomic_payload(type)) throw std::runtime_error("atomic storage requires a fixed-width integer or boolean");
  if (type == "bool" && operation.rfind("atomic-fetch-", 0) == 0)
    throw std::runtime_error("atomic fetch operations require integer storage");
  if (checked_lock_free && shared.empty())
    throw std::runtime_error("atomicIsLockFreeChecked requires an Atomic handle");
  if (notification || presence || lock_free) {
    value.kind = lock_free ? "atomic-is-lock-free" : operation;
    value.text.clear();
    value.type = checked_lock_free ? record_type({{"ok", "bool"}, {"value", "bool"}}) : "bool";
    return;
  }
  const auto order = count > operands ? atomic_order(value.arguments.at(operands)) : std::string("seq_cst");
  if (((load || wait) && (order == "release" || order == "acq_rel")) ||
      (store && (order == "consume" || order == "acquire" || order == "acq_rel")))
    throw std::runtime_error("memory order " + order + " is invalid for " + operation);
  if (compare_exchange) {
    auto failure = count == 5 ? atomic_order(value.arguments.at(4)) : default_failure_order(order);
    if (failure == "release" || failure == "acq_rel")
      throw std::runtime_error("atomic compare-exchange failure order requires relaxed, consume, acquire or seq_cst");
    value.fields = {std::move(failure)};
  }
  value.arguments.resize(operands);
  for (std::size_t i = 1; i < operands; ++i) {
    auto& operand = value.arguments.at(i);
    check(operand, type);
    if (operand.type != type) throw std::runtime_error("atomic operand must have the storage type");
  }
  value.kind = operation;
  value.text = order;
  if (compare_ref)
    value.type = "bool";
  else if (shared.empty())
    value.type = compare_exchange ? record_type({{"exchanged", "bool"}, {"observed", type}}) : store ? "void" : type;
  else if (compare_exchange)
    value.type = record_type({{"exchanged", "bool"}, {"observed", type}, {"ok", "bool"}});
  else
    value.type = (store || wait) ? "bool" : record_type({{"ok", "bool"}, {"value", type}});
}
}
