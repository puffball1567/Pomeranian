#ifndef C_HANDLES_API_H
#define C_HANDLES_API_H
#include <math.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdlib.h>

#define NODE_NONE UINT32_MAX
enum { NODE_OK = 0, NODE_FAILED = -3 };

typedef struct Node Node;
typedef struct Opaque Opaque;
typedef int32_t NodeStatus;
typedef struct { double x; struct Size { float w, h; } size; } Nested;
typedef struct Point { float x, y; } Point;
typedef struct Box { Point origin; uint8_t flag; bool on; int64_t wide; } Box;

Node *node_create(int32_t value);
NodeStatus node_open(int32_t value, Node **output);
int node_close(Node *node);
int32_t node_value(const Node *node);
void node_set(Node *, int32_t value);
int32_t node_absorb(Node *into, Node *from);
void node_measure(const Node *node, Box *output);
void node_pair(const Node *node, int32_t *first, uint64_t *second);
void node_one(const Node *node, int32_t *output);
Box node_shift(Box box, float amount);
int32_t node_live(void);
size_t node_length(const char *text);
const char *node_label(bool known);
bool node_flip(bool value);
int32_t type(int32_t value);

int32_t unannotated_pointer(const Node *node);
int32_t unannotated_text(const char *text);
int32_t variadic(int32_t count, ...);
int32_t no_prototype();
Opaque *opaque_get(void);
Node *node_borrowed(Node *node);
int32_t pixels(const uint8_t *bytes, size_t length);
int32_t callback(void (*run)(void *), void *data);
Nested nested_value(void);
#endif
