// PC test of MGZ/source/ntfs_scan.h : test_ntfs_scan <image> <mft.bin (its $MFT copied out)> <cluster> <record size> < paths
// prints "<path>\t<start>+<length> ..." in clusters' sectors of 512, to compare with ntfsinfo / filefrag
#include <stdio.h>
#include "../MGZ/source/ntfs_scan.h"
int main(int c, char **v)
{
	static char path[200000][600]; int n = 0, i, f;
	uint32_t clus = atoi(v[2]), rs = atoi(v[3]), no = 0;
	while(n < 200000 && fgets(path[n], 600, stdin)) { path[n][strcspn(path[n], "\n")] = 0; n++; }
	nsc_t s; memset(&s, 0, sizeof(s));
	for(i = 0; i < n; i++) nsc_want(&s, strrchr(path[i], '/') + 1, i);
	nsc_begin(&s);
	FILE *m = fopen(v[1], "rb"); uint8_t *b = malloc(rs);
	while(fread(b, 1, rs, m) == rs) nsc_feed(&s, b, rs, no++);
	nsc_end(&s);
	static uint32_t a[100000], l[100000];
	fprintf(stderr, "%u records, %d folders, %d files named like one, %d lists, %u pieces, oom %d\n", no, s.ndir, s.nfile, s.npc, s.nrun, s.oom);
	for(f = 0; f < s.nfile; f++) {
		char p[2000]; const char *w = path[s.file[f].id];
		if(!nsc_path(&s, f, strrchr(w, 0x2f) + 1, p, sizeof(p)) || strcmp(p, w)) { fprintf(stderr, "no match %d %s, wanted %s\n", s.file[f].parent, p, w); continue; }
		int k = nsc_pieces(&s, f, clus / 512, 512, 0, a, l, 100000);
		printf("%s\t%d", p, k);
		for(i = 0; i < k; i++) printf(" %u+%u", a[i], l[i]);
		printf("\n");
	}
	nsc_free(&s); free(b); fclose(m);
	return 0;
}
