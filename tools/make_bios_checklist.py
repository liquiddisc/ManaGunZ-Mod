#!/usr/bin/env python3
# Makes ManaGunZ_BIOS_checklist.txt from pkgfiles/USRDIR/sys/bios_list.txt (md5 size name, "# System" headers).
# Part 1 : the BIOS files the systems ManaGunZ plays need (same list as Settings > ROMS : BIOS files needed, BIOS_SHEET in
# main.c) with every MD5 accepted for each name. Part 2 : every BIOS file ManaGunZ recognises.
import os, sys

here = os.path.dirname(os.path.abspath(__file__))
root = os.path.dirname(here)
src = os.path.join(root, "pkgfiles/USRDIR/sys/bios_list.txt")
out = sys.argv[1] if len(sys.argv) > 1 else os.path.join(root, "pkgfiles/USRDIR/sys/pc/ManaGunZ_BIOS_checklist.txt")

# Per console : MANDATORY = every file it needs (a file two consoles share is listed under both), VARIANTS = other files
# or dumps that also work (another region, model or machine, a core option, the backup core). (name, note) ; a note
# "" = none. Same list as Settings > ROMS : BIOS files needed (BIOS_SHEET in main.c) for the mandatory ones.
MSX_NEED = ["Machines/MSX/config.ini", "Machines/MSX2/config.ini", "Machines/MSX2+/config.ini", "Machines/MSXturboR/config.ini"]
MSX_ROMS = ["MSX.rom", "MSX2.rom", "MSX2EXT.rom", "MSX2P.rom", "MSX2PEXT.rom", "MSX2PMUS.rom", "MSXTR.ROM", "MSXTREXT.ROM",
    "MSXTRMUS.ROM", "MSXTROPT.ROM", "MSXDOS23.ROM", "KANJI.rom", "MSXKANJI.rom", "MOONSOUND.rom", "PHILIPSDISK.rom",
    "PANASONICDISK.rom", "XBASIC2.rom"]
CONSOLES = [
    ("ColecoVision", "COLECO", "Gearcoleco", "",
        [("colecovision.rom", "")],
        [("Machines/COL - ColecoVision/coleco.rom", "same file : only for the backup core (blueMSX)"),
         ("Machines/COL - ColecoVision/config.ini", "free, comes with blueMSX : backup core only"),
         ("Databases/colecodb.xml", "free, comes with blueMSX : backup core only")]),
    ("Atari 5200", "ATARI5200", "Atari800", "",
        [("5200.rom", "")], []),
    ("Atari 800 / XL / XE", "ATARI800", "Atari800", "",
        [("ATARIXL.ROM", "the 800XL's operating system"), ("ATARIBAS.ROM", "Atari BASIC")], []),
    ("Atari Lynx", "LYNX", "Handy", "",
        [("lynxboot.img", "")], []),
    ("Intellivision", "INTV", "FreeIntv", "",
        [("exec.bin", ""), ("grom.bin", "")], []),
    ("Magnavox Odyssey2 / Videopac", "ODYSSEY", "O2EM", "",
        [("o2rom.bin", "")],
        [("c52.bin", "French Videopac : pick it in the core options"),
         ("g7400.bin", "Videopac+ G7400 : pick it in the core options"),
         ("jopac.bin", "French Jopac : pick it in the core options")]),
    ("Famicom Disk System", "FDS", "FCEUmm", "",
        [("disksys.rom", "")], []),
    ("PC Engine CD / TurboGrafx-CD", "PCECD", "Beetle PCE Fast", "",
        [("syscard3.pce", "System Card 3 : runs CD and Super CD games")],
        [("syscard3u.pce", "US System Card 3 : pick it in the core options"),
         ("syscard2.pce", "System Card 2 : older CD games only, core options"),
         ("syscard2u.pce", "US System Card 2 : core options"),
         ("syscard1.pce", "System Card 1 : oldest CD games only, core options"),
         ("gexpress.pce", "Games Express card : Games Express games, core options")]),
    ("Sega CD / Mega-CD", "SEGACD", "Genesis Plus GX", "the one for your games' region : all three if your games are from all regions",
        [("bios_CD_U.bin", "US games"), ("bios_CD_E.bin", "European games"), ("bios_CD_J.bin", "Japanese games")], []),
    ("Neo Geo", "NEOGEO", "FBNeo", "",
        [("neogeo.zip", "the zip as it is ; other recent versions of it work too")], []),
    ("MSX / MSX2 / MSX2+ / turbo R", "MSX", "blueMSX", "ManaGunZ Mod includes the free C-BIOS and the Databases : cartridge games run without these files. The real MSX ROMs below are needed for disk and tape games and run the most games : they come in the blueMSX core's download (system/bluemsx) ; put its Machines and Databases folders in the BIOS folder as they are",
        [(n, "") for n in MSX_NEED] + [("Machines/Shared Roms/" + n, "") for n in MSX_ROMS]
        + [("Databases/msxromdb.xml", ""), ("Databases/msxsysromdb.xml", ""), ("Databases/msxcaswavdb.xml", "for tapes")], []),
    ("SG-1000", "SG1000", "Genesis Plus GX", "no BIOS needed",
        [],
        [("Machines/SEGA - SG-1000/config.ini", "free, comes with blueMSX : only for the backup core"),
         ("Databases/segadb.xml", "free, comes with blueMSX : backup core only")]),
    ("Doom", "PRBOOM", "PrBoom", "free : already included with ManaGunZ Mod",
        [("prboom.wad", "")], []),
    ("Amiga", "AMIGA", "PUAE", "no file mandatory : the core has a free replacement Kickstart (some games won't run with it)",
        [],
        [("kick34005.A500", "Kickstart 1.3 : most A500 games (recommended)"),
         ("kick33180.A500", "Kickstart 1.2 : very old games"),
         ("kick37175.A500", "Kickstart 2.04 : A500+ games"),
         ("kick37350.A600", "Kickstart 2.05 : A600"),
         ("kick40063.A600", "Kickstart 3.1 : A600"),
         ("kick39106.A1200", "Kickstart 3.0 : A1200"),
         ("kick40068.A1200", "Kickstart 3.1 : A1200 / AGA games"),
         ("kick40068.A4000", "Kickstart 3.1 : A4000")]),
    ("Game Boy Advance", "GBA", "mGBA", "no file mandatory : the core has its own BIOS",
        [], [("gba_bios.bin", "the real BIOS : the start-up logo, a few games run better")]),
    ("Pokemon Mini", "POKEMINI", "PokeMini", "no file mandatory : the core has a free BIOS",
        [], [("bios.min", "the real BIOS")]),
    ("Fairchild Channel F", "CHANNELF", "FreeChaF", "",
        [("sl31253.bin", "first file"), ("sl31254.bin", "second file")],
        [("sl90025.bin", "Channel F II : in place of sl31253.bin")]),
]

entries, system = [], ""
for line in open(src, encoding="utf-8", errors="replace"):
    line = line.rstrip("\n")
    if not line.strip():
        continue
    if line.startswith("#"):
        if "md5 size name" not in line:
            system = line[1:].strip()
        continue
    p = line.split(None, 2)
    if len(p) == 3:
        entries.append((system, p[0].lower(), int(p[1]), p[2]))

extra = os.path.join(here, "bios_msx_md5.txt")
if os.path.exists(extra):
    for line in open(extra, encoding="utf-8"):
        p = line.rstrip("\n").split(" ", 2)
        if len(p) == 3 and not any(e[3] == p[2] for e in entries):
            entries.append(("Microsoft - MSX (blueMSX machine files)", p[0], int(p[1]), p[2]))

def rows_for(f):
    fl = f.lower()
    seen, rows = set(), []
    for e in entries:
        n = e[3].lower()
        if n == fl or n.endswith("/" + fl) or ("/" not in fl and n.rsplit("/", 1)[-1] == fl and n.startswith(("fbneo/",))):
            if e[1] in seen: continue
            seen.add(e[1]); rows.append(e)
    return rows

def size_txt(n):
    if n >= 1048576 and n % 1048576 == 0: return "%d MB" % (n // 1048576)
    if n >= 1024 and n % 1024 == 0: return "%d KB" % (n // 1024)
    return "%d bytes" % n

L = []
L.append("ManaGunZ Mod : BIOS checklist")
L.append("=" * 30)
L.append("")
L.append("Some systems need a BIOS file to start their games. BIOS files aren't included with ManaGunZ Mod (they're")
L.append("copyrighted) : use a copy from your own console. Check each file's MD5 against this list (Windows :")
L.append("certutil -hashfile <file> MD5 ; Linux : md5sum <file>). The right MD5 is what matters, not the name.")
L.append("")
L.append("Where to put them : a folder named BIOS at the root of a USB drive. Then on the PS3 : ManaGunZ Mod > Settings >")
L.append("ROMS : place the BIOS files. ManaGunZ recognises each file by its MD5 and copies it under the name the emulator")
L.append("needs. Settings > ROMS : BIOS files needed shows which ones are already there.")
L.append("")
L.append("[ ] = tick it when you have the file.")
L.append("")
L.append("")
L.append("PART 1 : each console ManaGunZ Mod plays that uses BIOS files")
L.append("-" * 63)
L.append("MANDATORY : every file that console needs (a file two consoles share is listed under each). VARIANTS : other files")
L.append("that also work (another region, model or machine). \"core options\" : in the game, L3 + R3 (the RetroArch menu) >")
L.append("Quick Menu > Core Options, then restart the game. Consoles not listed need no BIOS.")
def file_lines(f, note, box):
    rows = rows_for(f)
    tail = ("   (" + note + ")") if note else ""
    if not rows:
        L.append("    %s %-38s  any version%s" % (box, f, tail)); return
    L.append("    %s %-38s  %-11s MD5 %s%s" % (box, f, size_txt(rows[0][2]), rows[0][1], tail))
    for e in rows[1:]:
        L.append("      %-38s  %-11s  or %s" % ("", size_txt(e[2]) if e[2] != rows[0][2] else "", e[1]))
for name, folder, core, note, must, variants in CONSOLES:
    L.append("")
    L.append("%s  -  games in ROMS/%s  -  core : %s" % (name, folder, core))
    if note: L.append("  (" + note + ")")
    L.append("  Mandatory :")
    if not must: L.append("    none")
    for f, n in must: file_lines(f, n, "[ ]")
    if variants:
        L.append("  Variants (also work) :")
        for f, n in variants: file_lines(f, n, "[ ]")
L.append("")
L.append("")
L.append("PART 2 : every BIOS file ManaGunZ Mod recognises (libretro's list)")
L.append("-" * 66)
L.append("For other emulators (cores) and systems. Most of these systems can't run on a PS3 : only needed if you know a")
L.append("core you use reads them.")
cur = None
for system, md5, size, name in entries:
    if system != cur:
        L.append("")
        L.append(system)
        cur = system
    L.append("  [ ] %-40s  %-10s  %s" % (name, size_txt(size), md5))
L.append("")
open(out, "w", encoding="utf-8", newline="\r\n").write("\n".join(L) + "\n")
print(out, len(L), "lines")
