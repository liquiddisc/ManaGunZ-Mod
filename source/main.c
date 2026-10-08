#include <sys/file.h>
#include <stdio.h>
#include <string.h>
#include <ppu-lv2.h>
#include <lv2/process.h>
#include <sys/process.h>

int main(int argc, char *argv[])
{

#ifdef FILEMANAGER
	sysProcessExitSpawn2("/dev_hdd0/game/FILEMANAG/USRDIR/FileManager.self", NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);
	return 0;
#endif
#ifdef RPCS3
	sysProcessExitSpawn2("/dev_hdd0/game/MANAGUNZ0/USRDIR/ManaGunZ.self", NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);
	return 0;
#endif

	FILE* fp;
	char self_path[50];
	char launcher_id[10]={0};

	// its own folder : from the path it was started with (/dev_hdd0/game/<ID>/USRDIR/EBOOT.BIN).
	// game.dat (the XMB's last game) only when there's none : a shortcut started ManaGunZ's
	// game list instead of its game when game.dat still named ManaGunZ.
	// a PSP game picked in webMAN's Games folder : webMAN wrote "<ManaGunZ's ID>\n<game>" there and
	// started ManaGunZ through /app_home (its path doesn't name the folder)
	int psp_request = 0;
	if(argc > 0 && argv && argv[0] && strncmp(argv[0], "/dev_hdd0/game/", 15) == 0 && strlen(argv[0]) > 24 && argv[0][24] == '/') {
		strncpy(launcher_id, argv[0] + 15, 9);
	} else
	if((fp = fopen("/dev_hdd0/tmp/mgz_psp_mount.txt", "r"))!=NULL) {
		fread(launcher_id, 9, 1, fp);
		fclose(fp);
		psp_request = 1;
	} else
	if((fp = fopen("/dev_hdd0/vsh/pushlist/game.dat", "r"))!=NULL) {
		fread(launcher_id, 9, 1, fp);
		fclose(fp);
	}
	launcher_id[9]=0;

	sprintf(self_path, "/dev_hdd0/game/%s/USRDIR/ManaGunZ.self", launcher_id);

	// an XMB shortcut made by ManaGunZ : no ManaGunZ.self of its own, mgz_home.txt names
	// the ManaGunZ to start, which is told the shortcut's ID (it mounts the game in its AutoMount)
	char *args[2] = {NULL, NULL};
	if(psp_request) args[0] = launcher_id; // ManaGunZ's own ID (it'd read game.dat else)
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
		}
	}

	sysProcessExitSpawn2(self_path, args[0] ? (const char **) args : NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);

	return 0;

}
