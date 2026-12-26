package main

// A ROM's official name from its checksum, as RetroArch finds its pictures : each ROM's CRC32 (a zip : its game's CRC
// from the zip's directory, nothing unpacked) looked up in libretro's game database for its system (libretro-database
// rdb/<system>.rdb, downloaded once into the cache), so "Final Fantasy VI (J) [b1].smc" finds the pictures saved as
// "Final Fantasy VI (Japan)". The checksums : from ManaGunZ Mod's covers list (it reads them on the PS3), else from the
// ROM itself when its drive is on the PC ; the names found are kept (crc_names.txt) for the next runs.

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ManaGunZ Mod's ROM ID (rom_id) : RM + FNV-1a of the system folder (upper case), "/" and the file's name (upper case)
func romID(sys, name string) string {
	h := uint32(2166136261)
	for _, c := range []byte(strings.ToUpper(sys)) {
		h ^= uint32(c)
		h *= 16777619
	}
	h ^= '/'
	h *= 16777619
	for _, c := range []byte(strings.ToUpper(name)) {
		h ^= uint32(c)
		h *= 16777619
	}
	return "RM" + hex8(h)
}

func hex8(v uint32) string {
	const d = "0123456789ABCDEF"
	b := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		b[i] = d[v&15]
		v >>= 4
	}
	return string(b)
}

func crcCacheDir() string {
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "mgz_pc", "rdb")
}

// ---------------------------------------------------------------- libretro's database (RARCHDB : msgpack maps)

type mpReader struct {
	b   []byte
	pos int
	bad bool
}

func (r *mpReader) byte1() byte {
	if r.pos >= len(r.b) {
		r.bad = true
		return 0
	}
	c := r.b[r.pos]
	r.pos++
	return c
}

func (r *mpReader) take(n int) []byte {
	if n < 0 || r.pos+n > len(r.b) {
		r.bad = true
		r.pos = len(r.b)
		return nil
	}
	s := r.b[r.pos : r.pos+n]
	r.pos += n
	return s
}

func (r *mpReader) uintN(n int) uint64 {
	s := r.take(n)
	var v uint64
	for _, c := range s {
		v = v<<8 | uint64(c)
	}
	return v
}

// one value : a string or bytes (str/bin), a number, nil ; maps and arrays read through (their contents skipped)
func (r *mpReader) value() (kind byte, s []byte, n uint64) {
	c := r.byte1()
	switch {
	case c <= 0x7f:
		return 'i', nil, uint64(c)
	case c >= 0xa0 && c <= 0xbf:
		return 's', r.take(int(c & 0x1f)), 0
	case c >= 0x80 && c <= 0x8f:
		r.skipN(int(c&0x0f) * 2)
		return 'm', nil, 0
	case c >= 0x90 && c <= 0x9f:
		r.skipN(int(c & 0x0f))
		return 'a', nil, 0
	case c >= 0xe0:
		return 'i', nil, 0
	}
	switch c {
	case 0xc0:
		return 'n', nil, 0
	case 0xc2, 0xc3:
		return 'i', nil, 0
	case 0xc4, 0xd9:
		return 's', r.take(int(r.uintN(1))), 0
	case 0xc5, 0xda:
		return 's', r.take(int(r.uintN(2))), 0
	case 0xc6, 0xdb:
		return 's', r.take(int(r.uintN(4))), 0
	case 0xcc, 0xd0:
		return 'i', nil, r.uintN(1)
	case 0xcd, 0xd1:
		return 'i', nil, r.uintN(2)
	case 0xce, 0xd2, 0xca:
		return 'i', nil, r.uintN(4)
	case 0xcf, 0xd3, 0xcb:
		return 'i', nil, r.uintN(8)
	case 0xdc:
		r.skipN(int(r.uintN(2)))
		return 'a', nil, 0
	case 0xdd:
		r.skipN(int(r.uintN(4)))
		return 'a', nil, 0
	case 0xde:
		r.skipN(int(r.uintN(2)) * 2)
		return 'm', nil, 0
	case 0xdf:
		r.skipN(int(r.uintN(4)) * 2)
		return 'm', nil, 0
	}
	r.bad = true
	return 'n', nil, 0
}

func (r *mpReader) skipN(n int) {
	for i := 0; i < n && !r.bad; i++ {
		r.value()
	}
}

// a database's CRC -> name
func parseRDB(b []byte) map[uint32]string {
	out := map[uint32]string{}
	if len(b) < 16 || !bytes.HasPrefix(b, []byte("RARCHDB\x00")) {
		return out
	}
	end := len(b)
	if mo := int(binary.BigEndian.Uint64(b[8:16])); mo > 16 && mo < len(b) {
		end = mo
	}
	r := &mpReader{b: b[:end], pos: 16}
	for r.pos < len(r.b) && !r.bad {
		c := r.byte1()
		var n int
		switch {
		case c >= 0x80 && c <= 0x8f:
			n = int(c & 0x0f)
		case c == 0xde:
			n = int(r.uintN(2))
		case c == 0xdf:
			n = int(r.uintN(4))
		default:
			return out // (not a map : the end of the records)
		}
		var name string
		var crc uint32
		has := false
		for i := 0; i < n && !r.bad; i++ {
			_, k, _ := r.value()
			vk, v, _ := r.value()
			switch string(k) {
			case "name":
				name = string(v)
			case "crc":
				if vk == 's' && len(v) == 4 {
					crc = binary.BigEndian.Uint32(v)
					has = true
				}
			}
		}
		if has && name != "" {
			if _, dup := out[crc]; !dup {
				out[crc] = name
			}
		}
	}
	return out
}

var (
	rdbMu   sync.Mutex
	rdbMaps = map[string]map[uint32]string{}
)

// a system's database (repo : libretro-thumbnails' repo name, "Nintendo_-_Game_Boy" ; its database : "Nintendo - Game Boy")
func rdbFor(repo string) map[uint32]string {
	rdbMu.Lock()
	defer rdbMu.Unlock()
	if m, ok := rdbMaps[repo]; ok {
		return m
	}
	name := strings.ReplaceAll(repo, "_", " ")
	dir := crcCacheDir()
	p := filepath.Join(dir, name+".rdb")
	b, err := os.ReadFile(p)
	st, _ := os.Stat(p)
	if err != nil || st == nil || time.Since(st.ModTime()) > 60*24*time.Hour {
		u := "https://raw.githubusercontent.com/libretro/libretro-database/master/rdb/" + strings.ReplaceAll(name, " ", "%20") + ".rdb"
		c := &http.Client{Timeout: 120 * time.Second}
		if resp, e := c.Get(u); e == nil {
			if resp.StatusCode == 200 {
				if nb, e2 := io.ReadAll(resp.Body); e2 == nil && bytes.HasPrefix(nb, []byte("RARCHDB")) {
					b = nb
					os.MkdirAll(dir, 0755)
					os.WriteFile(p, nb, 0644)
				}
			}
			resp.Body.Close()
		}
	}
	m := parseRDB(b)
	rdbMaps[repo] = m
	if len(m) > 0 {
		logf("libretro's game list for %s : %d games\n", name, len(m))
	}
	return m
}

// ---------------------------------------------------------------- the ROMs on the PC's drives

var (
	romIdxOnce sync.Once
	romIdx     map[string]string // ROM ID -> file
)

// (CD games : libretro's lists find them by their serial, not a checksum ; .7z / .rar : not read. A cartridge .bin
// (Genesis) is read ; a CD's big .bin / .iso is left out by its size)
var cdExt = map[string]bool{".cue": true, ".ccd": true, ".chd": true, ".cdi": true, ".m3u": true, ".7z": true, ".rar": true}

// every drive's ROMS folder : each file's ROM ID (only names read)
func romIndex() map[string]string {
	romIdxOnce.Do(func() {
		romIdx = map[string]string{}
		for _, root := range allRoots() {
			rd := findDir(root, "ROMS")
			if rd == "" {
				continue
			}
			sys, _ := os.ReadDir(rd)
			for _, s := range sys {
				if !s.IsDir() {
					continue
				}
				sname := s.Name()
				filepath.WalkDir(filepath.Join(rd, sname), func(p string, d os.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return nil
					}
					nm := d.Name()
					if strings.EqualFold(nm, "pak0.pak") || strings.EqualFold(nm, "Doukutsu.exe") { // (ManaGunZ : told apart by their folder)
						nm = filepath.Base(filepath.Dir(p))
					}
					id := romID(sname, nm)
					if _, ok := romIdx[id]; !ok {
						romIdx[id] = p
					}
					return nil
				})
			}
		}
		if len(romIdx) > 0 {
			logf("ROMs on the PC's drives : %d (their checksums looked up in libretro's game lists)\n", len(romIdx))
		}
	})
	return romIdx
}

// a ROM's checksums to look up : the whole file, then without a copier / cartridge header (NES 16, Lynx 64,
// Atari 7800 128, SNES 512 bytes) ; a zip : its biggest file's CRC from the zip's directory
func romCRCs(path string) []uint32 {
	ext := strings.ToLower(filepath.Ext(path))
	if cdExt[ext] {
		return nil
	}
	if ext == ".zip" {
		zr, err := zip.OpenReader(path)
		if err != nil {
			return nil
		}
		defer zr.Close()
		var best *zip.File
		for _, f := range zr.File {
			if !f.FileInfo().IsDir() && (best == nil || f.UncompressedSize64 > best.UncompressedSize64) {
				best = f
			}
		}
		if best == nil {
			return nil
		}
		return []uint32{best.CRC32}
	}
	st, err := os.Stat(path)
	if err != nil || st.Size() <= 0 || st.Size() > 64<<20 {
		return nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	out := []uint32{crc32.ChecksumIEEE(b)}
	for _, h := range []int{16, 64, 128, 512} {
		if len(b) > h*2 {
			out = append(out, crc32.ChecksumIEEE(b[h:]))
		}
	}
	return out
}

var (
	crcNamesMu   sync.Mutex
	crcNames     map[string]string // ROM ID -> official name ("" : looked, none)
	crcNamesDirt bool
)

func crcNamesPath() string { return filepath.Join(crcCacheDir(), "crc_names.txt") }

func crcNamesLoad() {
	if crcNames != nil {
		return
	}
	crcNames = map[string]string{}
	b, _ := os.ReadFile(crcNamesPath())
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.SplitN(strings.TrimRight(l, "\r"), "\t", 2)
		if len(f) == 2 && strings.HasPrefix(f[0], "RM") {
			crcNames[f[0]] = f[1]
		}
	}
}

// at the end of a run : the names found kept
func crcNamesSave() {
	crcNamesMu.Lock()
	defer crcNamesMu.Unlock()
	if !crcNamesDirt || crcNames == nil {
		return
	}
	var sb strings.Builder
	for k, v := range crcNames {
		sb.WriteString(k + "\t" + v + "\n")
	}
	os.MkdirAll(crcCacheDir(), 0755)
	os.WriteFile(crcNamesPath(), []byte(sb.String()), 0644)
	crcNamesDirt = false
}

// a ROM's official name (libretro's, its pictures' name) from its checksum ; "" : not found
func officialName(g game, repo string) string {
	crcNamesMu.Lock()
	crcNamesLoad()
	if n, ok := crcNames[g.id]; ok {
		crcNamesMu.Unlock()
		return n
	}
	crcNamesMu.Unlock()
	// its checksums : from ManaGunZ Mod's list (made on the PS3 : no drive needed), else read from its drive on the PC
	crcs := g.crcs
	if len(crcs) == 0 {
		path := romIndex()[g.id]
		if path == "" {
			return "" // (its drive isn't on the PC : nothing kept, looked for again next time)
		}
		crcs = romCRCs(path)
	}
	name := ""
	db := rdbFor(repo)
	if len(db) == 0 {
		return "" // (its list not downloaded : nothing kept)
	}
	for _, c := range crcs {
		if n, ok := db[c]; ok {
			name = n
			break
		}
	}
	crcNamesMu.Lock()
	crcNames[g.id] = name
	crcNamesDirt = true
	crcNamesMu.Unlock()
	return name
}
