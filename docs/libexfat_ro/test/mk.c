#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <sys/stat.h>
#include "../ff.h"
#include "../mgz_exfat.h"
#include "gen.h"
static unsigned char b[1<<20];
static void ck(FRESULT r,const char*w){ if(r){printf("MK %s: %d\n",w,r);exit(1);} }
static void add(int id,FIL*f,unsigned long long o,UINT n){ UINT w; for(UINT i=0;i<n;i++)b[i]=gb(id,o+i); ck(f_write(f,b,n,&w),"write"); if(w!=n){puts("full");exit(1);} }
int main(){ if(mgz_exfat_mount("/exFAT130:/")){puts("mount");return 1;} const char*d[]={"0:/ROMS","0:/ROMS/N64","0:/ROMS/N64/Mario","0:/ROMS/SNES","0:/PSXISO"}; for(int i=0;i<5;i++)ck(f_mkdir(d[i]),d[i]);
 char p[600]; for(int i=0;i<NF;i++){ if(i==4)continue; FIL f; snprintf(p,600,"0:/%s",F[i].nm); ck(f_open(&f,p,FA_WRITE|FA_CREATE_NEW),p); for(unsigned long long o=0;o<F[i].sz;){UINT n=F[i].sz-o>sizeof b?sizeof b:F[i].sz-o; add(i,&f,o,n);o+=n;} ck(f_close(&f),"close"); }
 FIL a,z; ck(f_open(&a,"0:/PSXISO/Frag.bin",FA_WRITE|FA_CREATE_NEW),"a"); ck(f_open(&z,"0:/PSXISO/zz.pad",FA_WRITE|FA_CREATE_NEW),"z");
 for(unsigned long long o=0;o<F[4].sz;){UINT n=F[4].sz-o>40000?40000:F[4].sz-o; add(4,&a,o,n);o+=n; add(9,&z,o,33000);} ck(f_close(&a),"ca"); ck(f_close(&z),"cz");
 for(int i=0;i<600;i++){FIL f;snprintf(p,600,"0:/ROMS/SNES/Game number %04d with a long name (Europe) (Rev A).sfc",i);ck(f_open(&f,p,FA_WRITE|FA_CREATE_NEW),p);ck(f_close(&f),"c");}
 f_mount(0,"0:",0); return 0; }
