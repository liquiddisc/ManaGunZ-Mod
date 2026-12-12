#include <sys/stat.h>
#include <dirent.h>

#include "mgz_io.h"

#define MGZ_WBUF_SIZE (32*1024)
#define MGZ_RBUF_SIZE (16 * 1024)
#include "ff.h"

#define FREE(x) if(x!=NULL) {free(x);x=NULL;}

#define YES 1
#define NO  0
	
#define TYPE_NTFS	0 // ntfs lib support file system
#define TYPE_EXFAT	1

//extern u8 SetFilePerms(char *path);

int MGZ_truncate(char *path, u64 len)
{
    int ret;
    int fd;

	if( is_exFAT(path) ) {
		
		FIL fp;
		FRESULT res;    

		res = f_open(&fp, path, FA_CREATE_NEW | FA_WRITE | FA_READ); 
		if(res != FR_OK) {
			return -1;
		}
		res = f_lseek(&fp, f_size(&fp) - len);
		if(res != FR_OK) {
			f_close(&fp);
			return -1;
		}
		
		res = f_truncate(&fp);
		if(res != FR_OK) {
			f_close(&fp);
			return -1;
		}
		
		res = f_close(&fp);
		if( res != FR_OK) return -1;
		
		return res;
	}
	
    fd = ret = ps3ntfs_open(path, O_RDWR, 0666);

    if(ret < 0) return ret;

    ret = ps3ntfs_ftruncate(fd, len);
	
    ps3ntfs_close(fd);
	
    return ret;
}

static int wbc_written = 0, wbc_same = 0, wbc_why_n = 0;
static char wbc_why[3][200];
void MGZ_wbc_counts(int *written, int *same) { *written = wbc_written; *same = wbc_same; wbc_written = wbc_same = 0; }
// why the first files were written (since the last call) : line k, NULL past them
const char *MGZ_wbc_why(int k) { if(k < 0 || k >= wbc_why_n) { if(k >= wbc_why_n) wbc_why_n = 0; return NULL; } return wbc_why[k]; }

// (a file opened to be written : told to this hook when set ; the folders job notes the names it writes)
void (*MGZ_write_hook)(const char *path) = NULL;
MGZ_FILE* MGZ_fopen(char *filepath, const char *mode)
{	
	u8 exfat = is_exFAT(filepath); 	
	if(MGZ_write_hook && mode[0] == 'w') MGZ_write_hook(filepath);
	
	if(!exfat && mode[0] == 'w' && strchr(mode, 'c') && !strchr(mode, '+')) {
		MGZ_FILE *mf = (MGZ_FILE *) malloc(sizeof(MGZ_FILE));
		if(mf == NULL) return NULL;
		memset(mf, 0, sizeof(MGZ_FILE));
		mf->type = TYPE_NTFS;
		mf->fd = -1;
		mf->wcap = 16 * 1024;
		mf->wbuf = (char *) malloc(mf->wcap);
		mf->cpath = (char *) malloc(strlen(filepath) + 1);
		if(mf->wbuf == NULL || mf->cpath == NULL) { FREE(mf->wbuf); FREE(mf->cpath); FREE(mf); return NULL; }
		strcpy(mf->cpath, filepath);
		return mf;
	}
	
	int oflags;
	int m, o;
	switch (*mode++) {
		case 'r':	/* open for reading */
			m = exfat? FA_READ : O_RDONLY;
			o = 0;
			break;
		case 'w':	/* open for writing */
			m = exfat? FA_WRITE : O_WRONLY;
			o = exfat? FA_CREATE_ALWAYS : O_CREAT | O_TRUNC;
			break;
		case 'a':	/* open for appending */
			m = exfat? FA_WRITE : O_WRONLY;
			o = exfat? FA_CREATE_ALWAYS | FA_OPEN_APPEND : O_CREAT | O_APPEND;
			break;
		default:	/* illegal mode */
			return (0);
		}
		/* [rwa]\+ or [rwa]b\+ means read and write */
		if (*mode == '+' || (*mode == 'b' && mode[1] == '+')) {
			m = exfat? FA_READ | FA_WRITE : O_RDWR;
	}
	
	oflags = m | o;
	
	MGZ_FILE *mgz_file = (MGZ_FILE *) malloc(sizeof(MGZ_FILE));
	if(mgz_file == NULL) return NULL;
	
	mgz_file->type = exfat;
	mgz_file->wbuf = NULL;
	mgz_file->wlen = 0;
	mgz_file->cpath = NULL;
	mgz_file->wcap = 0;
	mgz_file->rbuf = NULL;
	mgz_file->rpos = mgz_file->rlen = 0;
	
	if(exfat) {
		int res = f_open(&mgz_file->fp, filepath, oflags);
		if( res != FR_OK) {
			FREE(mgz_file); 
			return NULL;
		}
	} 
	else {
		mgz_file->fd = ps3ntfs_open(filepath, oflags, 0777);
		
		if(mgz_file->fd<0) {
			//SetFilePerms(filepath);
			mgz_file->fd = ps3ntfs_open(filepath, oflags, 0777);
			if(mgz_file->fd<0) {
				FREE(mgz_file);
				return NULL;
			}
		}
	}
	
	if(!exfat && (m == O_WRONLY)) mgz_file->wbuf = (char *) malloc(MGZ_WBUF_SIZE); // (none : written straight, as before)
	if(!exfat && (m == O_RDONLY)) mgz_file->rbuf = (char *) malloc(MGZ_RBUF_SIZE); // (none : read straight, as before)
	
	return mgz_file;
}

// the read buffer refilled ; its bytes left (0 : the end)
static int MGZ_rfill(MGZ_FILE* mgz_file)
{
	if(mgz_file->rpos < mgz_file->rlen) return mgz_file->rlen - mgz_file->rpos;
	int r = ps3ntfs_read(mgz_file->fd, mgz_file->rbuf, MGZ_RBUF_SIZE);
	mgz_file->rpos = 0;
	mgz_file->rlen = (r > 0) ? r : 0;
	return mgz_file->rlen;
}
// all of it written (a write can take only a part) ; -1 : failed
static int MGZ_wall(int fd, const char *p, int n)
{
	int done = 0;
	while(done < n) {
		int w = ps3ntfs_write(fd, p + done, n - done);
		if(w <= 0) return -1;
		done += w;
	}
	return n;
}

// the buffered writes written out ; -1 : failed (they're dropped)
static int MGZ_wflush(MGZ_FILE* mgz_file)
{
	if(mgz_file->cpath) return 0; // (in memory until fclose)
	if(mgz_file->wbuf == NULL || mgz_file->wlen == 0) return 0;
	int n = mgz_file->wlen;
	mgz_file->wlen = 0;
	return MGZ_wall(mgz_file->fd, mgz_file->wbuf, n) < 0 ? -1 : 0;
}

static int MGZ_wput(MGZ_FILE* mgz_file, const char *p, int len)
{
	if(len <= 0) return 0;
	if(mgz_file->cpath) {
		if(mgz_file->wcap - mgz_file->wlen < len) {
			int nc = mgz_file->wcap;
			while(nc - mgz_file->wlen < len) nc *= 2;
			char *g = (char *) realloc(mgz_file->wbuf, nc);
			if(g == NULL) return -1;
			mgz_file->wbuf = g; mgz_file->wcap = nc;
		}
		memcpy(mgz_file->wbuf + mgz_file->wlen, p, len);
		mgz_file->wlen += len;
		return len;
	}
	if(MGZ_WBUF_SIZE - mgz_file->wlen < len) {
		if(MGZ_wflush(mgz_file) < 0) return -1;
		if(MGZ_WBUF_SIZE <= len) return MGZ_wall(mgz_file->fd, p, len);
	}
	memcpy(mgz_file->wbuf + mgz_file->wlen, p, len);
	mgz_file->wlen += len;
	return len;
}

s64 MGZ_fseek(MGZ_FILE* mgz_file, s64 pos, int whence)
{
	if(mgz_file->type==TYPE_NTFS) {
		MGZ_wflush(mgz_file);
		if(mgz_file->rbuf) { // (the buffered bytes not read yet : the drive is ahead of the reader)
			if(whence == SEEK_CUR) pos -= (mgz_file->rlen - mgz_file->rpos);
			mgz_file->rpos = mgz_file->rlen = 0;
		}
		return ps3ntfs_seek64(mgz_file->fd, (s64) pos, whence);
	}
		
	FRESULT res = -1;
	
	if(whence == SEEK_SET ) res = f_lseek(&mgz_file->fp, pos);
	if(whence == SEEK_CUR ) res = f_lseek(&mgz_file->fp, f_tell(&mgz_file->fp) + pos);
	if(whence == SEEK_END ) res = f_lseek(&mgz_file->fp, f_size(&mgz_file->fp));
	
	if( res == FR_OK ) return 0;
	
	return -1;
	
}

size_t MGZ_fread(void *ptr, size_t size, size_t count, MGZ_FILE* mgz_file)
{
	if(mgz_file->type==TYPE_NTFS) {
		MGZ_wflush(mgz_file);
		if(mgz_file->rbuf) {
			size_t want = size * count, got = 0;
			int have = mgz_file->rlen - mgz_file->rpos;
			if(have > 0) { got = (size_t) have < want ? (size_t) have : want; memcpy(ptr, mgz_file->rbuf + mgz_file->rpos, got); mgz_file->rpos += got; }
			if(got < want) {
				if(want - got >= MGZ_RBUF_SIZE) { int r = ps3ntfs_read(mgz_file->fd, (char *) ptr + got, want - got); if(r > 0) got += r; else if(got == 0) return r; }
				else while(got < want && MGZ_rfill(mgz_file) > 0) { size_t k = mgz_file->rlen - mgz_file->rpos; if(k > want - got) k = want - got; memcpy((char *) ptr + got, mgz_file->rbuf + mgz_file->rpos, k); mgz_file->rpos += k; got += k; }
			}
			return got;
		}
		return ps3ntfs_read(mgz_file->fd, (char*)ptr, size*count);
	}
	
	u32 br=0;
	
	if(f_read(&mgz_file->fp, ptr, (u32) size*count, &br)==FR_OK) return (size_t) br;
	
	return -1;
}

size_t MGZ_fwrite(void *ptr, size_t size, size_t count, MGZ_FILE* mgz_file)
{
	if(mgz_file->type==TYPE_NTFS) {
		if(mgz_file->wbuf) return MGZ_wput(mgz_file, (const char *) ptr, (int) (size*count));
		return ps3ntfs_write(mgz_file->fd, (char*)ptr, size*count);
	}
	
	u32 bw=0;
	
	if(f_write(&mgz_file->fp, ptr, (u32) size*count, &bw)==FR_OK) return (size_t) bw;
	
	return -1;
}

char *MGZ_fgets(char *str, int length, MGZ_FILE* mgz_file)
{
	if(mgz_file->type==TYPE_NTFS) {
		char c;
		int count=0;
		MGZ_wflush(mgz_file);
		if(length==0) return NULL;
		
		memset(str, 0, length);
		if(mgz_file->rbuf) { // (from the read buffer : the same lines as below)
			while(count < length - 1 && MGZ_rfill(mgz_file) > 0) {
				c = mgz_file->rbuf[mgz_file->rpos++];
				str[count++] = c;
				if(c == '\n' || c == 0) break;
			}
			if(count == 0) return NULL;
			return str;
		}
		while(ps3ntfs_read(mgz_file->fd, &c, 1))
		{	
			str[count]=c;
			if(count==length) break;
			count++;
			if(c=='\n' || c==0) break;
		}
		if(count == 0) return NULL;
		
		return str;
	}
	
	return f_gets(str, length, &mgz_file->fp);
}

int MGZ_fputs(char *str, MGZ_FILE* mgz_file)
{
	if(mgz_file->type==TYPE_NTFS) {
		if(mgz_file->wbuf) return MGZ_wput(mgz_file, str, strlen(str));
		return ps3ntfs_write(mgz_file->fd, str, strlen(str));
	}
	
	return f_puts(str, &mgz_file->fp);
}

// (12-11 user : the XMB's Recently launched folders made "in the background while the game loads" : bundle mode : each
// buffered file put in one bundle file instead ("MGZB" ; path's length u32, path, data's length u32, data ; big-endian),
// written later by ManaGunZ's RetroArch (frontend platform_ps3.c, while the game runs) or by ManaGunZ's next start
int MGZ_bundle_fd = -1;
static void bundle_put(int fd, const char *b, int n) { while(n > 0) { int r = ps3ntfs_write(fd, b, n); if(r <= 0) break; b += r; n -= r; } }
int MGZ_fclose(MGZ_FILE* mgz_file)
{	
	int ret = -1;
	
	if(mgz_file->cpath && MGZ_bundle_fd >= 0) {
		u32 pl = strlen(mgz_file->cpath), dl = mgz_file->wlen;
		bundle_put(MGZ_bundle_fd, (char *) &pl, 4); bundle_put(MGZ_bundle_fd, mgz_file->cpath, pl);
		bundle_put(MGZ_bundle_fd, (char *) &dl, 4); bundle_put(MGZ_bundle_fd, mgz_file->wbuf, dl);
		wbc_same++;
		FREE(mgz_file->wbuf); FREE(mgz_file->cpath); FREE(mgz_file);
		return 0;
	}
	if(mgz_file->cpath) {
		// the file there : the same size and bytes -> left as it is
		// (no seek : read to the end, one byte more than ours to see it's not longer)
		u8 same = 0;
		int why = 1, at = -1; s64 got = 0; // (why : 1 no file, 2 a size of its own, 3 a byte of its own at "at")
		int fd = ps3ntfs_open(mgz_file->cpath, O_RDONLY, 0);
		if(0 <= fd) {
			int want = mgz_file->wlen + 1;
			char *old = (char *) malloc(want);
			if(old) {
				while(got < want) { int r = ps3ntfs_read(fd, old + got, want - got); if(r <= 0) break; got += r; }
				if(got != mgz_file->wlen) why = 2;
				else {
					int k;
					for(k = 0; k < got && old[k] == mgz_file->wbuf[k]; k++);
					if(k == got) same = 1; else { why = 3; at = k; }
				}
				free(old);
			}
			ps3ntfs_close(fd);
		}
		if(!same && wbc_why_n < 3) { // (the first few : why they're written, for flow.log)
			if(why == 3) snprintf(wbc_why[wbc_why_n++], 200, "%s : other content, first change at byte %d of %d", mgz_file->cpath, at, mgz_file->wlen);
			else snprintf(wbc_why[wbc_why_n++], 200, "%s : %s (on the drive %lld bytes, now %d)", mgz_file->cpath,
				why == 1 ? "not there" : "another size", (long long) got, mgz_file->wlen);
		}
		if(same) { wbc_same++; ret = 0; }
		else {
			fd = ps3ntfs_open(mgz_file->cpath, O_WRONLY | O_CREAT | O_TRUNC, 0777);
			if(0 <= fd) {
				ret = (MGZ_wall(fd, mgz_file->wbuf, mgz_file->wlen) == mgz_file->wlen || mgz_file->wlen == 0) ? 0 : -1;
				if(ps3ntfs_close(fd) != 0) ret = -1;
				wbc_written++;
			}
		}
		FREE(mgz_file->wbuf);
		FREE(mgz_file->cpath);
		FREE(mgz_file);
		return ret;
	}
	if(mgz_file->type==TYPE_NTFS) {
		int wf = MGZ_wflush(mgz_file);
		ret=ps3ntfs_close(mgz_file->fd);
		if(wf < 0) ret = -1;
	}
	FREE(mgz_file->wbuf);
	FREE(mgz_file->rbuf);
	if(mgz_file->type==TYPE_EXFAT) ret=f_close(&mgz_file->fp);
	
	FREE(mgz_file);
	
	if(ret!=0) ret=-1;

	return ret;
}

u64 MGZ_ftell(MGZ_FILE* mgz_file)
{
	if(mgz_file->cpath) return mgz_file->wlen;
	if(mgz_file->type==TYPE_NTFS) { MGZ_wflush(mgz_file); return ps3ntfs_seek64(mgz_file->fd, 0, SEEK_CUR) - (mgz_file->rbuf ? (mgz_file->rlen - mgz_file->rpos) : 0); }
	
	return f_tell(&mgz_file->fp);
}

char MGZ_fgetc(MGZ_FILE* mgz_file)
{
	char c;
	
	if(mgz_file->type==TYPE_NTFS) {
		MGZ_wflush(mgz_file);
		if(mgz_file->rbuf) { if(MGZ_rfill(mgz_file) <= 0) return -1; return mgz_file->rbuf[mgz_file->rpos++]; }
		if( ps3ntfs_read(mgz_file->fd, &c, 1) != 1) return -1;
		return c;
	} else
	if(mgz_file->type==TYPE_EXFAT) {
		u32 br=0;
		if(f_read(&mgz_file->fp, &c, 1, &br)==FR_OK) {
			if(br!=1) return -1;
			return c;
		}
	}
	
	return -1;
}

char MGZ_fputc(char c, MGZ_FILE* mgz_file)
{
	if(mgz_file->type==TYPE_NTFS) {
		if(mgz_file->wbuf) { if(MGZ_wput(mgz_file, &c, 1) == 1) return c; return -1; }
		ps3ntfs_write(mgz_file->fd, (const char *) &c, 1);
	}
	
	if(mgz_file->type==TYPE_EXFAT) return f_putc(c, &mgz_file->fp);
	
	return -1;
}

// todo...
int MGZ_ferror(MGZ_FILE *mgz_file)
{
	return 0;
}

int MGZ_feof(MGZ_FILE *mgz_file)
{
	return 0;	
}

int MGZ_fflush(MGZ_FILE *mgz_file)
{
	if(mgz_file->type==TYPE_NTFS) { if(MGZ_wflush(mgz_file) < 0) return -1; return ps3ntfs_fsync(mgz_file->fd); }
	
	if(mgz_file->type==TYPE_EXFAT) return f_sync(&mgz_file->fp);
	
	return -1;
}

#define FILE		MGZ_FILE

#define fopen		MGZ_fopen
#define fread		MGZ_fread
#define fwrite		MGZ_fwrite
#define fclose		MGZ_fclose
#define fseek		MGZ_fseek
#define ftell 		MGZ_ftell
#define fputc		MGZ_fputc
#define fgetc 		MGZ_fgetc
#define fgets 		MGZ_fgets
#define fputs 		MGZ_fputs
#define truncate 	MGZ_truncate
//#define ferror		MGZ_ferror
//#define feof			MGZ_feof
#define fflush		MGZ_fflush

//*******************************************************************************************
//*******************************************************************************************
//*******************************************************************************************

int MGZ_rename(char *old_path, char *new_path)
{
	if( is_exFAT(old_path) && is_exFAT(new_path)) return f_rename(old_path, new_path);
	return ps3ntfs_rename(old_path, new_path);
}

int MGZ_unlink(char *path)
{
	if( is_exFAT(path) ) return f_unlink(path);
	
	return ps3ntfs_unlink(path);
}

int MGZ_mkdir(char *path, int mode)
{
	if( is_exFAT(path) ) {
		FRESULT res = f_mkdir(path);
		if( res!= FR_OK) return -1;
		// todo convert mode fflib chmod flags...
		res = f_chmod(path, 0, AM_RDO | AM_ARC | AM_SYS | AM_HID);
		return res;
	}
	return ps3ntfs_mkdir(path, mode);
}

#define unlink		MGZ_unlink
#define rename		MGZ_rename
#define mkdir		MGZ_mkdir
#define rmdir		unlink

int MGZ_stat(char *path, struct stat *st)
{
	if(is_exFAT(path)) {
		FILINFO fno;
		
		if(f_stat(path, &fno) != FR_OK) return -1;
		
		st->st_size = fno.fsize;
		st->st_mtime = fno.ftime;
		
		// todo 
		if(fno.fattrib & AM_DIR) {
			st->st_mode = S_IFDIR | 0777;
		} else {
			st->st_mode = S_IFMT | 0777;
		}
		return 0;
	}
	return ps3ntfs_stat(path, st);
}


//*******************************************************************************************
//*******************************************************************************************
//*******************************************************************************************

MGZ_DIR* MGZ_opendir(char *path)
{
	MGZ_DIR *mgz_dir = (MGZ_DIR *) malloc(sizeof(MGZ_DIR));
	if(!mgz_dir) return NULL;
	
	mgz_dir->dir = (struct dirent *) malloc(sizeof(struct dirent));
	if(!mgz_dir->dir) {
		FREE(mgz_dir);
		return NULL;
	}
	
	u8 exfat = is_exFAT(path);
	
	mgz_dir->type = exfat;
	
	if(exfat) {
		int x = f_opendir(&mgz_dir->fdir, path);
		if(x != FR_OK) {
			FREE(mgz_dir->dir);
			FREE(mgz_dir);
		}
		return mgz_dir;
	}
	
	mgz_dir->dir_iter = ps3ntfs_diropen(path);
	if(mgz_dir->dir_iter == NULL) {
		FREE(mgz_dir->dir);
		FREE(mgz_dir);
	}
	
	return mgz_dir;
}

int MGZ_closedir(MGZ_DIR *mgz_dir)
{
	int res = -1;
	if(mgz_dir->type == TYPE_EXFAT) {
		res = f_closedir(&mgz_dir->fdir);
	} else {
		res = ps3ntfs_dirclose(mgz_dir->dir_iter);
	}
	
	FREE(mgz_dir->dir);
	FREE(mgz_dir);
	
	return res;
}

struct dirent *MGZ_readdir(MGZ_DIR *mgz_dir)
{
	memset(mgz_dir->dir, 0, sizeof(struct dirent));
	
	struct dirent *d = mgz_dir->dir;
	
	if(mgz_dir->type == TYPE_EXFAT) {
		FILINFO fno;
		
		if( f_readdir(&mgz_dir->fdir, &fno) != FR_OK ) return NULL;
		
		if( fno.fname[0] == 0 ) return NULL;
		
		d->d_namlen = strlen(fno.fname);
		strcpy(d->d_name, fno.fname);
		
		if(fno.fattrib & AM_DIR) {
			d->d_type = DT_DIR;
		} else {
			d->d_type = DT_REG;
		}
		
		return d;
	}
	
	struct stat s;
	if( ps3ntfs_dirnext(mgz_dir->dir_iter, d->d_name, &s)  != 0) return NULL;
	
	if(S_ISDIR(s.st_mode)) {
		d->d_type = DT_DIR;
	} else {
		d->d_type = DT_REG;
	}
	return d;
}

#define DIR			MGZ_DIR

#define	opendir		MGZ_opendir
#define readdir		MGZ_readdir
#define	closedir	MGZ_closedir
