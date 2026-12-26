// The file index ($MFT) of a mounted NTFS drive, read in blocks (main.c : ntfs_moved_check). Here because it needs libntfs's own headers.
#ifndef HAVE_CONFIG_H
#define HAVE_CONFIG_H 1
#endif
#ifndef BIGENDIAN
#define BIGENDIAN 1
#endif
#ifndef PS3_GEKKO
#define PS3_GEKKO 1
#endif
#ifndef PS3_STDIO
#define PS3_STDIO 1
#endif
#include "../lib/libntfs_ext/source/config.h"
#include "../lib/libntfs_ext/source/ntfsinternal.h"
#include "../lib/libntfs_ext/source/attrib.h"
#include "../lib/libntfs_ext/source/volume.h"
#include "../lib/libntfs_ext/source/device.h"
#include "../lib/libntfs_ext/source/gekko_io.h"

// path : "ntfs0:/". 0 : read
int ntfs_index_info(const char *path, unsigned int *rec_size, unsigned int *spc, unsigned int *ss, unsigned long long *start, unsigned long long *bytes)
{
	ntfs_vd *vd = ntfsGetVolume(path);
	if(vd == NULL || vd->vol == NULL || vd->vol->mft_na == NULL) return -1;
	int r = -1;
	ntfsLock(vd);
	gekko_fd *fd = (gekko_fd *) vd->dev->d_private; // (its DEV_FD)
	if(fd && fd->sectorSize && vd->vol->cluster_size >= fd->sectorSize) {
		*rec_size = vd->vol->mft_record_size;
		*spc = vd->vol->cluster_size / fd->sectorSize;
		*ss = fd->sectorSize;
		*start = fd->startSector;
		*bytes = vd->vol->mft_na->initialized_size;
		r = 0;
	}
	ntfsUnlock(vd);
	return r;
}
// how many bytes read ; the drive is looked for each time (unplugged meanwhile : -1)
int ntfs_index_read(const char *path, unsigned long long pos, unsigned int n, void *buf)
{
	ntfs_vd *vd = ntfsGetVolume(path);
	if(vd == NULL || vd->vol == NULL || vd->vol->mft_na == NULL) return -1;
	ntfsLock(vd);
	int r = (int) ntfs_attr_pread(vd->vol->mft_na, pos, n, buf);
	ntfsUnlock(vd);
	return r;
}
