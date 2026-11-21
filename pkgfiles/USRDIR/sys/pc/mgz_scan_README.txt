mgz_scan : ManaGunZ's game scan, done on a PC (much faster than on the PS3)
===========================================================================

ManaGunZ put this program at the root of your drive (Settings > Put the PC game scanner on drives).

1. Quit ManaGunZ, turn the PS3 off and plug the drive into your PC.
2. Windows : open the drive and double-click mgz_scan.exe.
   Linux   : open a terminal in the drive's root and run   ./mgz_scan
             (if it says "permission denied" : chmod +x mgz_scan   first)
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

  mgz_scan -all              every drive with game folders
  mgz_scan E:\ F:\           Windows : those drives          (Linux : their folders, /run/media/you/PSX)
  mgz_scan -ps3 10.0.0.40    the PS3's address (else it's looked for on the network)
  mgz_scan -pkg              the pkg too, without the question ;   -nonet : not over the network

It never changes your games. ROMS folders are left to the PS3 (they're listed by file name there, already quick).
