/* mgz_exfat.c (ManaGunZ Mod) : an exFAT drive (a USB drive or the PS3's own SD / CF / Memory Stick slot) read by the emulators' own
 * file calls : "/exFAT130:/ROMS/..." or "exFAT130:/ROMS/..." in open, read, lseek, stat, opendir... goes to FatFs, every other file to the
 * calls there before. Read only : nothing is ever written to the drive (FF_FS_READONLY). One drive, the one the game is on.
 * The number is ManaGunZ's : 0-127 a USB drive, 128 Memory Stick, 129 CompactFlash, 130 SD card. */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <errno.h>
#include <fcntl.h>
#include <malloc.h>
#include <sys/stat.h>
#include "ff.h"
#include "diskio.h"
#include "mgz_exfat.h"

#define FD_BASE  0x6500          /* (lv2's and libntfs_ext's numbers are far below) */
#define FD_MAX   32
#define DIR_MAX  8
#define RA_SIZE  (64 * 1024)     /* read ahead : small reads one sector at a time would each be a device read */
#define MAP_N    512             /* the fast seek's table (a pair a piece of the file) */

typedef struct {
	int used;
	FIL f;
	unsigned long long pos, size;      /* the program's position */
	unsigned long long ra_pos; unsigned ra_len; unsigned char *ra;
	DWORD *map;
} xf_t;
static xf_t *xf[FD_MAX];
static FATFS xfs;
static int x_ready = 0, x_num = -1;

/* the device : by the platform (below, or the PC test's) */
int xdev_open(int num, unsigned *sector_size);
int xdev_read(unsigned char *buf, unsigned long long sector, unsigned count); /* 0 : read ; buf aligned to 128 */
void xdev_lock(void);
void xdev_unlock(void);

static unsigned x_ss = 0;
static unsigned char x_bounce[RA_SIZE] __attribute__((aligned(128)));

DSTATUS disk_initialize(BYTE d) { return (d == 0 && x_ss) ? 0 : STA_NOINIT; }
DSTATUS disk_status(BYTE d) { return (d == 0 && x_ss) ? 0 : STA_NOINIT; }
DRESULT disk_ioctl(BYTE d, BYTE cmd, void *p)
{
	if(d != 0 || !x_ss) return RES_NOTRDY;
	if(cmd == GET_SECTOR_SIZE) *(WORD *) p = (WORD) x_ss;
	return RES_OK;
}
DRESULT disk_read(BYTE d, BYTE *buf, LBA_t sec, UINT n)
{
	if(d != 0 || !x_ss) return RES_NOTRDY;
	int aligned = (((size_t) buf) & 127) == 0;
	unsigned max = RA_SIZE / x_ss;
	while(n) {
		unsigned c = n > max ? max : n;
		if(xdev_read(aligned ? buf : x_bounce, sec, c) != 0) return RES_ERROR;
		if(!aligned) memcpy(buf, x_bounce, c * x_ss);
		buf += c * x_ss; sec += c; n -= c;
	}
	return RES_OK;
}
#if !FF_FS_READONLY
DRESULT xdev_write(const BYTE *buf, LBA_t sec, UINT n);
DRESULT disk_write(BYTE d, const BYTE *buf, LBA_t sec, UINT n) { return xdev_write(buf, sec, n); }
#endif

/* "/exFAT130:/x" -> 130, *rest = "/x" ; -1 : not one */
static int xpath(const char *p, const char **rest)
{
	if(p == NULL) return -1;
	while(*p == '/') p++;
	if(strncmp(p, "exFAT", 5) != 0) return -1;
	p += 5;
	int n = 0, d = 0;
	while(*p >= '0' && *p <= '9' && d < 3) { n = n * 10 + (*p++ - '0'); d++; }
	if(d == 0 || *p != ':') return -1;
	*rest = p + 1;
	return n;
}
int mgz_exfat_is(const char *p) { const char *r; return xpath(p, &r) >= 0; }

/* the path FatFs gets ; 1 : on the mounted drive, 0 : an exFAT path but not this drive, -1 : not an exFAT path */
static int xname(const char *p, char *out, int len)
{
	const char *r;
	int n = xpath(p, &r);
	if(n < 0) return -1;
	if(!x_ready || n != x_num) return 0;
	while(*r == '/') r++;
	int l = snprintf(out, len, "0:/%s", r);
	if(l < 0 || l >= len) return 0;
	while(l > 3 && out[l - 1] == '/') out[--l] = 0;
	return 1;
}

static int xerr(FRESULT r)
{
	if(r == FR_NO_FILE || r == FR_NO_PATH || r == FR_INVALID_NAME) return ENOENT;
	if(r == FR_NOT_ENOUGH_CORE) return ENOMEM;
	return EIO;
}

static xf_t *xget(int fd) { int i = fd - FD_BASE; return (i >= 0 && i < FD_MAX && xf[i] && xf[i]->used) ? xf[i] : NULL; }
int mgz_exfat_fd(int fd) { return fd >= FD_BASE && fd < FD_BASE + FD_MAX; }

static void xfree(int i)
{
	if(!xf[i]) return;
	free(xf[i]->ra); free(xf[i]->map); free(xf[i]);
	xf[i] = NULL;
}

/* each : -2 not ours, else the call's own answer, *err set when it failed */
int mgz_exfat_open(const char *path, int flags, int *err)
{
	char nm[1100];
	int k = xname(path, nm, sizeof(nm)), i;
	if(k < 0) return -2;
	if(k == 0) { *err = ENOENT; return -1; }
	if((flags & O_ACCMODE) != O_RDONLY || (flags & (O_CREAT | O_TRUNC))) { *err = EROFS; return -1; }
	xdev_lock();
	for(i = 0; i < FD_MAX; i++) if(!xf[i]) break;
	if(i == FD_MAX) { xdev_unlock(); *err = EMFILE; return -1; }
	xf_t *x = (xf_t *) calloc(1, sizeof(xf_t));
	if(x) x->ra = (unsigned char *) memalign(128, RA_SIZE);
	if(!x || !x->ra) { free(x); xdev_unlock(); *err = ENOMEM; return -1; }
	FRESULT r = f_open(&x->f, nm, FA_READ);
	if(r != FR_OK) { free(x->ra); free(x); xdev_unlock(); *err = xerr(r); return -1; }
	x->size = f_size(&x->f);
	/* where the file's pieces are : without it each seek back walks the file from its start */
	x->map = (DWORD *) malloc(MAP_N * sizeof(DWORD));
	if(x->map && x->size) {
		x->map[0] = MAP_N;
		x->f.cltbl = x->map;
		r = f_lseek(&x->f, CREATE_LINKMAP);
		if(r == FR_NOT_ENOUGH_CORE && x->map[0] > MAP_N && x->map[0] < 0x100000) { /* (many pieces : the size it asks for) */
			DWORD want = x->map[0];
			DWORD *b = (DWORD *) realloc(x->map, want * sizeof(DWORD));
			if(b) { x->map = b; b[0] = want; x->f.cltbl = b; r = f_lseek(&x->f, CREATE_LINKMAP); }
		}
		if(r != FR_OK) { /* (opened again without it) */
			free(x->map); x->map = NULL;
			f_close(&x->f);
			memset(&x->f, 0, sizeof(x->f));
			r = f_open(&x->f, nm, FA_READ);
			if(r != FR_OK) { free(x->ra); free(x); xdev_unlock(); *err = xerr(r); return -1; }
		}
	}
	x->used = 1;
	xf[i] = x;
	xdev_unlock();
	return FD_BASE + i;
}

int mgz_exfat_close(int fd, int *err)
{
	if(!mgz_exfat_fd(fd)) return -2;
	xdev_lock();
	xf_t *x = xget(fd);
	if(!x) { xdev_unlock(); *err = EBADF; return -1; }
	f_close(&x->f);
	xfree(fd - FD_BASE);
	xdev_unlock();
	return 0;
}

long long mgz_exfat_read(int fd, void *ptr, size_t len, int *err)
{
	if(!mgz_exfat_fd(fd)) return -2;
	xdev_lock();
	xf_t *x = xget(fd);
	if(!x) { xdev_unlock(); *err = EBADF; return -1; }
	unsigned char *o = (unsigned char *) ptr;
	long long done = 0;
	while(len && x->pos < x->size) {
		if(x->pos >= x->ra_pos && x->pos < x->ra_pos + x->ra_len) {
			size_t at = (size_t) (x->pos - x->ra_pos), c = x->ra_len - at;
			if(c > len) c = len;
			memcpy(o, x->ra + at, c);
			o += c; len -= c; done += c; x->pos += c;
			continue;
		}
		int big = (len >= RA_SIZE) && (x->pos & (x_ss - 1)) == 0; /* (whole blocks straight to the program) */
		unsigned long long from = big ? x->pos : (x->pos & ~(unsigned long long) (4096 - 1));
		UINT want = big ? (UINT) ((len > 0x1000000 ? 0x1000000 : len) & ~(size_t) (RA_SIZE - 1)) : RA_SIZE, got = 0;
		FRESULT r = FR_OK;
		if(f_tell(&x->f) != from) r = f_lseek(&x->f, from);
		if(r == FR_OK && f_tell(&x->f) != from) r = FR_INT_ERR;
		if(r == FR_OK) r = f_read(&x->f, big ? o : x->ra, want, &got);
		if(r != FR_OK || got == 0) {
			if(!big) x->ra_len = 0;
			x->f.err = 0; x->f.sect = 0; /* (FatFs refuses a file for good after one failed read : the next try is a fresh one) */
			f_lseek(&x->f, 0);
			xdev_unlock();
			if(done) return done;
			*err = EIO;
			return -1;
		}
		if(big) { o += got; len -= got; done += got; x->pos += got; }
		else { x->ra_pos = from; x->ra_len = got; if(x->pos >= from + got) break; }
	}
	xdev_unlock();
	return done;
}

long long mgz_exfat_lseek(int fd, long long off, int dir, int *err)
{
	if(!mgz_exfat_fd(fd)) return -2;
	xdev_lock();
	xf_t *x = xget(fd);
	long long n = -1;
	if(!x) *err = EBADF;
	else {
		n = (dir == SEEK_SET) ? off : (dir == SEEK_CUR) ? (long long) x->pos + off : (dir == SEEK_END) ? (long long) x->size + off : -1;
		if(n < 0) { n = -1; *err = EINVAL; } else x->pos = n;
	}
	xdev_unlock();
	return n;
}

static void xstat(struct stat *st, int dir, unsigned long long size)
{
	memset(st, 0, sizeof(*st));
	st->st_mode = dir ? (S_IFDIR | 0555) : (S_IFREG | 0444);
	st->st_nlink = 1;
	st->st_size = size;
	st->st_blksize = 4096;
	st->st_blocks = (size + 511) / 512;
}
int mgz_exfat_fstat(int fd, struct stat *st, int *err)
{
	if(!mgz_exfat_fd(fd)) return -2;
	xf_t *x = xget(fd);
	if(!x) { *err = EBADF; return -1; }
	xstat(st, 0, x->size);
	return 0;
}
int mgz_exfat_stat(const char *path, struct stat *st, int *err)
{
	char nm[1100];
	FILINFO fi;
	int k = xname(path, nm, sizeof(nm));
	if(k < 0) return -2;
	if(k == 0) { *err = ENOENT; return -1; }
	if(strcmp(nm, "0:/") == 0) { xstat(st, 1, 0); return 0; }
	xdev_lock();
	FRESULT r = f_stat(nm, &fi);
	xdev_unlock();
	if(r != FR_OK) { *err = xerr(r); return -1; }
	xstat(st, (fi.fattrib & AM_DIR) != 0, fi.fsize);
	return 0;
}

struct mgz_xdir { FDIR d; };
static struct mgz_xdir *xd[DIR_MAX];
int mgz_exfat_opendir(const char *path, struct mgz_xdir **out, int *err)
{
	char nm[1100];
	int k = xname(path, nm, sizeof(nm)), i;
	*out = NULL;
	if(k < 0) return -2;
	if(k == 0) { *err = ENOENT; return -1; }
	xdev_lock();
	for(i = 0; i < DIR_MAX; i++) if(!xd[i]) break;
	struct mgz_xdir *q = (i < DIR_MAX) ? (struct mgz_xdir *) calloc(1, sizeof(*q)) : NULL;
	FRESULT r = q ? f_opendir(&q->d, nm) : FR_NOT_ENOUGH_CORE;
	if(r != FR_OK) { free(q); xdev_unlock(); *err = xerr(r); return -1; }
	xd[i] = q; *out = q;
	xdev_unlock();
	return 0;
}
int mgz_exfat_isdir(void *p) { int i; for(i = 0; i < DIR_MAX; i++) if(p && xd[i] == p) return 1; return 0; }
int mgz_exfat_readdir(struct mgz_xdir *q, char *name, int len, int *isdir) /* 1 : one, 0 : the end */
{
	FILINFO fi;
	xdev_lock();
	FRESULT r = f_readdir(&q->d, &fi);
	xdev_unlock();
	if(r != FR_OK || fi.fname[0] == 0) return 0;
	snprintf(name, len, "%s", fi.fname);
	*isdir = (fi.fattrib & AM_DIR) != 0;
	return 1;
}
void mgz_exfat_rewind(struct mgz_xdir *q) { xdev_lock(); f_readdir(&q->d, NULL); xdev_unlock(); }
void mgz_exfat_closedir(struct mgz_xdir *q)
{
	int i;
	xdev_lock();
	for(i = 0; i < DIR_MAX; i++) if(xd[i] == q) xd[i] = NULL;
	f_closedir(&q->d);
	xdev_unlock();
	free(q);
}

/* the drive this path is on : 0 mounted, else what failed (1 the device, 2 no exFAT / FAT there) ; -1 : not an exFAT path */
int mgz_exfat_mount(const char *path)
{
	const char *r;
	int n = xpath(path, &r);
	if(n < 0) return -1;
	if(x_ready) return n == x_num ? 0 : 1;
	unsigned ss = 0;
	if(xdev_open(n, &ss) != 0 || ss < 512 || ss > 4096) return 1;
	x_ss = ss;
	if(f_mount(&xfs, "0:", 1) != FR_OK) { x_ss = 0; return 2; }
	x_num = n; x_ready = 1;
	return 0;
}
