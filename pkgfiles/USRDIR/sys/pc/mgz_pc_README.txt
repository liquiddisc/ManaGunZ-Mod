ManaGunZ PC Tool (mgz_windows.exe / mgz_linux) : ManaGunZ Mod's slow work, done on a PC
====================================================================================

EACH RUN ONLY GETS THE COVERS STILL MISSING : the covers found by an earlier run (already in a pkg you
made) are remembered and never downloaded again, so just run it again to try for the rest.

Double-click the program (mgz_windows.exe on Windows ; mgz_linux on Linux, or ./mgz_linux in a terminal) : its window
opens in your web browser. It has two tabs :

  Download covers                   : the covers ManaGunZ Mod is missing, in MGZModCovers.pkg to install on the PS3.
  MAME / Doom / Quake & fragmented games : finds MAME ROMs, Doom files and Quake games that won't run, and fixes games split in many pieces on a drive.

Press Quit on the page (or close the black window) when you're done.


Download covers
===============

Makes a covers pkg using a covers list made on the PS3 :

  1. Load your covers list. On the PS3 : ManaGunZ Mod > Settings > Games/Covers scan & PC tool > Scan/Download covers > Covers download list for PC tool
     (Games missing a cover, or All games).
     ManaGunZ_covers_list.txt is saved at the root of your USB
     drives. Plug the drive into the PC : the tool finds the list there (or next to it, on the desktop, in
     Downloads), or pick the file yourself.

Pick where to put MGZModCovers.pkg, then press "Make the covers .pkg" :
  - a FAT32 drive connected to the PC (the list offers only those) : the pkg goes at its root, where the PS3's
    Package Manager > Install Package Files looks for pkgs. Plug that drive into the PS3 and install it.
  - Browse ... : any other folder. Then copy the pkg to a FAT32 drive's root yourself.
It downloads the missing covers, makes them the size ManaGunZ uses and packs them in the pkg. With "Delete the
downloaded pictures once the pkg is made" ticked (the default) only the pkg is left.

XMB icons : "Put the XMB icons in the pkg" (ticked by default) makes the XMB icon of each PS1 / PS2 / PSP / PS3 game for
the ManaGunZ Mod XMB folders (covers/xmbfit) here on the PC, and puts them in the pkg : the PS3 doesn't have to make them
(the slow part of building the folders). It covers the new covers, and the games whose cover is already on the PS3 but
without an icon (ManaGunZ Mod's list of them, read with the covers list ; no list yet : every game with a cover) : their
covers downloaded again here, nothing read from the PS3 but the lists. In a terminal : -noicons (no icons).

3. Install it on the PS3: Package Manager > Install Package Files. The covers go in ManaGunZ Mod's
   folder (/dev_hdd0/game/MANAGUNZM/USRDIR/covers) with the list saying which are there. Delete the pkg afterwards.

4. Apply: Launch ManaGunZ Mod once. Covers appear immediately, and XMB folder icons update automatically.
   (No XMB folders yet? Go to Settings > XMB & webMAN > Build XMB games-list entries/shortcuts). Quit ManaGunZ Mod
   to see the new icons on the XMB.

From a terminal (Windows : mgz_windows.exe instead of mgz_linux) :
  mgz_linux                     the window
  mgz_linux -nowait ManaGunZ_covers_list.txt [-o MGZModCovers.pkg]     the pkg from a list file
  -keep         keep the downloaded pictures (MGZModCovers/covers next to the pkg : not downloaded again next time)
  -all          every game, also the ones that already have a cover
  -no2d / -no3d no 2D covers (fronts) / no 3D covers (PS3 boxes)
  -j 8          downloads at the same time

Covers come from gamecovers.free.fr, GameTDB, xlenore and libretro-thumbnails.
Games without a disc ID (homebrew...) are skipped : ManaGunZ keeps their covers next to the game.
Build : go build (Linux) ; GOOS=windows GOARCH=amd64 go build (Windows), CGO_ENABLED=0.


Fragmented games
================

In the "MAME / Doom / Quake & fragmented games" tab, under the drives : "Fix fragmented games".
A game split in many pieces on a drive can fail to mount or stutter on the PS3 (NTFS drives especially).

1. Plug the drives into the PC, tick them, press "Fix fragmented games" ("Scan only" : just the list).
2. It counts each game's pieces (PS3ISO, PS2ISO, PSXISO, PSPISO, their sub-folders too) and copies the ones in over
   100 pieces into fewer, the most split first. Each copy is read back and compared with the original before it
   takes its place ; a copy that isn't better is deleted and the game left as it was. Never two copies at the end.
3. It needs free space on the drive : at least the biggest game + 1 GB (more free space : fewer pieces).
   It can take hours (a whole game is copied each time). Stop keeps the original of the game being copied.
4. Back on the PS3, for NTFS / exFAT drives : ManaGunZ Mod > Settings > Drives & HDD Cache > Rebuild NTFS / exFAT maps after defrag.
   It makes the fixed games' maps again (where their pieces are on the drive) in seconds, nothing copied ;
   without it their XMB mounts fail. FAT32 drives need nothing. (The same after a Windows defragment.)

A game that couldn't be made better (a full drive) isn't tried again : the drive's ManaGunZ_pc_fragmented_tried.txt
lists them ; delete it to try them all again. Windows and Linux, nothing to install, no administrator needed.

BIOS checklist
==============
ManaGunZ_BIOS_checklist.txt (next to this program) : the BIOS files the systems ManaGunZ Mod plays need, with their
names, sizes and MD5s, then every BIOS file ManaGunZ recognises. Check your files' MD5 (Windows : certutil -hashfile
<file> MD5 ; Linux : md5sum <file>), put them in a folder named BIOS at the root of a USB drive, then on the PS3 :
Settings > ROMS : place the BIOS files. BIOS files aren't included (copyrighted) : use a copy from your own console.
