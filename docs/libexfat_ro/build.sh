#!/bin/bash
# libmgzexfat.a for the RetroArch cores (GCC 7.2 : old/) and Salsa64 (GCC 13.2 : new/) ; only mgz_exfat_init is visible (no clash with a core's own FatFs)
cd "$(dirname "$0")"; export LD_LIBRARY_PATH=$HOME/ps3build/cglib
mk(){ local D=$1 P=$2/ppu/bin/powerpc64-ps3-elf- I=$2/ppu/include o=$1/o; [ -x ${P}gcc ] || P=$2/ppu/bin/ppu-; mkdir -p $o
 for f in ff ffunicode mgz_exfat hook_ps3 dev_ps3; do ${P}gcc -O2 -mcpu=cell -std=gnu11 -Wall -Wno-unused -fno-strict-aliasing -I. -I$I -c $f.c -o $o/$f.o || return 1; done
 ${P}ld -r $o/ff.o $o/ffunicode.o $o/mgz_exfat.o $o/hook_ps3.o $o/dev_ps3.o -o $D/all.o && ${P}objcopy --keep-global-symbol=mgz_exfat_init --keep-global-symbol=.mgz_exfat_init $D/all.o $D/mgzexfat.o && rm -f $D/libmgzexfat.a && ${P}ar rcs $D/libmgzexfat.a $D/mgzexfat.o && ${P}nm $D/mgzexfat.o | grep -v " [a-zR] " ; }
mk old $HOME/ps3build/root/opt/ps3dev; echo "== old rc $?"; mk new $HOME/ps3build/ps3dev13; echo "== new rc $?"
