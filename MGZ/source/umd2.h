// ManaGunZ Mod : a UMD-style icon, the look of a real one (own drawing, no logos) : a white case (round top, flat
// bottom), the disc's colourful label across its front, a white centre ring. out : W x H ARGB (byte 0 = alpha)
static void umd2_draw(unsigned char *out, int W, int H)
{
	int x, y;
	float hw = W * 0.465f, cx = W / 2.0f, top = H * 0.02f, bot = H * 0.985f;
	float r = hw, ccy = top + r; // (the round top's centre = the disc's)
	float rc = W * 0.10f; // (the bottom corners)
	float dr = r * 0.90f, hub = dr * 0.40f, hole = hub * 0.16f;
	for(y = 0; y < H; y++) for(x = 0; x < W; x++) {
		unsigned char *o = out + (y * W + x) * 4;
		o[0] = o[1] = o[2] = o[3] = 0;
		float px = x + 0.5f, py = y + 0.5f, dx = fabsf(px - cx), d;
		// the case's outline distance (<0 inside)
		if(py < ccy) d = sqrtf(dx * dx + (py - ccy) * (py - ccy)) - r;
		else if(py > bot - rc && dx > hw - rc) { float ex = dx - (hw - rc), ey = py - (bot - rc); d = sqrtf(ex * ex + ey * ey) - rc; }
		else { float a = dx - hw, b = py - bot; d = a > b ? a : b; }
		float c = umd_cov(d);
		if(c <= 0) continue;
		// white plastic : light from the top left, a soft grey edge
		float sh = 238 - (py / H) * 26 - (px / W) * 10;
		umd_px(o, (int) (255 * c), (int) sh, (int) sh, (int) (sh + 4));
		if(d > -3.0f) umd_px(o, (int) (110 * c * umd_cov(-d - 2.2f)), 150, 152, 160);
		// the disc
		float rx = px - cx, ry = py - ccy, rr = sqrtf(rx * rx + ry * ry);
		if(rr < dr + 1) {
			float dc = umd_cov(rr - dr);
			// a thin dark rim, then the label : deep blue to violet, warm swirls (no picture of any game)
			if(rr > dr - 1.6f) { umd_px(o, (int) (200 * dc), 70, 74, 86); }
			else {
				float ang = atan2f(ry, rx), t = rr / dr;
				float sw = 0.5f + 0.5f * sinf(ang * 3.0f + t * 7.0f);
				float sw2 = 0.5f + 0.5f * sinf(ang * 5.0f - t * 11.0f + 1.3f);
				int R = (int) (30 + 150 * sw * t + 60 * sw2 * (1 - t));
				int G = (int) (40 + 60 * sw2 * t + 30 * sw);
				int B = (int) (110 + 120 * (1 - sw) * t + 40 * sw2);
				if(R > 255) R = 255; if(G > 255) G = 255; if(B > 255) B = 255;
				umd_px(o, (int) (255 * dc), R, G, B);
				// the plastic's gloss across the disc
				float gl = 0.5f + 0.5f * cosf(ang * 2.0f + 2.4f);
				umd_px(o, (int) (60 * gl * gl * dc), 255, 255, 255);
			}
			// the white centre ring
			if(rr < hub + 1) {
				float hc = umd_cov(rr - hub);
				umd_px(o, (int) (255 * hc), 244, 245, 248);
				if(rr > hub - 1.5f) umd_px(o, (int) (120 * hc), 170, 172, 180);
				if(rr < hole + 2.2f && rr > hole) umd_px(o, (int) (140 * umd_cov(hole + 1.4f - rr)), 190, 192, 200);
				if(rr < hole + 1) umd_px(o, (int) (255 * umd_cov(rr - hole)), 214, 216, 222);
			}
		}
	}
}
