
/* 
    (c) 2013 Estwald <www.elotrolado.net>

    "ps3_io.c" is free software: you can redistribute it and/or modify
    it under the terms of the GNU General Public License as published by
    the Free Software Foundation, either version 3 of the License, or
    (at your option) any later version.

    "ps3_io.c" is distributed in the hope that it will be useful,
    but WITHOUT ANY WARRANTY; without even the implied warranty of
    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
    GNU General Public License for more details.

    You should have received a copy of the GNU General Public License
    along with HMANAGER4.  If not, see <http://www.gnu.org/licenses/>.

*/

#if defined(PS3_GEKKO)

#include "ntfs.h"
#include "iosupport.h"
#include "storage.h"
#include <malloc.h>

#include <sys/file.h>

#define FS_S_IFMT 0170000
#define UMASK(mode)		((mode)&~g_umask)
extern mode_t g_umask;

struct passwd * getpwnam(const char *name) { return 0; }
struct passwd * getpwuid(uid_t uid) { return 0; }
struct group	*getgrnam (const char * x)  { return 0; }
struct group	*getgrgid (gid_t x){ return 0; }
uid_t getuid(void) { return 0; }
gid_t getgid () { return -1; }

s32 lv2error(s32 error);

const devoptab_t *devoptab_list[33]={
    NULL, 
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL, 
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL, 
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL, 
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL,
    NULL
};


static int dev_fd[16] = {-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1};
static int dev_sectsize[16] = {512, 512, 512, 512, 512, 512, 512, 512, 512, 512, 512, 512, 512, 512, 512, 512};

// The 16 slots (usb000..usb015 below) and the PS3's USB storage ports (0..127 : 0-5 the console's own,
// 6 and up a hub's, and the number grows each time a drive comes back). The slots were the ports 0-7 :
// a drive on port 8 or more was never mounted (with 3 drives plugged in, only 1 showed ; some drives
// never showed). PS3_NTFS_ScanPorts gives the slots to the ports that have a drive.
#define PS3_USB_PORT_ID(n) (((n) < 6) ? (0x010300000000000AULL + (n)) : (0x010300000000001FULL + ((n) - 6)))
static int slot_port[16] = {0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15};

// the slot's port (what Cobra and dev_usbNNN number the drive with)
int PS3_NTFS_SlotPort(int fd)
{
    if(fd < 0 || fd > 15) return -1;
    return slot_port[fd];
}

bool PS3_NTFS_Shutdown(int fd);

// the ports with a drive, to the slots : a drive keeps its slot, the others go to the free slots
// (the drives must be unmounted : a slot given to another drive is closed first)
void PS3_NTFS_ScanPorts(void)
{
    int present[128], np = 0, port, fd, k;
    device_info_t info;

    for(port = 0; port < 128 && np < 128; port++) {
        info.unknown03 = 0x12345678; // hack for Iris Manager Disc Less
        if(sys_storage_get_device_info(PS3_USB_PORT_ID(port), &info) == 0) present[np++] = port;
    }

    int new_port[16], used[128];
    for(k = 0; k < 128; k++) used[k] = 0;
    // a drive already in a slot keeps it
    for(fd = 0; fd < 16; fd++) {
        new_port[fd] = -1;
        for(k = 0; k < np; k++) if(present[k] == slot_port[fd] && !used[k]) { new_port[fd] = present[k]; used[k] = 1; break; }
    }
    // the other drives : the free slots
    for(fd = 0; fd < 16; fd++) {
        if(new_port[fd] >= 0) continue;
        for(k = 0; k < np; k++) if(!used[k]) { new_port[fd] = present[k]; used[k] = 1; break; }
    }
    // a free slot left : a port no other slot has (as before : nothing there)
    for(fd = 0; fd < 16; fd++) {
        if(new_port[fd] >= 0) continue;
        for(port = 0; port < 128; port++) {
            int taken = 0;
            for(k = 0; k < 16; k++) if(new_port[k] == port) taken = 1;
            if(!taken) { new_port[fd] = port; break; }
        }
    }
    for(fd = 0; fd < 16; fd++) {
        if(new_port[fd] != slot_port[fd]) { PS3_NTFS_Shutdown(fd); slot_port[fd] = new_port[fd]; }
    }
}

bool PS3_NTFS_Startup(u64 id, int fd)
{
    int rr;
    
	static device_info_t disc_info;

    if(fd < 0 || fd > 15) return false;
   
    disc_info.unknown03 = 0x12345678; // hack for Iris Manager Disc Less
    disc_info.sector_size = 0;
    rr=sys_storage_get_device_info(id, &disc_info);
    if(rr != 0)  {dev_sectsize[fd] = 512; return false;}

    dev_sectsize[fd]  = disc_info.sector_size;

    if(dev_fd[fd] >= 0) return true;

    if(sys_storage_open(id, &dev_fd[fd])<0) {dev_fd[fd] = -1; return false;}

    dev_sectsize[fd] = disc_info.sector_size;

	return true; // ok
	
}

bool PS3_NTFS_Shutdown(int fd)
{
    if(fd < 0 || fd > 15) return false;

    if(dev_fd[fd] < 0) return false;

    sys_storage_close(dev_fd[fd]);
    
    dev_fd[fd] = -1;
   
	return true;
}

bool PS3_NTFS_ShutdownA(int fd)
{
    if(fd < 0 || fd > 15) return false;
    
    return true;
}

bool PS3_NTFS_ReadSectors(int fd, sec_t sector, sec_t numSectors, void* buffer)
{
    int flag = ((int) (s64) buffer) & 31;

    if(dev_fd[fd] < 0 || !buffer) return false;

    void *my_buff;
    
    if(flag) my_buff = memalign(16, dev_sectsize[fd] * numSectors); else my_buff = buffer;

    uint32_t sectors_read;

    if(!my_buff) return false;

    int n;
    int r;

    for(n = 0; n < 8; n++) {

        r = sys_storage_read(dev_fd[fd], (uint32_t) sector, (uint32_t) numSectors, 
            (uint8_t *) my_buff, &sectors_read); 

        if(r == 0x80010002) {PS3_NTFS_Shutdown(fd);}

        if(r == 0) break;
        usleep(62500);
    }

    if(flag) {
       if(r>=0) memcpy(buffer, my_buff, dev_sectsize[fd] * numSectors);

        free(my_buff);
    }

    if(r < 0) return false;

    if(sectors_read != numSectors) return false;

    return true;
		
}

bool PS3_NTFS_WriteSectors(int fd, sec_t sector, sec_t numSectors,const void* buffer)
{

    int flag = ((int) (s64) buffer) & 31;

    if(dev_fd[fd] < 0  || !buffer) return false;

    void *my_buff;
    
    if(flag) my_buff = memalign(32, dev_sectsize[fd] * numSectors); else my_buff = (void *) buffer;

    uint32_t sectors_read;

    if(!my_buff) return false;
    
    if(flag) memcpy(my_buff, buffer, dev_sectsize[fd] * numSectors);

    int n;
    int r;

    for(n = 0; n < 8; n++) {

        r = sys_storage_write(dev_fd[fd], (uint32_t) sector, (uint32_t) numSectors, 
        (uint8_t *) my_buff, &sectors_read);

        if(r == 0x80010002) {PS3_NTFS_Shutdown(fd); break;}
        if(r == 0) break;
        usleep(62500);
    }


    if(flag) free(my_buff);

    if(r < 0) return false;

    if(sectors_read != numSectors) return false;

    return true;
		
}

bool PS3_NTFS_ClearStatus()
{
	return true;
}
 
// (PS3_NTFS_IsInserted1..8 : the real check, sys_storage_get_device_info on the slot's port ; they called
// a stub that always said yes)

bool PS3_NTFS_IsInserted(int fd)
{
    int r;
    u64 id;
    device_info_t disc_info;

    if(fd < 0 || fd > 15) return false;

    id = PS3_USB_PORT_ID(slot_port[fd]);
    
    disc_info.unknown03 = 0x12345678; // hack for Iris Manager Disc Less
    r=sys_storage_get_device_info(id, &disc_info);
    
    if(r < 0) {
        if(r == 0x80010002) {PS3_NTFS_Shutdown(fd);}
        return false;
    }

	return true;
}

bool PS3_NTFS_Startup1()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[0]), 0);
}

bool PS3_NTFS_Startup2()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[1]), 1);
}

bool PS3_NTFS_Startup3()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[2]), 2);
}

bool PS3_NTFS_Startup4()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[3]), 3);
}

bool PS3_NTFS_Startup5()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[4]), 4);
}

bool PS3_NTFS_Startup6()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[5]), 5);
}

bool PS3_NTFS_Startup7()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[6]), 6);
}

bool PS3_NTFS_Startup8()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[7]), 7);
}

bool PS3_NTFS_IsInserted1()
{
	return PS3_NTFS_IsInserted(0);
}

bool PS3_NTFS_IsInserted2()
{
	return PS3_NTFS_IsInserted(1);
}

bool PS3_NTFS_IsInserted3()
{
	return PS3_NTFS_IsInserted(2);
}

bool PS3_NTFS_IsInserted4()
{
	return PS3_NTFS_IsInserted(3);
}

bool PS3_NTFS_IsInserted5()
{
	return PS3_NTFS_IsInserted(4);
}

bool PS3_NTFS_IsInserted6()
{
	return PS3_NTFS_IsInserted(5);
}

bool PS3_NTFS_IsInserted7()
{
	return PS3_NTFS_IsInserted(6);
}

bool PS3_NTFS_IsInserted8()
{
	return PS3_NTFS_IsInserted(7);
}

bool PS3_NTFS_Shutdown1()
{
    return PS3_NTFS_ShutdownA(0);
}

bool PS3_NTFS_Shutdown2()
{
    return PS3_NTFS_ShutdownA(1);
}

bool PS3_NTFS_Shutdown3()
{
    return PS3_NTFS_ShutdownA(2);
}

bool PS3_NTFS_Shutdown4()
{
    return PS3_NTFS_ShutdownA(3);
}

bool PS3_NTFS_Shutdown5()
{
    return PS3_NTFS_ShutdownA(4);
}

bool PS3_NTFS_Shutdown6()
{
    return PS3_NTFS_ShutdownA(5);
}

bool PS3_NTFS_Shutdown7()
{
    return PS3_NTFS_ShutdownA(6);
}

bool PS3_NTFS_Shutdown8()
{
    return PS3_NTFS_ShutdownA(7);
}

bool PS3_NTFS_ReadSectors1(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(0, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors2(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(1, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors3(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(2, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors4(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(3, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors5(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(4, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors6(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(5, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors7(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(6, sector, numSectors, buffer);
}

bool PS3_NTFS_ReadSectors8(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(7, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors1(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(0, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors2(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(1, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors3(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(2, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors4(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(3, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors5(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(4, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors6(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(5, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors7(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(6, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors8(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(7, sector, numSectors, buffer);
}

// (slots 9-16 : their tags '8', '9', 'A'..'F')

bool PS3_NTFS_Startup9()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[8]), 8);
}

bool PS3_NTFS_IsInserted9()
{
	return PS3_NTFS_IsInserted(8);
}

bool PS3_NTFS_Shutdown9()
{
    return PS3_NTFS_ShutdownA(8);
}

bool PS3_NTFS_ReadSectors9(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(8, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors9(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(8, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup10()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[9]), 9);
}

bool PS3_NTFS_IsInserted10()
{
	return PS3_NTFS_IsInserted(9);
}

bool PS3_NTFS_Shutdown10()
{
    return PS3_NTFS_ShutdownA(9);
}

bool PS3_NTFS_ReadSectors10(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(9, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors10(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(9, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup11()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[10]), 10);
}

bool PS3_NTFS_IsInserted11()
{
	return PS3_NTFS_IsInserted(10);
}

bool PS3_NTFS_Shutdown11()
{
    return PS3_NTFS_ShutdownA(10);
}

bool PS3_NTFS_ReadSectors11(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(10, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors11(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(10, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup12()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[11]), 11);
}

bool PS3_NTFS_IsInserted12()
{
	return PS3_NTFS_IsInserted(11);
}

bool PS3_NTFS_Shutdown12()
{
    return PS3_NTFS_ShutdownA(11);
}

bool PS3_NTFS_ReadSectors12(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(11, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors12(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(11, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup13()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[12]), 12);
}

bool PS3_NTFS_IsInserted13()
{
	return PS3_NTFS_IsInserted(12);
}

bool PS3_NTFS_Shutdown13()
{
    return PS3_NTFS_ShutdownA(12);
}

bool PS3_NTFS_ReadSectors13(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(12, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors13(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(12, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup14()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[13]), 13);
}

bool PS3_NTFS_IsInserted14()
{
	return PS3_NTFS_IsInserted(13);
}

bool PS3_NTFS_Shutdown14()
{
    return PS3_NTFS_ShutdownA(13);
}

bool PS3_NTFS_ReadSectors14(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(13, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors14(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(13, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup15()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[14]), 14);
}

bool PS3_NTFS_IsInserted15()
{
	return PS3_NTFS_IsInserted(14);
}

bool PS3_NTFS_Shutdown15()
{
    return PS3_NTFS_ShutdownA(14);
}

bool PS3_NTFS_ReadSectors15(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(14, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors15(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(14, sector, numSectors, buffer);
}

bool PS3_NTFS_Startup16()
{
    return PS3_NTFS_Startup(PS3_USB_PORT_ID(slot_port[15]), 15);
}

bool PS3_NTFS_IsInserted16()
{
	return PS3_NTFS_IsInserted(15);
}

bool PS3_NTFS_Shutdown16()
{
    return PS3_NTFS_ShutdownA(15);
}

bool PS3_NTFS_ReadSectors16(sec_t sector, sec_t numSectors, void* buffer)
{
    return PS3_NTFS_ReadSectors(15, sector, numSectors, buffer);
}

bool PS3_NTFS_WriteSectors16(sec_t sector, sec_t numSectors,const void* buffer)
{
    return PS3_NTFS_WriteSectors(15, sector, numSectors, buffer);
}

#define DEVICE_TYPE_NTFS1 (('U'<<24)|('S'<<16)|('B'<<8)|'0')
#define DEVICE_TYPE_NTFS2 (('U'<<24)|('S'<<16)|('B'<<8)|'1')
#define DEVICE_TYPE_NTFS3 (('U'<<24)|('S'<<16)|('B'<<8)|'2')
#define DEVICE_TYPE_NTFS4 (('U'<<24)|('S'<<16)|('B'<<8)|'3')
#define DEVICE_TYPE_NTFS5 (('U'<<24)|('S'<<16)|('B'<<8)|'4')
#define DEVICE_TYPE_NTFS6 (('U'<<24)|('S'<<16)|('B'<<8)|'5')
#define DEVICE_TYPE_NTFS7 (('U'<<24)|('S'<<16)|('B'<<8)|'6')
#define DEVICE_TYPE_NTFS8 (('U'<<24)|('S'<<16)|('B'<<8)|'7')
#define DEVICE_TYPE_NTFS9 (('U'<<24)|('S'<<16)|('B'<<8)|'8')
#define DEVICE_TYPE_NTFS10 (('U'<<24)|('S'<<16)|('B'<<8)|'9')
#define DEVICE_TYPE_NTFS11 (('U'<<24)|('S'<<16)|('B'<<8)|'A')
#define DEVICE_TYPE_NTFS12 (('U'<<24)|('S'<<16)|('B'<<8)|'B')
#define DEVICE_TYPE_NTFS13 (('U'<<24)|('S'<<16)|('B'<<8)|'C')
#define DEVICE_TYPE_NTFS14 (('U'<<24)|('S'<<16)|('B'<<8)|'D')
#define DEVICE_TYPE_NTFS15 (('U'<<24)|('S'<<16)|('B'<<8)|'E')
#define DEVICE_TYPE_NTFS16 (('U'<<24)|('S'<<16)|('B'<<8)|'F')


const DISC_INTERFACE __io_ntfs_usb000 = {
    DEVICE_TYPE_NTFS1,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup1,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted1,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors1,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors1,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown1
};

const DISC_INTERFACE __io_ntfs_usb001 = {
    DEVICE_TYPE_NTFS2,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup2,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted2,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors2,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors2,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown2
};

const DISC_INTERFACE __io_ntfs_usb002 = {
    DEVICE_TYPE_NTFS3,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup3,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted3,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors3,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors3,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown3
};

const DISC_INTERFACE __io_ntfs_usb003 = {
    DEVICE_TYPE_NTFS4,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup4,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted4,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors4,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors4,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown4
};

const DISC_INTERFACE __io_ntfs_usb004 = {
    DEVICE_TYPE_NTFS5,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup5,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted5,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors5,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors5,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown5
};

const DISC_INTERFACE __io_ntfs_usb005 = {
    DEVICE_TYPE_NTFS6,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup6,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted6,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors6,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors6,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown6
};

const DISC_INTERFACE __io_ntfs_usb006 = {
    DEVICE_TYPE_NTFS7,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup7,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted7,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors7,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors7,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown7
};
 
const DISC_INTERFACE __io_ntfs_usb007 = {
    DEVICE_TYPE_NTFS8,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup8,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted8,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors8,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors8,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown8
};

const DISC_INTERFACE __io_ntfs_usb008 = {
    DEVICE_TYPE_NTFS9,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup9,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted9,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors9,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors9,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown9
};

const DISC_INTERFACE __io_ntfs_usb009 = {
    DEVICE_TYPE_NTFS10,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup10,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted10,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors10,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors10,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown10
};

const DISC_INTERFACE __io_ntfs_usb010 = {
    DEVICE_TYPE_NTFS11,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup11,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted11,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors11,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors11,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown11
};

const DISC_INTERFACE __io_ntfs_usb011 = {
    DEVICE_TYPE_NTFS12,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup12,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted12,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors12,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors12,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown12
};

const DISC_INTERFACE __io_ntfs_usb012 = {
    DEVICE_TYPE_NTFS13,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup13,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted13,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors13,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors13,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown13
};

const DISC_INTERFACE __io_ntfs_usb013 = {
    DEVICE_TYPE_NTFS14,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup14,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted14,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors14,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors14,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown14
};

const DISC_INTERFACE __io_ntfs_usb014 = {
    DEVICE_TYPE_NTFS15,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup15,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted15,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors15,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors15,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown15
};

const DISC_INTERFACE __io_ntfs_usb015 = {
    DEVICE_TYPE_NTFS16,
    FEATURE_MEDIUM_CANREAD | FEATURE_MEDIUM_CANWRITE | FEATURE_PS3_USB,
    (FN_MEDIUM_STARTUP)&PS3_NTFS_Startup16,
	(FN_MEDIUM_ISINSERTED)&PS3_NTFS_IsInserted16,
	(FN_MEDIUM_READSECTORS)&PS3_NTFS_ReadSectors16,
	(FN_MEDIUM_WRITESECTORS)&PS3_NTFS_WriteSectors16,
	(FN_MEDIUM_CLEARSTATUS)&PS3_NTFS_ClearStatus,
	(FN_MEDIUM_SHUTDOWN)&PS3_NTFS_Shutdown16
};


#include <sys/errno.h>
#include "ntfsfile.h"
#include "ntfsdir.h"

static struct _reent reent1;

static int _init = 0;
#define MAX_LEVELS 128 // (open files at once : 32 were too few with the threads)

static int my_files[MAX_LEVELS];
static ntfs_file_state file_state[MAX_LEVELS];

static sys_lwmutex_t ps3ntfs_lock;

static void ps3ntfs_init()
{
    int n;
    
    static const sys_lwmutex_attr_t attr = {
	SYS_LWMUTEX_ATTR_PROTOCOL,SYS_LWMUTEX_ATTR_RECURSIVE,""
    };

    if (_init) return;

    sysLwMutexCreate(&ps3ntfs_lock, &attr);

    for(n = 0; n < MAX_LEVELS; n++) my_files[n] = 0;

    _init = 1;
}

static int get_dev(int fd)
{
    int n;

    if(fd <= 0) return 1;

    ntfs_file_state* file = (void *) (s64) fd;
    
    for(n = 0; n < 33; n++) {
        if(devoptab_list[n])  {
           if(file->is_ntfs && !strncmp("ntfs", devoptab_list[n]->name, 4)) return n;
           if(!file->is_ntfs && !strncmp("ext", devoptab_list[n]->name, 3)) return n;
        }
      
    }

    return 1;
}

static int get_dev2(const char *name)
{
    int n;

    
    for(n = 0; n < 33; n++) {
        if(devoptab_list[n])  {
           if(!strncmp(name, devoptab_list[n]->name, strlen(devoptab_list[n]->name))
               && (name[strlen(devoptab_list[n]->name)] == ':' || name[strlen(devoptab_list[n]->name)] == 0)) return n;
        }
      
    }

    return 1;
}

int ps3ntfs_open(const char *path, int flags, int mode) 
{
    int n = 1, m, ret;

    int is_ntfs = 0; 
    if(!strncmp(path, "ntfs", 4) || !strncmp(path, "/ntfs", 5) ||
       !strncmp(path, "ext", 3) || !strncmp(path, "/ext", 4)) is_ntfs = 1;

    reent1._errno = 0;

    ps3ntfs_init();
    
    sysLwMutexLock(&ps3ntfs_lock, 0);

    if(is_ntfs) {

        if(path[0]=='/') path++;

        for(n = 0; n < 33; n++) {
            if(devoptab_list[n])  { 
               if(!strncmp(path, devoptab_list[n]->name, strlen(devoptab_list[n]->name))
                   && (path[strlen(devoptab_list[n]->name)] == ':' || path[strlen(devoptab_list[n]->name)] == 0)) break;
            }
          
        }

        if(n == 33) {sysLwMutexUnlock(&ps3ntfs_lock); return -1;}
    }

    for(m = 0; m < MAX_LEVELS; m++) if(my_files[m] == 0) break;
    
    if(m == MAX_LEVELS) {sysLwMutexUnlock(&ps3ntfs_lock); return -1;}

    my_files[m] = 1;

    memset((void *) &file_state[m], 0, sizeof(ntfs_file_state));

    if(!is_ntfs) {
        int flag = flags&(O_ACCMODE|SYS_O_MSELF);
        int fd;

        if(flags&O_CREAT)
            flag |= SYS_O_CREAT;
        if(flags&O_TRUNC)
            flag |= SYS_O_TRUNC;
        if(flags&O_EXCL)
            flag |= SYS_O_EXCL;
        if(flags&O_APPEND)
            flag |= SYS_O_APPEND;

        if(flags&O_CREAT)
            mode = UMASK(mode);
        else
            mode = 0;

        int ret = sysLv2FsOpen(path, flag,&fd,mode,NULL,0);

        if(ret < 0) {my_files[m] = 0; reent1._errno = lv2error(ret); sysLwMutexUnlock(&ps3ntfs_lock); return -lv2error(ret);}

        if(flags & O_CREAT)
            sysLv2FsChmod(path,  FS_S_IFMT | mode);

        file_state[m].flags = 0x1000000 | (flag); // system device
        file_state[m].pos = fd;

        sysLwMutexUnlock(&ps3ntfs_lock);

        return (int) (s64) &file_state[m];
    }
    
    ret = devoptab_list[n]->open_r(&reent1, (void *) &file_state[m], path, flags, mode);

    if(ret < 0) my_files[m] = 0;

   // ntfs_file_state* file = (void *) (s64) ret;
   // if(file->is_ntfs) DrawDialogOK("NTFS"); else DrawDialogOK("EXT");
    sysLwMutexUnlock(&ps3ntfs_lock);
    return ret;

}

int ps3ntfs_close(int fd) 
{

    if(fd < 0) return -1;

    sysLwMutexLock(&ps3ntfs_lock, 0);
    
    reent1._errno = 0;

    int r;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    if(fs->flags & 0x1000000) { // is system device
        r = sysLv2FsClose(fs->pos);
        reent1._errno = lv2error(r);
        if(r < 0) r = -1;
    } else 
        r = devoptab_list[get_dev(fd)]->close_r(&reent1, fd);

    int m;

    for(m = 0; m < 32; m++) 
        if(fd == ((int) (s64) &file_state[m]) && my_files[m]) {my_files[m] = 0;  break;}

    sysLwMutexUnlock(&ps3ntfs_lock);
    
    return r;

}

int ps3ntfs_write(int fd, const char *ptr, size_t len) 
{
    if(fd < 0) return -1;
    
    reent1._errno = 0;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    int r;

    if(fs->flags & 0x1000000) { // is system device
        u64 by;
        r = sysLv2FsWrite(fs->pos, (const void*) ptr, len, &by);
        if(r>=0) r = (int) by; else {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    return devoptab_list[get_dev(fd)]->write_r(&reent1, fd, ptr, len);

}

int ps3ntfs_read(int fd, char *ptr, size_t len) 
{
    if(fd < 0) return -1;

    reent1._errno = 0;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    int r;

    if(fs->flags & 0x1000000) { // is system device
        u64 by;
        r = sysLv2FsRead(fs->pos, (void*) ptr, len, &by);
        if(r>=0) r = (int) by; else {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    return devoptab_list[get_dev(fd)]->read_r(&reent1, fd, ptr, len);

}

off_t  ps3ntfs_seek(int fd, off_t pos, int dir) 
{
    if(fd < 0) return -1;

    reent1._errno = 0;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    int r;

    if(fs->flags & 0x1000000) { // is system device
        u64 by;
        
        r = sysLv2FsLSeek64(fs->pos, (s64) pos, dir, &by);
        if(r>=0) r = (int) by; else {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    return devoptab_list[get_dev(fd)]->seek_r(&reent1, fd, pos, dir);

}

s64  ps3ntfs_seek64(int fd, s64 pos, int dir) 
{
    if(fd < 0) return -1;

    reent1._errno = 0;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    s64 r;

    if(fs->flags & 0x1000000) { // is system device
        u64 by;
        
        r = sysLv2FsLSeek64(fs->pos, (s64) pos, dir, &by);
        if(r>=0) r = (s64) by; else {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    return devoptab_list[get_dev(fd)]->seek64_r(&reent1, fd, pos, dir);

}

static void convertLv2Stat(struct stat *dst,sysFSStat *src)
{
	memset(dst,0,sizeof(struct stat));
	dst->st_mode = src->st_mode;
	dst->st_uid = src->st_uid;
	dst->st_gid = src->st_gid;
	dst->st_atime = src->st_atime;
	dst->st_mtime = src->st_mtime;
	dst->st_ctime = src->st_ctime;
	dst->st_size = src->st_size;
	dst->st_blksize = src->st_blksize;

}

int ps3ntfs_fstat(int fd, struct stat *st) 
{
    if(fd < 0) return -1;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    int r;

    if(fs->flags & 0x1000000) { // is system device
        
        sysFSStat stat;

	    r = sysLv2FsFStat(fs->pos,&stat);
	    if(!r && st) convertLv2Stat(st,&stat);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }
    
    reent1._errno = 0;

    return devoptab_list[get_dev(fd)]->fstat_r(&reent1, fd, st);

}

int ps3ntfs_stat(const char *file, struct stat *st) 
{
    if(strncmp(file, "ntfs", 4) && strncmp(file, "/ntfs", 5) && 
        strncmp(file, "ext", 3) && strncmp(file, "/ext", 4)) { // file system
        int r;
        sysFSStat stat;

	    r = sysLv2FsStat(file,&stat);
	    if(!r && st) convertLv2Stat(st,&stat);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    
    reent1._errno = 0;

    if(file[0]=='/') file++;

    return devoptab_list[get_dev2(file)]->stat_r(&reent1, file, st);

}

int ps3ntfs_link(const char *existing, const char  *newLink) 
{
    if(strncmp(newLink, "ntfs", 4) && strncmp(newLink, "/ntfs", 5) && 
        strncmp(newLink, "ext", 3) && strncmp(newLink, "/ext", 4)) { // file system
        int r;

	    r = sysLv2FsLink(existing, newLink);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }
    
    reent1._errno = 0;

    if(existing[0]=='/') existing++;
    if(newLink[0]=='/') newLink++;

    return devoptab_list[get_dev2(newLink)]->link_r(&reent1, existing, newLink);

}

int ps3ntfs_unlink(const char *name) 
{
    if(strncmp(name, "ntfs", 4) && strncmp(name, "/ntfs", 5) && 
        strncmp(name, "ext", 3) && strncmp(name, "/ext", 4)) { // file system
        int r;

        sysFSStat stat;

	    r = sysLv2FsStat(name,&stat);
        reent1._errno = r;
        if(r < 0) return r;
         
        if (S_ISDIR(stat.st_mode)) r = sysLv2FsRmdir(name);
	    r = sysLv2FsUnlink(name);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }
    
    reent1._errno = 0;

    if(name[0]=='/') name++;

    return devoptab_list[get_dev2(name)]->unlink_r(&reent1, name);

}


int ps3ntfs_chdir(const char *name) 
{
   // NOTE: unsupported because the PS3 support is thinking in absolute paths
    #if 0
    if(strncmp(name, "ntfs", 4) && strncmp(name, "/ntfs", 5) && 
        strncmp(name, "ext", 3) && strncmp(name, "/ext", 4)) { // file system
       
        return -1;
    }
    
    reent1._errno = 0;

    if(name[0]=='/') name++;

    return devoptab_list[get_dev2(name)]->chdir_r(&reent1, name);
    #endif
    return -1;

}

int ps3ntfs_rename(const char *oldName, const char *newName) 
{
    if(strncmp(newName, "ntfs", 4) && strncmp(newName, "/ntfs", 5) && 
        strncmp(newName, "ext", 3) && strncmp(newName, "/ext", 4)) { // file system
        int r;

	    r = sysLv2FsRename(oldName, newName);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }
    
    reent1._errno = 0;

    if(oldName[0]=='/') oldName++;
    if(newName[0]=='/') newName++;

    return devoptab_list[get_dev2(newName)]->rename_r(&reent1, oldName, newName);

}

int ps3ntfs_mkdir(const char *path, int mode) 
{
    if(strncmp(path, "ntfs", 4) && strncmp(path, "/ntfs", 5) && 
        strncmp(path, "ext", 3) && strncmp(path, "/ext", 4)) { // file system
        int r;

	    r = sysLv2FsMkdir(path, UMASK(mode));
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }
    
    reent1._errno = 0;

    if(path[0]=='/') path++;

    return devoptab_list[get_dev2(path)]->mkdir_r(&reent1, path, mode);

}

int ps3ntfs_file_to_sectors(const char *path, uint32_t *sec_out, uint32_t *size_out, int max, int phys)
{

    int is_ntfs = 0; 
    if(!strncmp(path, "ntfs", 4) || !strncmp(path, "/ntfs", 5) ||
       !strncmp(path, "ext", 3) || !strncmp(path, "/ext", 4)) is_ntfs = 1;

    reent1._errno = 0;

    ps3ntfs_init();

    if(is_ntfs) {

        if(path[0]=='/') path++;

    }

    else {
        return -1;
    }
    
    return devoptab_list[get_dev2(path)]->file_to_sectors(&reent1, (void *) path, sec_out, size_out, max, phys);
}

struct dopendir {
    s32 fd;
    char path[1024];
};

DIR_ITER*  ps3ntfs_diropen(const char *path) 
{
    int n = 1;

    if(strncmp(path, "ntfs", 4) && strncmp(path, "/ntfs", 5) && 
        strncmp(path, "ext", 3) && strncmp(path, "/ext", 4)) { // file system
        int r;
        s32 fd;

        r = sysLv2FsOpenDir(path, &fd);

        if(r == 0) {
            
            DIR_ITER *dirState = malloc(sizeof(struct dopendir) + ((sizeof(DIR_ITER) + 15) & ~15));

            if(!dirState) {sysLv2FsCloseDir(fd); return NULL;}

            reent1._errno = 0;

            memset((void *) dirState, 0, sizeof(struct dopendir)   + ((sizeof(DIR_ITER) + 15) & ~15));

            dirState->device = 0x1000000;
            dirState->dirStruct = (void*) (((char *) dirState) + ((sizeof(DIR_ITER) + 15) & ~15));
            struct dopendir * dopen = dirState->dirStruct;
            dopen->fd = fd;
            strcpy(dopen->path, path); strcat(dopen->path, "/");
            
            return dirState;

        }

        if(r < 0) {reent1._errno = lv2error(r);}

        return NULL;
    }

    if(path[0]=='/') path++;

    for(n = 0; n < 33; n++) {
        if(devoptab_list[n])  { 
           if(!strncmp(path, devoptab_list[n]->name, strlen(devoptab_list[n]->name))
                   && (path[strlen(devoptab_list[n]->name)] == ':' || path[strlen(devoptab_list[n]->name)] == 0)) break;
        }
      
    }

    if(n == 33) return NULL;


    DIR_ITER *dirState = malloc(devoptab_list[n]->dirStateSize + ((sizeof(DIR_ITER) + 15) & ~15));


    if(!dirState) return NULL;

    memset((void *) dirState, 0, devoptab_list[n]->dirStateSize  + ((sizeof(DIR_ITER) + 15) & ~15));

    dirState->dirStruct = (void*) (((char *) dirState) + ((sizeof(DIR_ITER) + 15) & ~15));
    dirState->device = n;

    reent1._errno = 0;

    return devoptab_list[n]->diropen_r(&reent1, (void *) dirState, path);

}

int ps3ntfs_dirreset(DIR_ITER *dirState) 
{
  
    if(!dirState) return -1;

    reent1._errno = 0;

    if(dirState->device & 0x1000000) {
        reent1._errno = ENOSYS;
        return -1;
    } 

    return devoptab_list[dirState->device]->dirreset_r(&reent1, dirState);

}

int ps3ntfs_dirnext(DIR_ITER *dirState, char *filename, struct stat *filestat) 
{
    if(!dirState) return -1;

    reent1._errno = 0;

    int r;

    if(dirState->device & 0x1000000) {
        struct dopendir * dopen = dirState->dirStruct;

        sysFSDirent entry;
        u64 read = 0;

        r = sysLv2FsReadDir(dopen->fd, &entry, &read);
        if(read == 0) r = -1;
        reent1._errno = r;
        
        if(r == 0) {
            memcpy(filename, entry.d_name, entry.d_namlen);
            filename[entry.d_namlen]= 0;

            if(filestat) {

                if(strcmp(filename, ".") == 0 || strcmp(filename, "..") == 0) {
                    memset(filestat, 0, sizeof(struct stat));
                    filestat->st_mode = S_IFDIR;
                } else
                // its type from the entry (1 folder, 2 file, 3 link) : no stat (a stat each on a FAT drive : the
                // whole folder looked through each time : PSPISO with ~1800 ISOs froze the file manager minutes) ;
                // no size (st_size -1)
                if(entry.d_type >= 1 && entry.d_type <= 3) {
                    memset(filestat, 0, sizeof(struct stat));
                    filestat->st_mode = (entry.d_type == 1) ? S_IFDIR : (entry.d_type == 3 ? S_IFLNK : S_IFREG);
                    filestat->st_size = -1;
                } else {
                    int n= strlen(dopen->path);
                    memset(filestat, 0, sizeof(struct stat));
                    strcat(dopen->path, (char *) filename);
                    ps3ntfs_stat((const char *) dopen->path, filestat);

                    dopen->path[n] = 0;
                }
            }    
        }

        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}

        return r;
    }

    return devoptab_list[dirState->device]->dirnext_r(&reent1, dirState, filename, filestat);

}

int ps3ntfs_dirclose(DIR_ITER *dirState) 
{
    if(!dirState) return -1;

    reent1._errno = 0;

    int r;

    if(dirState->device & 0x1000000) {
        struct dopendir * dopen = dirState->dirStruct;

        r = sysLv2FsCloseDir(dopen->fd);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}

    } else 
        r = devoptab_list[dirState->device]->dirclose_r(&reent1, dirState);

    free(dirState); dirState = NULL;

    return r;

}


int ps3ntfs_statvfs(const char *path, struct statvfs *buf) 
{
    reent1._errno = 0;

    if(strncmp(path, "ntfs", 4) && strncmp(path, "/ntfs", 5) && 
        strncmp(path, "ext", 3) && strncmp(path, "/ext", 4)) { // file system
       
        reent1._errno = ENOSYS;
        return -1;
    }

    if(path[0]=='/') path++;
  
    return devoptab_list[get_dev2(path)]->statvfs_r(&reent1, path, buf);

}

int ps3ntfs_ftruncate(int fd, off_t len) 
{
    if(fd < 0) return -1;

    reent1._errno = 0;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    int r;

    if(fs->flags & 0x1000000) { // is system device
        
	    r= sysLv2FsFtruncate(fs->pos, (u64) len);
        if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    return devoptab_list[get_dev(fd)]->ftruncate_r(&reent1, fd, len);

}

int ps3ntfs_fsync(int fd) 
{
    if(fd < 0) return -1;
    
    reent1._errno = 0;

    ntfs_file_state *fs = (ntfs_file_state *) (s64) fd;

    int r;

    if(fs->flags & 0x1000000) { // is system device

	    r = sysLv2FsFsync(fs->pos);
	    if(r < 0) {reent1._errno = lv2error(r); r = -lv2error(r);}
        return r;
    }

    return devoptab_list[get_dev(fd)]->fsync_r(&reent1, fd);

}

int ps3ntfs_errno(void)
{
    return reent1._errno;
}

// STANDART I/O 

#ifdef PS3_STDIO

#include <sys/reent.h>
#include <sys/types.h>
#include <sys/time.h>
#include <sys/times.h>
#include <sys/stat.h>
#include <sys/dirent.h>
#include <sys/resource.h>
#include <utime.h>

struct __syscalls_t {
	caddr_t (*sbrk_r)(struct _reent *r,ptrdiff_t incr);
	int (*close_r)(struct _reent *r,int fd);
	int (*open_r)(struct _reent *r,const char *file,int flags,int mode);
	_ssize_t (*read_r)(struct _reent *r,int fd,void *ptr,size_t len);
	_ssize_t (*write_r)(struct _reent *r,int fd,const void *ptr,size_t len);
	_off_t (*lseek_r)(struct _reent *r,int fd,_off_t pos,int dir);
	_off64_t (*lseek64_r)(struct _reent *r,int fd,_off64_t pos,int dir);
	int (*fstat_r)(struct _reent *r,int fd,struct stat *st);
	int (*fstat64_r)(struct _reent *r,int fd,struct stat *st);
	int (*stat_r)(struct _reent *r,const char *path,struct stat *st);
	int (*stat64_r)(struct _reent *r,const char *path,struct stat *st);
	int (*ftruncate_r)(struct _reent *r,int fd,off_t len);
	int (*truncate_r)(struct _reent *r,const char *path,off_t len);
	int (*fsync_r)(struct _reent *r,int fd);
	int (*link_r)(struct _reent *r,const char *old,const char *new);
	int (*unlink_r)(struct _reent *r,const char *name);
	int (*chmod_r)(struct _reent *r,const char *path,mode_t mode);
	int (*rename_r)(struct _reent *r,const char *old,const char *new);
	int (*utime_r)(struct _reent *r,const char *path,const struct utimbuf *times);

	mode_t (*umask_r)(struct _reent *r,mode_t cmask);

	int (*mkdir_r)(struct _reent *r,const char *path,mode_t mode);
	int (*rmdir_r)(struct _reent *r,const char *dirname);
	int (*chdir_r)(struct _reent *r,const char *dirname);
	char* (*getcwd_r)(struct _reent *r,char *buf,size_t size);

	int (*closedir_r)(struct _reent *r,DIR *dirp);
	DIR* (*opendir_r)(struct _reent *r,const char *dirname);
	struct dirent* (*readdir_r)(struct _reent *r,DIR *dirp);
	int (*readdir_r_r)(struct _reent *r,DIR *dirp,struct dirent *entry,struct dirent **result);
	void (*rewinddir_r)(struct _reent *r,DIR *dirp);
	void (*seekdir_r)(struct _reent *r,DIR *dirp,long int loc);
	long int (*telldir_r)(struct _reent *r,DIR *dirp);

	int (*getpid_r)(struct _reent *r);
	int (*isatty_r)(struct _reent *r,int fd);
	int (*execve_r)(struct _reent *r,char *name,char **argv,char **env);
	int (*gettod_r)(struct _reent *r,struct timeval *ptimeval,void *ptimezone);
	int (*settod_r)(struct _reent *r,const struct timeval *ptimeval,const struct timezone *ptimezone);
	int (*usleep_r)(struct _reent *r,useconds_t usec);
	int (*getrusage_r)(struct _reent *r,int who,struct rusage *r_usage);
	unsigned int (*sleep_r)(struct _reent *r,unsigned int sec);
	clock_t (*times_r)(struct _reent *r,struct tms *buf);

	int (*sys_lwmutex_create_r)(struct _reent *r,sys_lwmutex_t *lwmutex,const sys_lwmutex_attr_t *attr);
	int (*sys_lwmutex_destroy_r)(struct _reent *r,sys_lwmutex_t *lwmutex);
	int (*sys_lwmutex_lock_r)(struct _reent *r,sys_lwmutex_t *lwmutex,unsigned long long timeout);
	int (*sys_lwmutex_trylock_r)(struct _reent *r,sys_lwmutex_t *lwmutex);
	int (*sys_lwmutex_unlock_r)(struct _reent *r,sys_lwmutex_t *lwmutex);

	void (*exit)(int rc);
};

extern struct __syscalls_t __syscalls;
static struct __syscalls_t sv_syscalls;
static sys_lwmutex_t sys_lock;

// (every file the program opens goes through here, the HDD's too : 32 were in use and the next open
// returned with sys_lock still held -> every file access of every thread waited forever, ManaGunZ froze)
#define MAX_FDs 128
#define FDs_RANGE 0x888
static char FDs_path[MAX_FDs][48];   // what each one is (a leak : the watchdog lists them)
static volatile int FDs_used = 0;
int ps3ntfs_fds_used(void) { return FDs_used; }
// the open files' paths, "; " between them, in out
void ps3ntfs_fds_list(char *out, int len)
{
    int n, o = 0;
    out[0] = 0;
    for(n = 0; n < MAX_FDs && o < len - 52; n++) if(FDs_path[n][0]) o += snprintf(out + o, len - o, "%s; ", FDs_path[n]);
}

static int FDs[MAX_FDs];

int ps3ntfs_get_fd_from_FILE(FILE *fp)
{   
    int fd;

    if(!fp) return -EINVAL;

    fd = fp->_file;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) {
        return FDs[fd - FDs_RANGE];
    }

    return -EIO;
    
}

static int s_ps3ntfs_open(struct _reent *r, const char *path, int flags, int mode)
{
    int ret;
    int n;

    sysLwMutexLock(&sys_lock, 0);

    for(n = 0; n < MAX_FDs; n++) {
        if(FDs[n] == -1) break;
    }

    if(n == MAX_FDs) {r->_errno = EMFILE; sysLwMutexUnlock(&sys_lock); return -EMFILE;}
    
    ret = ps3ntfs_open(path, flags, mode);

    if(ret < 0) r->_errno= reent1._errno; else r->_errno = 0;
    
    if(ret>=0) {
        
        FDs[n] = ret;
        ret = FDs_RANGE + n;
        {
            // (its path's end : the useful part)
            int l = strlen(path);
            const char *p2 = (l > 47) ? path + l - 47 : path;
            strncpy(FDs_path[n], p2, 47); FDs_path[n][47] = 0;
        }
        FDs_used++;
    }

    sysLwMutexUnlock(&sys_lock);

    return ret;
}

static int s_ps3ntfs_close(struct _reent *r,int fd)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) {
        sysLwMutexLock(&sys_lock, 0); 
        int slot = fd - FDs_RANGE;
        ret = FDs[slot]; FDs[slot] = -1; fd = ret;
        if(FDs_path[slot][0]) { FDs_path[slot][0] = 0; if(FDs_used > 0) FDs_used--; }
    } else return sv_syscalls.close_r(r, fd); //return -EIO;

    ret = ps3ntfs_close(fd);

    if(ret < 0) r->_errno= reent1._errno;

    sysLwMutexUnlock(&sys_lock);

    return ret;
}

static _ssize_t s_ps3ntfs_read(struct _reent *r,int fd,void *ptr,size_t len)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.read_r(r, fd, ptr, len); //return -EIO;
    
    ret = ps3ntfs_read(fd, ptr, len);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}
static _ssize_t s_ps3ntfs_write(struct _reent *r,int fd,const void *ptr,size_t len)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.write_r(r, fd, ptr, len); //return -EIO;

    ret = ps3ntfs_write(fd, ptr, len);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static _off_t s_ps3ntfs_lseek(struct _reent *r,int fd, off_t pos,int dir)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.lseek_r(r, fd, pos, dir); //return -EIO;

    ret = ps3ntfs_seek(fd, pos, dir);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static _off64_t s_ps3ntfs_lseek64(struct _reent *r,int fd,_off64_t pos,int dir)
{
    _off64_t ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.lseek64_r(r, fd, pos, dir); //return -EIO;

    ret = ps3ntfs_seek64(fd, pos, dir);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}


static int s_ps3ntfs_fstat(struct _reent *r,int fd,struct stat *st)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.fstat_r(r, fd, st); //return -EIO;
    
    ret = ps3ntfs_fstat(fd, st);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_fstat64(struct _reent *r,int fd,struct stat *st)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.fstat64_r(r, fd, st); //return -EIO;
    
    ret = ps3ntfs_fstat(fd, st);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_stat(struct _reent *r,const char *path,struct stat *st)
{
    int ret;
    
    ret = ps3ntfs_stat(path, st);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_stat64(struct _reent *r,const char *path,struct stat *st)
{
    int ret;

    
    ret = ps3ntfs_stat(path, st);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_ftruncate(struct _reent *r,int fd,off_t len)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.ftruncate_r(r, fd, len); //return -EIO;
    
    ret = ps3ntfs_ftruncate(fd, len);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_truncate(struct _reent *r, const char *path,off_t len)
{
    int ret;
    int fd;
    
    sysLwMutexLock(&sys_lock, 0);

    fd = ret = ps3ntfs_open(path, O_RDONLY, 0);

    if(ret < 0) {
        r->_errno= reent1._errno;

        sysLwMutexUnlock(&sys_lock);

        return ret;
    }

    ret = ps3ntfs_ftruncate(fd, len);

    if(ret < 0) r->_errno= reent1._errno;

    ps3ntfs_close(fd);

    sysLwMutexUnlock(&sys_lock);

    return ret;
}

static int s_ps3ntfs_fsync(struct _reent *r, int fd)
{
    int ret;

    if(fd >= FDs_RANGE && fd < FDs_RANGE + MAX_FDs) fd = FDs[fd - FDs_RANGE];
    else return sv_syscalls.fsync_r(r, fd); //return -EIO;

    ret = ps3ntfs_fsync(fd);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_link(struct _reent *r,const char *old,const char *new)
{
    int ret;

    
    ret = ps3ntfs_link(old, new);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_unlink(struct _reent *r,const char *name)
{
    int ret = -1;
    struct stat st;

    if(ps3ntfs_stat(name, &st) < 0) {r->_errno= reent1._errno; return -1;}

    if(!S_ISDIR(st.st_mode))
        {ret = ps3ntfs_unlink(name);if(ret < 0) r->_errno= reent1._errno;}
    else r->_errno= ENOTDIR;

    return ret;
}

static int s_ps3ntfs_rename(struct _reent *r,const char *old,const char *new)
{
    int ret;
    
    ret = ps3ntfs_rename(old, new);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_mkdir(struct _reent *r,const char *path,mode_t mode)
{
    int ret;
  
    ret = ps3ntfs_mkdir(path, mode);

    if(ret < 0) r->_errno= reent1._errno;

    return ret;
}

static int s_ps3ntfs_rmdir(struct _reent *r,const char *dirname)
{
    int ret = -1;
    struct stat st;

    if(ps3ntfs_stat(dirname, &st) < 0) {r->_errno= reent1._errno; return -1;}

    if(S_ISDIR(st.st_mode))
        {ret = ps3ntfs_unlink(dirname);if(ret < 0) r->_errno= reent1._errno;}
    else r->_errno= ENOTDIR;

    return ret;
}

static int s_ps3ntfs_closedir_r(struct _reent *r,DIR *dirp)
{

    s32 ret = ps3ntfs_dirclose((DIR_ITER*) (s64) dirp->dd_fd);

	free(dirp->dd_buf);
	free(dirp);

    if(ret < 0) r->_errno= reent1._errno;

	return ret;
}

static DIR* s_ps3ntfs_opendir_r(struct _reent *r,const char *dirname)
{

    // directly from PSL1GHT v2
    sysLwMutexLock(&sys_lock, 0);

    DIR *dirp = (DIR*)malloc(sizeof(DIR));
	struct dirent *buffer = (struct dirent*)malloc(sizeof(struct dirent));

	if(!dirp || !buffer) {
		free(dirp);
		free(buffer);
		r->_errno = ENOMEM;
        sysLwMutexUnlock(&sys_lock);
		return NULL;
	}

	memset(dirp,0,sizeof(DIR));
	memset(buffer,0,sizeof(struct dirent));

	dirp->dd_buf = buffer;
	dirp->dd_len = sizeof(struct dirent);

    int ret = (int) (s64) ps3ntfs_diropen(dirname);
	if(ret) {
		dirp->dd_fd = (int)(s64) ret;
        sysLwMutexUnlock(&sys_lock);
		return dirp;
	}

	free(buffer);
	free(dirp);
	r->_errno= reent1._errno;
    sysLwMutexUnlock(&sys_lock);

	return NULL;
}

// from PSL1GHT v2

// the size of the last entry readdir gave on an NTFS / ext drive (its stat came with it) : -1 none
static long long ps3ntfs_readdir_size = -1;
long long ps3ntfs_last_readdir_size(void) { return ps3ntfs_readdir_size; }

static s32 readdir_i(DIR *dirp,struct dirent *entry,struct dirent **result)
{
	s32 ret;
	struct stat st;

    sysLwMutexLock(&sys_lock, 0);
	*result = NULL;
    ps3ntfs_readdir_size = -1;
    ret =ps3ntfs_dirnext((DIR_ITER *) (s64) dirp->dd_fd, entry->d_name, &st) ;
	if(ret<0) {sysLwMutexUnlock(&sys_lock);return ret;}
    ps3ntfs_readdir_size = (S_ISREG(st.st_mode) && st.st_size >= 0) ? (long long) st.st_size : -1; // (-1 : a PS3 drive's, not read)

    entry->d_namlen = strlen(entry->d_name);
    entry->d_type = S_ISDIR(st.st_mode) ? DT_DIR : (S_ISREG(st.st_mode) ? DT_REG : (S_ISLNK(st.st_mode) ? DT_LNK : 0));
    entry->d_ino = st.st_ino;
    entry->d_reclen = sizeof(struct dirent);
    entry->d_seekoff = dirp->dd_seek;

    dirp->dd_seek++;

    *result = entry;
	sysLwMutexUnlock(&sys_lock);

	return ret;
}

struct dirent* s_ps3ntfs_readdir_r(struct _reent *r,DIR *dirp)
{
    s32 ret;
	struct dirent *out = NULL;

	ret = readdir_i(dirp,(struct dirent*)dirp->dd_buf,&out);
	if(ret<0) {
        r->_errno= reent1._errno;
    }

	return out; 
}

static int s_ps3ntfs_readdir_r_r(struct _reent *r,DIR *dirp,struct dirent *entry,struct dirent **result)
{
    s32 ret = readdir_i(dirp,entry,result);
    if(ret < 0) r->_errno= reent1._errno;
	return ret;
}

static int __sys_io_init = 0;


void NTFS_deinit_system_io(void)
{   
    if(__sys_io_init)
        __syscalls = sv_syscalls;

    sysLwMutexUnlock(&sys_lock);
    sysLwMutexDestroy(&sys_lock);

    __sys_io_init = 0;
}

void NTFS_init_system_io(void) 
{
    int n;

    if(__sys_io_init) return;

    static const sys_lwmutex_attr_t attr = {
	SYS_LWMUTEX_ATTR_PROTOCOL,SYS_LWMUTEX_ATTR_RECURSIVE,""
    };

    sysLwMutexCreate(&sys_lock, &attr);

    sv_syscalls = __syscalls;

    atexit(NTFS_deinit_system_io);

    for(n = 0; n < MAX_FDs; n++) FDs[n] = -1;

    __syscalls.open_r = s_ps3ntfs_open;
    __syscalls.close_r = s_ps3ntfs_close;
    __syscalls.read_r = s_ps3ntfs_read;
    __syscalls.write_r = s_ps3ntfs_write;
    __syscalls.lseek_r = s_ps3ntfs_lseek;
    __syscalls.lseek64_r = s_ps3ntfs_lseek64;
    __syscalls.fstat_r = s_ps3ntfs_fstat;
    __syscalls.fstat64_r = s_ps3ntfs_fstat64;
    __syscalls.stat_r = s_ps3ntfs_stat;
    __syscalls.stat64_r = s_ps3ntfs_stat64;

    __syscalls.ftruncate_r = s_ps3ntfs_ftruncate;
    __syscalls.truncate_r = s_ps3ntfs_truncate;
    __syscalls.fsync_r = s_ps3ntfs_fsync;
    __syscalls.link_r = s_ps3ntfs_link;
    __syscalls.unlink_r = s_ps3ntfs_unlink;
    __syscalls.rename_r = s_ps3ntfs_rename;
    __syscalls.mkdir_r = s_ps3ntfs_mkdir;
    __syscalls.rmdir_r = s_ps3ntfs_rmdir;
    __syscalls.closedir_r = s_ps3ntfs_closedir_r;
    __syscalls.opendir_r = s_ps3ntfs_opendir_r;
    __syscalls.readdir_r = s_ps3ntfs_readdir_r;
    __syscalls.readdir_r_r = s_ps3ntfs_readdir_r_r;
    __sys_io_init = 1;

}
#else

void NTFS_deinit_system_io(void)
{
}

void NTFS_init_system_io(void)
{
}

#endif
#endif