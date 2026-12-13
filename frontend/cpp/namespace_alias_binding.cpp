// @koichiro
#include "namespace_aliases.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
using Targets = std::map<std::string, std::string>;
std::string parent_path(const std::string& path) {
  const auto dot = path.rfind('.');
  return dot == std::string::npos ? "" : path.substr(0, dot);
}
std::map<std::string, std::string> namespace_view(const SourceNamespaces& namespaces,
                                               const std::string& target) {
  const auto exact = namespaces.find(target);
  if (exact != namespaces.end()) return exact->second;
  const auto dot = target.find('.');
  const auto root = namespaces.find(target.substr(0, dot));
  if (root == namespaces.end() || dot == std::string::npos)
    throw std::runtime_error("unknown namespace alias target: " + target);
  const auto prefix = target.substr(dot + 1) + ".";
  std::map<std::string, std::string> view;
  for (auto member = root->second.lower_bound(prefix);
       member != root->second.end() && member->first.rfind(prefix, 0) == 0; ++member)
    view.emplace(member->first.substr(prefix.size()), member->second);
  if (view.empty()) throw std::runtime_error("namespace alias target is not a namespace: " + target);
  return view;
}
std::string qualified_root(const std::string& name, const std::string& root,
                           const Targets& targets, const SourceNamespaces& namespaces) {
  for (auto scope = parent_path(name); !scope.empty(); scope = parent_path(scope)) {
    const auto child = scope + "." + root;
    if (targets.count(child) || namespaces.count(child)) return child;
    if (namespaces.at(scope).count(root))
      throw std::runtime_error("namespace alias target is hidden by a value or type: " + root);
  }
  return root;
}
// Return an unresolved alias dependency instead of recursively expanding it.
std::pair<std::string, std::string> resolve_target(const std::string& name,
    const Targets& targets, const SourceNamespaces& namespaces, const Targets& canonical) {
  const auto& target = targets.at(name);
  auto dot = target.find('.');
  auto path = qualified_root(name, target.substr(0, dot), targets, namespaces);
  while (true) {
    if (targets.count(path)) {
      const auto resolved = canonical.find(path);
      if (resolved == canonical.end()) return {"", path};
      path = resolved->second;
    }
    if (dot == std::string::npos) break;
    const auto start = dot + 1;
    dot = target.find('.', start);
    path += "." + target.substr(start, dot == std::string::npos ? dot : dot - start);
    if (path.size() > 256) throw std::runtime_error("resolved namespace alias path exceeds 256 bytes");
  }
  (void)namespace_view(namespaces, path);
  return {path, ""};
}
Targets canonical_targets(const Targets& targets, const SourceNamespaces& namespaces) {
  Targets canonical;
  std::map<std::string, unsigned> state;
  for (const auto& [root, unused] : targets) {
    (void)unused;
    if (state[root] == 2) continue;
    std::vector<std::string> work{root}; state[root] = 1;
    while (!work.empty()) {
      const auto name = work.back();
      const auto [path, dependency] = resolve_target(name, targets, namespaces, canonical);
      if (!dependency.empty()) {
        if (state[dependency] == 1) throw std::runtime_error("cyclic namespace alias: " + name + " -> " + dependency);
        state[dependency] = 1; work.push_back(dependency); continue;
      }
      canonical.emplace(name, path); state[name] = 2; work.pop_back();
    }
  }
  return canonical;
}
SourceNamespaces alias_views(const Targets& canonical, const SourceNamespaces& namespaces,
                            std::size_t& bindings) {
  SourceNamespaces views;
  std::map<std::string, unsigned> state;
  for (const auto& [root, unused] : canonical) {
    (void)unused;
    if (state[root] == 2) continue;
    std::vector<std::string> work{root}; state[root] = 1;
    while (!work.empty()) {
      const auto name = work.back();
      const auto& target = canonical.at(name);
      const auto prefix = target + ".";
      bool waiting = false;
      for (const auto& [child, path] : canonical) {
        (void)path;
        if (child.rfind(prefix, 0) != 0 || state[child] == 2) continue;
        if (state[child] == 1) throw std::runtime_error("recursive namespace alias member view: " + child);
        state[child] = 1; work.push_back(child); waiting = true; break;
      }
      if (waiting) continue;
      auto& view = views.emplace(name, namespace_view(namespaces, target)).first->second;
      for (const auto& [child, path] : canonical) {
        (void)path;
        if (child.rfind(prefix, 0) != 0) continue;
        const auto relative = child.substr(prefix.size()) + ".";
        for (const auto& [member, value] : views.at(child)) {
          view.emplace(relative + member, value);
          if (view.size() > 8192 - bindings) throw std::runtime_error("namespace aliases exceed 8192 member bindings");
        }
      }
      if (view.size() > 8192 - bindings) throw std::runtime_error("namespace aliases exceed 8192 member bindings");
      bindings += view.size();
      state[name] = 2; work.pop_back();
    }
  }
  return views;
}
}
void bind_namespace_aliases(const Targets& targets, SourceNamespaces& namespaces,
                            const std::set<std::string>& imported_names) {
  if (targets.size() > 64) throw std::runtime_error("namespace aliases exceed 64 declarations");
  for (const auto& [name, unused] : targets) {
    (void)unused;
    const auto parent = parent_path(name);
    const auto leaf = name.substr(parent.empty() ? 0 : parent.size() + 1);
    if (namespaces.count(name) || imported_names.count(name) ||
        (!parent.empty() && namespaces.at(parent).count(leaf)))
      throw std::runtime_error("namespace alias conflicts with declaration or import: " + name);
  }
  std::size_t bindings = 0;
  const auto views = alias_views(canonical_targets(targets, namespaces), namespaces, bindings);
  for (const auto& [name, members] : views) namespaces.emplace(name, members);
  for (const auto& [name, members] : views) {
    for (auto parent = parent_path(name); !parent.empty(); parent = parent_path(parent)) {
      const auto prefix = name.substr(parent.size() + 1) + ".";
      for (const auto& [member, value] : members) {
        if (!namespaces.at(parent).emplace(prefix + member, value).second) continue;
        if (++bindings > 8192) throw std::runtime_error("namespace aliases exceed 8192 member bindings");
      }
    }
  }
}
}
// @spatial
// @initcheck
// @koichiro
