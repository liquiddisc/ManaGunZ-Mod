#ifndef MGZ_EXFAT_H
#define MGZ_EXFAT_H
#include <stddef.h>
struct stat; struct mgz_xdir;
int mgz_exfat_mount(const char *path);
int mgz_exfat_is(const char *path);
int mgz_exfat_fd(int fd);
int mgz_exfat_open(const char *path, int flags, int *err);
int mgz_exfat_close(int fd, int *err);
long long mgz_exfat_read(int fd, void *ptr, size_t len, int *err);
long long mgz_exfat_lseek(int fd, long long off, int dir, int *err);
int mgz_exfat_fstat(int fd, struct stat *st, int *err);
int mgz_exfat_stat(const char *path, struct stat *st, int *err);
int mgz_exfat_opendir(const char *path, struct mgz_xdir **out, int *err);
int mgz_exfat_isdir(void *p);
int mgz_exfat_readdir(struct mgz_xdir *q, char *name, int len, int *isdir);
void mgz_exfat_rewind(struct mgz_xdir *q);
void mgz_exfat_closedir(struct mgz_xdir *q);
#endif
