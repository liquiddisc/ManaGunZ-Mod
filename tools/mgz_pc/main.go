// mgz_pc's covers : MGZModCovers.pkg with the missing covers of the games in ManaGunZ Mod's covers list.
//
// The list : read from the PS3 over the network (webMAN's or ManaGunZ's FTP server, net.go), or a list file
// (ManaGunZ Mod > Settings > Download covers, then "Save a list of the missing covers for a PC ?" : at the root of
// the USB drives). The covers are downloaded on the PC (gamecovers.free.fr, GameTDB, xlenore, libretro-thumbnails),
// made the size ManaGunZ uses and packed in the pkg : installed on the PS3 (Package Manager), they go into
// /dev_hdd0/game/MANAGUNZM/USRDIR/covers. The downloaded pictures are deleted after (unless -keep).
package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// ---------------------------------------------------------------- the list

type game struct {
	title, system, id string
	has2D, has3D      string   // yes / no / ?
	crcs              []uint32 // a ROM's checksums from ManaGunZ Mod's list ("crc:XXXXXXXX[,YYYYYYYY]")
	pic0              string   // a ROM's XMB picture to make ("pic0:<name>.png" : ManaGunZ Mod hasn't got it)
}

func readList(path string) ([]game, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseList(data), nil
}

func parseList(data []byte) []game {
	var games []game
	for i, line := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue // header : title system id has_2D has_3D links
		}
		f := strings.Split(line, "\t")
		if len(f) < 5 {
			continue
		}
		g := game{title: f[0], system: f[1], id: f[2], has2D: f[3], has3D: f[4]}
		for _, x := range f[5:] {
			if strings.HasPrefix(x, "pic0:") {
				g.pic0 = x[5:]
			}
			if strings.HasPrefix(x, "crc:") {
				for _, h := range strings.Split(x[4:], ",") {
					if v, err := strconv.ParseUint(h, 16, 32); err == nil {
						g.crcs = append(g.crcs, uint32(v))
					}
				}
			}
		}
		games = append(games, g)
	}
	return games
}

// a real disc ID : BLUS30443, ULUS10041, SLUS_200.62 (4 letters, 5 digits)
func usableID(id string) bool {
	// a ROM's (ManaGunZ's RM + 8 hex digits)
	if len(id) == 10 && strings.HasPrefix(id, "RM") {
		for _, c := range id[2:] {
			if !strings.ContainsRune("0123456789ABCDEFabcdef", c) {
				return false
			}
		}
		return true
	}
	letters, digits := 0, 0
	for _, c := range id {
		if unicode.IsLetter(c) {
			letters++
		} else if unicode.IsDigit(c) {
			digits++
		}
	}
	return letters == 4 && digits == 5 && !strings.Contains(id, "MGZ_ERROR")
}

// SLUS_200.62 -> SLUS-20062
func dashSerial(id string) string {
	var b strings.Builder
	for i, c := range strings.ToUpper(id) {
		if i == 4 && c != '-' {
			b.WriteByte('-')
		}
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// ---------------------------------------------------------------- names (ManaGunZ's clean_title)

func isVersionWord(w string) bool {
	l := strings.ToLower(w)
	for _, p := range []string{"version", "ver", "rev", "v"} {
		if strings.HasPrefix(l, p) {
			r := strings.TrimPrefix(strings.TrimPrefix(l, p), ".")
			if r == "" || r[0] < '0' || r[0] > '9' {
				return false
			}
			for _, c := range r {
				if (c < '0' || c > '9') && c != '.' {
					return false
				}
			}
			return true
		}
	}
	return false
}

// "SLUS_217.38.Game v1.02 [SLUS-21738] (Ver. 1.4)" -> "Game"
func cleanTitle(t string) string {
	// leading serial
	if len(t) > 9 {
		p := t
		ok := true
		for i := 0; i < 4; i++ {
			if !unicode.IsLetter(rune(p[i])) {
				ok = false
			}
		}
		if ok {
			q := 4
			if p[q] == '_' || p[q] == '-' {
				q++
			}
			d := 0
			for q < len(p) && (unicode.IsDigit(rune(p[q])) || p[q] == '.') {
				if unicode.IsDigit(rune(p[q])) {
					d++
				}
				q++
			}
			if d == 5 {
				for q < len(p) && strings.ContainsRune(" ._-", rune(p[q])) {
					q++
				}
				t = p[q:]
			}
		}
	}
	var out []string
	words := strings.FieldsFunc(t, func(r rune) bool { return r == ' ' || r == '_' })
	for i := 0; i < len(words); i++ {
		w := words[i]
		if strings.HasPrefix(w, "[") {
			for i < len(words) && !strings.HasSuffix(words[i], "]") {
				i++
			}
			continue
		}
		if isVersionWord(w) {
			continue
		}
		lw := strings.ToLower(w)
		if lw == "ver." || lw == "ver" || lw == "version" {
			if i+1 < len(words) && len(words[i+1]) > 0 && unicode.IsDigit(rune(words[i+1][0])) {
				i++
			}
			continue
		}
		if len(w) > 2 && w[0] == '(' && w[len(w)-1] == ')' && isVersionWord(w[1:len(w)-1]) {
			continue
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

func nameRegions(id string) []string {
	r := byte(0)
	if len(id) > 2 {
		r = strings.ToUpper(id)[2]
	}
	switch r {
	case 'U':
		return []string{" (USA)", ""}
	case 'E':
		return []string{" (Europe)", " (Europe, Australia)", ""}
	case 'J', 'P':
		return []string{" (Japan)", ""}
	}
	return []string{" (USA)", " (Europe)", ""}
}

func libretroURL(system, name string) string {
	sys := map[string]string{"PS2": "Sony_-_PlayStation_2", "PS1": "Sony_-_PlayStation", "PSP": "Sony_-_PlayStation_Portable"}[system]
	n := strings.Map(func(r rune) rune {
		if strings.ContainsRune("&*/:`<>?\\|", r) {
			return '_'
		}
		return r
	}, name)
	return "https://raw.githubusercontent.com/libretro-thumbnails/" + sys + "/master/Named_Boxarts/" + url.PathEscape(n) + ".png"
}

// ---------------------------------------------------------------- downloads

var client = &http.Client{Timeout: 30 * time.Second}

// a JPG / PNG picture, or nil. A libretro symlink (a few bytes naming the real file) is followed.
func fetch(u string) image.Image {
	for hop := 0; hop < 2; hop++ {
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("User-Agent", "mgz_covers_pkg (ManaGunZ covers)")
		resp, err := client.Do(req)
		if err != nil {
			return nil
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 40<<20))
		resp.Body.Close()
		if err != nil || resp.StatusCode != 200 {
			return nil
		}
		s := strings.TrimSpace(string(body))
		if len(body) < 256 && strings.HasSuffix(strings.ToLower(s), ".png") && !strings.Contains(s, "/") {
			u = u[:strings.LastIndex(u, "/")+1] + url.PathEscape(s)
			continue
		}
		img, _, err := image.Decode(bytes.NewReader(body))
		if err != nil {
			return nil
		}
		return img
	}
	return nil
}

var size2D = map[string][2]int{"PS3": {260, 300}, "PS2": {250, 350}, "PS1": {250, 250}, "PSP": {200, 340}}

func gametdbRegions(id string) []string {
	switch strings.ToUpper(id)[2] {
	case 'E':
		return []string{"EN", "FR", "DE", "US"}
	case 'J':
		return []string{"JA", "US", "EN", "FR"}
	}
	return []string{"US", "EN", "JA", "FR"}
}

// RetroArch's games (ManaGunZ's list : system "ROM-<folder>") : libretro-thumbnails' repo per folder
var romRepos = map[string]string{
	"NES": "Nintendo_-_Nintendo_Entertainment_System", "FAMICOM": "Nintendo_-_Nintendo_Entertainment_System",
	"FDS": "Nintendo_-_Family_Computer_Disk_System", "SNES": "Nintendo_-_Super_Nintendo_Entertainment_System",
	"SFC": "Nintendo_-_Super_Nintendo_Entertainment_System", "GB": "Nintendo_-_Game_Boy", "GBC": "Nintendo_-_Game_Boy_Color",
	"GBA": "Nintendo_-_Game_Boy_Advance", "N64": "Nintendo_-_Nintendo_64", "NDS": "Nintendo_-_Nintendo_DS",
	"VBOY": "Nintendo_-_Virtual_Boy", "VB": "Nintendo_-_Virtual_Boy", "POKEMINI": "Nintendo_-_Pokemon_Mini",
	"GENESIS": "Sega_-_Mega_Drive_-_Genesis", "MEGAD": "Sega_-_Mega_Drive_-_Genesis", "MEGADRIVE": "Sega_-_Mega_Drive_-_Genesis",
	"MD": "Sega_-_Mega_Drive_-_Genesis", "SMS": "Sega_-_Master_System_-_Mark_III", "MASTER": "Sega_-_Master_System_-_Mark_III",
	"GG": "Sega_-_Game_Gear", "SG1000": "Sega_-_SG-1000", "SEGACD": "Sega_-_Mega-CD_-_Sega_CD", "MEGACD": "Sega_-_Mega-CD_-_Sega_CD",
	"32X": "Sega_-_32X", "PCE": "NEC_-_PC_Engine_-_TurboGrafx_16", "TG16": "NEC_-_PC_Engine_-_TurboGrafx_16",
	"PCECD": "NEC_-_PC_Engine_CD_-_TurboGrafx-CD", "SGX": "NEC_-_PC_Engine_SuperGrafx", "PCFX": "NEC_-_PC-FX",
	"MAME": "MAME", "FBNEO": "FBNeo_-_Arcade_Games", "FBA": "FBNeo_-_Arcade_Games", "ARCADE": "FBNeo_-_Arcade_Games",
	"NEOGEO": "SNK_-_Neo_Geo", "ATARI2600": "Atari_-_2600", "ATARI5200": "Atari_-_5200", "ATARI7800": "Atari_-_7800",
	"ATARI800": "Atari_-_8-bit_Family", "ATARIST": "Atari_-_ST", "LYNX": "Atari_-_Lynx", "JAGUAR": "Atari_-_Jaguar",
	"COLECO": "Coleco_-_ColecoVision", "MSX": "Microsoft_-_MSX", "MSX2": "Microsoft_-_MSX2", "INTV": "Mattel_-_Intellivision",
	"ODYSSEY": "Magnavox_-_Odyssey2", "O2": "Magnavox_-_Odyssey2", "WS": "Bandai_-_WonderSwan", "WSC": "Bandai_-_WonderSwan_Color",
	"NGP": "SNK_-_Neo_Geo_Pocket", "NGPC": "SNK_-_Neo_Geo_Pocket_Color", "ZX": "Sinclair_-_ZX_Spectrum",
	"SPECTRUM": "Sinclair_-_ZX_Spectrum", "ZX81": "Sinclair_-_ZX_81", "CPC": "Amstrad_-_CPC", "THOMSON": "Thomson_-_MOTO",
	"AMIGA": "Commodore_-_Amiga", "C64": "Commodore_-_64", "VICE": "Commodore_-_64", "PRBOOM": "DOOM", "DOOM": "DOOM",
	"VECTREX": "GCE_-_Vectrex", "VECX": "GCE_-_Vectrex", "DOS": "DOS", "DOSBOX": "DOS",
}

func isROM(system string) bool { return strings.HasPrefix(system, "ROM-") }

// libretro's file name : &*/:`<>?\| become _
func libretroName(name string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("&*/:`<>?\\|", r) {
			return '_'
		}
		return r
	}, name)
}

// a ROM's picture : its box (else its title screen), by its file's name, from its system's repo
func findROM(g game) (image.Image, string) {
	return findROMKinds(g, []string{"Named_Boxarts", "Named_Titles"})
}

// a ROM's picture of these kinds, in this order (libretro-thumbnails : Named_Boxarts, Named_Titles, Named_Snaps)
func findROMKinds(g game, kinds []string) (image.Image, string) {
	repo := romRepos[strings.ToUpper(strings.TrimPrefix(g.system, "ROM-"))]
	if repo == "" {
		return nil, ""
	}
	names := []string{g.title}
	// its official name first (its checksum in libretro's game list, as RetroArch does : crcname.go)
	if on := officialName(g, repo); on != "" && on != g.title {
		names = append([]string{on}, names...)
	}
	// (no checksum : its title's words matched to libretro's game list : GoodTools' "(U) [!]" names -> "(USA)")
	if nm := nameMatch(g.title, repo); nm != "" && nm != g.title {
		names = append(names[:1:1], append([]string{nm}, names[1:]...)...)
	}
	// (user 12-11) a MAME / FBNeo game known only by its zip's name : libretro's full name (its parent's for a clone)
	if (repo == "MAME" || repo == "FBNeo_-_Arcade_Games") && isShortName(g.title) {
		names = append(arcadeNames(g.title), names...)
	}
	// an Amiga TOSEC / WHDLoad name : versions, disk numbers and run-together words taken apart, then matched
	if repo == "Commodore_-_Amiga" {
		if c := amigaClean(g.title); c != "" && c != g.title {
			if nm := nameMatch(c, repo); nm != "" {
				names = append([]string{nm}, names...)
			}
			names = append(names, c)
		}
	}
	// "Game (USA) (Rev 1)" : also "Game (USA)", then "Game"
	if i := strings.LastIndex(g.title, " ("); i > 0 {
		names = append(names, g.title[:i])
		if j := strings.Index(g.title, " ("); j > 0 && j != i {
			names = append(names, g.title[:j])
		}
	}
	for _, kind := range kinds {
		for _, n := range names {
			u := "https://raw.githubusercontent.com/libretro-thumbnails/" + repo + "/master/" + kind + "/" + url.PathEscape(libretroName(n)) + ".png"
			if img := fetch(u); img != nil {
				return img, "libretro " + kind
			}
		}
	}
	return nil, ""
}

// at most w x h, its shape kept (the ROMs' boxes differ : SNES wide, NES tall...)
func resizeFit(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	if sw <= 0 || sh <= 0 {
		return resize(src, w, h)
	}
	nw, nh := w, sh*w/sw
	if nh > h {
		nh, nw = h, sw*h/sh
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	return resize(src, nw, nh)
}

// the 2D front : where it came from, or "" when there's none
func find2D(g game) (image.Image, string) {
	if isROM(g.system) {
		return findROM(g)
	}
	id := strings.ToUpper(g.id)
	if img := fetch("http://gamecovers.free.fr/download.php?file=" + url.QueryEscape(id) + ".jpg"); img != nil {
		return img, "gamecovers"
	}
	switch g.system {
	case "PS3":
		for _, r := range gametdbRegions(id) {
			if img := fetch("https://art.gametdb.com/ps3/cover/" + r + "/" + id + ".jpg"); img != nil {
				return img, "GameTDB " + r
			}
		}
	case "PS1", "PS2":
		repo := map[string]string{"PS2": "ps2-covers", "PS1": "psx-covers"}[g.system]
		if img := fetch("https://raw.githubusercontent.com/xlenore/" + repo + "/main/covers/default/" + dashSerial(id) + ".jpg"); img != nil {
			return img, "xlenore"
		}
	}
	if g.system == "PS1" || g.system == "PS2" || g.system == "PSP" {
		name := cleanTitle(g.title)
		if name != "" {
			regions := nameRegions(id)
			if strings.Contains(name, "(") {
				regions = []string{""}
			}
			for _, r := range regions {
				if img := fetch(libretroURL(g.system, name+r)); img != nil {
					return img, "libretro \"" + name + r + "\""
				}
			}
		}
	}
	return nil, ""
}

// the PS3 3D box (back + spine + front)
func find3D(id string) (image.Image, string) {
	id = strings.ToUpper(id)
	for _, q := range []string{"coverfullHQ", "coverfull"} {
		for _, r := range gametdbRegions(id)[:3] {
			if img := fetch("https://art.gametdb.com/ps3/" + q + "/" + r + "/" + id + ".jpg"); img != nil {
				return img, "GameTDB " + q + " " + r
			}
		}
	}
	return nil, ""
}

// ---------------------------------------------------------------- pictures

// area average (ManaGunZ's resize_img), on white for transparent pictures
func resize(src image.Image, w, h int) *image.RGBA {
	b := src.Bounds()
	rgba := image.NewRGBA(b)
	draw.Draw(rgba, b, &image.Uniform{color.White}, image.Point{}, draw.Src)
	draw.Draw(rgba, b, src, b.Min, draw.Over)
	sw, sh := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := y*sh/h, (y+1)*sh/h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < w; x++ {
			x0, x1 := x*sw/w, (x+1)*sw/w
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, n uint32
			for sy := y0; sy < y1; sy++ {
				o := sy*rgba.Stride + x0*4
				for sx := x0; sx < x1; sx++ {
					r += uint32(rgba.Pix[o])
					g += uint32(rgba.Pix[o+1])
					bl += uint32(rgba.Pix[o+2])
					o += 4
					n++
				}
			}
			d := y*dst.Stride + x*4
			dst.Pix[d], dst.Pix[d+1], dst.Pix[d+2], dst.Pix[d+3] = uint8(r/n), uint8(g/n), uint8(bl/n), 255
		}
	}
	return dst
}

func saveJPEG(img image.Image, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return jpeg.Encode(f, img, &jpeg.Options{Quality: 90})
}

// ---------------------------------------------------------------- pkg (PSL1GHT pkg.py's debug package)

const contentID = "EP0001-MANAGUNZM_00-0000000000000000"

var paramSFO, _ = base64.StdEncoding.DecodeString(
	"AFBTRgEBAADkAAAAbAEAAA0AAAAAAAQCBgAAAAgAAAAAAAAACAAEBAQAAAAEAAAACAAAABIABAQEAAAABAAAAAwAAAAbAAQCAwAA" +
		"AAQAAAAQAAAAJAAEBAQAAAAEAAAAFAAAADIABAITAQAAAAIAABgAAAA6AAQEBAAAAAQAAAAYAgAASQAEAggAAAAIAAAAHAIAAFgA" +
		"BAQEAAAABAAAACQCAABjAAQEBAAAAAQAAAAoAgAAcAAEAhMAAACAAAAALAIAAHYABAIKAAAAEAAAAKwCAAB/AAQCBgAAAAgAAAC8" +
		"AgAAQVBQX1ZFUgBBVFRSSUJVVEUAQk9PVEFCTEUAQ0FURUdPUlkASVRFTV9QUklPUklUWQBMSUNFTlNFAFBBUkVOVEFMX0xFVkVM" +
		"AFBTM19TWVNURU1fVkVSAFJFU09MVVRJT04AU09VTkRfRk9STUFUAFRJVExFAFRJVExFX0lEAFZFUlNJT04AADAxLjAwAAAAhQAA" +
		"AAEAAABIRwAAAAAAAFRoaXMgYXBwbGljYXRpb24gd2FzIGNyZWF0ZWQgd2l0aCB0aGUgb2ZmaWNpYWwgbm9uLW9mZmljaWFsIFNE" +
		"SyBjYWxsZWQgcHNsMWdodCwgZm9yIG1vcmUgaW5mb3JtYXRpb24gdmlzaXQgaHR0cDovL3d3dy5wc2wxZ2h0LmNvbS8gLiBUaGlz" +
		"IGlzIGluIG5vIHdheSBhc3NvY2lhdGVkIHdpdGggU29ueSBDb21wdXRlciBFbnRlcnRhaW5tZW50IEluYy4sIHBsZWFzZSBkbyBu" +
		"b3QgY29udGFjdCB0aGVtIGZvciBoZWxwLCB0aGV5IHdpbGwgbm90IGJlIGFibGUgdG8gcHJvdmlkZSBpdC4AAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAADAxLjgwMDAAPwAAABcBAABNYW5hR3VuWiBNb2QgdjEuNDAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA" +
		"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE1B" +
		"TkFHVU5aMAAAAAAAAAAwMS4wMAAAAA==")

type pkgItem struct {
	rel   string // path inside the package
	src   string // file on the PC ("" for a folder)
	data  []byte // or the data itself
	size  uint64
	flags uint32
}

const pkgOverwrite, pkgRaw, pkgDir = 0x80000000, 0x3, 0x4

func keystream(key []byte, counter uint64, n int) []byte {
	base := make([]byte, 0, 64)
	base = append(base, key[0:8]...)
	base = append(base, key[0:8]...)
	base = append(base, key[8:16]...)
	base = append(base, key[8:16]...)
	base = append(base, make([]byte, 24)...)
	out := make([]byte, 0, (n+15)/16*16)
	ctr := make([]byte, 8)
	for i := 0; i < (n+15)/16; i++ {
		binary.BigEndian.PutUint64(ctr, counter+uint64(i))
		h := sha1.Sum(append(append([]byte{}, base...), ctr...))
		out = append(out, h[:16]...)
	}
	return out[:n]
}

func crypt(key []byte, counter uint64, data []byte) []byte {
	ks := keystream(key, counter, len(data))
	out := make([]byte, len(data))
	for i := range data {
		out[i] = data[i] ^ ks[i]
	}
	return out
}

func pad16(n uint64) uint64 { return (n + 15) &^ 15 }

func itemData(it pkgItem) ([]byte, error) {
	if it.src == "" {
		return it.data, nil
	}
	return os.ReadFile(it.src)
}

// the items of a covers folder, as pkg.py packs a staged folder : files of a folder first, then
// each sub-folder followed by its contents
func coverItems(coversDir string) ([]pkgItem, error) {
	items := []pkgItem{{rel: "PARAM.SFO", data: paramSFO, size: uint64(len(paramSFO)), flags: pkgOverwrite | pkgRaw},
		{rel: "USRDIR", flags: pkgOverwrite | pkgDir}, {rel: "USRDIR/covers", flags: pkgOverwrite | pkgDir}}
	var walk func(dir, rel string) error
	walk = func(dir, rel string) error {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
		for _, e := range ents {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != ".jpg" && ext != ".png" {
				continue
			}
			fi, _ := e.Info()
			items = append(items, pkgItem{rel: rel + "/" + e.Name(), src: filepath.Join(dir, e.Name()), size: uint64(fi.Size()), flags: pkgOverwrite | pkgRaw})
		}
		for _, e := range ents {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				items = append(items, pkgItem{rel: rel + "/" + e.Name(), flags: pkgOverwrite | pkgDir})
				if err := walk(filepath.Join(dir, e.Name()), rel+"/"+e.Name()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return items, walk(coversDir, "USRDIR/covers")
}

func writePkg(items []pkgItem, out string) (uint64, error) {
	n := len(items)
	off := uint64(0x20 * n)
	nameOffs := make([]uint64, n)
	for i, it := range items {
		nameOffs[i] = off
		off += pad16(uint64(len(it.rel)))
	}
	var desc, names bytes.Buffer
	for i, it := range items {
		binary.Write(&desc, binary.BigEndian, struct {
			NameOff, NameLen uint32
			DataOff, Size    uint64
			Flags, Pad       uint32
		}{uint32(nameOffs[i]), uint32(len(it.rel)), off, it.size, it.flags, 0})
		off += pad16(it.size)
	}
	for _, it := range items {
		names.WriteString(it.rel)
		names.Write(make([]byte, pad16(uint64(len(it.rel)))-uint64(len(it.rel))))
	}
	table := append(desc.Bytes(), names.Bytes()...)
	dataSize := uint64(len(table))
	for _, it := range items {
		if it.flags&0xFF == pkgRaw {
			dataSize += pad16(it.size)
		}
	}
	header := func(cid, qa, kl []byte) []byte {
		var h bytes.Buffer
		binary.Write(&h, binary.BigEndian, []uint32{0x7F504B47, 1, 0xC0, 5, 0x80, uint32(n)})
		binary.Write(&h, binary.BigEndian, []uint64{dataSize + 0x1A0, 0x140, dataSize})
		h.Write(cid)
		h.Write(qa)
		h.Write(kl)
		return h.Bytes()
	}
	// QA digest : the files, the header (IDs zero), the table
	qa := sha1.New()
	for _, it := range items {
		if it.flags&0xFF != pkgRaw {
			continue
		}
		d, err := itemData(it)
		if err != nil {
			return 0, err
		}
		qa.Write(d)
	}
	qa.Write(header(make([]byte, 0x30), make([]byte, 16), make([]byte, 16)))
	qa.Write(table)
	qaDigest := qa.Sum(nil)[:16]
	cid := make([]byte, 0x30)
	copy(cid, contentID)
	klicensee := crypt(qaDigest, 0xFFFFFFFFFFFFFFFF, make([]byte, 16))
	head := header(cid, qaDigest, klicensee)
	hs := sha1.Sum(head)
	headSHA := hs[3:19]
	var meta bytes.Buffer
	binary.Write(&meta, binary.BigEndian, []uint32{1, 4, 3, 2, 4, 5, 3, 4, 0xE, 4, 8})
	binary.Write(&meta, binary.BigEndian, []uint16{0, 0})
	binary.Write(&meta, binary.BigEndian, []uint32{uint32(dataSize), 5, 4})
	binary.Write(&meta, binary.BigEndian, []uint16{0x1061, 0})
	ms := sha1.Sum(meta.Bytes())
	metaSHA := ms[3:19]
	padEnc := crypt(metaSHA, 0, make([]byte, 0x30))
	padEnc2 := crypt(headSHA, 0, padEnc)

	// (user 12-11) written as <name>.part, renamed when complete : Quit during it leaves no broken pkg
	part := out + ".part"
	f, err := os.Create(part)
	if err != nil {
		return 0, err
	}
	pkgPartMu.Lock()
	pkgPart = part
	pkgPartMu.Unlock()
	ok := false
	defer func() {
		f.Close()
		pkgPartMu.Lock()
		pkgPart = ""
		pkgPartMu.Unlock()
		if ok {
			os.Remove(out)
			if os.Rename(part, out) != nil {
				ok = false
			}
		}
		if !ok {
			os.Remove(part)
		}
	}()
	for _, b := range [][]byte{head, headSHA, padEnc2, meta.Bytes(), metaSHA, padEnc} {
		f.Write(b)
	}
	f.Write(crypt(qaDigest, 0, table))
	ctr := uint64(len(table) / 16)
	for _, it := range items {
		if it.flags&0xFF != pkgRaw {
			continue
		}
		d, err := itemData(it)
		if err != nil {
			return 0, err
		}
		d = append(d, make([]byte, pad16(uint64(len(d)))-uint64(len(d)))...)
		f.Write(crypt(qaDigest, ctr, d))
		ctr += uint64(len(d) / 16)
	}
	if _, err := f.Write(make([]byte, 0x60)); err != nil {
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	ok = true
	return dataSize + 0x1A0, nil
}

// the pkg being written (its .part), deleted by Quit
var (
	pkgPartMu sync.Mutex
	pkgPart   string
)

// ---------------------------------------------------------------- main

func findList() string {
	exe, _ := os.Executable()
	for _, p := range []string{filepath.Join(filepath.Dir(exe), "ManaGunZ_covers_list.txt"), "ManaGunZ_covers_list.txt"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

type options struct {
	all, no2d, no3d, check bool
	noTitles               bool // no ROM title screens (their big XMB pictures)
	clean                  bool // the downloaded pictures deleted once the pkg is made
	icons                  bool // the XMB icons (covers/xmbfit) of this pkg's covers made and put in it
	ps3                    string
	jobs                   int
}

// the covers pkg's name
const coversPkgName = "MGZModCovers.pkg"

type result struct {
	got2, got3, gotPic, notFound, noID int
	missing                            []string
	files                              []string // this run's covers, relative to coversDir (<ID>.JPG, 3D/<ID>.jpg)
	foundKeys                          []string // this run's covers found : "<kind>:<ID>" (remembered once in a pkg)
}

func (r result) print() {
	logf("\n%d 2D and %d 3D covers found, %d ROM title screens (XMB pictures), %d not found, %d games without a disc ID skipped.\n",
		r.got2, r.got3, r.gotPic, r.notFound, r.noID)
}

// the covers of the games without one (or all : -all), into coversDir : <ID>.JPG, 3D/<ID>.jpg
func downloadCovers(games []game, coversDir string, opt options) result {
	type job struct {
		g    game
		kind int // 2, 3, or 4 : a ROM's title screen (its big XMB picture)
	}
	var r result
	var work []job
	for _, g := range games {
		if !usableID(g.id) {
			r.noID++
			continue
		}
		if _, ok := size2D[g.system]; !ok && !isROM(g.system) {
			continue
		}
		if !opt.no2d && (opt.all || g.has2D != "yes") {
			work = append(work, job{g, 2})
		}
		if !opt.no3d && g.system == "PS3" && (opt.all || g.has3D != "yes") {
			work = append(work, job{g, 3})
		}
		if !opt.noTitles && isROM(g.system) && g.pic0 != "" && !strings.ContainsAny(g.pic0, "/\\") {
			work = append(work, job{g, 4})
		}
	}
	// (user 12-11 : "remember what covers were missing") the covers an earlier run found and packed : not looked for
	// again, whatever list is used (an old list still has them "missing") ; only the ones still missing are tried
	if !opt.all {
		prev := foundLoad()
		left, skipped := work[:0], 0
		for _, j := range work {
			if prev[foundKey(j.kind, j.g.id)] {
				skipped++
				continue
			}
			left = append(left, j)
		}
		if skipped > 0 {
			logf("%d covers found by an earlier run (already in a pkg) : not looked for again\n", skipped)
		}
		work = left
	}
	// (user 12-09 : the time left was far off) the ones already downloaded (a run before) taken out first : counted as
	// instant they made the speed look much faster than the real downloads ; the rest in a shuffled order : the list's
	// order put whole slow groups (ROM title screens : several sites tried each) at the end
	{
		left := work[:0]
		for _, j := range work {
			var rel string
			if j.kind == 4 {
				rel = "pic0/" + j.g.pic0
			} else if j.kind == 2 {
				rel = covSub(j.g.id) + "/" + j.g.id + ".JPG"
			} else {
				rel = "3D/" + j.g.id + ".jpg"
			}
			if st, err := os.Stat(filepath.Join(coversDir, filepath.FromSlash(rel))); err == nil && st.Size() > 0 {
				if j.kind == 4 {
					r.gotPic++
				} else if j.kind == 2 {
					r.got2++
				} else {
					r.got3++
				}
				r.files = append(r.files, rel)
				r.foundKeys = append(r.foundKeys, foundKey(j.kind, j.g.id))
				continue
			}
			left = append(left, j)
		}
		if n := len(work) - len(left); n > 0 {
			logf("%d covers already downloaded (a run before)\n", n)
		}
		work = left
		rnd := rand.New(rand.NewSource(1))
		rnd.Shuffle(len(work), func(a, b int) { work[a], work[b] = work[b], work[a] })
	}
	if len(work) == 0 {
		return r
	}
	logf("%d covers to look for ...\n", len(work))
	// one name for the whole step (two names, one per kind, restarted the time-left count at each change)
	stage := "Downloading covers"
	for _, j := range work {
		if j.kind == 4 {
			stage = "Downloading covers and title screens"
			break
		}
	}

	var mu sync.Mutex
	done := 0
	ch := make(chan job)
	var wg sync.WaitGroup
	for w := 0; w < opt.jobs; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range ch {
				var img image.Image
				var src, rel string
				if j.kind == 4 {
					rel = "pic0/" + j.g.pic0 // (ManaGunZ Mod moves covers/pic0/ into its XMB pictures' folder)
				} else if j.kind == 2 {
					rel = covSub(j.g.id) + "/" + j.g.id + ".JPG" // ManaGunZ : covers/c<hex>/<ID>.JPG (its sub-folder)
				} else {
					rel = "3D/" + j.g.id + ".jpg" // covers/3D/<ID>.jpg
				}
				path := filepath.Join(coversDir, filepath.FromSlash(rel))
				// already downloaded (a run before) : not again
				if st, err := os.Stat(path); err == nil && st.Size() > 0 {
					mu.Lock()
					done++
					setProgress(stage, done, len(work))
					if j.kind == 4 {
						r.gotPic++
					} else if j.kind == 2 {
						r.got2++
					} else {
						r.got3++
					}
					r.files = append(r.files, rel)
					r.foundKeys = append(r.foundKeys, foundKey(j.kind, j.g.id))
					if done%100 == 0 || done == len(work) {
						logf("[%d/%d] (already downloaded)\n", done, len(work))
					}
					mu.Unlock()
					continue
				}
				if j.kind == 4 {
					// its title screen (libretro's Named_Titles, its official name first), else its box
					img, src = findROMKinds(j.g, []string{"Named_Titles", "Named_Boxarts"})
					var pb []byte
					var err error
					if img != nil {
						pb, err = pic0Make(img)
					}
					mu.Lock()
					done++
					setProgress(stage, done, len(work))
					if img != nil && err == nil && os.MkdirAll(filepath.Dir(path), 0755) == nil && os.WriteFile(path, pb, 0644) == nil {
						r.gotPic++
						r.files = append(r.files, rel)
						r.foundKeys = append(r.foundKeys, foundKey(j.kind, j.g.id))
						logf("[%d/%d] title screen  %s  (%s)\n", done, len(work), j.g.title, src)
					} else {
						r.notFound++
						r.missing = append(r.missing, fmt.Sprintf("title\t%s\t%s", j.g.id, j.g.title))
						logf("[%d/%d] title screen not found : %s\n", done, len(work), j.g.title)
					}
					mu.Unlock()
					continue
				}
				if j.kind == 2 {
					img, src = find2D(j.g)
					if img != nil && isROM(j.g.system) {
						img = resizeFit(img, 256, 256)
					} else if img != nil {
						sz := size2D[j.g.system]
						img = resize(img, sz[0], sz[1])
					}
				} else {
					img, src = find3D(j.g.id)
					if img != nil {
						img = resize(img, 950, 520)
					}
				}
				mu.Lock()
				done++
				setProgress(stage, done, len(work))
				if img != nil && saveJPEG(img, path) == nil {
					if j.kind == 2 {
						r.got2++
					} else {
						r.got3++
					}
					r.files = append(r.files, rel)
					r.foundKeys = append(r.foundKeys, foundKey(j.kind, j.g.id))
					logf("[%d/%d] %dD  %s  (%s)\n", done, len(work), j.kind, j.g.title, src)
				} else {
					r.notFound++
					r.missing = append(r.missing, fmt.Sprintf("%dD\t%s\t%s", j.kind, j.g.id, j.g.title))
					logf("[%d/%d] %dD  not found : %s [%s]\n", done, len(work), j.kind, j.g.title, j.g.id)
				}
				mu.Unlock()
			}
		}()
	}
	for _, j := range work {
		ch <- j
	}
	close(ch)
	wg.Wait()
	crcNamesSave() // (the official names found : kept for the next runs)
	sort.Strings(r.missing)
	return r
}

var noWait *bool

// the window stays open until a key (Enter) : double-clicked, the result can be read
func pause() {
	if noWait != nil && *noWait {
		return
	}
	logp("\nPress Enter to close.")
	bufio.NewReader(os.Stdin).ReadString('\n')
}

func main() {
	// "scan" : the game scan (scan.go) ; started with nothing (a double-click) : the window (a page in the browser)
	if len(os.Args) > 1 && os.Args[1] == "scan" {
		scanMain(os.Args[2:])
		return
	}
	// "pictures" : the ROMs' XMB pictures made here and sent to the PS3 (pictures.go)
	if len(os.Args) > 1 && os.Args[1] == "pictures" {
		picturesMain(os.Args[2:])
		return
	}
	if len(os.Args) == 1 {
		runGUI()
		return
	}
	out := flag.String("o", coversPkgName, "the package to make")
	all := flag.Bool("all", false, "every game (also the ones ManaGunZ Mod says have a cover)")
	no2d := flag.Bool("no2d", false, "no 2D covers")
	no3d := flag.Bool("no3d", false, "no 3D covers (PS3)")
	jobs := flag.Int("j", 8, "downloads at the same time")
	ps3IP := flag.String("ps3", "", "the PS3's IP address (else it's looked for on the network)")
	usePkg := flag.Bool("pkg", false, "from a covers list file (ManaGunZ_covers_list.txt), no network")
	keep := flag.Bool("keep", false, "keep the downloaded pictures (<pkg name>/covers) after the pkg is made")
	noIcons := flag.Bool("noicons", false, "no XMB icons (covers/xmbfit) in the pkg")
	noWait = flag.Bool("nowait", false, "don't wait for Enter at the end")
	check := flag.Bool("check", false, "only read ManaGunZ Mod's list from the PS3 (nothing downloaded)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mgz_windows.exe / mgz_linux   (no options : the window)\n"+
			"<program> scan [drives] [-all]   (the games list for ManaGunZ Mod, on each drive)\n"+
			"<program> [-ps3 IP] [-o "+coversPkgName+"] [-all] [-no2d] [-no3d] [-keep]   (covers pkg, the list read from the PS3)\n"+
			"<program> -pkg [ManaGunZ_covers_list.txt] [-o "+coversPkgName+"] [-keep]   (covers pkg from a list file)\n\n")
		flag.PrintDefaults()
	}
	// options before or after the list's name (Go's flag package stops at the first non-option)
	var opts, pos []string
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			opts = append(opts, a)
			n := strings.TrimLeft(a, "-")
			if (n == "o" || n == "j" || n == "ps3") && i+1 < len(args) {
				opts = append(opts, args[i+1])
				i++
			}
		} else {
			pos = append(pos, a)
		}
	}
	flag.CommandLine.Parse(append(opts, pos...))
	opt := options{all: *all, no2d: *no2d, no3d: *no3d, jobs: *jobs, check: *check, clean: !*keep, icons: !*noIcons, ps3: *ps3IP}
	listPath := flag.Arg(0)

	logln("ManaGunZ Mod covers\n===================")
	// the list read from the PS3 over the network, unless a list file is given (-pkg, or its name)
	if !*usePkg && listPath == "" {
		tmp := filepath.Join(strings.TrimSuffix(*out, filepath.Ext(*out)), "ManaGunZ_covers_list.txt")
		if fetchCoversList(*ps3IP, tmp) {
			if opt.check {
				pause()
				return
			}
			listPath = tmp
		} else if listPath = findList(); listPath != "" {
			logln("\nUsing", listPath, "instead.")
		}
	}
	if listPath == "" {
		listPath = findList()
	}
	if listPath == "" {
		logln("ManaGunZ_covers_list.txt not found.\n\nOn the PS3 : ManaGunZ Mod > Settings > Download covers, then answer\n" +
			"\"Save a list of the missing covers for a PC ?\" : it's at the root of the USB drive. Put it next to this program, or give its path.")
		pause()
		os.Exit(1)
	}
	if err := pkgRun(listPath, *out, opt); err != nil {
		pause()
		os.Exit(1)
	}
	pause()
}

// several covers lists put together (lists from several PS3s, or saved at different times) : every game once (by its
// system and ID, its title when it has none), "yes" when one of them says so ; the first list's header
func mergeLists(paths []string, out string) error {
	var order []string
	rows := map[string][]string{}
	header := ""
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for i, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
			if i == 0 {
				if header == "" {
					header = l
				}
				continue
			}
			f := strings.Split(l, "\t")
			if len(f) < 5 {
				continue
			}
			k := f[1] + "\t" + strings.ToUpper(f[2])
			if f[2] == "" {
				k = f[1] + "\t" + f[0]
			}
			if old, ok := rows[k]; ok {
				if f[3] == "yes" {
					old[3] = "yes"
				}
				if f[4] == "yes" {
					old[4] = "yes"
				}
				continue
			}
			rows[k] = f
			order = append(order, k)
		}
	}
	var buf strings.Builder
	buf.WriteString(header + "\n")
	for _, k := range order {
		buf.WriteString(strings.Join(rows[k], "\t") + "\n")
	}
	logf("%d covers lists put together : %d games\n", len(paths), len(order))
	return os.WriteFile(out, []byte(buf.String()), 0644)
}

// ManaGunZ_covers_list.txt with has_2D / has_3D "yes" for each game whose cover is in coversDir (<ID>.JPG,
// 3D/<ID>.jpg) ; the rest of each line as it was. The header ends with "mgz_covers_pkg" : ManaGunZ reads it then.
func markPresent(listPath, coversDir string) ([]byte, int, error) {
	data, err := os.ReadFile(listPath)
	if err != nil {
		return nil, 0, err
	}
	have := map[string]bool{}
	// (the 2D covers : in the main folder and its c<hex> sub-folders)
	var walk2 func(dir string, top bool)
	walk2 = func(dir string, top bool) {
		ents, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if e.IsDir() {
				if top && len(e.Name()) >= 2 && e.Name()[0] == 'c' {
					walk2(filepath.Join(dir, e.Name()), false)
				}
				continue
			}
			if strings.EqualFold(filepath.Ext(e.Name()), ".jpg") {
				have["2:"+strings.ToUpper(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))] = true
			}
		}
	}
	walk2(coversDir, true)
	if ents, err := os.ReadDir(filepath.Join(coversDir, "3D")); err == nil {
		for _, e := range ents {
			if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".jpg") {
				have["3:"+strings.ToUpper(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))] = true
			}
		}
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n")
	n := 0
	for i, line := range lines {
		if i == 0 {
			if !strings.Contains(line, "mgz_covers_pkg") {
				lines[0] = line + "\tmgz_covers_pkg"
			}
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) < 5 || f[2] == "" {
			continue
		}
		id := strings.ToUpper(f[2])
		if f[3] != "yes" && have["2:"+id] {
			f[3] = "yes"
			n++
		}
		if f[4] != "yes" && f[1] == "PS3" && have["3:"+id] {
			f[4] = "yes"
			n++
		}
		lines[i] = strings.Join(f, "\t")
	}
	return []byte(strings.Join(lines, "\n")), n, nil
}

// the USB way : the covers of the list's games downloaded (kept in <pkg name>/covers, not again
// next time) and packed in a .pkg ; the pkg's path, or an error
func pkgRun(listPath, out string, opt options) error {
	games, err := readList(listPath)
	if err != nil {
		logln("Can't read", listPath, ":", err)
		return err
	}
	outDir := strings.TrimSuffix(out, filepath.Ext(out))
	coversDir := filepath.Join(outDir, "covers")
	logf("%d games in %s\nCovers folder : %s\n\n", len(games), listPath, coversDir)

	r := downloadCovers(games, coversDir, opt)
	if len(r.missing) > 0 {
		os.MkdirAll(outDir, 0755)
		os.WriteFile(filepath.Join(outDir, "not_found.txt"), []byte(strings.Join(r.missing, "\n")+"\n"), 0644)
	}
	r.print()
	if opt.icons {
		setProgress("Making the XMB icons", 0, 0)
		if n := makeIcons(games, coversDir); n > 0 {
			logf("%d XMB icons made (ManaGunZ Mod XMB folders : PS2 / PSP / PS3, covers/xmbfit) : the PS3 won't have to make them\n", n)
		}
	}
	if opt.icons {
		logln("\nThe XMB icons the PS3 hasn't got :")
		n := iconsFromList(listPath, coversDir, filepath.Join(outDir, "icons_work"), opt.jobs)
		if n < 0 {
			// (12-11 user : the PC makes them, never read over FTP) no icons list : every game with a cover
			n = iconsForCovered(games, coversDir, filepath.Join(outDir, "icons_work"), opt.jobs)
		}
		if n > 0 {
			logf("  %d icons made, in the pkg\n", n)
		}
	}

	if _, err := os.Stat(coversDir); err != nil {
		logln("No covers : no package made.")
		if opt.clean {
			os.RemoveAll(outDir)
		}
		return fmt.Errorf("no covers")
	}
	setProgress("Making the pkg", 0, 0)
	// the same list, its has_2D / has_3D "yes" for the covers there now : saved over the list (the next run doesn't
	// look for them again) and put in the pkg, so ManaGunZ knows them once it's installed (no "Scan all" needed)
	listData, nYes, lerr := markPresent(listPath, coversDir)
	if lerr == nil {
		if werr := os.WriteFile(listPath, listData, 0644); werr != nil {
			logln("Couldn't update", listPath, ":", werr, "(the pkg still has the new list)")
		} else {
			logf("%s updated : %d more covers marked \"yes\" (also in the pkg)\n", listPath, nYes)
		}
	}
	items, err := coverItems(coversDir)
	if err == nil && lerr == nil {
		items = append(items, pkgItem{rel: "USRDIR/setting", flags: pkgOverwrite | pkgDir},
			pkgItem{rel: "USRDIR/setting/covers_list.txt", data: listData, size: uint64(len(listData)), flags: pkgOverwrite | pkgRaw})
	}
	if err == nil {
		var size uint64
		size, err = writePkg(items, out)
		if err == nil {
			foundSave(r.foundKeys)
			pics := 0
			for _, it := range items {
				if it.src != "" {
					pics++
				}
			}
			logf("\n%s : %d covers, %.1f MB\n", out, pics, float64(size)/1048576)
			logln("\nOn the PS3 : Package Manager > Install Package Files (it lists the pkgs at a FAT32 USB drive's root\n" +
				"and in the PS3's /dev_hdd0/packages).\n" +
				"The covers go into ManaGunZ Mod's folder (/dev_hdd0/game/MANAGUNZM/USRDIR/covers ; ManaGunZ Mod itself\n" +
				"isn't changed), with the list saying which covers are there.\n\n" +
				"After installing it : start ManaGunZ Mod once (a message says what it did). In ManaGunZ Mod the covers show\n" +
				"straight away. On the XMB : ManaGunZ Mod XMB folders already built : it puts the new icons on them by itself,\n" +
				"quit ManaGunZ Mod to see them. Never built : Settings > XMB & webMAN > XMB games-list, then quit\n" +
				"ManaGunZ Mod (games added since : run XMB games-list again).")
		}
	}
	if err != nil {
		logln("Package not made :", err)
		return err
	}
	// the pictures are in the pkg now : their folder deleted (unless kept : a later run then doesn't download them again)
	if opt.clean {
		if e := os.RemoveAll(outDir); e != nil {
			logln("Couldn't delete the downloaded pictures :", e)
		} else {
			logln("\nThe downloaded pictures deleted (" + outDir + ") : only the pkg is left.")
		}
	}
	return nil
}
