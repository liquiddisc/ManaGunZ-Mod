// Direct boot : a game started by ManaGunZ gets an error from cellDiscGameGetBootDiscInfo ("which disc was I started from ?") : some loop on
// it for good, a black screen (Resistance 2, Hot Shots Golf's starter : read in their memory, 12-24). The call is answered inside the
// game's own program : its import stub branches to a few instructions put in the unused room after its code.
// No PS3 calls in here : tested on the PC too.
#define PDF_NONE	0	// it doesn't make that call
#define PDF_DONE	1	// changed
#define PDF_CANT	-1	// it does, but it can't be changed (or not a program we can read)
#define PDF_NID		0xB72BC4E6u	// cellDiscGameGetBootDiscInfo
static unsigned int pdf_r32(const unsigned char *p) { return ((unsigned int) p[0] << 24) | (p[1] << 16) | (p[2] << 8) | p[3]; }
static unsigned int pdf_r16(const unsigned char *p) { return (p[0] << 8) | p[1]; }
static unsigned long long pdf_r64(const unsigned char *p) { return ((unsigned long long) pdf_r32(p) << 32) | pdf_r32(p + 4); }
static void pdf_w32(unsigned char *p, unsigned int v) { p[0] = v >> 24; p[1] = v >> 16; p[2] = v >> 8; p[3] = v; }
static void pdf_w64(unsigned char *p, unsigned long long v) { pdf_w32(p, (unsigned int) (v >> 32)); pdf_w32(p + 4, (unsigned int) v); }
// where len bytes at address va are in the file, or -1
static long long pdf_off(const unsigned char *b, unsigned int n, unsigned long long va, unsigned int len)
{
	unsigned long long ph = pdf_r64(b + 32); int i, c = pdf_r16(b + 56);
	for(i = 0; i < c; i++) {
		const unsigned char *p = b + ph + i * 56;
		unsigned long long o = pdf_r64(p + 8), a = pdf_r64(p + 16), fs = pdf_r64(p + 32);
		if(pdf_r32(p) != 1 || va < a || va - a > fs || len > fs - (va - a)) continue;
		if(o > n || fs > n - o) return -1;
		return (long long) (o + (va - a));
	}
	return -1;
}
// b : the decrypted program (n bytes), changed in place ; id : the disc's ID (BCUS98120)
static int pdf_fix(unsigned char *b, unsigned int n, const char *id)
{
	unsigned int slot[4], ns = 0, i, k, done = 0;
	if(n < 64 || pdf_r32(b) != 0x7F454C46 || b[4] != 2 || b[5] != 2) return PDF_CANT;
	unsigned long long ph = pdf_r64(b + 32); unsigned int c = pdf_r16(b + 56);
	if(pdf_r16(b + 54) != 56 || ph > n || (unsigned long long) c * 56 > n - ph) return PDF_CANT;
	for(i = 0; i < c; i++) { // the list of what it imports
		const unsigned char *p = b + ph + i * 56;
		if(pdf_r32(p) != 0x60000002) continue;
		long long pp = pdf_off(b, n, pdf_r64(p + 16), 32);
		if(pp < 0) return PDF_CANT;
		unsigned int s = pdf_r32(b + pp + 24), e = pdf_r32(b + pp + 28);
		while(s < e) {
			long long so = pdf_off(b, n, s, 28);
			if(so < 0) return PDF_CANT;
			unsigned int sz = b[so] ? b[so] : 44, nf = pdf_r16(b + so + 6), fn = pdf_r32(b + so + 20), ad = pdf_r32(b + so + 24);
			if(sz < 28) return PDF_CANT;
			long long fo = nf ? pdf_off(b, n, fn, nf * 4) : 0;
			if(fo < 0) return PDF_CANT;
			for(k = 0; k < nf; k++) if(pdf_r32(b + fo + k * 4) == PDF_NID) { if(ns >= 4) return PDF_CANT; slot[ns++] = ad + k * 4; }
			s += sz;
		}
	}
	if(ns == 0) return PDF_NONE;
	if(id == NULL || strlen(id) < 9) return PDF_CANT;
	// the code goes right after the text segment's, where nothing is loaded
	for(i = 0; i < c; i++) {
		unsigned char *p = b + ph + i * 56;
		if(pdf_r32(p) != 1 || !(pdf_r32(p + 4) & 1)) continue; // (the program's code)
		unsigned long long o = pdf_r64(p + 8), va = pdf_r64(p + 16), fs = pdf_r64(p + 32);
		if(fs != pdf_r64(p + 40) || o > n || fs > n - o) continue;
		unsigned int code[20], m = 0, w[3], at = (unsigned int) ((fs + 15) & ~15ULL), end = at + sizeof(code), j;
		if(o + end > n) continue;
		int ok = 1;
		for(j = 0; j < c && ok; j++) { // (nothing else there, in the file or in memory)
			const unsigned char *q = b + ph + j * 56;
			if(j == i || pdf_r32(q) != 1 || pdf_r64(q + 40) == 0) continue;
			unsigned long long qo = pdf_r64(q + 8), qa = pdf_r64(q + 16);
			if(qo < o + end && qo + pdf_r64(q + 32) > o + fs) ok = 0;
			if(qa < va + end && qa + pdf_r64(q + 40) > va + fs) ok = 0;
		}
		for(k = (unsigned int) fs; k < end && ok; k++) if(b[o + k]) ok = 0;
		if(!ok) continue;
		w[0] = pdf_r32((const unsigned char *) id); w[1] = pdf_r32((const unsigned char *) id + 4); w[2] = (unsigned int) (unsigned char) id[8] << 24;
		code[m++] = 0xF8410028;					// std r2,0x28(r1) (its callers read r2 back)
		for(k = 0; k < 3; k++) {
			code[m++] = 0x3D800000 | (w[k] >> 16);		// lis r12
			code[m++] = 0x618C0000 | (w[k] & 0xffff);	// ori r12,r12
			code[m++] = 0x91830000 | (k * 4);		// stw r12,k*4(r3) : the ID
		}
		code[m++] = 0x39800001; code[m++] = 0x9183000C;	// the parental level : 1
		code[m++] = 0x39800000;
		for(k = 16; k < 32; k += 4) code[m++] = 0x91830000 | k;
		code[m++] = 0x38600000; code[m++] = 0x4E800020;	// li r3,0 ; blr
		for(k = 0; k + 32 <= fs; k += 4) { // its stubs : li r12,0 ; oris r12,r12,hi ; lwz r12,lo(r12) ; std r2,0x28(r1)
			unsigned char *t = b + o + k;
			if(pdf_r32(t) != 0x39800000 || pdf_r32(t + 12) != 0xF8410028) continue;
			for(j = 0; j < ns; j++) {
				if(pdf_r32(t + 4) != (0x658C0000 | ((slot[j] + 0x8000) >> 16)) || pdf_r32(t + 8) != (0x818C0000 | (slot[j] & 0xffff))) continue;
				if(at - k >= 0x2000000) return PDF_CANT;
				pdf_w32(t, 0x48000000 | (at - k)); // b
				done++;
				break;
			}
		}
		if(done < ns) return PDF_CANT;
		for(k = 0; k < m; k++) pdf_w32(b + o + at + k * 4, code[k]);
		pdf_w64(p + 32, end); pdf_w64(p + 40, end);
		return PDF_DONE;
	}
	return PDF_CANT;
}
