ManaGunZ PC tool (mgz_pc) : ManaGunZ's slow work, done on a PC
===============================================================

Double-click the program (mgz_pc.exe on Windows ; mgz_pc on Linux, or ./mgz_pc in a terminal) : its window
opens in your web browser. It has three tabs :

  Scan games            : reads your drives' games (pick the drives) and gives ManaGunZ the list.
  Covers : make a pkg   : downloads the covers ManaGunZ is missing into a pkg (the PS3 can stay off).
  Covers : send to PS3  : the same, put straight into ManaGunZ over the network.

Press Quit on the page (or close the black window) when you're done.


Scan games
==========

ManaGunZ put this program at the root of your drive (Settings > Put the ManaGunZ PC tool on drives).

1. Quit ManaGunZ, turn the PS3 off and plug the drive into your PC.
2. Windows : open the drive and double-click mgz_pc.exe (the window : tick the drives, Scan).
   Linux   : open a terminal in the drive's root and run   ./mgz_pc scan
             (if it says "permission denied" : chmod +x mgz_pc   first)
3. Wait for "Done". It reads every disc image and game folder in the drive's game folders (PS3ISO, PS2ISO,
   PSXISO, PSXGAMES, PSPISO, GAMES, GAMEZ, and your own ones from ManaGunZ_scan_dirs.txt) and makes the
   drive's game list. It gives it to ManaGunZ one of these ways :
     - the PS3 is on (webMAN's or ManaGunZ's FTP server) : straight into ManaGunZ's folder over the network ;
     - else : once at the drive's root (ManaGunZ_pc_scan_import.txt : ManaGunZ takes it into its folder at its
       next scan and deletes it from the drive).
     - a pkg, only if you want one : it asks at the end (or run it with -pkg). ManaGunZ_pc_scan.pkg is then next
       to this program : Package Manager > Install Package Files (from a FAT32 drive's root) ; then delete it.
4. Plug the drive back into the PS3 (any USB port), start ManaGunZ and use Scan for new games or Rescan
   everything. The games in the list aren't opened again on the PS3 : the scan is much faster. A game added
   or changed since is read on the PS3 as before, so nothing is missed. The lists stay in ManaGunZ's folder
   (USRDIR/setting/pc_scan) ; the drive is recognised by its games, whatever port it's in.

Run it again whenever you add games on the PC.

  mgz_pc scan -all              every drive with game folders
  mgz_pc scan E:\ F:\           Windows : those drives          (Linux : their folders, /run/media/you/PSX)
  mgz_pc scan -ps3 10.0.0.40    the PS3's address (else it's looked for on the network)
  mgz_pc scan -pkg              the pkg too, without the question ;   -nonet : not over the network

It never changes your games. ROMS folders are left to the PS3 (they're listed by file name there, already quick).


Covers
======


Double-click the program (mgz_pc.exe on Windows) : its window opens in your web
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
     Windows : double-click mgz_pc.exe
     Linux   : ./mgz_pc
   It finds the PS3 on the network by itself, reads which covers are missing,
   downloads them and puts them straight into ManaGunZ on the PS3.
   Windows may ask to allow it on the network : allow it (private network).

3. Start ManaGunZ again : the new covers are there.

If the PS3 isn't found, the program asks for its IP address (ManaGunZ shows it as
"FTP ftp://<IP>"), or run it with the address : mgz_pc -ps3 192.168.1.20

The covers it downloads are kept in ManaGunZ_covers next to the program : if a run stops
halfway, run it again and it only sends what is left, without downloading them again.

The window stays open at the end until you press Enter.

The USB way (no network)
------------------------

1. On the PS3 : ManaGunZ > Settings (START) > Download covers. At the end it asks
   "Save the covers list for the PC ?" : pick "Games missing a cover".
   ManaGunZ_covers_list.txt is written at the root of your USB drives.

2. On the PC : put ManaGunZ_covers_list.txt next to the program and run
     mgz_pc -pkg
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
