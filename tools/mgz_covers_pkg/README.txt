mgz_covers_pkg - a covers pkg for ManaGunZ, made on a PC
=========================================================

1. On the PS3 : ManaGunZ > Settings (START) > Download covers. At the end it asks
   "Save the covers list for the PC ?" : pick "Games missing a cover" (or "All games").
   ManaGunZ_covers_list.txt is written at the root of your USB drives.

2. On the PC : put ManaGunZ_covers_list.txt next to the program and run it.
     Windows : double-click mgz_covers_pkg.exe
     Linux   : ./mgz_covers_pkg ManaGunZ_covers_list.txt
   It downloads the covers (gamecovers.free.fr, GameTDB, xlenore, libretro), makes them the
   size ManaGunZ uses and writes ManaGunZ_covers.pkg (and the covers in ManaGunZ_covers/).
   Covers it couldn't find are listed in ManaGunZ_covers/not_found.txt.

3. On the PS3 : copy ManaGunZ_covers.pkg to a USB drive, then
   Package Manager > Install Package Files. The covers go into
   /dev_hdd0/game/MANAGUNZ0/USRDIR/covers ; ManaGunZ itself isn't changed.
   Then in ManaGunZ : Settings > Download covers > Scan all covers > None (just check).

Options (before or after the list's name) :
  -o NAME.pkg   the package's name (default ManaGunZ_covers.pkg)
  -all          every game in the list, also the ones that already have a cover
  -no2d         no 2D covers (fronts)
  -no3d         no 3D covers (PS3 boxes)
  -j 8          downloads at the same time

Games without a disc ID (homebrew...) are skipped : ManaGunZ keeps their covers next to the game.
Build : go build (Linux) ; GOOS=windows GOARCH=amd64 go build (Windows), CGO_ENABLED=0.
