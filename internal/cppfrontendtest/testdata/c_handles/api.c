// @koichiro file
// @spatial file
// @initcheck file
#include "api.h"
#include <string.h>

struct Node { int32_t value; };
static int32_t live;

Node *node_create(int32_t value) {
  if (value < 0) return NULL;
  /* @mem test::node_memory { alloc: malloc, free: free, owner: node } */
  Node *node = malloc(sizeof *node);
  if (!node) return NULL;
  node->value = value;
  ++live;
  return node;
}
NodeStatus node_open(int32_t value, Node **output) {
  *output = node_create(value);
  return *output ? NODE_OK : NODE_FAILED;
}
/* @frees(node) */
int node_close(Node *node) { --live; free(node); return 0; }
int32_t node_value(const Node *node) { return node->value; }
void node_set(Node *node, int32_t value) { node->value = value; }
/* @frees(from) */
int32_t node_absorb(Node *into, Node *from) {
  into->value += from->value;
  node_close(from);
  return into->value;
}
void node_measure(const Node *node, Box *output) {
  output->origin.x = (float)node->value;
  output->origin.y = 0.25f;
  output->flag = 255;
  output->on = true;
  output->wide = -9000000000;
}
void node_pair(const Node *node, int32_t *first, uint64_t *second) {
  *first = node->value;
  *second = UINT64_MAX;
}
void node_one(const Node *node, int32_t *output) { *output = node->value + 1; }
Box node_shift(Box box, float amount) { box.origin.x += amount; box.on = !box.on; return box; }
int32_t node_live(void) { return live; }
size_t node_length(const char *text) { return strlen(text); }
const char *node_label(bool known) { return known ? "node" : NULL; }
bool node_flip(bool value) { return !value; }
int32_t type(int32_t value) { return value; }
