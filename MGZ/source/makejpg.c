#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <ppu-types.h>
#include <jpeglib.h>

// don't include extern.h here : its TRUE/FALSE clash with jpeglib's boolean
#define SUCCESS 	1
#define FAILED	 	0

typedef struct
{
	void *bmp_out;

	u32 pitch;
	u32 width;
	u32 height;
} imgData;

u8 make_jpg(char *outfile, imgData data, int quality)
{
	if(data.bmp_out == NULL || data.width == 0 || data.height == 0) return FAILED;

	FILE *fp = fopen(outfile, "wb");
	if(!fp) return FAILED;

	u8 *row = (u8 *) malloc(data.width * 3);
	if(!row) {
		fclose(fp);
		return FAILED;
	}

	struct jpeg_compress_struct cinfo;
	struct jpeg_error_mgr jerr;

	cinfo.err = jpeg_std_error(&jerr);
	jpeg_create_compress(&cinfo);
	jpeg_stdio_dest(&cinfo, fp);

	cinfo.image_width = data.width;
	cinfo.image_height = data.height;
	cinfo.input_components = 3;
	cinfo.in_color_space = JCS_RGB;
	jpeg_set_defaults(&cinfo);
	jpeg_set_quality(&cinfo, quality, TRUE);
	jpeg_start_compress(&cinfo, TRUE);

	while(cinfo.next_scanline < cinfo.image_height) {
		u8 *src = (u8 *) data.bmp_out + cinfo.next_scanline * data.pitch;
		u32 j;
		for(j = 0; j < data.width; j++) {
			row[3*j+0] = src[4*j+1];
			row[3*j+1] = src[4*j+2];
			row[3*j+2] = src[4*j+3];
		}
		JSAMPROW rp = row;
		jpeg_write_scanlines(&cinfo, &rp, 1);
	}

	jpeg_finish_compress(&cinfo);
	jpeg_destroy_compress(&cinfo);
	free(row);
	fclose(fp);

	return SUCCESS;
}

u8 resize_img(imgData *in, imgData *out, u32 width, u32 height)
{
	memset(out, 0, sizeof(imgData));
	if(in->bmp_out == NULL || in->width == 0 || in->height == 0 || width == 0 || height == 0) return FAILED;

	u8 *dst = (u8 *) malloc(width * height * 4);
	if(dst == NULL) return FAILED;

	u32 x, y, sx, sy, c;
	for(y = 0; y < height; y++) {
		u32 y0 = (u64) y * in->height / height;
		u32 y1 = (u64) (y+1) * in->height / height;
		if(y1 <= y0) y1 = y0 + 1;
		for(x = 0; x < width; x++) {
			u32 x0 = (u64) x * in->width / width;
			u32 x1 = (u64) (x+1) * in->width / width;
			if(x1 <= x0) x1 = x0 + 1;

			u32 sum[4] = {0, 0, 0, 0};
			for(sy = y0; sy < y1; sy++) {
				u8 *src = (u8 *) in->bmp_out + sy * in->pitch + x0 * 4;
				for(sx = x0; sx < x1; sx++, src += 4) {
					for(c = 0; c < 4; c++) sum[c] += src[c];
				}
			}
			u32 n = (x1 - x0) * (y1 - y0);
			u8 *d = dst + (y * width + x) * 4;
			for(c = 0; c < 4; c++) d[c] = sum[c] / n;
		}
	}

	out->bmp_out = dst;
	out->width = width;
	out->height = height;
	out->pitch = width * 4;

	return SUCCESS;
}
