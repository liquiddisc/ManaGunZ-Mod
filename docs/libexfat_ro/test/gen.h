/* the byte at o of file id : known without keeping the files */
static inline unsigned char gb(int id, unsigned long long o){ unsigned long long x=(o>>3)*0x9E3779B97F4A7C15ULL+id*7919ULL+(o>>35); x^=x>>29; x*=0xBF58476D1CE4E5B9ULL; x^=x>>32; return x>>((o&7)*8); }
static const struct {const char*nm; unsigned long long sz;} F[]={
{"ROMS/N64/Super Mario 64 (USA).z64",8388608},{"ROMS/N64/Mario/Zelda \xC3\xA9t\xC3\xA9 \xE3\x82\xBC\xE3\x83\xAB\xE3\x83\x80 [!].n64",33554432+77},
{"ROMS/SNES/tiny.sfc",3},{"ROMS/SNES/empty.sfc",0},{"PSXISO/Frag.bin",40000000},{"PSXISO/Big.iso",4400000000ULL}};
#define NF 6
