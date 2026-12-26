// (12-26 user : deleting ManaGunZ took too long : ~35 files a second, 30,000 small files) what each PS3 / PS2 / PS1 game had in files of its own
// (its drive map, a PS2 game's header, its jump, its restart file) is in the shared scripts : webMAN writes the picked game's when it's mounted.
// No PS3 code here : tested on the PC.
#ifndef GAME_PACK_H
#define GAME_PACK_H
#define GP_CHUNK	700		// (bytes a line : webMAN takes 2,047 characters)
#define GP_MAPMAX	1800	// (a bigger map, a very fragmented ISO : a file of its own as before)
int gp_emit(char *out, int cap, const char *tmp, const unsigned char *tpl, int tl, const unsigned char *d, int len);
int gp_text(char *out, int cap, const char *f, const char *t, int n);
int gp_find(const char *all, const char *id, const char *f, char *out, int cap);
#ifdef __PPU__
#include <ppu-types.h>
typedef struct { u64 k, size; u32 len; u8 *d; } pk_t; // (a game's drive map ; size : a PS2 game's ISO)
void pk_load(); void pk_save(); void pk_free(); void pk_dev(const char *name, u64 dev);
pk_t *pk_get(const char *path); u8 pk_put(const char *path, const u8 *d, u32 len, u64 size); u8 gp_tpl_save(u8 *tpl, int n);
u8 gp_map_lines(pk_t *e, const char *game, char *nm, u8 *h, u8 *tpl, int hn, char *out, int cap);
#endif
#endif
