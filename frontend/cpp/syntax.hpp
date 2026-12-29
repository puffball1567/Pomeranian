#pragma once
#include "source_locations.hpp"
#include <cstddef>
#include <map>
#include <string>
#include <vector>
#include <utility>
#include <set>

namespace source_frontend {
struct Token {
  std::string text;
  std::size_t offset;
  bool line_break_before = false;
  // For a Koichiro comment, the offset of the code token it annotates.
  std::size_t koichiro_target = std::string::npos;
};
struct Expression {
  std::string kind;
  std::string text;
  std::vector<Expression> arguments;
  std::string type = "i64";
  std::vector<std::string> fields = {};
  std::vector<std::string> type_arguments = {};
  bool rest_packed = false;
  // A compiler-selected function identity cannot be redirected by a local
  // value with the same source spelling. This flag never enters KIR.
  bool resolved_target = false;
  // Frontend-only non-null evidence for immutable callable values. The leaf
  // is a pure function reference; no initializer expression is replayed.
  std::vector<Expression> callable_fallback = {};
  // Module-resolved extension identity. Keep text as the source property name
  // for field/getter precedence, lexical shadowing and diagnostics.
  std::string method_lookup = {};
  // Snapshot concrete value arguments before borrowing an owning receiver.
  bool snapshot_arguments = false;
  // Statically selected synchronous callback; never a callable value ABI.
  std::string borrowed_array_target = {};
  // Integer literal base and suffix category ("" for an unsuffixed decimal
  // literal, "x" for another base, followed by u/l/ul/ll/ull). It selects
  // the C++ [lex.icon] type and never enters KIR.
  std::string literal_category = {};
};
struct SwitchCase;
struct ValueStep { std::string field; Expression index; };
enum class ClassInitializerKind { none, base, delegation };
struct Statement {
  std::string kind;
  std::string name;
  std::string type;
  Expression value;
  std::vector<Statement> body;
  std::vector<Statement> alternative;  // else branch, catch handler or for update
  std::vector<SwitchCase> cases;
  Expression index;
  std::string operation;
  std::vector<Expression> indices;
  std::vector<ValueStep> path = {};
  bool is_loop() const { return kind == "while" || kind == "for"; }
  std::string label = {};
  // An internal one-shot loop around a for decision body. Continues land here
  // so the enclosing iteration can run its update with the decision in scope.
  bool for_decision_body = false;
  std::string cpp_alias = {};
  bool const_pointee = false;
  bool maintains_invariant = false;
  bool koichiro_copy = false;
  bool koichiro_mem = false;
  bool koichiro_allocator = false;
  bool koichiro_move = false;
  bool koichiro_adopts = false;
  bool koichiro_goto_finally = false;
  bool koichiro_goto_noreturn = false;
  bool koichiro_variant = false;
  bool koichiro_escapes = false;
  bool koichiro_arena = false;
  bool koichiro_arena_alloc = false;
  bool koichiro_goto_backward = false;
  std::vector<Expression> koichiro_call_targets = {};
  SourceLocation source_location = {};
  ClassInitializerKind class_initializer = ClassInitializerKind::none;
};
struct SwitchCase {
  Expression value;
  bool is_default = false;
  bool fallthrough = false;
  std::vector<Statement> body;
};
bool falls_through(const Statement& statement);
bool falls_through(const std::vector<Statement>& body);
// Every syntactically reachable boundary exit is a source throw.
bool throws_only(const std::vector<Statement>& body);
Statement lower_scoped_initializer(std::vector<Statement> initializer, Statement statement);
Statement lower_while_decision(Statement loop, std::vector<Statement> decision);
struct Parameter {
  std::string name; std::string type; Expression default_value = {};
  // Private synchronous captures borrow retained owners through checked KIR.
  bool no_consume = false;
  // Private alias parameters retain native storage identity during a direct call.
  std::string cpp_alias = {};
};
struct ParameterOrder {
  std::string upper;
  bool strict;
};

struct CPPRefcountContract {
  std::string type = {};
  std::string count = {};
  std::string retain = {};
  std::string release = {};
  std::string destroy = {};
};

struct CPPImportAnnotations {
  std::pair<std::string, std::string> counted_by = {};
  std::pair<std::string, std::string> list = {};
  std::string drains = {};
  std::string jumping_helper = {};
  std::pair<std::string, std::string> jump_target = {};
  std::pair<std::string, std::string> realloc = {};
  std::vector<std::string> distinct = {};
  CPPRefcountContract refcounted = {};
  std::string unsafe_release = {};
  std::vector<std::pair<std::string, std::string>> lock_classes = {};
  std::pair<std::string, std::string> lock_order = {};
  std::vector<std::string> guarded_field = {};
  std::map<std::string, std::pair<std::string, std::string>> lock_handoff = {};
  std::string unique = {};
  std::string returns_into = {};
  std::string nonnull = {};
  bool nullable = false;
  bool has_locks() const {
    return !lock_classes.empty() || !lock_order.first.empty() || !guarded_field.empty() || !lock_handoff.empty();
  }
  bool has_jump() const {
    return !jumping_helper.empty() || !jump_target.first.empty();
  }
  bool any() const {
    return !counted_by.first.empty() || !list.first.empty() || !drains.empty() ||
        has_locks() || has_jump() || !realloc.first.empty() || !distinct.empty() || !unsafe_release.empty() ||
        !refcounted.type.empty() || !unique.empty() || !returns_into.empty() || !nonnull.empty() || nullable;
  }
};
struct SourceContractPackage {
  std::string name;
  std::string version;
  std::vector<std::pair<std::string, std::string>> requires_definitions;
};

struct Function {
  std::string name;
  std::vector<std::string> type_parameters = {};
  std::vector<std::string> type_parameter_constraints = {};
  std::vector<std::string> type_parameter_defaults = {};
  std::vector<Parameter> parameters;
  std::string result_type;
  std::vector<Statement> body;
  bool global_constant = false;
  Expression constant_value = {};
  bool public_export = false;
  bool c_export = false;
  bool value_method = false;
  std::string default_target = {};
  std::string foreign_cpp = {};
  std::string foreign_library = {};
  std::string foreign_name = {};
  std::string value_method_name = {};
  bool named_function = false;
  // Module declarations remain distinct from lifted scope-bound arrows.
  bool module_arrow = false;
  bool local_arrow = false;
  bool inferred_expression_arrow = false;
  bool contextual_arrow_parameters = false;
  std::string function_overload_name = {};
  bool class_member = false;
  bool class_constructor = false;
  // Canonical base identity on a derived factory, before record erasure.
  std::string class_base_type = {};
  std::vector<Parameter> class_fields = {};
  bool constructor_snapshot = false;
  bool class_getter = false;
  bool class_setter = false;
  bool class_static_getter = false;
  std::vector<std::string> class_readonly_fields = {};
  // Frontend-only module visibility; no source module names enter KIR types.
  std::string source_module = {};
  std::string source_file = {};
  std::string source_name = {};
  SourceLocation source_location = {};
  std::set<std::string> source_imports = {};
  bool rest_parameter = false;
  bool throws_source_error = false;
  bool require_koichiro = false;
  CPPImportAnnotations cpp_annotations = {};
  std::set<std::string> koichiro_checks = {};
  std::string koichiro_review = {};
  bool koichiro_box_raii = false;
  std::set<std::string> koichiro_moves = {};
  std::set<std::string> koichiro_frees = {};
  bool koichiro_ownership_overlay = false;
  SourceContractPackage koichiro_contract_package = {};
  bool koichiro_owns_result = false;
  bool must_use_result = false;
  bool no_source_throw = false;
  std::map<std::string, std::string> parameter_minimums = {};
  std::map<std::string, ParameterOrder> parameter_orders = {};
  std::map<std::string, std::string> reference_effects = {};
  // Parser-only namespace context; removed after lexical reference binding.
  std::string declaration_namespace = {};
};
std::vector<Token> lex(const std::string& source);
using CPPTypeBindings = std::map<std::pair<std::string, std::string>, std::string>;
struct CPPBindings {
  std::vector<Function> functions;
  CPPTypeBindings types;
  std::map<std::string, std::set<std::string>> enum_members;
};
CPPBindings parse_cpp_bindings(const std::vector<Token>& tokens, unsigned pointer_bits, const std::string& data_model);
std::vector<Function> parse(const std::vector<Token>& tokens, unsigned pointer_bits = 0,
    const std::string& data_model = "", const CPPBindings& bindings = {});
void lower_default_parameters(std::vector<Function>& functions);
void lower_labeled_loops(std::vector<Function>& functions);
void label_loop(Statement& statement, const std::string& label);
bool has_default_parameters(const std::vector<Parameter>& parameters);
std::string default_adapter_name(const std::string& name, std::size_t arity);
Statement lower_for(std::vector<Statement> initializer, Expression condition,
                    std::vector<Statement> update, std::vector<Statement> body);
Statement lower_for_decision(std::vector<Statement> initializer, std::vector<Statement> decision,
                             Expression condition, std::vector<Statement> update,
                             std::vector<Statement> body, std::size_t ordinal);
void check(std::vector<Function>& functions, const std::string& entry, bool require_exports);
void check_library_exports(const std::vector<Function>& functions, bool library, bool require_exports);
Statement lower_do(Expression condition, std::vector<Statement> body,
                   std::size_t ordinal);
Statement lower_range(const std::string& kind, const std::string& name,
                      Expression source, std::vector<Statement> body,
                      std::size_t ordinal, const std::string& index_name = "");
Statement lower_array_logical(Statement update, std::size_t ordinal);
Statement lower_pattern_range(const std::string& kind, const Expression& pattern,
    Expression source, std::vector<Statement> body,
    std::size_t ordinal, std::size_t pattern_ordinal);
std::vector<Statement> lower_destructuring(const std::string& kind,
    const Expression& pattern, Expression value,
    const std::string& type, std::size_t ordinal);
std::string lower(std::vector<Function> functions, const std::string& entry, unsigned pointer_bits = 0, const std::string& data_model = "");
void check_buffer(std::vector<Function>& functions);
}
