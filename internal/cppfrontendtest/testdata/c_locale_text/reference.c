/* Handwritten C reference for the locale scenarios in main.pome. */
#include <ctype.h>
#include <locale.h>
#include <stdbool.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <wctype.h>

static const char *flag(bool value) { return value ? "true" : "false"; }

static int bit(int value, int shift) { return value != 0 ? 1 << shift : 0; }

static void narrow(void) {
    for (int c = EOF; c < 256; c++) {
        int mask = bit(isalnum(c), 0) | bit(isalpha(c), 1) | bit(isblank(c), 2) | bit(iscntrl(c), 3) |
                   bit(isdigit(c), 4) | bit(isgraph(c), 5) | bit(islower(c), 6) | bit(isprint(c), 7) |
                   bit(ispunct(c), 8) | bit(isspace(c), 9) | bit(isupper(c), 10) | bit(isxdigit(c), 11);
        printf("c %d %d %d %d\n", c, mask, toupper(c), tolower(c));
    }
}

static void wide(void) {
    const wint_t points[14] = {0x41, 0x61, 0x35, 0xe9, 0xc9, 0xdf, 0x3b1, 0x391, 0x3042, 0x30a2, 0xff21, 0x3000,
                               0x2028, WEOF};
    for (int i = 0; i < 14; i++) {
        wint_t w = points[i];
        int mask = bit(iswalpha(w), 0) | bit(iswdigit(w), 1) | bit(iswlower(w), 2) | bit(iswpunct(w), 3) |
                   bit(iswspace(w), 4) | bit(iswupper(w), 5);
        printf("w %lu %d %lu %lu\n", (unsigned long)w, mask, (unsigned long)towupper(w), (unsigned long)towlower(w));
    }
}

static void collate(char words[16][256], int n) {
    for (int i = 0; i < n; i++) {
        char row[17] = {0};
        for (int j = 0; j < n; j++) {
            int s = strcoll(words[i], words[j]);
            row[j] = s < 0 ? '<' : s > 0 ? '>' : '=';
        }
        printf("s %s\n", row);
    }
}

int main(void) {
    static char words[16][256];
    int n = 0;
    while (n < 16 && fgets(words[n], sizeof words[n], stdin) != NULL) {
        words[n][strcspn(words[n], "\n")] = '\0';
        n++;
    }
    const char *names[6] = {"C", "POSIX", "C.UTF-8", "en_US.UTF-8", "ja_JP.UTF-8", "xx_NONE.UTF-8"};
    for (int i = 0; i < 6; i++) {
        bool present = setlocale(LC_ALL, names[i]) != NULL;
        printf("locale %s %s\n", names[i], flag(present));
        if (present) {
            narrow();
            wide();
            collate(words, n);
        }
    }
    bool ctype = setlocale(LC_CTYPE, "C") != NULL;
    bool order = setlocale(LC_COLLATE, "en_US.UTF-8") != NULL;
    printf("split %s %s\n", flag(ctype), flag(order));
    if (order) {
        wide();
        collate(words, n);
    }
    setlocale(LC_ALL, "C");
    return 0;
}
