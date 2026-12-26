# ManaGunZ Mod

A fork of [Zarh's ManaGunZ](https://github.com/Zarh/ManaGunZ) for the PS3, made for big libraries: thousands of PS1, PS2, PS3 and PSP games across several USB drives, plus tens of thousands of ROMs.

## Download

Get the latest `.pkg` from the [Releases](../../releases) page and install it with the PS3's Package Manager. It installs as **ManaGunZ Mod** (`MANAGUNZM`), so it replaces the original ManaGunZ.

## What it adds

- A saved game list (no full scan at every start), fast scans for new games, and drives that come up in any order so you can switch USB ports and not have to rescan.
- Cover flow, 3D flow and cover improvements.
- webMAN MOD XMB folders ("Games MGZmod"): every game and ROM on the XMB, by console, with covers.
- ROMs started with ManaGunZ's own bundled emulators (NES, SNES, Nintendo 64, Genesis / 32X, GB / GBC / GBA, PC Engine, Commodore 64, arcade and more).
- PS1, PS3, PSP games and ROMs run straight from external drives (FAT32, exFAT or NTFS). PS2 games are copied to the internal HDD first.
- exFAT cards in the PS3's own SD / CompactFlash slots can be read too.
- PS3 games can start directly from ManaGunZ, without going to the XMB (a setting).
- A PC tool for Windows and Linux (`mgz_windows.exe` / `mgz_linux`, included in the pkg; ManaGunZ can put it on your drives): downloads missing covers (I tried to make it get as many as possible but many come up missing mostly for the more obscure ROMS) and ROM title screens into one pkg, finds MAME ROMs that won't run, and finds and fixes fragmented games (games split into many pieces on a drive, which can fail to mount or stutter). Afterwards ManaGunZ's "Remap defragmented NTFS / exFAT drives" setting remaps the fixed games in seconds, nothing copied.
- Faster file explorer.

The full list is in [CHANGELOG-ManaGunZ-mod.md](CHANGELOG-ManaGunZ-mod.md).

## Screenshots

The webMAN MOD XMB folders made by ManaGunZ Mod (captured from a PS3):

| | |
|---|---|
| ![Games MGZmod in the XMB](docs/screenshots/01_games_mgzmod.png) | ![Inside Games MGZmod](docs/screenshots/02_inside_games_mgzmod.png) |
| **Games MGZmod** in the Game column | Inside it: all games, recently mounted, saved shortcuts |
| ![ROM systems](docs/screenshots/03_roms_systems.png) | ![PSP folder](docs/screenshots/04_psp.png) |
| ROMs: a folder per system, with RetroArch's icons | PSP: grouped by how they run on the PS3's PSP emulator |

## Built-in RetroArch cores

**New in build 637:** Nintendo 64 (Salsa64), Commodore 64 (VICE x64), Channel F (FreeChaF), SuperGrafx (Beetle SuperGrafx), Vectrex (vecx), Cave Story (NXEngine), Quake (TyrQuake), Game & Watch (gw) and ZX81 (81).

37 libretro cores built for the PS3 (PSL1GHT) and the Salsa64 Nintendo 64 emulator come inside the pkg (`USRDIR/cores`). ManaGunZ starts them itself, so no RetroArch install is needed for these systems. They read ROMs from FAT32, exFAT and NTFS drives, and the ROMs can be in subfolders of each system's folder. Amiga floppy disks and some zipped ROMs are copied to the internal HDD first.

| System | Core |
|---|---|
| NES / Famicom, Famicom Disk System | FCEUmm |
| SNES / Super Famicom | Snes9x 2010 |
| Mega Drive / Genesis, Master System, Game Gear, SG-1000, Mega-CD / Sega CD | Genesis Plus GX |
| Nintendo 64 | Salsa64 (with ManaGunZ Mod's changes) |
| 32X | PicoDrive (current version, with its PS3 dynarec) |
| Game Boy / Game Boy Color | Gambatte |
| Game Boy Advance | gpSP, VBA Next |
| PC Engine / TurboGrafx-16 | Beetle PCE Fast |
| SuperGrafx | Beetle SuperGrafx |
| Arcade | FinalBurn Neo, MAME 2003-Plus, MAME 2003, MAME 2000 |
| Atari 2600 | Stella 2014 |
| Atari 5200 / 8-bit computers | Atari800 |
| Atari 7800 | ProSystem |
| Atari Lynx | Handy |
| ColecoVision | GearColeco |
| Intellivision | FreeIntv |
| Odyssey² / Videopac | O2EM |
| MSX | blueMSX |
| Neo Geo Pocket / Color | Beetle NeoPop |
| Virtual Boy | Beetle VB |
| WonderSwan / Color | Beetle WonderSwan |
| Pokémon Mini | PokeMini |
| Amstrad CPC | Caprice32 |
| ZX Spectrum | Fuse |
| Amiga | PUAE |
| Thomson MO/TO | Theodore |
| Commodore 64 | VICE x64 |
| ZX81 | 81 |
| Vectrex | vecx |
| Channel F | FreeChaF |
| Game & Watch | gw |
| Doom | PrBoom |
| Quake | TyrQuake |
| Cave Story | NXEngine |

Some systems need BIOS files (your own); ManaGunZ reports which ones are missing.

## BIOS files

Some systems need a BIOS file to start their games. They aren't included (they're copyrighted): use a copy from your own console. Put them in a folder named `BIOS` at the root of a USB drive, then run **Settings > ROMS : place the BIOS files**. They're recognised by their contents, so the file names can differ. **Settings > ROMS : BIOS files needed** shows this list on the PS3, with which ones are already there.

| System | Games folder | File(s) | Size |
|---|---|---|---|
| ColecoVision | ROMS/COLECO | colecovision.rom | 8 KB |
| Atari 5200 | ROMS/ATARI5200 | 5200.rom | 2 KB |
| Atari 800 / XL / XE | ROMS/ATARI800 | ATARIXL.ROM + ATARIBAS.ROM | 16 KB + 8 KB |
| Atari Lynx | ROMS/LYNX | lynxboot.img | 512 bytes |
| Intellivision | ROMS/INTV | exec.bin + grom.bin | 8 KB + 2 KB |
| Magnavox Odyssey2 | ROMS/ODYSSEY | o2rom.bin | 1 KB |
| Channel F | ROMS/CHANNELF | sl31253.bin (or sl90025.bin) + sl31254.bin | 1 KB each |
| Famicom Disk System | ROMS/FDS | disksys.rom | 8 KB |
| PC Engine CD | ROMS/PCECD | syscard3.pce | 256 KB |
| Sega CD / Mega-CD | ROMS/SEGACD | bios_CD_U.bin, bios_CD_E.bin or bios_CD_J.bin (your games' region) | 128 KB each |
| Neo Geo | ROMS/NEOGEO | neogeo.zip | MAME / FBNeo set |
| Amiga (optional) | ROMS/AMIGA | kick34005.A500, kick40068.A1200 | 256 KB, 512 KB |

Systems not listed need no BIOS.

Put all the files straight into the `BIOS` folder. No subfolders are needed: ManaGunZ puts each file where its emulator looks for it.

MSX games run without a BIOS (C-BIOS is included). If you have the original MSX system files, put them in the same `BIOS` folder under their usual names (MSX.rom, MSX2.rom, MSX2EXT.rom...).

`neogeo.zip` goes in the `BIOS` folder too. It also works next to your Neo Geo games.

The full checklist with every accepted MD5 is in [`pkgfiles/USRDIR/sys/pc/ManaGunZ_BIOS_checklist.txt`](pkgfiles/USRDIR/sys/pc/ManaGunZ_BIOS_checklist.txt), shipped next to the PC tool (`tools/make_bios_checklist.py` makes it from `sys/bios_list.txt`).

## Needs

- A PS3 with a custom firmware (CFW). ManaGunZ Mod itself runs like the original ManaGunZ; this mod is tested on Cobra CFWs (Evilnat 4.93, Rebug). HEN isn't tested.
- Only for the webMAN XMB folders ("Games MGZmod"): [webMAN MOD](https://github.com/aldostools/webMAN-MOD) (tested with 1.47.48) and a **Cobra** CFW. The folders' ROM and PSP entries mount through Cobra.
- No games, ROMs or BIOS files are included: use your own.

## Building

See the Building section of the [changelog](CHANGELOG-ManaGunZ-mod.md#building).

## Credits

ManaGunZ by Zarh and its contributors. The bundled cores are libretro cores (see `pkgfiles/USRDIR/cores/README.txt`); each keeps its own license. The Nintendo 64 emulator is [Salsa64](https://github.com/ricowp81/Salsa64) by ricowp81 (GPL-2.0). The changes made to them are in [`docs/patches`](docs/patches) and [`docs/salsa64_mgz.patch`](docs/salsa64_mgz.patch). More credits are in the [changelog](CHANGELOG-ManaGunZ-mod.md#credits).

ManaGunZ Mod is free and not for sale.
