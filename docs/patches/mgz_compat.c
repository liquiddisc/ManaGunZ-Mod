/* mgz_compat.c (ManaGunZ Mod) : calls of a newer libretro-common than RetroArch 1.22.2's, for SuperGrafx and TyrQuake */
#include <stddef.h>
#include <stdint.h>
#include <stdbool.h>
#include <string.h>
typedef struct RFILE RFILE;
int64_t filestream_tell(RFILE *f);
int64_t filestream_seek(RFILE *f, int64_t off, int pos);
int64_t filestream_read(RFILE *f, void *d, int64_t len);
/* no file is mapped in memory on the PS3 : "not available", the caller reads it */
const uint8_t *filestream_get_mapped_ptr(RFILE *f, int64_t *len) { (void) f; if(len) *len = 0; return NULL; }
const uint8_t *filestream_map(RFILE *f, int64_t *len) { (void) f; if(len) *len = 0; return NULL; }
bool filestream_volume(RFILE *f, unsigned want, void *vol) { (void) f; (void) want; (void) vol; return false; }
/* at an offset, the stream's own position kept */
int64_t filestream_read_at(RFILE *f, void *d, int64_t len, int64_t off)
{
	int64_t was, r;
	if(!f || len < 0) return -1;
	was = filestream_tell(f);
	if(filestream_seek(f, off, 0) != 0) return -1;
	r = filestream_read(f, d, len);
	if(was >= 0) filestream_seek(f, was, 0);
	return r;
}
/* CRC-16 / CCITT (0x1021, high bit first) */
uint16_t encoding_crc16_ccitt(uint16_t crc, const uint8_t *p, size_t n)
{
	int k;
	while(n--) { crc ^= (uint16_t) *p++ << 8; for(k = 0; k < 8; k++) crc = (crc & 0x8000) ? (crc << 1) ^ 0x1021 : crc << 1; }
	return crc;
}
