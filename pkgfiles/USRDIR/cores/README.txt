picodrive_libretro_psl1ght.SELF : the 32X core ManaGunZ starts 32X ROMs with

RetroArch CE's PicoDrive (1.99, 2022) runs the 32X without its PS3 dynarec (too slow : the games
don't run). This is today's PicoDrive (its PS3 dynarec, added in 2023 : executable memory from
Cobra's PS3MAPI) linked in the PSL1GHT RetroArch. It reads its settings from
/dev_hdd0/game/SSNE10001/USRDIR/retroarch.cfg (ManaGunZ writes it at each 32X launch).

Built from :
  PicoDrive  libretro/picodrive master (1890c29322, 2026-09-26) - its license : COPYING in its source
  RetroArch  libretro/RetroArch v1.22.2 (69a4f0ea1e) - GPLv3 (master, 2026-10 : its new file
             code couldn't read the game on the PS3, "Could not read content file")
  make -f Makefile.libretro platform=psl1ght (CC with -D__PSL1GHT__ -mcpu=cell), then
  make -f Makefile.psl1ght with it as libretro_psl1ght.a ; libretro's PSL1GHT build image toolchain
  (reallibretroretroarch/libretro-build-psl1ght) ; signed with scetool (--self-type=APP).
  ps3mapi_ps3_lib.h (not in PSL1GHT) : PS3MAPI's page allocate / free (syscall 8, 0x7777, 0x0033 /
  0x0034), as webMAN-MOD's include/ps3mapi/ps3mapi_payload.h has them.
