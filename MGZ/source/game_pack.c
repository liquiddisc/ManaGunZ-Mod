#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <sys/stat.h>
#include "iso_group.h"
#include "game_pack.h"

// a word webMAN's search for "else" / "end if" / ":label" could take for its own, anywhere but in the script's own lines
static int isog_word(const char *s, int n, const char *w)
{
	int l = strlen(w), i;
	for(i = 0; i + l <= n; i++) if(strncasecmp(s + i, w, l) == 0 && (i == 0 || (unsigned char) s[i - 1] <= ' ') && (i + l == n || (unsigned char) s[i + l] <= ' ')) return 1;
	return 0;
}
static int isog_safe(const char *id, const char *body, int len)
{
	int i;
	if(len <= 0 || strlen(id) != 9 || body[len - 1] != '\n' || memchr(body, 0, len)) return 0;
	if(isog_word(body, len, "else")) return 0;
	for(i = 0; i + 3 <= len; i++) if(body[i] == ':' && strncasecmp(body + i + 1, "MZ", 2) == 0) return 0;
	return 1;
}
// what a game adds to the file : its 2 index parts, its label, its end
static int isog_cost(int len) { return len + 200; }
// 1 : in the group ; 0 : it needs its own file
int isog_add(isog_t *g, const char *id, const char *body, int len)
{
	int i;
	if(g->body == NULL || g->n >= N_ISOG || !isog_safe(id, body, len) || g->used + isog_cost(len) + 400 > ISOG_MAX) return 0;
	for(i = 0; i < g->n; i++) if(strcmp(g->id[i], id) == 0) return 0;
	strcpy(g->id[g->n], id); g->at[g->n] = g->head; g->len[g->n] = len;
	memcpy(g->body + g->head, body, len); g->head += len; g->used += isog_cost(len); g->n++;
	return 1;
}
// the file's text (out : ISOG_MAX + 1) ; its length, 0 : it didn't fit
int isog_text_or(isog_t *g, char *out, const char *none) // (none : what it does when no name fits)
{
	int l = 0, i;
	for(i = 0; i < g->n; i++) l += snprintf(out + l, ISOG_MAX - l, "if exist " ISOG_SEL "/%s\ngoto %s\nend if\n", g->id[i], g->id[i]);
	l += snprintf(out + l, ISOG_MAX - l, "%s" ISOG_STOP, none);
	for(i = 0; i < g->n; i++) {
		if(l + g->len[i] + 200 > ISOG_MAX) return 0;
		l += snprintf(out + l, ISOG_MAX - l, ":%s\nunmap " ISOG_SEL "/%s\n", g->id[i], g->id[i]);
		memcpy(out + l, g->body + g->at[i], g->len[i]); l += g->len[i];
		l += snprintf(out + l, ISOG_MAX - l, ISOG_STOP);
	}
	return l;
}
int isog_text(isog_t *g, char *out) { return isog_text_or(g, out, "popup This entry is out of date. Make the XMB folders again in ManaGunZ.\n"); }

// the lines that make 'data' out of a copy of 'tpl' (tl bytes) in the file 'tmp'. The length, 0 : no room
int gp_emit(char *out, int cap, const char *tmp, const unsigned char *tpl, int tl, const unsigned char *d, int len)
{
	static const char *hx = "0123456789abcdef";
	int i = 0, l = 0;
	while(i < len) {
		if(i < tl && d[i] == tpl[i]) { i++; continue; }
		int e = i + 1, last = i; // (runs less than 24 bytes apart : one line)
		while(e < len && e - i < GP_CHUNK && e - last < 24) { if(e >= tl || d[e] != tpl[e]) last = e; e++; }
		int n = last - i + 1, k;
		if(l + 2 * n + 120 > cap) return 0;
		l += snprintf(out + l, cap - l, "/write.ps3?f=%s&pos=%d&t=", tmp, i);
		for(k = 0; k < n; k++) { out[l++] = hx[d[i + k] >> 4]; out[l++] = hx[d[i + k] & 15]; }
		out[l++] = '\n'; out[l] = 0;
		i += n;
	}
	return l;
}
// text, as webMAN's "&t=" gives it back (decoded once ; | : a new line). -1 : no room
static int gp_esc(char *out, int cap, const char *t, int n)
{
	static const char *hx = "0123456789ABCDEF";
	int l = 0, i;
	for(i = 0; i < n; i++) {
		if(l + 4 > cap) return -1;
		unsigned char c = t[i];
		if(c == '\n') out[l++] = '|';
		else if(strchr("%&+#\"", c)) { out[l++] = '%'; out[l++] = hx[c >> 4]; out[l++] = hx[c & 15]; }
		else out[l++] = c;
	}
	out[l] = 0;
	return l;
}
// the lines that write a script (whole lines) to the file 'f' : 1,500 characters a line at most. 0 : it can't
int gp_text(char *out, int cap, const char *f, const char *t, int n)
{
	int l = 0, a = 0, first = 1;
	while(a < n) {
		static char e[1700]; int b = a, x = a, k = 0;
		while(b < n) { // (line by line, as many as fit)
			const char *q = (const char *) memchr(t + b, '\n', n - b); int z = q ? (int) (q - t) + 1 : n;
			if(gp_esc(e, 1500, t + a, z - a) < 0) break;
			x = b = z;
		}
		if(x == a) return 0; // (one line alone is too long)
		int m = x - a; if(!first || x < n) { if(t[x - 1] == '\n') m--; } // (what's added after the first ends its own line)
		k = gp_esc(e, 1690, t + a, m);
		if(l + k + 160 > cap) return 0;
		if(first && x == n) l += snprintf(out + l, cap - l, "/write.ps3?f=%s&t=%s\n", f, e);
		else l += snprintf(out + l, cap - l, "%s?f=%s&t=%s%s\n", first ? "/write.ps3" : "/write_ps3", f, e, first ? "|" : "");
		first = 0; a = x;
	}
	return l;
}
// the other way : a game's script out of a shared file's text (after its ":<ID>" line). Its length, 0 : not there
int gp_find(const char *all, const char *id, const char *f, char *out, int cap)
{
	char lb[16], pre[2][120]; int l = 0, k;
	snprintf(lb, sizeof(lb), "\n:%s\n", id);
	const char *p = strstr(all, lb);
	if(p == NULL) return 0;
	snprintf(pre[0], 120, "/write.ps3?f=%s&t=", f); snprintf(pre[1], 120, "/write_ps3?f=%s&t=", f);
	for(p += strlen(lb); *p && *p != ':'; ) {
		const char *e = strchr(p, '\n'); if(e == NULL) e = p + strlen(p);
		for(k = 0; k < 2; k++) if(strncmp(p, pre[k], strlen(pre[k])) == 0) {
			const char *q;
			for(q = p + strlen(pre[k]); q < e && l < cap - 2; q++) {
				if(*q == '|') out[l++] = '\n';
				else if(*q == '%' && q + 2 < e + 1) { char h[3] = {q[1], q[2], 0}; out[l++] = (char) strtol(h, NULL, 16); q += 2; }
				else out[l++] = *q;
			}
			if(k == 1 && l && out[l - 1] != '\n') out[l++] = '\n';
		}
		if(*e == 0) break;
		p = e + 1;
	}
	out[l] = 0;
	return l;
}

#ifdef __PPU__
#define YES 1
#define NO 0
#define GFREE(x) do { if(x) { free(x); x = NULL; } } while(0)
#define GP_TMP	"/dev_hdd0/tmp/mgz_m1"
#define GP_DIR	"/dev_hdd0/game/MANAGUNZM/USRDIR/ntfs_maps"
#define SUCCESS 1
#define _FILE 1
extern char ManaGunZ_id[10];
char *LoadFile(char *path, int *file_size);
int SaveFile(char *path, char *mem, int file_size);
u8 path_info(char *path);
void gp_log(char *f, int a, int b);
// ---- THE GAMES' DRIVE MAPS, ALL IN ONE FILE (setting/ntfs_maps.bin, 12-26) : the folders job puts them in the mount scripts (game_pack.h), webMAN writes
// a game's own when it's mounted. Loaded and saved by the folders job
static struct { pk_t *a; int n, cap, mem_n; u8 dirty, loaded; char *mem; } pks;
static void pk_file(char *p, int len) { snprintf(p, len, "/dev_hdd0/game/%s/USRDIR/setting/ntfs_maps.bin", ManaGunZ_id); }
static u64 pk_key(const char *s) { u64 h = 14695981039346656037ULL; while(*s) { h ^= (u8) *s++; h *= 1099511628211ULL; } return h ? h : 1; }
static pk_t *pk_slot(u64 k) // (open addressing : its place, or the empty one)
{
	if(pks.cap == 0) return NULL;
	u32 i = (u32) (k ^ (k >> 32)) & (pks.cap - 1);
	while(pks.a[i].k && pks.a[i].k != k) i = (i + 1) & (pks.cap - 1);
	return &pks.a[i];
}
static u8 pk_grow()
{
	if((pks.n + 1) * 2 < pks.cap) return YES;
	pk_t *o = pks.a; int oc = pks.cap, i, nc = pks.cap ? pks.cap * 2 : 32768;
	pk_t *a = (pk_t *) calloc(nc, sizeof(pk_t));
	if(a == NULL) return NO;
	pks.a = a; pks.cap = nc;
	for(i = 0; i < oc; i++) if(o[i].k) *pk_slot(o[i].k) = o[i];
	free(o);
	return YES;
}
static void pk_dfree(u8 *d) { if(d && !(pks.mem && (char *) d >= pks.mem && (char *) d < pks.mem + pks.mem_n)) free(d); }
void pk_load()
{
	if(pks.loaded) return;
	pks.loaded = YES; pks.dirty = NO;
	char p[160]; pk_file(p, sizeof(p));
	int sz = 0, o = 8;
	pks.mem = path_info(p) == _FILE ? LoadFile(p, &sz) : NULL;
	if(pks.mem == NULL || sz < 8 || memcmp(pks.mem, "MGZMAP1", 8) != 0) { GFREE(pks.mem); return; }
	pks.mem_n = sz;
	while(o + 20 <= sz) {
		u64 k, z; u32 l;
		memcpy(&k, pks.mem + o, 8); memcpy(&z, pks.mem + o + 8, 8); memcpy(&l, pks.mem + o + 16, 4); o += 20;
		if(k == 0 || l == 0 || l > 4096 || o + (int) l > sz || !pk_grow()) break;
		pk_t *e = pk_slot(k); if(e->k == 0) pks.n++;
		e->k = k; e->size = z; e->len = l; e->d = (u8 *) pks.mem + o; o += l;
	}
	gp_log("drive maps : %d read", pks.n, 0);
}
pk_t *pk_get(const char *path) { if(!pks.loaded || pks.n == 0) return NULL; pk_t *e = pk_slot(pk_key(path)); return (e && e->k) ? e : NULL; }
u8 pk_put(const char *path, const u8 *d, u32 len, u64 size)
{
	if(!pks.loaded || len > GP_MAPMAX || !pk_grow()) return NO;
	pk_t *e = pk_slot(pk_key(path));
	if(e->k && e->len == len && e->size == size && memcmp(e->d, d, len) == 0) return YES;
	u8 *m = (u8 *) malloc(len);
	if(m == NULL) return NO;
	memcpy(m, d, len);
	if(e->k) pk_dfree(e->d); else pks.n++;
	e->k = pk_key(path); e->size = size; e->len = len; e->d = m; pks.dirty = YES;
	return YES;
}
void pk_save()
{
	if(!pks.loaded || !pks.dirty) return;
	int i, z = 8, o = 8; char p[160];
	for(i = 0; i < pks.cap; i++) if(pks.a[i].k) z += 20 + pks.a[i].len;
	char *m = (char *) malloc(z);
	if(m == NULL) return;
	memcpy(m, "MGZMAP1", 8);
	for(i = 0; i < pks.cap; i++) if(pks.a[i].k) {
		memcpy(m + o, &pks.a[i].k, 8); memcpy(m + o + 8, &pks.a[i].size, 8); memcpy(m + o + 16, &pks.a[i].len, 4); memcpy(m + o + 20, pks.a[i].d, pks.a[i].len); o += 20 + pks.a[i].len;
	}
	pk_file(p, sizeof(p));
	if(SaveFile(p, m, z) == SUCCESS) pks.dirty = NO;
	free(m);
	gp_log("drive maps : %d saved (%d KB)", pks.n, z / 1024);
}
void pk_free()
{
	int i;
	for(i = 0; i < pks.cap; i++) if(pks.a[i].k) pk_dfree(pks.a[i].d);
	GFREE(pks.a); GFREE(pks.mem); pks.n = pks.cap = pks.mem_n = 0; pks.loaded = NO;
}
// each NTFS drive's number (its USB port) in a small file : the mount scripts put it in the map, a drive moved to another port : only this changes
void pk_dev(const char *name, u64 dev)
{
	char p[200]; u64 o = 0; int sz = 0;
	snprintf(p, sizeof(p), "/dev_hdd0/game/" "MANAGUNZM" "/USRDIR/ntfs_maps/%s.dev", name);
	char *m = path_info(p) == _FILE ? LoadFile(p, &sz) : NULL;
	if(m && sz == 8) memcpy(&o, m, 8);
	GFREE(m);
	if(o == dev) return;
	mkdir(GP_DIR, 0777);
	SaveFile(p, (char *) &dev, 8);
}

u8 gp_tpl_save(u8 *tpl, int n)
{
	static char z[20 + 0x200];
	mkdir(GP_DIR, 0777);
	return SaveFile(GP_DIR "/ps2_header.tpl", (char *) tpl, n) == SUCCESS && SaveFile(GP_DIR "/ps2_map.tpl", z, sizeof(z)) == SUCCESS;
}
// nm : the map's path, h : a PS2 game's header (tpl : the empty one)
u8 gp_map_lines(pk_t *e, const char *game, char *nm, u8 *h, u8 *tpl, int hn, char *out, int cap)
{
	static char tz[20 + 0x200];
	char drv[16]; int l = 0, k;
	char *b = strrchr(nm, '/'); if(b == NULL) return NO; b++;
	for(k = 0; k < 15 && game[k + 1] && game[k + 1] != ':' && game[k + 1] != '/'; k++) drv[k] = game[k + 1];
	drv[k] = 0;
	if(h) { // PS2
		char *x = strstr(b, ".ntfs[PS2ISO]"); if(x == NULL) return NO;
		l += snprintf(out + l, cap - l, "fcopy " GP_DIR "/ps2_header.tpl=" GP_TMP "\n");
		k = gp_emit(out + l, cap - l, GP_TMP, tpl, hn, h, hn);
		if(k == 0) return NO;
		l += k;
		l += snprintf(out + l, cap - l, "fcopy " GP_TMP "=" GP_DIR "/%.*s.PS2ISO.hdr.iso\nfcopy " GP_DIR "/ps2_map.tpl=" GP_TMP "\n", (int) (x - b), b);
		if(l >= cap) return NO;
		k = gp_emit(out + l, cap - l, GP_TMP, (u8 *) tz, sizeof(tz), e->d, e->len);
	} else {
		l += snprintf(out + l, cap - l, "/write.ps3?f=" GP_TMP "&t=0\n");
		k = gp_emit(out + l, cap - l, GP_TMP, NULL, 0, e->d, e->len);
	}
	if(k == 0) return NO;
	l += k;
	if(strncmp(drv, "ntfs", 4) == 0) l += snprintf(out + l, cap - l, "/write.ps3?f=" GP_TMP "&pos=0&b=" GP_DIR "/%s.dev\n", drv); // (its port now)
	if(l < cap) l += snprintf(out + l, cap - l, "fcopy " GP_TMP "=" GP_DIR "/%s\n", b);
	return l < cap;
}
#endif
