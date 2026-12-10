/* RANDROTT port - reading the template library (RTR) and writing the level
 * file (RTL/RTC).  Both use ROTT's level-file layout:
 *   4 bytes tag, 4 bytes version (0x0101), 100 headers of 64 bytes, plane data.
 * Planes are 128x128 16-bit words, RLEW-compressed: the word <tag> is followed
 * by <count> <value>.                                                        */
#include "randrott.h"
#include <stdlib.h>
#include <string.h>

struct maphdr {                     /* 64 bytes, little endian */
    uint32_t used, crc, rlewtag, specials;
    uint32_t start[3], length[3];
    char     name[24];
};

struct tplmap tpl[100];
int g_ntemplates, g_nlayouts;
int g_clean_headers;                /* CLEAN switch: zero what the original leaves uninitialised */

static uint16_t planes[3][MAPCELLS + 1];   /* +1: the compressor peeks one word past the end */
uint16_t *W = planes[0], *S = planes[1], *I = planes[2];

static uint8_t *rtr_raw;            /* whole template file */
static size_t   rtr_size;
static struct maphdr rtr_hdr[100];

static void fatal(const char *fmt, const char *a)
{
    printf(fmt, a);
    printf("\n");
    exit(1);
}

void alloc_planes(void) { /* the original mallocs three planes per attempt; ours are static */ }

/* @163b0 */
static void rlew_expand(const uint8_t *src, size_t srclen, uint16_t *dst, int count, unsigned tag)
{
    const uint8_t *end = src + srclen;
    int n = 0;
#define NEXT() (src + 2 <= end ? (src += 2, (unsigned)(src[-2] | src[-1] << 8)) : (src = end, 0u))
    while (n < count && src < end) {
        unsigned w = NEXT();
        if (w != tag) { dst[n++] = (uint16_t)w; continue; }
        unsigned run = NEXT(), val = NEXT();
        while (run-- && n < count) dst[n++] = (uint16_t)val;
    }
#undef NEXT
}

/* @1641c: runs longer than 3 (or any run of the tag value) become tag,count,value */
static size_t rlew_compress(const uint16_t *src, int count, uint8_t *dst, unsigned tag)
{
    uint8_t *o = dst;
    for (int i = 0; i < count;) {
        unsigned val = src[i];
        int run = 1;
        while (i + run < count && src[i + run] == val) run++;
        i += run;
        if (run > 3 || val == tag) {
            *o++ = tag & 0xff; *o++ = tag >> 8;
            *o++ = run & 0xff; *o++ = (run >> 8) & 0xff;
            *o++ = val & 0xff; *o++ = val >> 8;
        } else {
            while (run--) { *o++ = val & 0xff; *o++ = val >> 8; }
        }
    }
    return (size_t)(o - dst);
}

/* @1691c: CRC-16 (polynomial 0xA001, initial value 0) */
static unsigned crc16(const uint8_t *p, size_t n)
{
    unsigned crc = 0;
    while (n--) {
        crc ^= *p++;
        for (int k = 0; k < 8; k++) crc = (crc & 1) ? (crc >> 1) ^ 0xA001 : crc >> 1;
    }
    return crc & 0xffff;
}

/* @1659c */
static void load_template(int slot)
{
    const struct maphdr *h = &rtr_hdr[slot];
    for (int p = 0; p < 3; p++) {
        tpl[slot].p[p] = calloc(MAPCELLS, sizeof(uint16_t));
        if (h->start[p] > rtr_size || h->length[p] > rtr_size - h->start[p])
            fatal("RTL_LoadMap: plane outside of file in %s", "template");
        rlew_expand(rtr_raw + h->start[p], h->length[p], tpl[slot].p[p], MAPCELLS, h->rlewtag);
    }
}

/* @164b8 plus the two loading loops of main (@10662, @106c5) */
void rtr_load(const char *path)
{
    FILE *f = fopen(path, "rb");
    if (!f) fatal("%s not found.", path);
    fseek(f, 0, SEEK_END);
    rtr_size = (size_t)ftell(f);
    rewind(f);
    rtr_raw = malloc(rtr_size + 1);
    if (fread(rtr_raw, 1, rtr_size, f) != rtr_size) fatal("Error reading %s", path);
    fclose(f);

    if (rtr_size < 8 + sizeof rtr_hdr || memcmp(rtr_raw, "RTR", 4) != 0)
        fatal("RTL_OpenMap: %s is not a valid RTR map template.", path);
    if ((rtr_raw[4] | rtr_raw[5] << 8 | rtr_raw[6] << 16 | (unsigned)rtr_raw[7] << 24) != 0x101)
        fatal("RTL_OpenMap: %s is not a version 1.1 map template.", path);
    memcpy(rtr_hdr, rtr_raw + 8, sizeof rtr_hdr);  /* little-endian hosts only */

    /* slots 0..: Connections, Entry Rooms, Exit Rooms, Actors, then room sheets */
    for (g_ntemplates = 0; g_ntemplates < 50 && rtr_hdr[g_ntemplates].used; g_ntemplates++)
        load_template(g_ntemplates);
    if (g_ntemplates <= 4) {
        printf("RandRott requires that RTR files at a minimum contain\n"
               "the following templates:\n"
               "   1 Connection template\n   1 Entrance template\n   1 Exit template\n"
               "   1 Actor template\n   At least 1 Room template\n\n"
               "Please add these to your RTR files or use the defaults.\n");
        exit(1);
    }
    /* slots 50..: room-plan sheets */
    int n;
    for (n = 50; n < 100 && rtr_hdr[n].used; n++) load_template(n);
    g_nlayouts = n - 50;
    if (g_nlayouts == 0) {
        printf("No map templates found in RTR file.\n");
        exit(1);
    }
}

/* ---- output ---- */

static FILE *out;
static uint8_t outhdr[0x1994];      /* the original's whole file struct; headers start at 0x8c */
static int out_nummaps;
static uint32_t out_pos;

/* The original mallocs this struct and only clears the `used` field of each
 * header, so unused headers (and the tail of each level name) go to disk with
 * whatever the heap held.  With the stock RANDROTT.RTR under DOS/4GW that is,
 * observed in every reference file:
 *   - the raw (compressed) sprite plane of the last room-plan sheet,
 *   - 12 bytes of heap bookkeeping,
 *   - then the raw info plane of the last room sheet,
 * all at the same offsets as in the struct.  ROTT never reads these bytes.
 * We reproduce them so the files compare equal; CLEAN writes zeros instead.  */
static void dos_heap_leftovers(void)
{
    static const uint8_t heap_hdr[12] = { 0x94,0x1e,0,0, 0x28,0xd0,0x1b,0, 0x28,0xd0,0x1b,0 };
    memset(outhdr, 0, sizeof outhdr);
    if (g_clean_headers) return;
    const struct maphdr *a = &rtr_hdr[50 + g_nlayouts - 1], *b = &rtr_hdr[g_ntemplates - 1];
    size_t la = a->length[1], lb = b->length[2];
    if (lb > sizeof outhdr) lb = sizeof outhdr;
    memcpy(outhdr, rtr_raw + b->start[2], lb);
    if (la + 12 <= sizeof outhdr) {
        memcpy(outhdr, rtr_raw + a->start[1], la);
        memcpy(outhdr + la, heap_hdr, 12);
    }
}

static void put32(uint8_t *p, uint32_t v)
{
    p[0] = v & 0xff; p[1] = (v >> 8) & 0xff; p[2] = (v >> 16) & 0xff; p[3] = v >> 24;
}

/* @167ec.  The tag written is "RTC" for both game and comm-bat files. */
void rtl_create(const char *path)
{
    dos_heap_leftovers();
    for (int n = 0; n < 100; n++) put32(outhdr + 0x8c + n * 64, 0);
    out = fopen(path, "wb+");
    if (!out) fatal("Error opening %s", path);
    static const uint8_t magic[8] = { 'R','T','C',0, 1,1,0,0 };
    fwrite(magic, 1, 8, out);
    fwrite(outhdr + 0x8c, 1, 6400, out);
    out_nummaps = 0;
    out_pos = 0x1908;
}

/* @166b4 */
void rtl_write_map(void)
{
    static uint8_t buf[0x40000];
    uint8_t *h = outhdr + 0x8c + out_nummaps * 64;
    size_t total = 0;
    for (int p = 0; p < 3; p++) {
        size_t len = rlew_compress(planes[p], MAPCELLS, buf + total, 0xbeef);
        put32(h + 0x1c + 4 * p, (uint32_t)len);
        put32(h + 0x10 + 4 * p, out_pos + (uint32_t)total);
        total += len;
    }
    fwrite(buf, 1, total, out);
    out_pos += (uint32_t)total;
    put32(h + 0, 1);
    put32(h + 8, 0xbeef);
    put32(h + 12, 0);
    put32(h + 4, crc16(buf, total));
    sprintf((char *)h + 0x28, "RandROTT Level #%d", out_nummaps + 1);
    out_nummaps++;
}

/* @16894: rewrite the headers, then append the parameter text */
void rtl_close(const char *trailer)
{
    fseek(out, 8, SEEK_SET);
    fwrite(outhdr + 0x8c, 1, 6400, out);
    fseek(out, 0, SEEK_END);
    fwrite(trailer, 1, strlen(trailer), out);
    fclose(out);
}
