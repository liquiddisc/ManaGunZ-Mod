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

salsa64.SELF : the Nintendo 64 emulator ManaGunZ starts N64 ROMs with : Salsa64 v0.2.16 by ricowp81 (github.com/ricowp81/Salsa64,
commit 69b4d84), GPL-2.0, with ManaGunZ Mod's changes : docs/salsa64_mgz.patch in its source (github.com/liquiddisc/ManaGunZ-Mod)

exFAT drives and cards (the PS3's SD / CompactFlash slots too) : these cores and salsa64.SELF read a game there themselves, read only, with
FatFs R0.14 (Copyright (C) 2019, ChaN, all right reserved ; its license : docs/libexfat_ro/LICENSE.txt) and ManaGunZ Mod's docs/libexfat_ro

Added 2026-12-24, each linked in the same RetroArch 1.22.2 (sources : github.com/libretro, their commits and licenses) :
  vice_x64 (Commodore 64)       vice-libretro cd72607, GPL-2.0        mednafen_supergrafx (SuperGrafx)  beetle-supergrafx-libretro 9c11dcd, GPL-2.0
  vecx (Vectrex)                libretro-vecx dccff54, LICENSE.md     tyrquake (Quake)                  tyrquake cb8e54f, GPL-2.0
  nxengine (Cave Story)         nxengine-libretro fd1c068             81 (ZX81)                         81-libretro 23d3c04, LICENSE
  freechaf (Channel F)          FreeChaF 76c7a84, LICENSE             gw (Game & Watch)                 gw-libretro 864cffd, LICENSE

The changes made to RetroArch and to these cores : docs/patches in ManaGunZ Mod's source. ManaGunZ Mod is free and not for sale.
