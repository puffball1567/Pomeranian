#ifndef EXAMPLE_COUNTER_H
#define EXAMPLE_COUNTER_H
#include <stdint.h>

#define COUNTER_LIMIT 1000u

typedef struct Counter Counter;
typedef enum CounterMode { COUNTER_UP = 0, COUNTER_DOWN = 1 } CounterMode;
typedef struct CounterRange {
  int32_t low;
  int32_t high;
} CounterRange;

/* @allocator example::counter { alloc: counter_create, free: counter_destroy } */

/* @owns(ret) */
/* @nullable */
Counter *counter_create(int32_t start, CounterMode mode);

/* @frees(counter) */
void counter_destroy(Counter *counter);

/* @borrows(counter) */
int32_t counter_step(Counter *counter, int32_t amount);

/* @borrows(counter) */
float counter_ratio(const Counter *counter, float total);

/* @borrows(counter) */
int32_t counter_clamp(Counter *counter, CounterRange range);

/* @borrows(counter) */
/* @borrows(output) */
int32_t counter_range(const Counter *counter, CounterRange *output);

/* @borrows(text) */
int32_t counter_digits(const char *text);

const char *counter_mode_name(CounterMode mode);
#endif
