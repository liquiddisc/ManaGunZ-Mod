# Changes to the bundled emulators

Each patch applies to the source of the core it is named after, with `patch -p1` or `git apply` (a few old ones name a single file: apply those by hand). The commits are in `pkgfiles/USRDIR/cores/README.txt`.

- `controller2_gameplay_only.patch`: seven cores (each file's path starts with the core's folder): controller 2 only plays; Commodore 64: controller 1 follows the joystick port the game reads. Apply it after the cores' own patches.
- `RetroArch-1.22.2.patch`: RetroArch v1.22.2, for every libretro core (starting a ROM from ManaGunZ, NTFS and exFAT drives, disc swap keys, 240p). In its makefile, `MGZ_SRC` is the folder holding `libntfs_ext` and `libexfat_ro`.
- `mgz_compat.c`: small functions missing from PSL1GHT, linked in some cores.
- `../salsa64_mgz.patch`: the Nintendo 64 emulator Salsa64, commit 69b4d84.
- `../libexfat_ro`: the read-only exFAT reader.
