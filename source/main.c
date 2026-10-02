#include <sys/file.h>
#include <stdio.h>
#include <string.h>
#include <ppu-lv2.h>
#include <lv2/process.h>
#include <sys/process.h>

int main()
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

	if((fp = fopen("/dev_hdd0/vsh/pushlist/game.dat", "r"))!=NULL) {
		fread(launcher_id, 9, 1, fp);
		fclose(fp);
	}
	launcher_id[9]=0;
	
	sprintf(self_path, "/dev_hdd0/game/%s/USRDIR/ManaGunZ.self", launcher_id);

	// an XMB shortcut made by ManaGunZ : no ManaGunZ.self of its own, mgz_home.txt names
	// the ManaGunZ to start (it mounts the game in the shortcut's AutoMount)
	if((fp = fopen(self_path, "rb")) != NULL) fclose(fp);
	else {
		char home_path[64], home[10] = {0};
		sprintf(home_path, "/dev_hdd0/game/%s/USRDIR/mgz_home.txt", launcher_id);
		if((fp = fopen(home_path, "r")) != NULL) {
			fread(home, 9, 1, fp);
			fclose(fp);
			home[9] = 0;
			sprintf(self_path, "/dev_hdd0/game/%s/USRDIR/ManaGunZ.self", home);
		}
	}

	sysProcessExitSpawn2(self_path, NULL, NULL, NULL, 0, 1001, SYS_PROCESS_SPAWN_STACK_SIZE_1M);
	
	return 0;

}