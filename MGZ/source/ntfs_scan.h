// (12-24 user : "thats a huge flaw") Where the games' pieces are on an NTFS drive, all of them in one read of the drive's file index
// (its $MFT), instead of a look-up per game (0.7 s each : 2 hours for the list). Only bytes in and out here, no PS3 call : the same code is
// tested on a PC against ntfsinfo (tools/test_ntfs_scan.c).
#ifndef NTFS_SCAN_H
#define NTFS_SCAN_H
#include <stdint.h>
#include <stdlib.h>
#include <string.h>

typedef struct { uint64_t lcn, len; } nsc_run_t;             // in clusters
typedef struct { uint32_t rec, parent, name; } nsc_dir_t;    // name : its place in names
typedef struct { uint32_t rec, parent; int id; } nsc_file_t; // a file named like a wanted one
typedef struct { uint32_t rec; uint64_t vcn; uint32_t at, n; uint64_t size; uint8_t bad; } nsc_piece_t; // a part of a file's list of pieces
typedef struct { uint64_t h; int id; } nsc_want_t;
typedef struct {
	nsc_want_t *want; int nwant, cwant;
	nsc_dir_t *dir; int ndir, cdir;
	nsc_file_t *file; int nfile, cfile;
	nsc_piece_t *pc; int npc, cpc;
	nsc_run_t *run; uint32_t nrun, crun;
	char *names; uint32_t nnames, cnames;
	uint8_t oom;
} nsc_t;

static inline uint32_t nsc_u16(const uint8_t *p) { return p[0] | p[1] << 8; }
static inline uint32_t nsc_u32(const uint8_t *p) { return p[0] | p[1] << 8 | p[2] << 16 | (uint32_t) p[3] << 24; }
static inline uint64_t nsc_u64(const uint8_t *p) { return nsc_u32(p) | (uint64_t) nsc_u32(p + 4) << 32; }
static uint64_t nsc_hash(const char *s) { uint64_t h = 1469598103934665603ULL; while(*s) { h ^= (uint8_t) *s++; h *= 1099511628211ULL; } return h; }
#define NSC_ROOM(s, a, n, c, t) (((n) < (c)) || nsc_grow((s), (void **) &(a), &(c), sizeof(t)))
static int nsc_grow(nsc_t *s, void **a, void *cp, size_t sz)
{
	uint32_t c = *(uint32_t *) cp, nc = c ? c * 2 : 1024;
	void *q = realloc(*a, (size_t) nc * sz);
	if(q == NULL) { s->oom = 1; return 0; }
	*a = q; *(uint32_t *) cp = nc;
	return 1;
}
static void nsc_free(nsc_t *s) { free(s->want); free(s->dir); free(s->file); free(s->pc); free(s->run); free(s->names); memset(s, 0, sizeof(*s)); }
// a wanted file : its name alone (no folder), its number
static void nsc_want(nsc_t *s, const char *name, int id)
{
	if(!NSC_ROOM(s, s->want, s->nwant, s->cwant, nsc_want_t)) return;
	s->want[s->nwant].h = nsc_hash(name); s->want[s->nwant++].id = id;
}
static int nsc_cmp_want(const void *a, const void *b) { const nsc_want_t *x = a, *y = b; return x->h < y->h ? -1 : x->h > y->h ? 1 : x->id - y->id; }
static int nsc_cmp_dir(const void *a, const void *b) { const nsc_dir_t *x = a, *y = b; return x->rec < y->rec ? -1 : x->rec > y->rec; }
static int nsc_cmp_pc(const void *a, const void *b) { const nsc_piece_t *x = a, *y = b; if(x->rec != y->rec) return x->rec < y->rec ? -1 : 1; return x->vcn < y->vcn ? -1 : x->vcn > y->vcn; }
static void nsc_begin(nsc_t *s) { if(s->nwant > 1) qsort(s->want, s->nwant, sizeof(nsc_want_t), nsc_cmp_want); }
static int nsc_first(nsc_t *s, uint64_t h)
{
	int lo = 0, hi = s->nwant;
	while(lo < hi) { int m = (lo + hi) / 2; if(s->want[m].h < h) lo = m + 1; else hi = m; }
	return (lo < s->nwant && s->want[lo].h == h) ? lo : -1;
}
static void nsc_utf8(const uint8_t *u, int n, char *o) // (o : 4 * 255 + 1)
{
	int i;
	for(i = 0; i < n; i++) {
		uint32_t c = nsc_u16(u + 2 * i);
		if(c >= 0xD800 && c < 0xDC00 && i + 1 < n) { uint32_t d = nsc_u16(u + 2 * i + 2); if(d >= 0xDC00 && d < 0xE000) { c = 0x10000 + ((c - 0xD800) << 10) + (d - 0xDC00); i++; } }
		if(c < 0x80) *o++ = c;
		else if(c < 0x800) { *o++ = 0xC0 | c >> 6; *o++ = 0x80 | (c & 63); }
		else if(c < 0x10000) { *o++ = 0xE0 | c >> 12; *o++ = 0x80 | (c >> 6 & 63); *o++ = 0x80 | (c & 63); }
		else { *o++ = 0xF0 | c >> 18; *o++ = 0x80 | (c >> 12 & 63); *o++ = 0x80 | (c >> 6 & 63); *o++ = 0x80 | (c & 63); }
	}
	*o = 0;
}
// one record of the index, as read from the drive (changed here : its sectors' last 2 bytes put back)
static void nsc_feed(nsc_t *s, uint8_t *r, uint32_t rsz, uint32_t recno)
{
	if(memcmp(r, "FILE", 4)) return;
	uint32_t uo = nsc_u16(r + 4), uc = nsc_u16(r + 6), k;
	if(uc != rsz / 512 + 1 || uo + 2 * uc > rsz) return;
	for(k = 1; k < uc; k++) { uint8_t *e = r + k * 512 - 2; if(e[0] != r[uo] || e[1] != r[uo + 1]) return; e[0] = r[uo + 2 * k]; e[1] = r[uo + 2 * k + 1]; }
	uint32_t fl = nsc_u16(r + 0x16), used = nsc_u32(r + 0x18), at = nsc_u16(r + 0x14);
	if(!(fl & 1)) return; // (a deleted file)
	if(used > rsz) used = rsz;
	uint32_t base = nsc_u32(r + 0x20), own = base ? base : recno;
	int wanted = base ? 1 : 0; // (a record that goes on another one : its pieces kept, whose they are isn't known yet)
	uint32_t a;
	for(a = at; a + 16 <= used; ) { // the names first ; an attribute list : its pieces kept too
		uint32_t t = nsc_u32(r + a), l = nsc_u32(r + a + 4);
		if(t == 0xFFFFFFFF || l < 16 || a + l > used) break;
		if(t == 0x20) wanted = 1;
		if(t == 0x30 && r[a + 8] == 0) {
			uint32_t vo = nsc_u16(r + a + 0x14), vl = nsc_u32(r + a + 0x10);
			uint8_t *v = r + a + vo;
			if(vo + vl <= l && vl >= 0x42 && 0x42 + 2u * v[0x40] <= vl && v[0x41] != 2) { // (2 : the short 8.3 name)
				char nm[1024];
				nsc_utf8(v + 0x42, v[0x40], nm);
				if(nsc_u32(v + 0x38) & 0x10000000) {
					uint32_t nl = strlen(nm) + 1;
					while(s->nnames + nl > s->cnames && !s->oom) nsc_grow(s, (void **) &s->names, &s->cnames, 1);
					if(!s->oom && NSC_ROOM(s, s->dir, s->ndir, s->cdir, nsc_dir_t)) {
						memcpy(s->names + s->nnames, nm, nl);
						s->dir[s->ndir].rec = own; s->dir[s->ndir].parent = nsc_u32(v); s->dir[s->ndir++].name = s->nnames;
						s->nnames += nl;
					}
				} else {
					uint64_t h = nsc_hash(nm);
					int w = nsc_first(s, h);
					for(; w >= 0 && w < s->nwant && s->want[w].h == h; w++) {
						if(!NSC_ROOM(s, s->file, s->nfile, s->cfile, nsc_file_t)) break;
						s->file[s->nfile].rec = own; s->file[s->nfile].parent = nsc_u32(v); s->file[s->nfile++].id = s->want[w].id;
						wanted = 1;
					}
				}
			}
		}
		a += l;
	}
	if(!wanted) return;
	for(a = at; a + 16 <= used; ) {
		uint32_t t = nsc_u32(r + a), l = nsc_u32(r + a + 4);
		if(t == 0xFFFFFFFF || l < 16 || a + l > used) break;
		if(t == 0x80 && r[a + 9] == 0 && NSC_ROOM(s, s->pc, s->npc, s->cpc, nsc_piece_t)) {
			nsc_piece_t *p = &s->pc[s->npc++];
			p->rec = own; p->vcn = 0; p->at = s->nrun; p->n = 0; p->size = 0; p->bad = 0;
			if(r[a + 8] == 0 || l < 0x40 || (nsc_u16(r + a + 12) & 0x40FF)) p->bad = 1; // (in the index itself, compressed, encrypted)
			else {
				p->vcn = nsc_u64(r + a + 0x10);
				uint64_t want_n = nsc_u64(r + a + 0x18) + 1 - p->vcn, got = 0;
				if(p->vcn == 0) p->size = nsc_u64(r + a + 0x30);
				uint8_t *m = r + a + nsc_u16(r + a + 0x20), *e = r + a + l;
				int64_t lcn = 0;
				while(m < e && *m) {
					int nl = *m & 15, no = *m >> 4, j;
					m++;
					if(nl == 0 || nl > 8 || no == 0 || no > 8 || m + nl + no > e) { p->bad = 1; break; } // (no place : a hole in the file)
					uint64_t len = 0; int64_t d = 0;
					for(j = nl; j-- > 0; ) len = len << 8 | m[j];
					d = (int8_t) m[nl + no - 1];
					for(j = no - 1; j-- > 0; ) d = (int64_t) ((uint64_t) d << 8 | m[nl + j]);
					m += nl + no;
					lcn += d;
					if(lcn < 0 || !NSC_ROOM(s, s->run, s->nrun, s->crun, nsc_run_t)) { p->bad = 1; break; }
					s->run[s->nrun].lcn = lcn; s->run[s->nrun++].len = len;
					p->n++; got += len;
				}
				if(got != want_n) p->bad = 1;
			}
		}
		a += l;
	}
}
static void nsc_end(nsc_t *s)
{
	if(s->ndir > 1) qsort(s->dir, s->ndir, sizeof(nsc_dir_t), nsc_cmp_dir);
	if(s->npc > 1) qsort(s->pc, s->npc, sizeof(nsc_piece_t), nsc_cmp_pc);
}
// the path of the file f ("/PS3ISO/Game.iso"), its own name given ; 0 : not known
static int nsc_path(nsc_t *s, int f, const char *name, char *out, int olen)
{
	const char *st[64]; int n = 0, k, l = 0;
	uint32_t p = s->file[f].parent;
	while(p != 5) { // (5 : the drive's root)
		nsc_dir_t kd; kd.rec = p;
		nsc_dir_t *d = s->ndir ? (nsc_dir_t *) bsearch(&kd, s->dir, s->ndir, sizeof(nsc_dir_t), nsc_cmp_dir) : NULL;
		if(d == NULL || n == 64) return 0;
		st[n++] = s->names + d->name; p = d->parent;
	}
	out[0] = 0;
	for(k = n - 1; k >= -1; k--) {
		const char *t = k >= 0 ? st[k] : name; int tl = strlen(t);
		if(l + tl + 2 > olen) return 0;
		out[l++] = '/'; memcpy(out + l, t, tl + 1); l += tl;
	}
	return 1;
}
// the pieces of the file f in the drive's sectors (spc : sectors a cluster, ss : a sector's bytes, start : the partition's first), side by side
// ones joined, the last one cut at the file's end. How many ; -1 : not known (compressed, a hole, more than max...)
static int nsc_pieces(nsc_t *s, int f, uint32_t spc, uint32_t ss, uint64_t start, uint32_t *sec, uint32_t *len, int max)
{
	uint32_t rec = s->file[f].rec, k;
	int lo = 0, hi = s->npc, n = 0;
	while(lo < hi) { int m = (lo + hi) / 2; if(s->pc[m].rec < rec) lo = m + 1; else hi = m; }
	if(lo >= s->npc || s->pc[lo].rec != rec || s->pc[lo].vcn != 0 || s->pc[lo].size == 0) return -1;
	uint64_t left = (s->pc[lo].size + ss - 1) / ss, vcn = 0;
	for(; lo < s->npc && s->pc[lo].rec == rec && left; lo++) {
		nsc_piece_t *p = &s->pc[lo];
		if(p->bad || p->vcn != vcn) return -1;
		for(k = 0; k < p->n && left; k++) {
			nsc_run_t *r = &s->run[p->at + k];
			uint64_t a = start + r->lcn * spc, l = r->len * spc;
			vcn += r->len;
			if(l > left) l = left;
			left -= l;
			if(a + l > 0xFFFFFFFFULL) return -1;
			if(n && (uint64_t) sec[n - 1] + len[n - 1] == a) { len[n - 1] += l; continue; }
			if(n == max) return -1;
			sec[n] = a; len[n++] = l;
		}
	}
	return left ? -1 : n;
}
#endif
