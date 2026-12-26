// (12-25 user : "make the fewer files option but make it safe so it wont break mounts") the PS3 / PS2 / PS1 games' mount scripts in shared files :
// the games whose IDs have the same 2 letters after "MZ" (the same file whatever else is in the list) share one. Each game's script is in it
// word for word ; the start of the file goes to the one whose name exists (mapped by its XMB entry : MGZ_SEL_DIR/<ID>, as the ROM entries').
// A game that can't be (its text has a word webMAN's "if" / "goto" would stop at, or no room) keeps a file of its own, as before.
// Tested on the PC with webMAN's own script reader (docs / isogrp_test.c), every game of a real list.
#ifndef ISO_GROUP_H
#define ISO_GROUP_H
#define ISOG_MAX	54000	// (webMAN reads 64 KB of a script)
#define N_ISOG		200	// (games in a file)
#define ISOG_STOP	"abort if not exist /dev_hdd0/tmp/mgz_sel_none\n"	// (a file that is never there : the script ends here)
#define ISOG_SEL	"/dev_hdd0/tmp/mgz_sel"
typedef struct { char id[N_ISOG][10]; int at[N_ISOG], len[N_ISOG], n, used, head; char *body; } isog_t;
int isog_add(isog_t *g, const char *id, const char *body, int len); // 1 : in the group ; 0 : it needs its own file
int isog_text_or(isog_t *g, char *out, const char *none);
int isog_text(isog_t *g, char *out);
#endif
