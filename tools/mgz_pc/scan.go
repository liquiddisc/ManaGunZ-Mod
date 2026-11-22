// The games list for ManaGunZ Mod : reads the games on a PC's drives the way ManaGunZ's scan on the PS3 does, and
// leaves each drive's list once at its root (ManaGunZ_pc_scan_import.txt). ManaGunZ Mod takes it at launch into its
// folder (USRDIR/setting/pc_scan/<drive>.txt), deletes it from the drive and applies it : each game's console, ID
// and title come from the list instead of opening the game on the PS3 (the slow part : ~1 to 3 s a disc image on a
// USB drive there). A game not in the list, or changed since (its size), is read on the PS3 as before. The list's
// drive is found by its games (a few looked for on each drive), not by the USB port. No network.
//
// ManaGunZ (Settings > Put the ManaGunZ PC tool on drives) copies this program to the drives' roots.
//
//	mgz_linux scan            the drive it's on
//	mgz_linux scan D:\ E:\    those drives (their roots)
//	mgz_linux scan -all       every drive with game folders (Windows : C: to Z: ; Linux : /run/media, /media, /mnt)
//
// The rules follow ManaGunZ's code (MGZ/source/main.c) : the folders get_GAMELIST scans (read_scan_dir), the files
// maybe_game_file / is_iso keep, ISOtype_or_folder (the folder's console during a scan), get_ext (game folders),
// get_SectorSize / get_FileOffset / LoadFileFromISO (ISO9660, 2048 / 2352 / 2336 / 2448-byte sectors), GetParamSFO
// (its TITLE / TITLE_ID / DISC_ID, a key prefix match), Get_ID_from_CNF.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"io"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// read_scan_dir : webMAN's game folders, always there ; the user's own come from ManaGunZ_scan_dirs.txt (ManaGunZ
// puts its scan_dir.txt next to this program)
var stdDirs = []string{"PS3ISO", "PS2ISO", "PSXISO", "PSXGAMES", "PSPISO", "GAMES", "GAMEZ"}

type scanGame struct {
	rel   string // its path in the drive, as the PS3 sees it ("PSXISO/x.bin")
	size  int64  // 0 : a game folder
	kind  string // PS3ISO PS2ISO PS1ISO PSPISO PS3JB PS2JB PS1JB PSPJB ISO
	id    string
	title string
	pics  int // Have_GAMEPIC's result, -1 not known (the PS3's covers folders not seen)
	mame  int // an arcade zip : the core that runs it (mameCores), -1 none, -2 not checked
}

// ---------------------------------------------------------------- reading a disc image

// a disc image, maybe split (x.iso.0, x.iso.1 ... : ManaGunZ's is_splitted_iso ; x.66600, x.66601 ...)
type disc struct {
	parts []*os.File
	sizes []int64
}

func openDisc(path string) (*disc, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	st, _ := f.Stat()
	d := &disc{parts: []*os.File{f}, sizes: []int64{st.Size()}}
	low := strings.ToLower(path)
	base := ""
	format := ""
	if strings.HasSuffix(low, ".0") {
		base, format = path[:len(path)-1], "%s%d"
	} else if strings.HasSuffix(low, ".66600") {
		base, format = path[:len(path)-2], "%s%02d"
	}
	if base != "" {
		for i := 1; i < 100; i++ {
			g, err := os.Open(fmt.Sprintf(format, base, i))
			if err != nil {
				break
			}
			gs, _ := g.Stat()
			d.parts = append(d.parts, g)
			d.sizes = append(d.sizes, gs.Size())
		}
	}
	return d, nil
}

func (d *disc) close() {
	for _, f := range d.parts {
		f.Close()
	}
}

func (d *disc) size() int64 {
	var t int64
	for _, s := range d.sizes {
		t += s
	}
	return t
}

// n bytes at off (zeros past the end, as fread leaves the PS3's buffers)
func (d *disc) read(off int64, n int) []byte {
	b := make([]byte, n)
	got := 0
	for i, f := range d.parts {
		if got >= n {
			break
		}
		if off >= d.sizes[i] {
			off -= d.sizes[i]
			continue
		}
		k, _ := f.ReadAt(b[got:], off)
		got += k
		off = 0
	}
	return b
}

var cd001 = []byte{0x01, 0x43, 0x44, 0x30, 0x30, 0x31, 0x01, 0x00}

// get_SectorSize
func sectorSize(d *disc) (ss int64, jp int64, ok bool) {
	for _, s := range []int64{0x800, 0x930, 0x920, 0x990} {
		if bytes.Equal(d.read(s*0x10, 8), cd001) {
			return s, 0, true
		}
		if bytes.Equal(d.read(s*0x10+0x18, 8), cd001) {
			return s, 0x18, true
		}
	}
	return 0, 0, false
}

func be32(b []byte) uint32 { return binary.BigEndian.Uint32(b) }

// get_FileOffset : a file's offset and size in the disc image
func fileOffset(d *disc, path string) (int64, uint32, bool) {
	ss, jp, ok := sectorSize(d)
	if !ok {
		return 0, 0, false
	}
	dirLBA := be32(d.read(ss*0x10+0xA2+jp, 4))
	if dirLBA == 0 {
		return 0, 0, false
	}
	dirSize := be32(d.read(ss*0x10+0xAA+jp, 4))
	comps := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for ci, name := range comps {
		if name == "" {
			return 0, 0, false
		}
		k := len(name)
		var offset, dsize uint32
		nsect := (dirSize + 0x7FF) / 0x800
		if nsect < 1 {
			nsect = 1
		}
		if nsect > 16 {
			nsect = 16
		}
		for sn := uint32(0); sn < nsect && offset == 0; sn++ {
			sector := d.read(ss*int64(dirLBA+sn), int(ss))
			rec := sector[jp:]
			pos := 0
			for pos+0x21 < 0x800 {
				recLen := int(rec[pos])
				if recLen == 0 || recLen < 0x22 || pos+recLen > 0x800 {
					break
				}
				nameLen := int(rec[pos+0x20])
				if 0x21+nameLen <= recLen && k <= nameLen &&
					strings.EqualFold(string(rec[pos+0x21:pos+0x21+k]), name) &&
					(nameLen == k || rec[pos+0x21+k] == ';') {
					offset = be32(rec[pos+0x06:])
					dsize = be32(rec[pos+0x0E:])
					if offset == 0 {
						break
					}
					if ci == len(comps)-1 {
						return int64(offset)*ss + jp, dsize, true
					}
					break
				}
				pos += recLen
			}
		}
		if offset == 0 {
			return 0, 0, false
		}
		dirLBA, dirSize = offset, dsize
	}
	return 0, 0, false
}

// LoadFileFromISO
func loadFromISO(d *disc, name string) []byte {
	off, size, ok := fileOffset(d, name)
	if !ok || off == 0 || size == 0 {
		return nil
	}
	if off+int64(size) > d.size() {
		return nil // (never past the image's end)
	}
	isBin := bytes.Equal(d.read(off-0x14, 8), []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0x00})
	out := make([]byte, 0, size)
	pos := off
	for uint32(len(out)) < size {
		n := uint32(2048)
		if uint32(len(out))+n > size {
			n = size - uint32(len(out))
		}
		out = append(out, d.read(pos, int(n))...)
		pos += int64(n)
		if isBin {
			pos += 0x130
		}
	}
	return out
}

// GetParamSFO : a value from a PARAM.SFO (sfo at off in r) ; its key matched by prefix, as ManaGunZ does
func sfoValue(read func(off int64, n int) []byte, start int64, key string) (string, bool) {
	h := read(start, 20)
	if !bytes.Equal(h[0:4], []byte{0x00, 0x50, 0x53, 0x46}) {
		return "", false
	}
	keyStart := int64(binary.LittleEndian.Uint32(h[8:]))
	dataStart := int64(binary.LittleEndian.Uint32(h[12:]))
	n := int(binary.LittleEndian.Uint32(h[16:]))
	if n == 0 || n > 256 {
		return "", false
	}
	tab := read(start+20, n*16)
	for i := 0; i < n; i++ {
		e := tab[i*16:]
		kOff := int64(binary.LittleEndian.Uint16(e[0:]))
		typ := binary.LittleEndian.Uint16(e[2:])
		maxLen := binary.LittleEndian.Uint32(e[8:])
		dOff := int64(binary.LittleEndian.Uint32(e[12:]))
		k := read(start+keyStart+kOff, 64)
		if z := bytes.IndexByte(k, 0); z >= 0 {
			k = k[:z]
		}
		if !strings.HasPrefix(string(k), key) {
			continue
		}
		v := read(start+dataStart+dOff, 128)
		switch typ {
		case 0x004, 0x204:
			if maxLen > 127 {
				maxLen = 127
			}
			v = v[:maxLen]
			if z := bytes.IndexByte(v, 0); z >= 0 {
				v = v[:z]
			}
			return string(v), true
		case 0x404:
			return strconv.Itoa(int(int32(binary.LittleEndian.Uint32(v)))), true
		}
		return "", false
	}
	return "", false
}

func sfoFromISO(d *disc, sfoPath, key string) (string, bool) {
	off, size, ok := fileOffset(d, sfoPath)
	if !ok || off == 0 || size == 0 {
		return "", false
	}
	return sfoValue(d.read, off, key)
}

func sfoFromFile(path, key string) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	read := func(off int64, n int) []byte {
		out := make([]byte, n)
		if off < int64(len(b)) {
			copy(out, b[off:])
		}
		return out
	}
	return sfoValue(read, 0, key)
}

// Get_ID_from_CNF
func idFromCNF(mem []byte) string {
	s := string(mem)
	if z := strings.IndexByte(s, 0); z >= 0 {
		s = s[:z]
	}
	line := s
	if i := strings.Index(s, "BOOT"); i >= 0 {
		line = s[i:]
	}
	if i := strings.IndexAny(line, "\r\n"); i >= 0 {
		line = line[:i]
	}
	start := -1
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' || line[i] == ':' || line[i] == '/' {
			start = i + 1
		}
	}
	if start < 0 {
		return ""
	}
	n := 0
	for start+n < len(line) && line[start+n] != ';' && line[start+n] != ' ' && line[start+n] != '\t' && n < 19 {
		n++
	}
	return line[start : start+n]
}

// ---------------------------------------------------------------- what a game is

// iso_folder_type : the console of the folder an ISO is in (any depth)
func folderKind(rel string) string {
	up := strings.ToUpper("/" + rel)
	for i, t := range []string{"/PS3ISO/", "/PS2ISO/", "/PSXISO/", "/PSPISO/"} {
		if strings.Contains(up, t) {
			return []string{"PS3ISO", "PS2ISO", "PS1ISO", "PSPISO"}[i]
		}
	}
	if strings.Contains(up, "/PSXGAMES/") {
		return "PS1ISO"
	}
	return ""
}

// ISOtype : the disc image read
func isoType(d *disc) string {
	ss, jp, ok := sectorSize(d)
	if !ok {
		return "ISO"
	}
	m := d.read(ss*0x10+jp, 0x40)
	if string(m[0x28:0x31]) == "PS3VOLUME" {
		return "PS3ISO"
	}
	if string(m[0x8:0x10]) == "PSP GAME" {
		return "PSPISO"
	}
	if cnf := loadFromISO(d, "SYSTEM.CNF"); cnf != nil {
		s := string(cnf)
		if strings.Contains(s, "BOOT2") {
			return "PS2ISO"
		}
		if strings.Contains(s, "BOOT") {
			return "PS1ISO"
		}
		return "ISO"
	}
	if loadFromISO(d, "/PS3_GAME/PARAM.SFO") != nil {
		return "PS3ISO"
	}
	if loadFromISO(d, "/PSP_GAME/PARAM.SFO") != nil {
		return "PSPISO"
	}
	return "ISO"
}

func isFile(p string) bool { st, err := os.Stat(p); return err == nil && st.Mode().IsRegular() }

// get_ext for a folder : a game folder's console, "" a plain folder
func folderGame(abs string) string {
	if isFile(filepath.Join(abs, "PS3_GAME", "PARAM.SFO")) {
		return "PS3JB"
	}
	if isFile(filepath.Join(abs, "PSP_GAME", "PARAM.SFO")) {
		return "PSPJB"
	}
	if f, err := os.Open(filepath.Join(abs, "SYSTEM.CNF")); err == nil {
		defer f.Close()
		line, _ := bufio.NewReader(f).ReadString('\n')
		if len(line) > 127 {
			line = line[:127]
		}
		if strings.Contains(line, " =") {
			if i := strings.IndexAny(line, " ="); i >= 0 {
				line = line[:i]
			}
		}
		if line == "BOOT2" {
			return "PS2JB"
		}
		if line == "BOOT" {
			return "PS1JB"
		}
	}
	return ""
}

// maybe_game_file + is_iso
func maybeGame(name string) bool {
	low := strings.ToLower(name)
	for _, e := range []string{".iso", ".bin", ".mdf", ".img", ".iso.0", ".66600"} {
		if len(low) > len(e) && strings.HasSuffix(low, e) {
			return true
		}
	}
	return false
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return ' '
		}
		return r
	}, s)
}

// a disc image's console, ID and title ; as add_GAMELIST_as : the title only from PARAM.SFO (PS3 / PSP), else ""
// (ManaGunZ then uses the file name, as it does)
func readISO(abs, rel string, size int64) scanGame {
	g := scanGame{rel: rel, size: size}
	g.kind = folderKind(rel)
	d, err := openDisc(abs)
	if err != nil {
		if g.kind == "" {
			g.kind = "ISO"
		}
		return g
	}
	defer d.close()
	if g.kind == "" {
		g.kind = isoType(d)
	}
	switch g.kind {
	case "PS3ISO":
		g.title, _ = sfoFromISO(d, "/PS3_GAME/PARAM.SFO", "TITLE")
		g.id, _ = sfoFromISO(d, "/PS3_GAME/PARAM.SFO", "TITLE_ID")
	case "PSPISO":
		g.title, _ = sfoFromISO(d, "/PSP_GAME/PARAM.SFO", "TITLE")
		g.id, _ = sfoFromISO(d, "/PSP_GAME/PARAM.SFO", "DISC_ID")
	case "PS2ISO", "PS1ISO":
		if cnf := loadFromISO(d, "SYSTEM.CNF"); cnf != nil {
			g.id = idFromCNF(cnf)
		}
	}
	if len(g.id) > 19 {
		g.id = g.id[:19]
	}
	g.title, g.id = clean(g.title), clean(g.id)
	return g
}

func readFolder(abs, rel, kind string) scanGame {
	g := scanGame{rel: rel, kind: kind}
	switch kind {
	case "PS3JB":
		g.title, _ = sfoFromFile(filepath.Join(abs, "PS3_GAME", "PARAM.SFO"), "TITLE")
		g.id, _ = sfoFromFile(filepath.Join(abs, "PS3_GAME", "PARAM.SFO"), "TITLE_ID")
	case "PS2JB", "PS1JB":
		if b, err := os.ReadFile(filepath.Join(abs, "SYSTEM.CNF")); err == nil {
			g.id = idFromCNF(b)
		}
	case "PSPJB":
		// (ManaGunZ lists a PSP game folder as a PS2 one : no title, no ID read ; the same here)
	}
	if len(g.id) > 19 {
		g.id = g.id[:19]
	}
	g.title, g.id = clean(g.title), clean(g.id)
	return g
}

// ---------------------------------------------------------------- a drive

type scanner struct {
	cache  map[string]scanGame // the drive's last list (rel : the game), its unchanged games not read again
	reused int
	fpTodo []fpJob // the ROMs whose fingerprints are read (not in the last list)
	listed int     // the ROM files listed so far (the window shows it)
	total  int // the games to read (counted first, from the folders' names only : the window's progress bar)
	games  []scanGame
	done   int
	start  time.Time
	lastAt time.Time
}

func (s *scanner) progress(rel string) {
	s.done++
	if time.Since(s.lastAt) > time.Second {
		s.lastAt = time.Now()
		r := rel
		if len(r) > 70 {
			r = r[:70]
		}
		if guiMode {
			setProgress("Reading the games : "+r, s.done, s.total)
		} else {
			fmt.Printf("\r  %d games read (%s)  %-70s", s.done, time.Since(s.start).Round(time.Second), r)
		}
	}
}

// the window closed while the games list was made (Leave) : everything stops, what's read is kept (the cache)
var stopReq int32

func stopping() bool { return atomic.LoadInt32(&stopReq) == 1 }

// get_GAMELIST : a folder's games, its sub-folders gone through
func (s *scanner) walk(abs, rel string) {
	ents, err := os.ReadDir(abs)
	if err != nil {
		return
	}
	for _, e := range ents {
		if stopping() {
			return
		}
		name := e.Name()
		a := filepath.Join(abs, name)
		r := rel + "/" + name
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			st, err := os.Stat(a)
			if err != nil {
				continue
			}
			isDir = st.IsDir()
		}
		if isDir {
			if k := folderGame(a); k != "" {
				s.games = append(s.games, readFolder(a, r, k))
				s.progress(r)
			} else {
				s.walk(a, r)
			}
			continue
		}
		if !maybeGame(name) {
			continue
		}
		low := strings.ToLower(name)
		// is_iso (by GetExtension) : .iso .bin .mdf .img, and the split parts' first (.iso.0 / .66600)
		ok := false
		for _, x := range []string{".iso", ".bin", ".mdf", ".img"} {
			if strings.HasSuffix(low, x) || strings.HasSuffix(low, x+".0") || strings.HasSuffix(low, x+".66600") {
				ok = true
			}
		}
		if !ok {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if c, ok := s.cache[r]; ok && c.size == info.Size() && c.kind != "ROM" { // (the same name and size : unchanged)
			c.pics = -1
			s.games = append(s.games, c)
			s.reused++
			s.progress(r)
			continue
		}
		s.games = append(s.games, readISO(a, r, info.Size()))
		s.progress(r)
	}
}

// the folders at a drive's root ManaGunZ scans (case doesn't matter on the drive ; written as ManaGunZ names them)
func scanDirs(root string) []string {
	dirs := append([]string{}, stdDirs...)
	if b, err := os.ReadFile(filepath.Join(root, "ManaGunZ_scan_dirs.txt")); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			l = strings.TrimSpace(l)
			if l == "" || strings.HasPrefix(strings.ToUpper(l), "ROMS") {
				continue
			}
			known := false
			for _, d := range dirs {
				if strings.EqualFold(d, l) {
					known = true
				}
			}
			if !known {
				dirs = append(dirs, l)
			}
		}
	}
	return dirs
}

// the real folder for a ManaGunZ folder name (FAT32 / NTFS on Linux : the case can differ)
func findDir(root, name string) string {
	p := filepath.Join(root, filepath.FromSlash(name))
	if st, err := os.Stat(p); err == nil && st.IsDir() {
		return p
	}
	if strings.Contains(name, "/") {
		return ""
	}
	ents, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	for _, e := range ents {
		if e.IsDir() && strings.EqualFold(e.Name(), name) {
			return filepath.Join(root, e.Name())
		}
	}
	return ""
}

func hasGameDirs(root string) bool {
	for _, d := range scanDirs(root) {
		if findDir(root, d) != "" {
			return true
		}
	}
	return false
}

// the games walk() will find, by the names only (nothing read in them) : for the progress bar
func countGames(abs string) int {
	ents, err := os.ReadDir(abs)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range ents {
		name := e.Name()
		a := filepath.Join(abs, name)
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			st, err := os.Stat(a)
			if err != nil {
				continue
			}
			isDir = st.IsDir()
		}
		if isDir {
			if folderGame(a) != "" {
				n++
			} else {
				n += countGames(a)
			}
			continue
		}
		if !maybeGame(name) {
			continue
		}
		low := strings.ToLower(name)
		for _, x := range []string{".iso", ".bin", ".mdf", ".img"} {
			if strings.HasSuffix(low, x) || strings.HasSuffix(low, x+".0") || strings.HasSuffix(low, x+".66600") {
				n++
				break
			}
		}
	}
	return n
}

// ManaGunZ's get_ROMS : depth 0 is ROMS (its folders are the systems, BIOS / system left out, its own files not games),
// folders down to depth 7 ; every file there listed ("ROM"), the PS3 keeps the games among them
const romsMaxDepth = 7

// a ROM's fingerprint : "H" and the FNV-1a of its first 4 KB (ManaGunZ Mod's rom_fp, the same) ; "" : unreadable
func romFingerprint(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	b := make([]byte, 4096)
	n, _ := io.ReadFull(f, b)
	if n <= 0 {
		return ""
	}
	h := uint32(2166136261)
	for _, c := range b[:n] {
		h ^= uint32(c)
		h *= 16777619
	}
	return fmt.Sprintf("H%08X", h)
}

type fpJob struct {
	i    int    // the game (s.games)
	path string // its file
}

// romReaders : the ROMs' fingerprints read 4 at a time (a hard drive puts the requests in a better order : on a USB hard
// drive, about 2 to 3 times faster than one at a time ; more than 8 fight over its head)
const romReaders = 4

func (s *scanner) romFingerprints() {
	n := len(s.fpTodo)
	if n == 0 {
		return
	}
	jobs := make(chan fpJob)
	var done int64
	var wg sync.WaitGroup
	for w := 0; w < romReaders; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if !stopping() {
					s.games[j.i].id = romFingerprint(j.path)
				}
				atomic.AddInt64(&done, 1)
			}
		}()
	}
	stop := make(chan bool)
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				d := int(atomic.LoadInt64(&done))
				if guiMode {
					setProgress(fmt.Sprintf("Reading the ROMs : %d / %d files", d, n), d, n)
				} else {
					fmt.Printf("\r  %d / %d ROM files read (%s)", d, n, time.Since(s.start).Round(time.Second))
				}
			}
		}
	}()
	for _, j := range s.fpTodo {
		if stopping() {
			break
		}
		jobs <- j
	}
	close(jobs)
	wg.Wait()
	close(stop)
	if !stopping() {
		logf("  %d ROM files read (their fingerprints), %d unchanged since the last list\n", n, s.reused)
	}
	s.fpTodo = nil
}

// romsAsBefore : the window's tick box / -romsasbefore : the ROM files taken from the drive's last list as they are
// (not listed again : no added / removed ROM looked for)
var romsAsBefore = false

func (s *scanner) romsFromCache(top string) int {
	n := 0
	for rel, c := range s.cache {
		if c.kind != "ROM" || !strings.HasPrefix(rel, top+"/") {
			continue
		}
		s.games = append(s.games, scanGame{rel: rel, size: c.size, kind: "ROM", id: c.id, pics: -1, mame: -2})
		n++
	}
	s.reused += n
	return n
}

func (s *scanner) walkROMs(abs, rel string, depth int) {
	ents, err := os.ReadDir(abs)
	if err != nil {
		return
	}
	for _, e := range ents {
		if stopping() {
			return
		}
		name := e.Name()
		if e.IsDir() {
			if depth == 0 && (strings.EqualFold(name, "BIOS") || strings.EqualFold(name, "system")) {
				continue
			}
			if depth < romsMaxDepth {
				s.walkROMs(filepath.Join(abs, name), rel+"/"+name, depth+1)
			}
			continue
		}
		if depth == 0 || !e.Type().IsRegular() {
			continue
		}
		// its size and fingerprint (its first 4 KB) : ManaGunZ Mod's XMB ROM disc finds the ROM by them
		g := scanGame{rel: rel + "/" + name, kind: "ROM", pics: -1, mame: -2}
		if info, err := e.Info(); err == nil {
			g.size = info.Size()
		}
		if c, ok := s.cache[g.rel]; ok && c.kind == "ROM" && c.size == g.size && strings.HasPrefix(c.id, "H") {
			g.id = c.id
			s.reused++
		} else {
			s.fpTodo = append(s.fpTodo, fpJob{len(s.games), filepath.Join(abs, name)}) // (read after : romFingerprints)
		}
		s.games = append(s.games, g)
		s.listed++
		if time.Since(s.lastAt) > time.Second {
			s.lastAt = time.Now()
			if guiMode {
				setProgress(fmt.Sprintf("Listing the files in the ROMS folders : %d files", s.listed), 0, 0)
			} else {
				fmt.Printf("\r  %d ROM files listed (%s)", s.listed, time.Since(s.start).Round(time.Second))
			}
		}
	}
}

// a drive's list (its file name in ManaGunZ's pc_scan folder, its contents)
func scanDrive(root string) (string, []byte) {
	logf("\n%s\n", root)
	label, size := driveInfo(root)
	// its name : the drive's label and size (a drive scanned again replaces its old list)
	name := strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`\/:*?"<>| `, r) || r > 0x7E {
			return '_'
		}
		return r
	}, label)
	if name == "" {
		name = "drive"
	}
	name = fmt.Sprintf("%s_%dGB.txt", name, size/1000000000)
	s := &scanner{start: time.Now()}
	if useCache {
		s.cache = loadCache(name)
		if len(s.cache) > 0 {
			logf("  the last list of this drive : %d games (the ones not changed since aren't read again)\n", len(s.cache))
		}
	}
	if guiMode {
		setProgress("Counting the games on "+root, 0, 0)
		for _, d := range scanDirs(root) {
			if abs := findDir(root, d); abs != "" {
				s.total += countGames(abs)
			}
		}
		setProgress("Reading the games on "+root, 0, s.total)
	}
	for _, d := range scanDirs(root) {
		abs := findDir(root, d)
		if abs == "" {
			continue
		}
		if guiMode {
			logf("  %s ...\n", d)
		} else {
			fmt.Printf("\r  %-100s\r  %s ...\n", "", d)
		}
		s.walk(abs, d)
	}
	// the ROMs (ManaGunZ lists them on the internal drive and FAT32 drives only : RetroArch can't read NTFS / exFAT) :
	// every file in their folders, ManaGunZ Mod sorts out which are games (its file types, tracks, BIOS) with the names
	if driveFS(root) == "FAT32" {
		for _, r := range []string{"ROMS", "ROMS_1", "ROMS_2", "ROMS_3", "ROMS_4"} {
			abs := findDir(root, r)
			if abs == "" {
				continue
			}
			if guiMode {
				logf("  %s ...\n", r)
				setProgress("Listing the files in "+r, 0, 0)
			} else {
				fmt.Printf("\r  %-100s\r  %s ...\n", "", r)
			}
			n0 := len(s.games)
			if romsAsBefore && s.cache != nil && s.romsFromCache(r) > 0 {
				logf("  %s : %d files (from the last list, not listed again)\n", r, len(s.games)-n0)
				continue
			}
			s.walkROMs(abs, r, 0)
			logf("  %s : %d files\n", r, len(s.games)-n0)
		}
		s.romFingerprints()
		s.mameCheck(root)
	}
	if !guiMode {
		fmt.Printf("\r  %-110s\r", "")
	}
	sort.Slice(s.games, func(i, j int) bool { return s.games[i].rel < s.games[j].rel })
	if s.reused > 0 {
		logf("  %d games unchanged since the last list (not read again)\n", s.reused)
	}
	var buf bytes.Buffer
	picsKnown, pics2D, pics3D, picsNone := 0, 0, 0, 0
	fmt.Fprintf(&buf, "MGZ_PC_SCAN 1\t%s\t%d games\t%s\t%s\n", time.Now().Format("2006-01-02 15:04:05"), len(s.games), label, name)
	counts := map[string]int{}
	for _, g := range s.games {
		pics := ""
		if g.kind == "ROM" {
			// (7th : an arcade zip's core, "M<n>", ManaGunZ Mod's MAME_CORES order ; "M-1" : none)
			mm := ""
			if g.mame > -2 {
				mm = fmt.Sprintf("M%d", g.mame)
			}
			fmt.Fprintf(&buf, "%s\t%d\tROM\t%s\t\t\t%s\n", g.rel, g.size, g.id, mm)
			counts[g.kind]++
			continue
		}
		if p := havePics(root, g); p >= 0 {
			pics = strconv.Itoa(p)
			picsKnown++
			if p&pic2D != 0 {
				pics2D++
			}
			if p&pic3D != 0 {
				pics3D++
			}
			if p&(pic2D|pic3D) == 0 {
				picsNone++
			}
		}
		fmt.Fprintf(&buf, "%s\t%d\t%s\t%s\t%s\t%s\n", g.rel, g.size, g.kind, g.id, g.title, pics)
		counts[g.kind]++
	}
	keys := []string{}
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := []string{}
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, counts[k]))
	}
	if n := counts["ROM"]; n > 0 {
		logf("  %d games and %d ROM files in %s (%s)\n", len(s.games)-n, n, time.Since(s.start).Round(time.Second), strings.Join(parts, ", "))
	} else {
		logf("  %d games in %s (%s)\n", len(s.games), time.Since(s.start).Round(time.Second), strings.Join(parts, ", "))
	}
	if picsKnown > 0 {
		logf("  covers : %d with a 2D cover, %d with a 3D one, %d with neither (ManaGunZ won't check these games' covers again)\n", pics2D, pics3D, picsNone)
	} else {
		logln("  covers : ManaGunZ Mod checks them itself")
	}
	if !stopping() {
		saveCache(name, buf.Bytes())
	} else {
		// stopped : what's read now, and the last list's games not reached (else the next run read them all again)
		var cb bytes.Buffer
		seen := map[string]bool{}
		fmt.Fprintf(&cb, "MGZ_PC_SCAN 1\t%s\tcache\t%s\t%s\n", time.Now().Format("2006-01-02 15:04:05"), label, name)
		line := func(g scanGame) {
			fmt.Fprintf(&cb, "%s\t%d\t%s\t%s\t%s\t\n", g.rel, g.size, g.kind, g.id, g.title)
			seen[g.rel] = true
		}
		for _, g := range s.games {
			if g.kind == "ROM" && g.id == "" { // (not read yet)
				continue
			}
			line(g)
		}
		// (the last list's, read now when the box was off : the stop never loses what an earlier run saved)
		old := s.cache
		if old == nil {
			old = loadCache(name)
		}
		for rel, c := range old {
			if !seen[rel] {
				line(c)
			}
		}
		saveCache(name, cb.Bytes())
	}
	if stopping() {
		logf("  Stopped : the %d games read so far are kept for the next run (nothing put on the drive)\n", len(s.games))
		return name, nil
	}
	return name, buf.Bytes()
}

// -fresh / the window's tick box off : every game read again
var useCache = true

// the drives' last lists, kept on the PC (the user's cache folder : mgz_pc/lists)
func cacheFile(name string) string {
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "mgz_pc", "lists", name)
}

func loadCache(name string) map[string]scanGame {
	p := cacheFile(name)
	if p == "" {
		return nil
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	out := map[string]scanGame{}
	for i, l := range strings.Split(string(b), "\n") {
		f := strings.Split(strings.TrimRight(l, "\r"), "\t")
		if i == 0 || len(f) < 5 || (f[2] == "ROM" && !strings.HasPrefix(f[3], "H")) {
			continue
		}
		sz, _ := strconv.ParseInt(f[1], 10, 64)
		if sz <= 0 {
			continue
		}
		out[f[0]] = scanGame{rel: f[0], size: sz, kind: f[2], id: f[3], title: f[4], pics: -1}
	}
	return out
}

func saveCache(name string, data []byte) {
	p := cacheFile(name)
	if p == "" {
		return
	}
	os.MkdirAll(filepath.Dir(p), 0755)
	os.WriteFile(p, data, 0644)
}

// ---------------------------------------------------------------- which drives

// the root of the drive this program is on
func ownRoot() string {
	exe, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return mountRoot(wd)
	}
	exe, _ = filepath.EvalSymlinks(exe)
	return mountRoot(filepath.Dir(exe))
}

func allRoots() []string {
	var out []string
	if runtime.GOOS == "windows" {
		for c := 'C'; c <= 'Z'; c++ {
			r := string(c) + `:\`
			if st, err := os.Stat(r); err == nil && st.IsDir() && hasGameDirs(r) {
				out = append(out, r)
			}
		}
		return out
	}
	user := os.Getenv("USER")
	for _, pat := range []string{"/run/media/" + user + "/*", "/run/media/*/*", "/media/" + user + "/*", "/media/*", "/mnt/*"} {
		m, _ := filepath.Glob(pat)
		for _, r := range m {
			if st, err := os.Stat(r); err == nil && st.IsDir() && hasGameDirs(r) {
				dup := false
				for _, o := range out {
					if o == r {
						dup = true
					}
				}
				if !dup {
					out = append(out, r)
				}
			}
		}
	}
	return out
}

// -covers : the PS3's covers folders' names saved before (covers_2d.txt, covers_3d.txt) : each game's covers
// given with it (else ManaGunZ Mod checks them itself, as it always did)
var coversDir string

// the one-time list on a drive's root (ManaGunZ Mod moves it into its folder, then deletes it)
const importName = "ManaGunZ_pc_scan_import.txt"

func scanMain(args []string) {
	logln("ManaGunZ PC tool : the games list for ManaGunZ Mod")
	var roots []string
	all := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "-all", "--all":
			all = true
		case "-nonet": // (the scan never uses the network now : kept so old commands still work)
		case "-romsasbefore":
			romsAsBefore = true
			continue
		case "-mamemove":
			moveMame = true
			continue
		case "-fresh":
			useCache = false
		case "-covers":
			if i+1 < len(args) {
				coversDir = args[i+1]
				i++
			}
		case "-h", "-help", "--help":
			logln("<program> scan [drive roots...] [-all] [-fresh] : puts each drive's games list on it for ManaGunZ Mod\n" +
				"  -fresh : every game read again (else the ones unchanged since the last list are taken from it)")
			return
		default:
			roots = append(roots, a)
		}
	}
	if all {
		roots = append(roots, allRoots()...)
	}
	if len(roots) == 0 {
		roots = []string{ownRoot()}
	}
	if scanRun(roots) > 0 {
		os.Exit(1)
	}
}

// the drives' games read, each drive's list put once at its root ; how many things failed
func scanRun(roots []string) int {
	hddPics = nil
	steps, n := 2, 0
	if coversDir != "" {
		steps = 3
	}
	step := func(what string) {
		n++
		logf("\n==== Step %d/%d : %s\n", n, steps, what)
		if guiMode {
			setProgress(fmt.Sprintf("Step %d/%d : %s", n, steps, what), 0, 0)
		}
	}
	if coversDir != "" {
		step("the covers : from the lists saved in " + coversDir)
		hddPics = savedCovers(coversDir)
		hddMGZ = "MANAGUNZ0"
	}
	step(fmt.Sprintf("reading the games on %d drive(s)", len(roots)))
	type list struct {
		name, root string
		data       []byte
	}
	var lists []list
	for _, r := range roots {
		if !hasGameDirs(r) {
			logf("\n%s : no game folders (PS3ISO, PS2ISO, PSXISO, PSPISO, GAMES...) at its root, left alone\n", r)
			continue
		}
		if guiMode {
			setProgress(fmt.Sprintf("Step %d/%d : reading the games on %s", n, steps, r), 0, 0)
		}
		nm, d := scanDrive(r)
		if stopping() {
			logln("\nStopped (the window was closed) : no list put on the drives. The next run starts where this one stopped.")
			return 1
		}
		lists = append(lists, list{nm, r, d})
	}
	step("putting the list on each drive for ManaGunZ Mod")
	if len(lists) == 0 {
		logln("\nNo games found : no list made.")
		return 1
	}
	failed := 0
	for _, l := range lists {
		p := filepath.Join(l.root, importName)
		if err := os.WriteFile(p, l.data, 0644); err != nil {
			logf("  %s : not written (%v)\n", p, err)
			failed++
		} else {
			logf("  %s : written\n", p)
		}
	}
	if failed < len(lists) {
		logln("\nDone. Connect the drive(s) to the PS3 and start ManaGunZ Mod : it applies the list when it starts\n" +
			"(no slow scan of these games on the PS3), keeps it in its own folder and deletes the file from the drive.")
	}
	return failed
}

// ---------------------------------------------------------------- the window's drive list

type driveEntry struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Size  string `json:"size"`
	Games bool   `json:"games"` // game folders at its root
	Own   bool   `json:"own"`   // this program is on it
}

// the PC's drives (Windows C: to Z: ; Linux : the mounted ones under /run/media, /media, /mnt), the game ones first
func pcDrives() []driveEntry {
	own := ownRoot()
	var roots []string
	if runtime.GOOS == "windows" {
		for c := 'C'; c <= 'Z'; c++ {
			r := string(c) + `:\`
			if st, err := os.Stat(r); err == nil && st.IsDir() {
				roots = append(roots, r)
			}
		}
	} else {
		if b, err := os.ReadFile("/proc/self/mounts"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				p := strings.Fields(l)
				if len(p) < 2 {
					continue
				}
				m := unescapeMount(p[1])
				if strings.HasPrefix(m, "/run/media/") || strings.HasPrefix(m, "/media/") || strings.HasPrefix(m, "/mnt/") {
					roots = append(roots, m)
				}
			}
		}
		found := false
		for _, r := range roots {
			if r == own {
				found = true
			}
		}
		if !found && own != "/" {
			roots = append(roots, own)
		}
	}
	var out []driveEntry
	for _, r := range roots {
		label, size := driveInfo(r)
		out = append(out, driveEntry{Path: r, Label: label, Size: fmt.Sprintf("%.0f GB", float64(size)/1e9), Games: hasGameDirs(r), Own: r == own})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Games && !out[j].Games })
	return out
}

// ---------------------------------------------------------------- the covers (Have_GAMEPIC)

var hddPics map[string]bool // the covers on the PS3's internal drive (nil : not seen)
var hddMGZ string           // ManaGunZ's folder there

const (
	picICON0   = 1
	pic2D      = 2
	pic3D      = 4
	picUnknown = 16
)

// Get_PICType : what a picture is, by its size
func picType(w, h int) int {
	switch {
	case w == 320 && h == 176:
		return picICON0
	case w == 250 && h == 250, w == 450 && h == 450, w == 250 && h == 350, w == 260 && h == 300, w == 200 && h == 340:
		return pic2D
	case w == 600 && h == 450, w == 850 && h == 570, w == 950 && h == 520, w == 800 && h == 640:
		return pic3D
	}
	if w <= h {
		return pic2D
	}
	r := float64(w) / float64(h)
	if d := r - 320.0/176.0; d < 0.02 && d > -0.02 {
		return picICON0
	}
	return pic3D
}

// Get_PIC : a picture's kind (not a PNG / JPEG : unknown)
func picKind(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return picUnknown
	}
	defer f.Close()
	c, _, err := image.DecodeConfig(f)
	if err != nil {
		return picUnknown
	}
	return picType(c.Width, c.Height)
}

// Have_GAMEPIC for a game, -1 when the PS3's covers folders weren't seen
func havePics(root string, g scanGame) int {
	if hddPics == nil {
		return -1
	}
	id := g.id
	if id == "" {
		id = "MGZ_ERROR.404"
	}
	ret := 0
	if g.kind == "PS3ISO" || g.kind == "PS3JB" || g.kind == "PSPISO" { // (a PSP folder is a PS2 one to ManaGunZ)
		ret |= picICON0
	}
	exts := []string{".jpg", ".JPG", ".png", ".PNG"}
	t := ""
	if g.kind == "PS1ISO" || g.kind == "PS1JB" {
		t = "_FRONT"
	}
	m := "/dev_hdd0/game/" + hddMGZ + "/USRDIR/"
	for _, e := range exts {
		if hddPics[m+"covers/3D/"+id+t+e] {
			ret |= pic3D
			break
		}
	}
	dirs := []string{m + "covers/", "/dev_hdd0/tmp/covers/", "/dev_hdd0/game/BLES80608/USRDIR/covers/"}
	found := false
	for _, d := range dirs {
		for _, e := range exts {
			if hddPics[d+id+e] {
				found = true
			}
		}
	}
	if !found && g.kind != "PS3ISO" && g.kind != "PS3JB" {
		for _, e := range exts {
			if hddPics["/dev_hdd0/game/BLES80608/USRDIR/covers_retro/psx/"+id+"_COV"+e] {
				found = true
			}
		}
	}
	if found {
		ret |= pic2D
	}
	// a picture next to the game (its name, its last 4 characters off)
	if len(g.rel) > 4 {
		base := filepath.Join(root, filepath.FromSlash(g.rel[:len(g.rel)-4]))
		for _, e := range exts {
			if isFile(base + e) {
				ret |= picKind(base + e)
				break
			}
		}
	}
	return ret
}

// -covers : the names in ManaGunZ's covers/ and covers/3D/ (curl --list-only), read before the PS3 was turned off
func savedCovers(dir string) map[string]bool {
	m := "/dev_hdd0/game/MANAGUNZ0/USRDIR/"
	all := map[string]bool{}
	for _, x := range [][2]string{{"covers_2d.txt", m + "covers/"}, {"covers_3d.txt", m + "covers/3D/"}} {
		b, err := os.ReadFile(filepath.Join(dir, x[0]))
		if err != nil {
			logf("  %s : not read (%v)\n", x[0], err)
			continue
		}
		n := 0
		for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r", ""), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				all[x[1]+l] = true
				n++
			}
		}
		logf("  %s : %d covers\n", x[0], n)
	}
	if len(all) == 0 {
		return nil
	}
	return all
}
