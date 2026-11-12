mgz_covers_pkg - the covers ManaGunZ couldn't download, from a PC
==================================================================

Double-click the program (mgz_covers_pkg.exe on Windows) : its window opens in your web
browser. Pick one of the two ways there, click the button and follow the progress bar :

  Make a pkg (the PS3 can stay off) : it finds ManaGunZ_covers_list.txt by itself (next to
  the program, on the desktop, in Downloads or on a USB drive plugged into the PC), downloads
  the covers and makes ManaGunZ_covers.pkg next to the program. Copy it to a USB drive and
  install it on the PS3 with Package Manager > Install Package Files.

  Send to the PS3 : the PS3 on, with webMAN (or ManaGunZ open) : the covers go straight in.

Press Quit on the page (or close the black window) when you're done.
The same ways from a terminal are below.

The easy way (PS3 and PC on the same home network)
--------------------------------------------------

1. On the PS3 : open ManaGunZ once and let it check the covers (at the top it says
   "Covers checked"), or run Settings > Download covers.
   Keep the PS3 on, with webMAN running or ManaGunZ open.

2. On the PC : run the program.
     Windows : double-click mgz_covers_pkg.exe
     Linux   : ./mgz_covers_pkg
   It finds the PS3 on the network by itself, reads which covers are missing,
   downloads them and puts them straight into ManaGunZ on the PS3.
   Windows may ask to allow it on the network : allow it (private network).

3. Start ManaGunZ again : the new covers are there.

If the PS3 isn't found, the program asks for its IP address (ManaGunZ shows it as
"FTP ftp://<IP>"), or run it with the address : mgz_covers_pkg -ps3 192.168.1.20

The covers it downloads are kept in ManaGunZ_covers next to the program : if a run stops
halfway, run it again and it only sends what is left, without downloading them again.

The window stays open at the end until you press Enter.

The USB way (no network)
------------------------

1. On the PS3 : ManaGunZ > Settings (START) > Download covers. At the end it asks
   "Save the covers list for the PC ?" : pick "Games missing a cover".
   ManaGunZ_covers_list.txt is written at the root of your USB drives.

2. On the PC : put ManaGunZ_covers_list.txt next to the program and run
     mgz_covers_pkg -pkg
   (or drop the list on the program). It writes ManaGunZ_covers.pkg.

3. On the PS3 : copy ManaGunZ_covers.pkg to a USB drive, then
   Package Manager > Install Package Files.
   The pkg also has the list, edited to say which covers are there now (the list
   next to the program is updated too) : ManaGunZ reads it when it starts, no check needed.

Options
-------
  -ps3 IP       the PS3's address (else it's looked for on the network)
  -check        only find the PS3 and count the missing covers
  -pkg          the USB way (a .pkg from ManaGunZ_covers_list.txt)
  -o NAME.pkg   the package's name (USB way, default ManaGunZ_covers.pkg)
  -all          every game, also the ones that already have a cover
  -no2d         no 2D covers (fronts)
  -no3d         no 3D covers (PS3 boxes)
  -j 8          downloads at the same time
  -nowait       don't wait for Enter at the end

Covers come from gamecovers.free.fr, GameTDB, xlenore and libretro-thumbnails.
Games without a disc ID (homebrew...) are skipped : ManaGunZ keeps their covers next to the game.
Build : go build (Linux) ; GOOS=windows GOARCH=amd64 go build (Windows), CGO_ENABLED=0.
