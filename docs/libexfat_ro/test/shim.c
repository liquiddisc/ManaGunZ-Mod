#define _GNU_SOURCE
#include <stdio.h>
#include <unistd.h>
#include <fcntl.h>
#include <pthread.h>
#include <stdlib.h>
static int fd=-1; static unsigned ss=512; static pthread_mutex_t m=PTHREAD_MUTEX_INITIALIZER; long nread; int fail_after=-1;
int xdev_open(int n,unsigned*s){(void)n; char*e=getenv("XSS"); if(e)ss=atoi(e); fd=open(getenv("XIMG"),O_RDWR); *s=ss; return fd<0;}
int xdev_read(unsigned char*b,unsigned long long sec,unsigned c){ if(((size_t)b)&127){puts("UNALIGNED");exit(3);} nread++; if(fail_after>=0&&fail_after--==0){fail_after=0;return 1;} return pread(fd,b,(size_t)c*ss,sec*ss)!=(ssize_t)((size_t)c*ss);}
void xdev_lock(void){pthread_mutex_lock(&m);} void xdev_unlock(void){pthread_mutex_unlock(&m);}
#if !FF_FS_READONLY
#include "../ff.h"
#include "../diskio.h"
DRESULT xdev_write(const BYTE*b,LBA_t s,UINT n){return pwrite(fd,b,(size_t)n*ss,s*ss)==(ssize_t)((size_t)n*ss)?RES_OK:RES_ERROR;}
#endif
