/* Handwritten C reference for the stdio stream scenarios in main.pome. */
#include <stdbool.h>
#include <stdio.h>
#include <string.h>

static const char *flag(bool value) { return value ? "true" : "false"; }

static void positions(const char *text) {
    FILE *f = tmpfile();
    if (f == NULL) { puts("tmpfile failed"); return; }
    long n = (long)strlen(text);
    int put = fputs(text, f);
    long end = ftell(f);
    int mid = fseek(f, n / 2, SEEK_SET);
    int at_mid = fgetc(f);
    int back = fseek(f, -1, SEEK_CUR);
    int again = fgetc(f);
    int last = fseek(f, -1, SEEK_END);
    int tail = fgetc(f);
    int bad = fseek(f, -(n + 1), SEEK_SET);
    long kept = ftell(f);
    int gap = fseek(f, 2, SEEK_END);
    fputc(90, f);
    long size = ftell(f);
    fseek(f, n, SEEK_SET);
    int hole = fgetc(f);
    rewind(f);
    int first = fgetc(f);
    printf("pos %s %ld %d %d %d %d %d %d %d %ld %d %ld %d %d\n", flag(put >= 0), end, mid, at_mid, back, again,
           last, tail, bad, kept, gap, size, hole, first);
    fclose(f);
}

static void indicators(const char *text) {
    FILE *f = tmpfile();
    if (f == NULL) { puts("tmpfile failed"); return; }
    fputs(text, f);
    rewind(f);
    int count = 0;
    while (fgetc(f) != EOF) { count++; }
    bool at_end = feof(f) != 0;
    bool err = ferror(f) != 0;
    int pushed = ungetc(65, f);
    bool cleared = feof(f) != 0;
    int reread = fgetc(f);
    int extra = fgetc(f);
    bool eof_again = feof(f) != 0;
    clearerr(f);
    bool after_clear = feof(f) != 0;
    fseek(f, 0, SEEK_END);
    fgetc(f);
    bool seek_eof = feof(f) != 0;
    fseek(f, 0, SEEK_SET);
    bool seek_cleared = feof(f) != 0;
    printf("eof %d %s %s %d %s %d %d %s %s %s %s\n", count, flag(at_end), flag(err), pushed, flag(cleared), reread,
           extra, flag(eof_again), flag(after_clear), flag(seek_eof), flag(seek_cleared));
    fclose(f);
}

static void errors(const char *path, const char *text) {
    FILE *w = fopen(path, "w");
    if (w == NULL) { puts("open failed"); return; }
    fputs(text, w);
    fclose(w);
    FILE *r = fopen(path, "r");
    if (r == NULL) { puts("open failed"); return; }
    int wrote = fputc(66, r);
    bool failed = ferror(r) != 0;
    bool eof_set = feof(r) != 0;
    clearerr(r);
    bool cleared = ferror(r) != 0;
    int read = fgetc(r);
    printf("err %d %s %s %s %d\n", wrote, flag(failed), flag(eof_set), flag(cleared), read);
    fclose(r);
    remove(path);
}

static void buffering(const char *path, int mode, const char *label) {
    FILE *w = fopen(path, "w");
    if (w == NULL) { puts("open failed"); return; }
    int set = setvbuf(w, NULL, mode, 64);
    FILE *r = fopen(path, "r");
    if (r == NULL) { fclose(w); puts("open failed"); return; }
    fputc(65, w);
    int before = fgetc(r);
    clearerr(r);
    fputc(10, w);
    int line = fgetc(r);
    clearerr(r);
    fflush(w);
    int after = fgetc(r);
    printf("buf %s %d %d %d %d\n", label, set, before, line, after);
    fclose(r);
    fclose(w);
    remove(path);
}

static bool read_line(char *line, size_t size) {
    if (fgets(line, (int)size, stdin) == NULL) { return false; }
    line[strcspn(line, "\n")] = '\0';
    return true;
}

int main(void) {
    char dir[4096], line[4096], path[4200], missing[4200];
    if (!read_line(dir, sizeof dir)) { return 0; }
    snprintf(missing, sizeof missing, "%s/missing/none.txt", dir);
    FILE *none = fopen(missing, "r");
    printf("missing %s\n", flag(none != NULL));
    if (none != NULL) { fclose(none); }
    snprintf(path, sizeof path, "%s/stream.txt", dir);
    buffering(path, _IOFBF, "full");
    buffering(path, _IOLBF, "line");
    buffering(path, _IONBF, "none");
    while (read_line(line, sizeof line)) {
        positions(line);
        indicators(line);
        errors(path, line);
    }
    return 0;
}
