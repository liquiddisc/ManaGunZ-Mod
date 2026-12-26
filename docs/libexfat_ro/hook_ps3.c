/* hook_ps3.c (ManaGunZ Mod) : mgz_exfat.c in the C library's file calls (PSL1GHT's __syscalls) ; the drive itself : dev_ps3.c */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <errno.h>
#include <dirent.h>
#include <reent.h>
#include <unistd.h>
#include <fcntl.h>
#include <sys/stat.h>
#include <sys/syscalls.h>
#include "mgz_exfat.h"

void xdev_init(void);
void xdev_lock(void);
void xdev_unlock(void);

static struct __syscalls_t sv;

static int h_open(struct _reent *r, const char *p, int fl, int mode)
{
	int e = 0, k = mgz_exfat_open(p, fl, &e);
	if(k == -2) return sv.open_r(r, p, fl, mode);
	if(k < 0) r->_errno = e;
	return k;
}
static int h_close(struct _reent *r, int fd)
{
	int e = 0, k = mgz_exfat_close(fd, &e);
	if(k == -2) return sv.close_r(r, fd);
	if(k < 0) r->_errno = e;
	return k;
}
static _ssize_t h_read(struct _reent *r, int fd, void *b, size_t n)
{
	int e = 0; long long k = mgz_exfat_read(fd, b, n, &e);
	if(k == -2) return sv.read_r(r, fd, b, n);
	if(k < 0) r->_errno = e;
	return (_ssize_t) k;
}
static _ssize_t h_write(struct _reent *r, int fd, const void *b, size_t n)
{
	if(mgz_exfat_fd(fd)) { r->_errno = EBADF; return -1; }
	return sv.write_r(r, fd, b, n);
}
static _off_t h_lseek(struct _reent *r, int fd, _off_t o, int d)
{
	int e = 0; long long k = mgz_exfat_lseek(fd, o, d, &e);
	if(k == -2) return sv.lseek_r(r, fd, o, d);
	if(k < 0) r->_errno = e;
	return (_off_t) k;
}
static _off64_t h_lseek64(struct _reent *r, int fd, _off64_t o, int d)
{
	int e = 0; long long k = mgz_exfat_lseek(fd, o, d, &e);
	if(k == -2) return sv.lseek64_r(r, fd, o, d);
	if(k < 0) r->_errno = e;
	return (_off64_t) k;
}
static int h_fstat(struct _reent *r, int fd, struct stat *st)
{
	int e = 0, k = mgz_exfat_fstat(fd, st, &e);
	if(k == -2) return sv.fstat_r(r, fd, st);
	if(k < 0) r->_errno = e;
	return k;
}
static int h_fstat64(struct _reent *r, int fd, struct stat *st)
{
	int e = 0, k = mgz_exfat_fstat(fd, st, &e);
	if(k == -2) return sv.fstat64_r(r, fd, st);
	if(k < 0) r->_errno = e;
	return k;
}
static int h_stat(struct _reent *r, const char *p, struct stat *st)
{
	int e = 0, k = mgz_exfat_stat(p, st, &e);
	if(k == -2) return sv.stat_r(r, p, st);
	if(k < 0) r->_errno = e;
	return k;
}
static int h_stat64(struct _reent *r, const char *p, struct stat *st)
{
	int e = 0, k = mgz_exfat_stat(p, st, &e);
	if(k == -2) return sv.stat64_r(r, p, st);
	if(k < 0) r->_errno = e;
	return k;
}
/* read only : what would change the drive is refused */
static int h_unlink(struct _reent *r, const char *p) { if(mgz_exfat_is(p)) { r->_errno = EROFS; return -1; } return sv.unlink_r(r, p); }
static int h_rename(struct _reent *r, const char *a, const char *b) { if(mgz_exfat_is(a) || mgz_exfat_is(b)) { r->_errno = EROFS; return -1; } return sv.rename_r(r, a, b); }
static int h_mkdir(struct _reent *r, const char *p, mode_t m) { if(mgz_exfat_is(p)) { r->_errno = EROFS; return -1; } return sv.mkdir_r(r, p, m); }
static int h_rmdir(struct _reent *r, const char *p) { if(mgz_exfat_is(p)) { r->_errno = EROFS; return -1; } return sv.rmdir_r(r, p); }

/* a folder : the program's DIR is the start of our own block */
typedef struct { DIR d; struct dirent e; struct mgz_xdir *x; } xdir_t;
#define XD_MAX 8
static xdir_t *hd[XD_MAX];
static int hd_i(DIR *d) { int i; for(i = 0; i < XD_MAX; i++) if(d && (DIR *) hd[i] == d) return i; return -1; }
static DIR *h_opendir(struct _reent *r, const char *p)
{
	struct mgz_xdir *x = NULL;
	int e = 0, i, k = mgz_exfat_opendir(p, &x, &e);
	if(k == -2) return sv.opendir_r(r, p);
	if(k < 0) { r->_errno = e; return NULL; }
	xdir_t *q = (xdir_t *) calloc(1, sizeof(xdir_t));
	xdev_lock();
	for(i = 0; i < XD_MAX; i++) if(!hd[i]) break;
	if(q && i < XD_MAX) hd[i] = q;
	xdev_unlock();
	if(!q || i == XD_MAX) { free(q); mgz_exfat_closedir(x); r->_errno = ENOMEM; return NULL; }
	q->x = x;
	return (DIR *) q;
}
static int h_closedir(struct _reent *r, DIR *d)
{
	int i = hd_i(d);
	if(i < 0) return sv.closedir_r(r, d);
	xdir_t *q = hd[i];
	hd[i] = NULL;
	mgz_exfat_closedir(q->x);
	free(q);
	return 0;
}
static int one(xdir_t *q, struct dirent *e)
{
	int dir = 0;
	memset(e, 0, sizeof(*e));
	if(!mgz_exfat_readdir(q->x, e->d_name, sizeof(e->d_name), &dir)) return 0;
	e->d_type = dir ? DT_DIR : DT_REG;
	e->d_namlen = strlen(e->d_name);
	e->d_reclen = sizeof(*e);
	return 1;
}
static struct dirent *h_readdir(struct _reent *r, DIR *d)
{
	int i = hd_i(d);
	if(i < 0) return sv.readdir_r(r, d);
	return one(hd[i], &hd[i]->e) ? &hd[i]->e : NULL;
}
static int h_readdir_r(struct _reent *r, DIR *d, struct dirent *e, struct dirent **res)
{
	int i = hd_i(d);
	if(i < 0) return sv.readdir_r_r(r, d, e, res);
	*res = one(hd[i], e) ? e : NULL;
	return 0;
}
static void h_rewinddir(struct _reent *r, DIR *d)
{
	int i = hd_i(d);
	if(i < 0) { if(sv.rewinddir_r) sv.rewinddir_r(r, d); return; }
	mgz_exfat_rewind(hd[i]->x);
}

/* the program's start, with the game's path : -1 not on an exFAT drive (nothing changed), 0 read from there now, 1 no such drive, 2 not exFAT */
int mgz_exfat_init(const char *path)
{
	static int done = 0;
	if(!mgz_exfat_is(path)) return -1;
	if(!done) {
		xdev_init();
	}
	int r = mgz_exfat_mount(path);
	if(r != 0 || done) return r;
	done = 1;
	sv = __syscalls;
	__syscalls.open_r = h_open;       __syscalls.close_r = h_close;
	__syscalls.read_r = h_read;       __syscalls.write_r = h_write;
	__syscalls.lseek_r = h_lseek;     if(sv.lseek64_r) __syscalls.lseek64_r = h_lseek64;
	__syscalls.fstat_r = h_fstat;     if(sv.fstat64_r) __syscalls.fstat64_r = h_fstat64;
	__syscalls.stat_r = h_stat;       if(sv.stat64_r) __syscalls.stat64_r = h_stat64;
	if(sv.unlink_r) __syscalls.unlink_r = h_unlink;
	if(sv.rename_r) __syscalls.rename_r = h_rename;
	if(sv.mkdir_r) __syscalls.mkdir_r = h_mkdir;
	if(sv.rmdir_r) __syscalls.rmdir_r = h_rmdir;
	__syscalls.opendir_r = h_opendir; __syscalls.closedir_r = h_closedir;
	__syscalls.readdir_r = h_readdir; if(sv.readdir_r_r) __syscalls.readdir_r_r = h_readdir_r;
	__syscalls.rewinddir_r = h_rewinddir;
	return 0;
}
