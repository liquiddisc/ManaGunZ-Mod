#define _GNU_SOURCE
#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <fcntl.h>
#include <errno.h>
#include <pthread.h>
#include <sys/stat.h>
#include "../mgz_exfat.h"
#include "gen.h"
extern long nread; extern int fail_after; static int bad;
#define OK(c) do{ if(!(c)){printf("BAD line %d: %s\n",__LINE__,#c);bad++;} }while(0)
static void rnd(int id,int fd,int n,unsigned seed){ static __thread unsigned char b[300000+64]; int e; for(int k=0;k<n;k++){ unsigned long long o=(((unsigned long long)rand_r(&seed)<<20)^rand_r(&seed))%(F[id].sz+2000); int m=rand_r(&seed)%4; size_t l=m==0?rand_r(&seed)%16:m==1?rand_r(&seed)%5000:m==2?2048:rand_r(&seed)%300000; if(rand_r(&seed)%5==0)o&=~2047ULL; unsigned al=rand_r(&seed)%3?0:rand_r(&seed)%63;
  if(mgz_exfat_lseek(fd,o,SEEK_SET,&e)!=(long long)o){bad++;return;} long long r=mgz_exfat_read(fd,b+al,l,&e), w=o>=F[id].sz?0:(F[id].sz-o<l?F[id].sz-o:l); if(r!=w){printf("BAD len file %d off %llu len %zu got %lld want %lld\n",id,o,l,r,w);bad++;return;} for(long long i=0;i<r;i++)if(b[al+i]!=gb(id,o+i)){printf("BAD data file %d at %llu\n",id,o+i);bad++;return;} } }
static void*th(void*a){ long i=(long)a; int e,id=(i%2)?4:(i%4?1:5); char p[600]; snprintf(p,600,"/exFAT130:/%s",F[id].nm); int fd=mgz_exfat_open(p,O_RDONLY,&e); if(fd<0){bad++;return 0;} rnd(id,fd,300,i*77+5); mgz_exfat_close(fd,&e); return 0; }
int main(){ int e=0; struct stat s; char p[600]; static unsigned char b[1<<20];
 OK(mgz_exfat_mount("/dev_usb000/x")==-1); OK(mgz_exfat_mount("/exFAT130:/ROMS/x")==0); OK(mgz_exfat_mount("exFAT130:/")==0); OK(mgz_exfat_mount("/exFAT1:/")!=0);
 OK(mgz_exfat_open("/dev_hdd0/x",O_RDONLY,&e)==-2); OK(mgz_exfat_stat("/exFATx",&s,&e)==-2); OK(mgz_exfat_open("/exFAT130:/no/x",O_RDONLY,&e)==-1&&e==ENOENT); OK(mgz_exfat_open("/exFAT3:/ROMS",O_RDONLY,&e)==-1);
 OK(mgz_exfat_open("/exFAT130:/ROMS/SNES/tiny.sfc",O_RDWR,&e)==-1&&e==EROFS); OK(mgz_exfat_open("/exFAT130:/ROMS",O_RDONLY,&e)==-1); OK(mgz_exfat_read(5,b,1,&e)==-2); OK(mgz_exfat_read(0x6503,b,1,&e)==-1&&e==EBADF);
 OK(!mgz_exfat_stat("/exFAT130:/",&s,&e)&&S_ISDIR(s.st_mode)); OK(!mgz_exfat_stat("exFAT130:/ROMS/N64/",&s,&e)&&S_ISDIR(s.st_mode)); OK(!mgz_exfat_stat("/exFAT130://roms/n64/super mario 64 (usa).Z64",&s,&e)&&s.st_size==8388608&&S_ISREG(s.st_mode));
 for(int i=0;i<NF;i++){ snprintf(p,600,"%sexFAT130:/%s",i&1?"/":"",F[i].nm); OK(!mgz_exfat_stat(p,&s,&e)&&(unsigned long long)s.st_size==F[i].sz); int fd=mgz_exfat_open(p,O_RDONLY,&e); OK(fd>=0); if(fd<0)continue; OK(!mgz_exfat_fstat(fd,&s,&e)&&(unsigned long long)s.st_size==F[i].sz); OK(mgz_exfat_lseek(fd,0,SEEK_END,&e)==(long long)F[i].sz); OK(mgz_exfat_read(fd,b,10,&e)==0); OK(mgz_exfat_lseek(fd,-1,SEEK_SET,&e)==-1); mgz_exfat_lseek(fd,0,SEEK_SET,&e);
  if(i<5){ unsigned long long o=0; long long r; size_t want[]={1000000,7,2048,65536,131072}; int k=0; while((r=mgz_exfat_read(fd,b,want[k++%5],&e))>0){ for(long long j=0;j<r;j++)if(b[j]!=gb(i,o+j)){printf("BAD seq %d %llu\n",i,o+j);bad++;goto n;} o+=r; } OK(r==0&&o==F[i].sz); } n: if(F[i].sz>100)rnd(i,fd,400,i+1); OK(!mgz_exfat_close(fd,&e)); }
 int fd=mgz_exfat_open("/exFAT130:/PSXISO/Frag.bin",O_RDONLY,&e); long a=nread; for(int i=0;i<4000;i++){mgz_exfat_read(fd,b,256,&e);} printf("4000 reads of 256 bytes : %ld device reads\n",nread-a); a=nread; for(int i=0;i<200;i++){mgz_exfat_lseek(fd,((i*7919LL)%19000)*2048,SEEK_SET,&e);mgz_exfat_read(fd,b,2048,&e);} printf("200 seeks in the file in pieces : %ld device reads\n",nread-a); mgz_exfat_close(fd,&e);
 struct mgz_xdir*d; int n=0,isd; char nm[1025]; OK(mgz_exfat_opendir("/dev_hdd0",&d,&e)==-2); OK(mgz_exfat_opendir("/exFAT130:/nope",&d,&e)==-1); OK(!mgz_exfat_opendir("/exFAT130:/ROMS/SNES",&d,&e)); OK(mgz_exfat_isdir(d)); while(mgz_exfat_readdir(d,nm,1025,&isd))n++; OK(n==602); mgz_exfat_rewind(d); n=0; while(mgz_exfat_readdir(d,nm,1025,&isd))n++; OK(n==602); mgz_exfat_closedir(d); OK(!mgz_exfat_isdir(d));
 int fds[40]; for(int i=0;i<40;i++)fds[i]=mgz_exfat_open("/exFAT130:/ROMS/SNES/tiny.sfc",O_RDONLY,&e); OK(fds[31]>=0&&fds[32]==-1); for(int i=0;i<32;i++)OK(!mgz_exfat_close(fds[i],&e));
 pthread_t t[8]; for(long i=0;i<8;i++)pthread_create(t+i,0,th,(void*)i); for(int i=0;i<8;i++)pthread_join(t[i],0);
 fd=mgz_exfat_open("/exFAT130:/PSXISO/Big.iso",O_RDONLY,&e); fail_after=0; OK(mgz_exfat_read(fd,b,100,&e)==-1&&e==EIO); fail_after=-1; mgz_exfat_lseek(fd,0,SEEK_SET,&e); OK(mgz_exfat_read(fd,b,100,&e)==100&&b[50]==gb(5,50)); mgz_exfat_close(fd,&e);
 printf("%s (%d)\n",bad?"FAILED":"ALL PASSED",bad); return bad!=0; }
