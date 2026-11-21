mgz_scan : ManaGunZ's game scan, done on a PC (much faster than on the PS3)
===========================================================================

ManaGunZ put this program at the root of your drive (Settings > Put the PC game scanner on drives).

1. Quit ManaGunZ, turn the PS3 off and plug the drive into your PC.
2. Windows : open the drive and double-click mgz_scan.exe.
   Linux   : open a terminal in the drive's root and run   ./mgz_scan
             (if it says "permission denied" : chmod +x mgz_scan   first)
3. Wait for "Done". It reads every disc image and game folder in the drive's game folders (PS3ISO, PS2ISO,
   PSXISO, PSXGAMES, PSPISO, GAMES, GAMEZ, and your own ones from ManaGunZ_scan_dirs.txt) and writes
   ManaGunZ_pc_scan.txt at the drive's root.
4. Plug the drive back into the PS3 (any USB port), start ManaGunZ and use Scan for new games or Rescan
   everything. The games in the list aren't opened again on the PS3 : the scan is much faster. A game added
   or changed since is read on the PS3 as before, so nothing is missed.

Run it again whenever you add games on the PC.

More drives at once :   mgz_scan -all          (every drive with game folders)
                        mgz_scan E:\ F:\       (Windows : those drives)
                        mgz_scan /run/media/you/PSX   (Linux : those drives' folders)

It only writes ManaGunZ_pc_scan.txt ; it never changes your games. ROMS folders are left to the PS3 (they're
listed by file name there, already quick).
