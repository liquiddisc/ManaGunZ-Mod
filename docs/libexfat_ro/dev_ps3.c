/* dev_ps3.c (ManaGunZ Mod) : the drive for mgz_exfat.c : lv2's storage calls (sectors read, nothing written) and the lock */
#include <string.h>
#include <unistd.h>
#include <ppu-lv2.h>
#include <sys/mutex.h>

typedef struct { char label[0x28]; u64 sector_count; u32 sector_size; u32 unknown; u8 writable; u8 pad[64]; } devinfo_t;
static int x_fd = -1;
static unsigned x_dev_ss = 512;
static sys_mutex_t x_mtx;
static int x_mtx_ok = 0;

static s32 st_open(u64 id, int *fd) { lv2syscall4(600, id, 0, (u64) fd, 0); return_to_user_prog(s32); }
static s32 st_read(int fd, u64 sec, u64 n, void *b, u32 *got, u64 fl) { lv2syscall7(602, fd, 0, sec, n, (u64) b, (u64) got, fl); return_to_user_prog(s32); }
static s32 st_info(u64 id, devinfo_t *d) { lv2syscall2(609, id, (u64) d); return_to_user_prog(s32); }

int xdev_open(int n, unsigned *ss)
{
	static devinfo_t di __attribute__((aligned(16)));
	u64 id = (n == 130) ? 0x103000100000010ULL : (n == 129) ? 0x103000200000010ULL : (n == 128) ? 0x103000000000010ULL :
	         (n < 6) ? 0x10300000000000AULL + n : 0x10300000000001FULL + (n - 6);
	memset(&di, 0, sizeof(di));
	if(st_info(id, &di) != 0 || di.sector_size == 0) return 1;
	if(st_open(id, &x_fd) != 0) return 1;
	*ss = x_dev_ss = di.sector_size;
	return 0;
}
int xdev_read(unsigned char *b, unsigned long long sec, unsigned n)
{
	int k; u64 fl = 0;
	for(k = 0; k < 10; k++) {
		u32 got = 0;
		s32 r = st_read(x_fd, sec, n, b, &got, fl);
		if(r == 0 && got == n) return 0;
		if((u32) r == 0x80010002) { if(fl) return 1; fl = 0x22; }
		usleep(50000);
	}
	return 1;
}
void xdev_lock(void) { if(x_mtx_ok) sysMutexLock(x_mtx, 0); }
void xdev_unlock(void) { if(x_mtx_ok) sysMutexUnlock(x_mtx); }

void xdev_init(void)
{
	sys_mutex_attr_t a;
	memset(&a, 0, sizeof(a));
	a.attr_protocol = SYS_MUTEX_PROTOCOL_PRIO;
	a.attr_recursive = SYS_MUTEX_ATTR_NOT_RECURSIVE;
	a.attr_pshared = SYS_MUTEX_ATTR_NOT_PSHARED;
	a.attr_adaptive = SYS_MUTEX_ATTR_NOT_ADAPTIVE;
	strcpy(a.name, "mgzxf");
	x_mtx_ok = (sysMutexCreate(&x_mtx, &a) == 0);
}
