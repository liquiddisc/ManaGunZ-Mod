#include <sys/file.h>
#include <stdio.h>
#include <string.h>
#include <ppu-lv2.h>
#include <lv2/process.h>
#include <sys/process.h>
#include <lv2/sysfs.h>
// how far a launch got, written with lv2's own calls (nothing of ManaGunZ's in between) :
// /dev_hdd0/tmp/mgz_boot.txt, a line per step (a black screen at launch : the last line says where)
static void boot_mark(const char *who, const char *what)
{
	s32 fd;
	u64 w;
	char line[300];
	int n = snprintf(line, sizeof(line), "%s : %s\n", who, what);
	if(sysLv2FsOpen("/dev_hdd0/tmp/mgz_boot.txt", SYS_O_WRONLY | SYS_O_CREAT | SYS_O_APPEND, &fd, 0666, NULL, 0) == 0) {
		sysLv2FsWrite(fd, line, n, &w);
		sysLv2FsClose(fd);
	}
}


// TITLE_ID of a PARAM.SFO (little endian) : 0 when found
static int sfo_title_id(const char *sfo, char *id)
{
	unsigned char b[4096];
	FILE *fp = fopen(sfo, "rb");
	if(fp == NULL) return -1;
	int n = (int) fread(b, 1, sizeof(b), fp);
	fclose(fp);
	if(n < 0x14 || memcmp(b, "\0PSF", 4) != 0) return -1;
	unsigned int keys = b[8] | (b[9] << 8) | (b[10] << 16) | (b[11] << 24);
	unsigned int data = b[12] | (b[13] << 8) | (b[14] << 16) | (b[15] << 24);
	unsigned int cnt = b[16] | (b[17] << 8) | (b[18] << 16) | (b[19] << 24);
	unsigned int i;
	for(i = 0; i < cnt && 0x14 + i * 16 + 16 <= (unsigned int) n; i++) {
		unsigned char *e = b + 0x14 + i * 16;
		unsigned int k = keys + (e[0] | (e[1] << 8));
		unsigned int d = data + (e[12] | (e[13] << 8) | (e[14] << 16) | (e[15] << 24));
		if(k + 9 > (unsigned int) n || d + 9 > (unsigned int) n) continue;
		if(strcmp((char *) b + k, "TITLE_ID") == 0) {
			memcpy(id, b + d, 9);
			id[9] = 0;
			return 0;
		}
	}
	return -1;
}

int main(int argc, char *argv[])
{

#ifdef FILEMANAGER
	sysProcessExitSpawn2("/dev_hdd0/game/FILEMANAG/USRDIR/FileManager.self", NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);
	return 0;
#endif
#ifdef RPCS3
	sysProcessExitSpawn2("/dev_hdd0/game/MANAGUNZM/USRDIR/ManaGunZ.self", NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);
	return 0;
#endif

	FILE* fp;
	char self_path[50];
	char launcher_id[10]={0};

	// its own folder : from the path it was started with (/dev_hdd0/game/<ID>/USRDIR/EBOOT.BIN).
	// game.dat (the XMB's last game) only when there's none : a shortcut started ManaGunZ's
	// game list instead of its game when game.dat still named ManaGunZ.
	// a PSP game picked in webMAN's Games folder : webMAN mounted it and started ManaGunZ through
	// /app_home (/play.ps3?<ID>) : its path doesn't name the folder, /app_home/PARAM.SFO does
	// (game.dat named the PSP launcher played last : ManaGunZ wasn't found, nothing ran). ManaGunZ
	// is told ("mgz_app_home") : it mounts webMAN's last game its way.
	int psp_request = 0, app_home = 0;
	if(argc > 0 && argv && argv[0] && strncmp(argv[0], "/dev_hdd0/game/", 15) == 0 && strlen(argv[0]) > 24 && argv[0][24] == '/') {
		strncpy(launcher_id, argv[0] + 15, 9);
	} else
	if((fp = fopen("/dev_hdd0/tmp/mgz_psp_mount.txt", "r"))!=NULL) {
		fread(launcher_id, 9, 1, fp);
		fclose(fp);
		psp_request = 1;
	} else
	if(sfo_title_id("/app_home/PARAM.SFO", launcher_id) == 0) {
		app_home = 1;
	} else
	if((fp = fopen("/dev_hdd0/vsh/pushlist/game.dat", "r"))!=NULL) {
		fread(launcher_id, 9, 1, fp);
		fclose(fp);
	}
	launcher_id[9]=0;

	sprintf(self_path, "/dev_hdd0/game/%s/USRDIR/ManaGunZ.self", launcher_id);

	// an XMB shortcut made by ManaGunZ : no ManaGunZ.self of its own, mgz_home.txt names
	// the ManaGunZ to start, which is told the shortcut's ID (it mounts the game in its AutoMount)
	char *args[3] = {NULL, NULL, NULL};
	if(psp_request || app_home) args[0] = launcher_id; // ManaGunZ's own ID (it'd read game.dat else)
	if(app_home) args[1] = "mgz_app_home";
	if((fp = fopen(self_path, "rb")) != NULL) fclose(fp);
	else {
		char home_path[64], home[10] = {0};
		sprintf(home_path, "/dev_hdd0/game/%s/USRDIR/mgz_home.txt", launcher_id);
		if((fp = fopen(home_path, "r")) != NULL) {
			fread(home, 9, 1, fp);
			fclose(fp);
			home[9] = 0;
			sprintf(self_path, "/dev_hdd0/game/%s/USRDIR/ManaGunZ.self", home);
			args[0] = launcher_id;
			args[1] = NULL;
		}
	}

	{
		char m[256];
		snprintf(m, sizeof(m), "id %s app_home %d psp %d -> %s %s", launcher_id, app_home, psp_request, self_path, args[0] ? args[0] : "");
		boot_mark("loader", m);
	}
	sysProcessExitSpawn2(self_path, args[0] ? (const char **) args : NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);
	boot_mark("loader", "the spawn came back : ManaGunZ.self didn't start");

	return 0;

}
