#ifndef POMERANIAN_LOCALE_TEXT_H
#define POMERANIAN_LOCALE_TEXT_H
#include <ctype.h>
#include <locale.h>
#include <stdio.h>
#include <string.h>
#include <wctype.h>

/* setlocale returns char *, but callers must not modify the string. The
   helper exposes the same result as const char *. */
static inline const char *select_locale(int category, const char *name) { return setlocale(category, name); }
#endif
