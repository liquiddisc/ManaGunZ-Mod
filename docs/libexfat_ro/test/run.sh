#!/bin/bash
# PC test : run.sh <scratch folder> : 2 exFAT images (512 and 4096-byte sectors) filled, checked by fsck.exfat, read back by mgz_exfat.c
T=$1; cd "$(dirname "$0")"; C="gcc -O2 -w -std=gnu11 -I.."; S="../ff.c ../ffunicode.c ../mgz_exfat.c shim.c"
$C -DFF_FS_READONLY=0 $S mk.c -o $T/mk -lpthread & a=$!; $C -g -fsanitize=address,undefined $S t.c -o $T/t -lpthread & b=$!; wait $a || exit 1; wait $b || exit 1
one(){ I=$T/c$1.img; rm -f $I; truncate -s 6G $I; mkfs.exfat -c $2 $([ $1 = 4096 ] && echo "-s 4096") $I > $T/m$1 2>&1 || cat $T/m$1; export XIMG=$I XSS=$1; $T/mk && fsck.exfat -n $I 2>&1 | tail -2; timeout 100 $T/t 2>&1 | tail -15; rm -f $I; }
( one 512 32K > $T/o512 2>&1 ) & ( one 4096 128K > $T/o4096 2>&1 ) & wait
echo "== 512"; cat $T/o512; echo "== 4096"; cat $T/o4096
