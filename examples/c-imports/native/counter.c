// @koichiro file
// @spatial file
// @initcheck file
#include "counter.h"
#include <stdlib.h>

struct Counter {
  int32_t value;
  CounterMode mode;
};

Counter *counter_create(int32_t start, CounterMode mode) {
  /* @mem example::memory { alloc: malloc, free: free, owner: counter } */
  Counter *counter = malloc(sizeof *counter);
  if (!counter) return NULL;
  counter->value = start;
  counter->mode = mode;
  return counter;
}

void counter_destroy(Counter *counter) { free(counter); }

int32_t counter_step(Counter *counter, int32_t amount) {
  counter->value += counter->mode == COUNTER_DOWN ? -amount : amount;
  return counter->value;
}

float counter_ratio(const Counter *counter, float total) {
  return (float)counter->value / total;
}

int32_t counter_clamp(Counter *counter, CounterRange range) {
  if (counter->value < range.low) counter->value = range.low;
  if (counter->value > range.high) counter->value = range.high;
  return counter->value;
}

int32_t counter_range(const Counter *counter, CounterRange *output) {
  output->low = counter->value - 1;
  output->high = counter->value + 1;
  return 0;
}

int32_t counter_digits(const char *text) {
  int32_t count = 0;
  for (; *text != '\0'; ++text)
    if (*text >= '0' && *text <= '9') ++count;
  return count;
}

const char *counter_mode_name(CounterMode mode) {
  switch (mode) {
    case COUNTER_UP: return "up";
    case COUNTER_DOWN: return "down";
  }
  return NULL;
}
