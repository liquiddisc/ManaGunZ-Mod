// ManaGunZ Mod : a UMD-style icon (own drawing) : the shell, the disc in its window, the game's icon as the label.
// out : W x H ARGB (byte 0 = alpha), ic : the game's icon ARGB (iw x ih, pitch iw*4) or NULL
#include <math.h>
static void umd_px(unsigned char *o, int a, int r, int g, int b)
{
	// (over what's there : alpha blend)
	int oa = o[0], na = a + oa * (255 - a) / 255;
	if(na == 0) return;
	o[1] = (r * a + o[1] * oa * (255 - a) / 255) / na;
	o[2] = (g * a + o[2] * oa * (255 - a) / 255) / na;
	o[3] = (b * a + o[3] * oa * (255 - a) / 255) / na;
	o[0] = na;
}
static float umd_cov(float d) { return d <= -0.5f ? 1.0f : d >= 0.5f ? 0.0f : 0.5f - d; } // (edge smoothing)
static float umd_shell_d(float x, float y, float cx, float top, float w, float h)
{
	// distance to the shell's outline (<0 inside) : a rounded top, straight sides, a wide round bottom
	float hw = w / 2, rt = 16, rb = w * 0.62f;
	float dx = fabsf(x - cx), bot = top + h;
	float yb = bot - rb; // (the bottom circle's centre)
	if(y >= yb && rb > 0) {
		float d1 = sqrtf(dx * dx + (y - yb) * (y - yb)) - rb; // bottom arc
		float d2 = dx - hw;
		return d1 > d2 ? d1 : d2;
	}
	if(y < top + rt && dx > hw - rt) { float ex = dx - (hw - rt), ey = y - (top + rt); return sqrtf(ex * ex + ey * ey) - rt; }
	float a = dx - hw, b = top - y;
	return a > b ? a : b;
}
static void umd_draw(unsigned char *out, int W, int H, const unsigned char *ic, int iw, int ih)
{
	int x, y;
	float cx = W / 2.0f, top = 3, sh = H - 6, sw = sh * 0.92f;
	float dcx = cx, dcy = top + sh * 0.36f, dr = sw * 0.34f, hub = dr * 0.30f, hole = dr * 0.13f;
	for(y = 0; y < H; y++) for(x = 0; x < W; x++) {
		unsigned char *o = out + (y * W + x) * 4;
		o[0] = o[1] = o[2] = o[3] = 0;
		float px = x + 0.5f, py = y + 0.5f;
		float my = (2 * top + sh) - py; // (the round end at the top, as a UMD)
		float d = umd_shell_d(px, my, cx, top, sw, sh);
		float c = umd_cov(d);
		if(c <= 0) continue;
		// the shell : dark smoked plastic, lighter at the top, a thin light rim
		float t = (my - top) / sh;
		int sr = 52 - t * 22, sg = 56 - t * 22, sb = 66 - t * 22;
		umd_px(o, (int) (235 * c), sr, sg, sb);
		if(d > -2.2f) umd_px(o, (int) (120 * c * umd_cov(-d - 1.6f)), 190, 196, 210);
		// the disc in its round window
		float rx = px - dcx, ry = py - dcy, rr = sqrtf(rx * rx + ry * ry);
		if(rr < dr + 1) {
			float win = umd_cov(rr - dr);
			// window ring
			if(rr > dr - 3) umd_px(o, (int) (200 * win), 24, 26, 32);
			else {
				float ang = atan2f(ry, rx);
				float shine = 0.5f + 0.5f * cosf(2 * ang + 0.8f);
				int v = 150 + (int) (90 * shine) - (int) (30 * rr / dr);
				int tint = (int) (18 * sinf(rr * 0.9f)); // (rainbow-ish rings)
				umd_px(o, (int) (255 * win), v - tint, v, v + tint + 10);
				if(rr < hub) {
					float hc = umd_cov(rr - hub);
					umd_px(o, (int) (255 * hc), 200, 204, 212);
					if(rr < hub - 2) umd_px(o, 255, 168, 172, 182);
					if(rr < hole + 1) umd_px(o, (int) (255 * umd_cov(rr - hole)), 20, 22, 28);
				}
			}
		}
	}
	// the label : the game's icon, top of the shell, a thin white frame
	if(ic && iw > 0 && ih > 0) {
		float lw = sw * 0.80f, lh = lw * ih / iw, maxh = sh * 0.42f;
		if(lh > maxh) { lh = maxh; lw = lh * iw / ih; }
		int lx = (int) (cx - lw / 2), ly = (int) (top + sh - 10 - lh), LW = (int) lw, LH = (int) lh;
		for(y = -2; y < LH + 2; y++) for(x = -2; x < LW + 2; x++) {
			int X = lx + x, Y = ly + y;
			if(X < 0 || Y < 0 || X >= W || Y >= H) continue;
			unsigned char *o = out + (Y * W + X) * 4;
			if(x < 0 || y < 0 || x >= LW || y >= LH) { umd_px(o, 230, 235, 238, 244); continue; }
			// (nearest-neighbour from 2x2 average : the icon is small)
			float sx = (x + 0.5f) * iw / LW, sy = (y + 0.5f) * ih / LH;
			int ix = (int) sx, iy = (int) sy; if(ix >= iw) ix = iw - 1; if(iy >= ih) iy = ih - 1;
			const unsigned char *p = ic + (iy * iw + ix) * 4;
			umd_px(o, 255, 255, 255, 255);
			umd_px(o, p[0], p[1], p[2], p[3]);
		}
	}
}
