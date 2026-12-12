ManaGunZ PC tool (mgz_windows.exe / mgz_linux) : ManaGunZ Mod's slow work, done on a PC
====================================================================================

EACH RUN ONLY GETS THE COVERS STILL MISSING : the covers found by an earlier run (already in a pkg you
made) are remembered and never downloaded again, so just run it again to try for the rest.

Double-click the program (mgz_windows.exe on Windows ; mgz_linux on Linux, or ./mgz_linux in a terminal) : its window
opens in your web browser. It has two tabs :

  Create games list for ManaGunZ : a list of the games on the drives you tick, that ManaGunZ Mod uses at launch.
  Make a covers .pkg             : the covers ManaGunZ Mod is missing, in MGZModCovers.pkg to install on the PS3.

Press Quit on the page (or close the black window) when you're done.


Create games list for ManaGunZ
==============================

ManaGunZ Mod put this program at the root of your drives (Settings > Put the ManaGunZ PC tool on drives).

1. Quit ManaGunZ Mod, turn the PS3 off and plug the drives into your PC.
2. Double-click the program, tick the drives, press "Create the games list" and wait for "Done".
   It reads every disc image and game folder in the drives' game folders (PS3ISO, PS2ISO, PSXISO, PSXGAMES,
   PSPISO, GAMES, GAMEZ, and your own ones from ManaGunZ_scan_dirs.txt) and leaves one small file at each
   drive's root : ManaGunZ_pc_scan_import.txt.
3. Plug the drives back into the PS3 (any USB port) and start ManaGunZ Mod. At launch it applies the list
   straight away : the drive's games are replaced by the list's, without reading the drive's folders (a few
   files are checked to be sure the list is that drive's). On FAT32 drives the ROMS folders are in the list
   too. It keeps the list in its own folder (USRDIR/setting/pc_scan) and deletes the file from the drive.

"Only read new or changed games" (ticked by default) : the PC keeps each drive's last list, and a game with the
same name and size as then is taken from it instead of being read again, so a rescan takes seconds. Untick it
(or use -fresh in a terminal) to read every game again.

Run it again whenever you add or remove games on the PC : until then ManaGunZ Mod shows the drive as the list
had it (or use Settings > Scan games on the PS3). It never changes your games.

  mgz_linux scan -all              every drive with game folders
  mgz_linux scan E:\ F:\           Windows : those drives          (Linux : their folders, /run/media/you/PSX)


Make a covers .pkg
==================

Makes a covers pkg using the ManaGunZ Mod covers list made on the PS3. Two ways to get the list :

  From the PS3 over the network (FTP, faster) : the PS3 on, on the same network, with webMAN running or
     ManaGunZ Mod open. The tool finds it by itself (or type its IP address : ManaGunZ shows "FTP ftp://<IP>").
     Windows may ask to allow the program on the network : allow it (private network).
  A covers list file : on the PS3, ManaGunZ Mod > Settings > Download covers ; at the end answer
     "Save a list of the missing covers for a PC ?" : ManaGunZ_covers_list.txt is saved at the root of your
     USB drives. The tool finds it there (or next to it, on the desktop, in Downloads), or pick the file.

Pick where to put MGZModCovers.pkg, then press "Make the covers .pkg" :
  - a FAT32 drive connected to the PC (the list offers only those) : the pkg goes at its root, where the PS3's
    Package Manager > Install Package Files looks for pkgs. Plug that drive into the PS3 and install it.
  - The PS3 over the network (FTP) : sent straight into the PS3's packages folder, /dev_hdd0/packages
    (Package Manager > Install Package Files lists it there too). Nothing is left on the PC.
  - Browse ... : any other folder. Then copy the pkg to a FAT32 drive's root yourself.
It downloads the missing covers, makes them the size ManaGunZ uses and packs them in the pkg. With "Delete the
downloaded pictures once the pkg is made" ticked (the default) only the pkg is left.

XMB icons : "Put the XMB icons in the pkg" (ticked by default) makes the XMB icon of each PS1 / PS2 / PSP / PS3 game for
the ManaGunZ Mod XMB folders (covers/xmbfit) here on the PC, and puts them in the pkg : the PS3 doesn't have to make them
(the slow part of building the folders). It covers the new covers, and the games whose cover is already on the PS3 but
without an icon (ManaGunZ Mod's list of them, read with the covers list ; no list yet : every game with a cover) : their
covers downloaded again here, nothing read from the PS3 but the lists. In a terminal : -noicons (no icons).

On the PS3 : Package Manager > Install Package Files, pick MGZModCovers.pkg. It puts the covers in ManaGunZ Mod's
folder (/dev_hdd0/game/MANAGUNZM/USRDIR/covers) with the list saying which are there. Then delete the pkg.
Then start ManaGunZ Mod once : a message says what it did.
  - In ManaGunZ Mod : the covers show straight away. Nothing to do.
  - On the XMB (the ManaGunZ Mod XMB folders) :
      folders already built : ManaGunZ Mod puts the new icons on them by itself ; quit ManaGunZ Mod to see them.
      never built, or games added since : Settings > XMB & webMAN > Build ManaGunZ Mod XMB folders alongside
      webMAN Games, then quit ManaGunZ Mod.

From a terminal (Windows : mgz_windows.exe instead of mgz_linux) :
  mgz_linux                     the window
  mgz_linux -nowait [-ps3 IP]      the pkg, the list read from the PS3
  mgz_linux -pkg ManaGunZ_covers_list.txt [-o MGZModCovers.pkg]     the pkg from a list file
  -keep         keep the downloaded pictures (MGZModCovers/covers next to the pkg : not downloaded again next time)
  -check        only read the list from the PS3 and count the missing covers
  -all          every game, also the ones that already have a cover
  -no2d / -no3d no 2D covers (fronts) / no 3D covers (PS3 boxes)
  -j 8          downloads at the same time

Make XMB pictures for ROMs
--------------------------
The big picture next to a ROM on the PS3's XMB (the ManaGunZ Mod XMB folders) is made from its cover. The PS3 takes about
2.5 seconds for each one (hours for thousands of ROMs) ; this tab makes them on the PC and sends them to the PS3 over
the network. ManaGunZ Mod writes the list of the missing ones when it builds the ManaGunZ Mod XMB folders, so build the folders
once first. The pictures show on the XMB right away (no need to make the folders again). The PS3 must be on, with
webMAN or ManaGunZ Mod running.
  mgz_linux pictures [-ps3 IP] [-j 4]

Covers come from gamecovers.free.fr, GameTDB, xlenore and libretro-thumbnails.
Games without a disc ID (homebrew...) are skipped : ManaGunZ keeps their covers next to the game.
Build : go build (Linux) ; GOOS=windows GOARCH=amd64 go build (Windows), CGO_ENABLED=0.


Fragmented games
================

In the "Create games list for ManaGunZ" tab, under the drives : "Fix fragmented games".
A game split in many pieces on a drive can fail to mount or stutter on the PS3 (NTFS drives especially).

1. Plug the drives into the PC, tick them, press "Fix fragmented games" ("Only list them" : just the list).
2. It counts each game's pieces (PS3ISO, PS2ISO, PSXISO, PSPISO, their sub-folders too) and copies the ones in over
   100 pieces into fewer, the most split first. Each copy is read back and compared with the original before it
   takes its place ; a copy that isn't better is deleted and the game left as it was. Never two copies at the end.
3. It needs free space on the drive : at least the biggest game + 1 GB (more free space : fewer pieces).
   It can take hours (a whole game is copied each time). Stop keeps the original of the game being copied.
4. Back on the PS3, for NTFS / exFAT drives : ManaGunZ > Settings > "Remap defragmented NTFS / exFAT drives".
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
