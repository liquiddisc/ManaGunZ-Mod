# ManaGunZ Mod: changes from Zarh's ManaGunZ

ManaGunZ mod is a fork of [Zarh's ManaGunZ](https://github.com/Zarh/ManaGunZ) (its last release, commit `f87bb3a`).
It keeps everything ManaGunZ does and adds the following, built for big libraries: thousands of PS1, PS2, PS3 and PSP games across several USB drives, plus tens of thousands of RetroArch ROMs. It is tested on a PS3 with Evilnat 4.93 CFW and webMAN MOD 1.47.48.

The full history is in the git log (162 commits since the fork). This page sums it up by area.

---

## New in build 639

- **BIOS import:** MSX system files lying loose in the BIOS folder are put in the right subfolders (Machines/Shared Roms), with the machines' config files. Any Neo Geo `neogeo.zip` is copied too.

## New in build 638

- **PSP launchers:** installed only when there are PSP games in the list, one after the other, and tried by itself two times at most. Before, a failed install was asked for again at each return to the XMB and left entries with a generic icon.

## New in build 637

- **Drastically improved speed of building XMB game entries.** ROMs share mount scripts instead of having one file each, and work already done is remembered. Progress is labelled Part 1/4 to Part 4/4, and stopping with Circle keeps what is already done.
- Far fewer files: games share their scripts, so a big library makes a few thousand small files instead of tens of thousands.
- PS2 games picked on the XMB mount by themselves after the copy to the internal HDD.
- Nothing starts by itself on the XMB any more: a game is mounted, and you start it from its disc icon.
- **Deleting ManaGunZ** is much quicker and cleaner: everything it put outside its own folder is removed at the next start, with a message when it's finished.
- **XMB cover sizes fixed.** PS1, PS2 and PS3 covers, and PSP games that show the picture from the game, are no longer stretched on the XMB. **This needs the XMB folders rebuilt once after updating:** Settings > XMB & webMAN > Build XMB games-list entries/shortcuts > the "Faster" option. The covers are fixed one time only, at about 280 a minute. Circle stops it, and the next run carries on from there.
- **Recently mounted:** games of every system mounted from the XMB are added the next time ManaGunZ opens (the last 200 mounts).
- **External drives:** ROMs, PS1, PS3 and PSP games run from FAT32, exFAT and NTFS drives. exFAT cards in the PS3's own SD / CompactFlash slots are read too. PS2 games are still copied to the internal HDD first.
- **New emulators in the pkg:** Nintendo 64 (Salsa64), Commodore 64, SuperGrafx, Vectrex, Channel F, Game & Watch, ZX81, Quake and Cave Story.
- **Nintendo 64:** changes to Salsa64: missing pictures behind the fog and wrong timing in Beetle Adventure Racing!, big ROM hacks (B3313) that didn't start, ROMs read from exFAT and NTFS drives, 240p. Holding L1 + L2 + R1 + R2 for about a second goes back to ManaGunZ.
- **Quake:** each Quake and mission pack has its own entry and name. The freeze at "New Game" in Quoth is fixed. All Quakes share one settings file, and so do all Dooms.
- **Controls** redone for Doom, Quake, Heretic, Hexen, Channel F, Vectrex, Virtual Boy, WonderSwan, Odyssey², Commodore 64, Amiga, Nintendo 64, Atari 2600 paddles, ZX81, Game & Watch and Cave Story. On the Amiga, the left stick moves the mouse.
- **PS3 game data on a USB drive:** one setting makes PS3 games install their game data to a FAT32 USB drive instead of the internal HDD, also when they're started from the XMB, and another deletes a game's data. ManaGunZ asks once, then gets the games ready: it turns on each game's permission to use USB drives and, for Unreal Engine 3 games, makes odd seconds in the ISO's file dates even (FAT32 can't store them). Encrypted ISOs stay encrypted, but need their `.dkey` file in a folder named `Keys` on a drive. Games added later are done after a scan. Games that read their data in a way that only works on the internal HDD get a changed copy of the PS3's own `libfs.sprx`, made on your PS3 and used by redirect: nothing in dev_flash is changed. Cobra only. Tested with Hot Shots Golf: Out of Bounds and 50 Cent: Blood on the Sand; other games may still refuse. There is no undo option yet, but the old values are saved in ManaGunZ's `setting` folder.
- **Controller 2 only plays.** It no longer opens keyboards, pauses, resets, swaps controllers or presses console keys (Commodore 64, Amiga, Amstrad CPC, ZX Spectrum, Atari 800 / 5200, Intellivision, Channel F). Player 2 has the same playing buttons as player 1.
- **Commodore 64:** controller 1 follows the joystick port the game reads, so games made for port 1 work without pressing R3. Square also fires, L2 is F7, and clicking the left stick no longer types a key.
- **Commodore 64 folder:** the folder can be named `COMMODORE 64`. The sides, disks and tapes of a game are one entry; hold R1+R2 or L1+L2 for 3 seconds to switch.
- **PS3 games without a cover** show the picture from inside the game on the XMB, and missing PS3 pictures are fixed.
- **Last game after leaving ManaGunZ:** mounted again once, without repeated tries or messages during play.
- **Direct boot (new setting):** turn it on once, and every PS3 game launched from ManaGunZ starts right away without going to the XMB first. No need to set it for each game. A game that needs its disc icon goes to the XMB instead.
- **240p choices:** Off, On, On except Vectrex and Game & Watch, or only the consoles you tick.
- **Remove a drive's games from the list,** for a drive you no longer use. No file is deleted.
- **BIOS screens:** which files each console needs, which are there, and a backup of them.
- **Covers:** the new consoles are included, names are matched better for Vectrex and Channel F, and the lists come from GitHub when libretro's server has none.
- **PC tool:** also finds Doom and Quake files that won't run, and makes XMB covers in the right size (covers pkgs from older versions have stretched ones).
- **Doom:** maps saved with ZDoom's compressed and GL node formats now load. Heretic mods find `heretic.wad` in their folder.
- **Fixed:** ROMs of many consoles didn't mount from the XMB. Their entries pointed at title files that had moved. Build the XMB games list once after updating to repair them.
- **Fixed:** PS1 games on NTFS drives didn't mount from the XMB with webMAN MOD 1.47.50. ManaGunZ replaces its disc reader (`raw_iso.sprx`) with a working one and keeps a copy of the original.
- **Fixed:** the disc mounted at the time could show up as a stray entry in the PS3 folder on the XMB.
- **Fixed:** the start-up script was cut at 64 KB on big libraries, so the jump to the Game column, the fan setting and the remount of the last game didn't run.
- **Fixed:** a memory error when writing some of ManaGunZ's own files, which could freeze it.
- **Fixed:** moving a folder on the same drive in the file explorer no longer adds up every file's size first.

## Game list and scans

- **Saved game list.** ManaGunZ starts from the list saved last time (`USRDIR/setting/gamelist.bin`) instead of scanning every drive at every start.
  - It is saved safely: written to a temporary file, then swapped in, with readable backup copies. A list that suddenly gets much smaller (a drive that wasn't ready) is kept aside, and Settings can restore it.
  - Games on drives that aren't plugged in stay in the list.
- **Startup question.** You choose how to start: use the saved list, scan for new games, scan specific folders, or rescan everything. There is also a setting to always use the saved list.
- **Scan for new games.** Lists every game folder and compares it with the saved list:
  - only new files are opened, so it stays fast;
  - games whose files are gone are taken out of the list;
  - games on unplugged drives are left alone.
- **Scan specific folders.** Tick the folders (PS2ISO, PSPISO, ROMS…) to update.
- **During a scan:**
  - **Circle** stops it and keeps the games found so far (the next start offers to add the rest);
  - **START** picks more folders to scan once it ends.
- **Robust scans:**
  - a drive that stalls on one game is survived: the file is skipped after it stopped two scans;
  - USB drives are remounted only when a drive came or went;
  - drives that come up in another order (`dev_usb000` one time, `dev_usb002` the next) are handled: a game not at its path is looked for on the other drives.
- **Speed with huge lists:**
  - sorting is O(n log n) (it used to be O(n²));
  - the list arrays are sized once when loading and grow in steps of 4,096 while scanning;
  - the safety save runs at most once a minute, written in large blocks.
- Non-game files (pictures, text files…) aren't opened during scans.

## Cover flow, 3D flow and the interface

- **Freeze fixes:** cover flow with big lists, the root-display preview, oversized pictures, and a log that could hang on a DEX console.
- **L1 / R1** jump to the previous or next letter, with a letter bar.
- **3D flow:** boxes keep their real shape on 4:3 and 16:9 TVs, and a setting sets the box width.
- Covers too big for their memory slot are shrunk instead of dropped, and never spill into another game's cover.
- Covers load where you scroll, including during the cover check. The covers on screen are loaded first.
- **ROMs** show their box art or title screen in cover flow (2D and 3D), or their system's RetroArch icon when they have no cover.
- **Filter box (Square):**
  - a **ROMS** line with a ▶ triangle: Right opens a checklist of the ROM systems to show or hide;
  - systems without a RetroArch core are marked "no core";
  - the box defaults to the bottom left and the ROMS list stays on screen, which helps on CRTs.
- **Dialogs:**
  - lists to pick from instead of chained Yes/No questions;
  - progress and the current step on the loading screen;
  - the scan screen shows Circle and START.

## Covers


- **Wrong covers from a cover site:** a short list of game IDs for which gamecovers.free.fr has another game's box (e.g. the Russian 007 Quantum of Solace showed Sega Mega Drive Ultimate Collection): those get the same game's cover from its other ID, and a wrong one already downloaded is replaced.
- **Downloaded on the PS3:**
  - **2D fronts** for PS1, PS2, PS3 and PSP, with fallbacks by name for games without a usable ID;
  - **3D boxes** for PS3 games (GameTDB full covers, saved at 950×520 to `covers/3D/`);
  - **HTTPS** through libcurl and PolarSSL (the firmware's own SSL can't reach GitHub or GameTDB);
  - **ROM covers** from [libretro-thumbnails](https://github.com/libretro-thumbnails): box art, else the title screen, fitted to 256×256.
- **What it remembers:** found and "not found" results are remembered per game. A site that doesn't answer is tried again next time.
- **Options:** only new covers or scan all, and refresh (download everything again). A watchdog catches requests that hang.
- **Covers list for the PC:** Settings → "Make a covers download list" writes an HTML page and a text file with each game, its ID, what it has, and the download links.
- **`tools/mgz_covers_pkg` (Windows / Linux, Go):** a PC tool that reads ManaGunZ's covers list and gets the missing covers, ROM covers included. It runs in a browser-page window when double-clicked. It either:
  - makes an **installable .pkg** of the covers (the PS3 can stay off), or
  - finds the PS3 on the network and **sends the covers over FTP**, keeping a copy on the PC.

## Mounting

- **PS2 and PSP from NTFS / exFAT:** PSP plays from there through a fake disc (no copy). PS2 is copied to the internal HDD first.
- **PS2 copy to the HDD from any drive:** FAT32 split ISOs are joined. Sizes, free space and progress are shown.
- **PSP:**
  - Cobra picks the emulator, which fixes black screens;
  - the game is set up the way webMAN does it: no stale background or sound on the launcher;
  - the PSP Launcher is checked, backed up and repaired (`lambda.db`);
  - no DVD mount, which used to freeze the PS3;
  - after mounting, ManaGunZ returns to the XMB and asks webMAN to open the **PSP Launcher folder**, without starting the game.
- **Mount steps:** shown on screen, timed and logged. A game not at its path is looked for on the other drives.
- **webMAN's "load last game":** the mounted game is recorded for webMAN MOD. Settings can turn the option on, and the first start after a reboot says whether it worked. This is off for PSP, where it caused black screens.

## webMAN XMB folders ("Games MGZmod")

- **What it is:** Settings → XMB shortcuts → webMAN XMB folders writes a folder tree that webMAN MOD shows in the XMB:
  - Game → webMAN Games → **Games MGZmod** → PS3 / PS2 / PS1 / PSP / ROMS;
  - letter folders past 250 games, and pages past 250 games per letter (the XMB won't open bigger lists).
- **Mounting from it:** webMAN's XMB proxy mounts a game right where it is selected. NTFS and exFAT games are included through webMAN's mapping files, which ManaGunZ makes.
- **PSP:**
  - games are grouped by how they run on the PS3 PSP emulator (Playable, Minor issues, Not rated, Major issues, Unplayable), from the psdevwiki list. The groups are only a guide: a game in Major issues or Unplayable may still launch, and some or all of it may work;
  - selecting one mounts it and opens the PSP Launcher folder (no auto-start).
- **ROMS:** a folder per system, with RetroArch's icons. webMAN starts the ROMs through RetroArch.
  - mounting a ROM moves the XMB only once, to the PLAYSTATION 3 spot (glass icon and the game's title), and the disc spot shows the new game instead of the previous one. On a firmware without the PLAYSTATION 3 spot, the XMB goes to the disc spot instead (not tested).
  - ROMs mount fast from big folders: on a FAT32 drive webMAN's ROM mount took about 7 s in a folder of thousands of ROMs (each file look-up reads the whole folder list). The entries now mount the ROM through a path on the PS3's hard disk mapped to it: about 1 s, any folder size, nothing to rearrange. The disc spot refreshes about 1 s after the move.
- **Recently mounted:** its description says that games mounted from the XMB are added when ManaGunZ is opened again.
- **Boot to the Game column:** Settings → XMB → "XMB : Game column at startup" has three choices: Off, On (as soon as the XMB appears) and Once the drives are mounted (one jump after slow drives, e.g. NTFS behind a hub, have appeared: no second jump, a bit later).
- **Icons:** each folder's icon is a collage of its covers, made on the PS3.
- **"Jump to mounted game XMB listing":** takes the XMB straight to the mounted game's entry in these folders, for every console and ROMs.
- **Shortcut pkgs:** small pkgs for chosen games, each starting its game from the XMB (more than 250 at once works).

## ROMS (RetroArch)

- **Scan:** `ROMS/<system>/` folders (and `ROMS_1` to `ROMS_4`) on USB drives and the internal HDD are scanned, with range subfolders up to two levels deep. Each ROM gets a stable ID made from its system and file name.
- **Display:**
  - an XMB-style **ROMS column** with a folder per system and RetroArch's icons (Circle goes back);
  - ROMs are sorted after the console games, by system.
- **Launching:**
  - the right core is started directly from RetroArch **CE** (`RETROARCH`) or the official RetroArch (`SSNE10000` / `SSNE10001`), with the ROM; CE is preferred;
  - when a core is missing, ManaGunZ says which RetroArch package has it, and systems without a core are marked.
- **BIOS:** Settings → "ROMS : place the BIOS files":
  - finds your own BIOS files (a `BIOS` folder at a drive's root, `ROMS/BIOS`, BIOS-named files next to the ROMs) and recognises them by MD5, against libretro's System.dat (514 files known);
  - copies them under the names the cores need into RetroArch's system folders;
  - reports what is still missing for the systems you have cores for.
  - Nothing is downloaded.
- BIOS files are never listed as games.

## Other

- **Settings help:** shown at the bottom of the screen, under the list, so a long one no longer covers the settings.
- **PC tool, buttons:** fixed a page error that stopped every button (Browse, games list, covers, fragmented games) from doing anything. Quit or closing the tab now stops a fragmented-games fix safely, and the note under the bar says what closing does for each job. After each game is copied, the check of the copy against the original shows its own progress (the bar no longer sits at 100 % for minutes).
- **PC tool, fragmented games:** the PC tool (mgz_windows.exe / mgz_linux) counts each game's pieces on the ticked drives and copies the ones in over 100 pieces into fewer, the worst first; each copy is checked against the original before it takes its place. Windows and Linux, nothing to install, no administrator needed.

- **FTP server** in ManaGunZ (port 2121).
- **Logs:** `USRDIR/setting/flow.log` records startup steps, mounts, scans, cover downloads and where a freeze happened.
- **Startup:**
  - fixed freezes on "Searching lv2 offsets" with an unknown firmware (DEX);
  - USB and kernel steps time out and say which step is waiting;
  - after a reboot, a report says what happened.
- `md5` / `sha1` are renamed inside ManaGunZ so they don't clash with PolarSSL. `bd.c`'s `version` is made static.

---

## Not tested on a PS3 yet

These are built but not yet confirmed on real hardware:
- the HTTPS cover downloads;
- the BIOS placement;
- Commodore 64, SuperGrafx and Cave Story;
- PS1, PS3 and PSP games from an exFAT card in the SD / CompactFlash slots (Nintendo 64 ROMs from an SD card work);
- the new controls of build 637 apart from the Nintendo 64's, and the 240p choices;
- the Quake mission packs other than Quoth;
- ROM launching through every core;
- "Jump to mounted game XMB listing";
- the new "Scan for new games" that removes missing games.

## Building

As for Zarh's ManaGunZ (PSL1GHT toolchain), with `-lcurl -lpolarssl` from the PS3 portlibs. `make pkg` builds `ManaGunZ_Mod.pkg`.

The PC covers tool is built with Go: `cd tools/mgz_covers_pkg && go build`.

## Credits

- **ManaGunZ:** Zarh and its contributors.
- **webMAN MOD:** aldostools.
- **RetroArch / libretro:** the cores, [RetroArch's XMB icons](https://github.com/libretro/retroarch-assets) (CC-BY 4.0), [libretro-thumbnails](https://github.com/libretro-thumbnails) and [libretro-database](https://github.com/libretro/libretro-database) (System.dat).
- **RetroArch CE:** Crystal (PSX-Place).
- **Cover sources:** GameTDB and xlenore.
- **PSP compatibility list:** psdevwiki.
- The changes in this fork were written with the help of Claude (Anthropic); the commits are marked "Co-Authored-By".
