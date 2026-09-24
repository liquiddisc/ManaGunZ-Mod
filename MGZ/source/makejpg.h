#ifndef MAKEJPG_H
#define MAKEJPG_H

#include "makepng.h"

// write an A8R8G8B8 picture (as returned by imgLoadFromFile) to a JPEG file
u8 make_jpg(char *outfile, imgData data, int quality);

// box-filter resize of an A8R8G8B8 picture, the result is malloc'ed (free out->bmp_out)
u8 resize_img(imgData *in, imgData *out, u32 width, u32 height);

#endif
