package main

// The arcade zips checked against the four cores ManaGunZ Mod starts them with (MAME 2003-Plus, FBNeo, MAME 2003,
// MAME 2000) : each core's DAT made small (mame/<core>.idx, the same as ManaGunZ's USRDIR/sys/mame : a line per set
// "name \t parent-or-BIOS \t flags \t crc,crc,..." ; flags P not working, D needs a CHD, B a BIOS). A zip runs in a
// core when its name is one of the core's sets, not P / D, and every CRC is in the zip or its parent's / BIOS's zip in
// the same folder (the zips' CRCs : their directory, nothing unpacked). ManaGunZ's mame_check_one, the same rules.

import (
	"bufio"
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed mame/*.idx
var mameFS embed.FS

var mameCores = []string{"mame2003_plus", "fbneo", "mame2003", "mame2000"}
var mameIdxFiles = []string{"mame2003_plus.idx", "fbneo_arcade.idx", "mame2003.idx", "mame2000.idx"}

type mameSet struct {
	romof string
	flags string
	crcs  []uint32
}

var mameIdx []map[string]*mameSet

func mameLoad() {
	if mameIdx != nil {
		return
	}
	for _, f := range mameIdxFiles {
		m := map[string]*mameSet{}
		b, _ := mameFS.ReadFile("mame/" + f)
		sc := bufio.NewScanner(bytes.NewReader(b))
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			p := strings.Split(sc.Text(), "\t")
			if len(p) < 4 {
				continue
			}
			s := &mameSet{romof: p[1], flags: p[2]}
			for _, c := range strings.Split(p[3], ",") {
				if v, err := strconv.ParseUint(c, 16, 32); err == nil {
					s.crcs = append(s.crcs, uint32(v))
				}
			}
			m[p[0]] = s
		}
		mameIdx = append(mameIdx, m)
	}
}

// a zip's files' CRCs (its central directory) ; nil, false : not a readable zip
func zipCRCs(path string) ([]uint32, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, false
	}
	sz := st.Size()
	rd := int64(65558)
	if sz < rd {
		rd = sz
	}
	if rd < 22 {
		return nil, false
	}
	b := make([]byte, rd)
	if _, err := f.ReadAt(b, sz-rd); err != nil && err != io.EOF {
		return nil, false
	}
	e := -1
	for i := int(rd) - 22; i >= 0; i-- {
		if b[i] == 'P' && b[i+1] == 'K' && b[i+2] == 5 && b[i+3] == 6 {
			e = i
			break
		}
	}
	if e < 0 {
		return nil, false
	}
	n := int(binary.LittleEndian.Uint16(b[e+10:]))
	cds := int64(binary.LittleEndian.Uint32(b[e+12:]))
	cdo := int64(binary.LittleEndian.Uint32(b[e+16:]))
	var cd []byte
	if cdo >= sz-rd && cdo-(sz-rd)+cds <= rd {
		cd = b[cdo-(sz-rd) : cdo-(sz-rd)+cds]
	} else {
		cd = make([]byte, cds)
		if _, err := f.ReadAt(cd, cdo); err != nil && err != io.EOF {
			return nil, false
		}
	}
	var out []uint32
	o := 0
	for i := 0; i < n && o+46 <= len(cd); i++ {
		if !(cd[o] == 'P' && cd[o+1] == 'K' && cd[o+2] == 1 && cd[o+3] == 2) {
			break
		}
		out = append(out, binary.LittleEndian.Uint32(cd[o+16:]))
		o += 46 + int(binary.LittleEndian.Uint16(cd[o+28:])) + int(binary.LittleEndian.Uint16(cd[o+30:])) + int(binary.LittleEndian.Uint16(cd[o+32:]))
	}
	return out, true
}

type mameChecker struct {
	cache map[string][]uint32
	ok    map[string]bool
}

func (m *mameChecker) crcs(path string) ([]uint32, bool) {
	if c, found := m.cache[path]; found {
		return c, m.ok[path]
	}
	c, ok := zipCRCs(path)
	m.cache[path], m.ok[path] = c, ok
	return c, ok
}

// one zip : the core that runs it (an index in mameCores), -1 none ; why
func (m *mameChecker) check(abs string) (int, string) {
	dir, file := filepath.Split(abs)
	ext := filepath.Ext(file)
	if !strings.EqualFold(ext, ".zip") {
		return -1, "not a .zip (not checked)"
	}
	name := strings.ToLower(strings.TrimSuffix(file, ext))
	zc, ok := m.crcs(abs)
	if !ok {
		return -1, "not a readable zip"
	}
	why := ""
	for c := range mameCores {
		st := mameIdx[c][name]
		if st == nil {
			continue
		}
		if strings.Contains(st.flags, "B") {
			if why == "" {
				why = "a BIOS (used by other games)"
			}
			continue
		}
		if strings.Contains(st.flags, "P") {
			if why == "" {
				why = "not working in " + mameCores[c]
			}
			continue
		}
		if strings.Contains(st.flags, "D") {
			if why == "" {
				why = "needs a CHD disk (" + mameCores[c] + ")"
			}
			continue
		}
		av := [][]uint32{zc}
		missZip := ""
		q := st
		for q != nil && q.romof != "" && len(av) < 4 {
			pz := filepath.Join(dir, q.romof+".zip")
			if pc, pok := m.crcs(pz); pok {
				av = append(av, pc)
			} else if missZip == "" {
				missZip = q.romof + ".zip"
			}
			q = mameIdx[c][q.romof]
		}
		missing := 0
		for _, v := range st.crcs {
			hit := false
			for _, a := range av {
				for _, x := range a {
					if x == v {
						hit = true
						break
					}
				}
				if hit {
					break
				}
			}
			if !hit {
				missing++
			}
		}
		if missing == 0 {
			return c, mameCores[c]
		}
		if !strings.HasPrefix(why, "missing") {
			pl := "s"
			if missing == 1 {
				pl = ""
			}
			if missZip != "" {
				why = fmt.Sprintf("missing %d file%s : needs %s in the same folder (%s)", missing, pl, missZip, mameCores[c])
			} else {
				why = fmt.Sprintf("missing %d file%s (another version of the set, %s)", missing, pl, mameCores[c])
			}
		}
	}
	if why == "" {
		why = "unknown to these cores (a software list item or a newer MAME's set)"
	}
	return -1, why
}

func isArcadeSys(sys string) bool {
	for _, a := range []string{"MAME", "FBNEO", "FBA", "ARCADE", "NEOGEO"} {
		if strings.EqualFold(sys, a) {
			return true
		}
	}
	return false
}

// moveMame : the window's tick box / -mamemove : the zips that won't run (not the BIOS sets, nor the ones that only
// need their parent in the same folder) and the extra copies of a set moved to <drive>/MAME_not_working (their folders
// kept), out of the games list
var moveMame = false

// the drive's arcade zips checked ; the report at ROMS/MAME_check.txt ; each ROM's core kept for the list (mame field)
func (s *scanner) mameCheck(root string) {
	mameLoad()
	m := &mameChecker{cache: map[string][]uint32{}, ok: map[string]bool{}}
	var idx []int
	for i, g := range s.games {
		if g.kind != "ROM" {
			continue
		}
		p := strings.Split(g.rel, "/")
		if len(p) < 3 || !isArcadeSys(p[1]) || !strings.EqualFold(filepath.Ext(g.rel), ".zip") {
			continue
		}
		idx = append(idx, i)
	}
	if len(idx) == 0 {
		return
	}
	logf("  arcade zips : %d, checked against %s\n", len(idx), strings.Join(mameCores, ", "))
	type res struct {
		i    int
		core int
		why  string
	}
	var rs []res
	last := time.Now()
	for k, i := range idx {
		if stopping() {
			return
		}
		c, why := m.check(filepath.Join(root, filepath.FromSlash(s.games[i].rel)))
		s.games[i].mame = c
		rs = append(rs, res{i, c, why})
		if time.Since(last) > time.Second {
			last = time.Now()
			if guiMode {
				setProgress("Checking the MAME zips", k, len(idx))
			} else {
				fmt.Printf("\r  %d / %d MAME zips checked", k, len(idx))
			}
		}
	}
	// the same set in more than one folder : the one that runs kept (the first one when none or several do)
	byName := map[string][]int{}
	for k, r := range rs {
		nm := strings.ToLower(filepath.Base(s.games[r.i].rel))
		byName[nm] = append(byName[nm], k)
	}
	extra := map[int]bool{}
	for _, ks := range byName {
		if len(ks) < 2 {
			continue
		}
		keep := ks[0]
		for _, k := range ks {
			if rs[k].core >= 0 && (rs[keep].core < 0 || rs[k].core < rs[keep].core) {
				keep = k
			}
		}
		for _, k := range ks {
			if k != keep {
				extra[k] = true
			}
		}
	}
	// the report
	count := make([]int, len(mameCores))
	var bad, bios, parent []string
	for k, r := range rs {
		rel := s.games[r.i].rel
		switch {
		case r.core >= 0:
			count[r.core]++
		case strings.HasPrefix(r.why, "a BIOS"):
			bios = append(bios, rel)
		case strings.Contains(r.why, "in the same folder"):
			parent = append(parent, rel+"   ("+r.why+")")
		default:
			bad = append(bad, rel+"   ("+r.why+")")
		}
		_ = k
	}
	sort.Strings(bad)
	sort.Strings(parent)
	var dups []string
	for k := range extra {
		dups = append(dups, s.games[rs[k].i].rel)
	}
	sort.Strings(dups)
	run := 0
	for _, n := range count {
		run += n
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "MAME check : %d arcade zips (%s)\r\n", len(rs), time.Now().Format("2006-01-02 15:04"))
	fmt.Fprintf(&out, "Checked against the cores ManaGunZ Mod starts them with : each zip's files (CRC) against each core's set list.\r\n\r\n")
	fmt.Fprintf(&out, "Will run : %d (MAME 2003-Plus %d, FBNeo %d, MAME 2003 %d, MAME 2000 %d)\r\n", run, count[0], count[1], count[2], count[3])
	fmt.Fprintf(&out, "Won't run : %d\r\nNeed their parent zip in the same folder : %d\r\nBIOS sets (kept, other games use them) : %d\r\nExtra copies of a set : %d\r\n\r\n", len(bad), len(parent), len(bios), len(dups))
	section := func(t string, l []string) {
		fmt.Fprintf(&out, "%s : %d\r\n", t, len(l))
		for _, x := range l {
			fmt.Fprintf(&out, "   %s\r\n", x)
		}
		out.WriteString("\r\n")
	}
	section("WON'T RUN", bad)
	section("NEED THEIR PARENT ZIP IN THE SAME FOLDER", parent)
	section("EXTRA COPIES (the same set in another folder)", dups)
	rp := filepath.Join(root, "ROMS", "MAME_check.txt")
	if d := findDir(root, "ROMS"); d != "" {
		rp = filepath.Join(d, "MAME_check.txt")
	}
	if err := os.WriteFile(rp, out.Bytes(), 0644); err == nil {
		logf("  MAME check : %d will run, %d won't, %d need their parent zip, %d extra copies : %s\n", run, len(bad), len(parent), len(dups), rp)
	}
	if !moveMame {
		return
	}
	// moved out of ROMS (the folders kept), out of the list
	gone := map[int]bool{}
	moved, failed := 0, 0
	for k, r := range rs {
		if !(extra[k] || (r.core < 0 && !strings.HasPrefix(r.why, "a BIOS") && !strings.Contains(r.why, "in the same folder"))) {
			continue
		}
		rel := s.games[r.i].rel
		src := filepath.Join(root, filepath.FromSlash(rel))
		dst := filepath.Join(root, "MAME_not_working", filepath.FromSlash(strings.TrimPrefix(rel, strings.SplitN(rel, "/", 2)[0]+"/")))
		os.MkdirAll(filepath.Dir(dst), 0755)
		if os.Rename(src, dst) == nil {
			moved++
			gone[r.i] = true
		} else {
			failed++
		}
	}
	if moved > 0 {
		kept := s.games[:0]
		for i, g := range s.games {
			if !gone[i] {
				kept = append(kept, g)
			}
		}
		s.games = kept
	}
	logf("  moved to MAME_not_working (at the drive's root) : %d%s\n", moved, map[bool]string{true: fmt.Sprintf(", %d couldn't be moved", failed), false: ""}[failed > 0])
}

// the window's "Check MAME ROMs" : the arcade folders' zips of each drive's ROMS folders checked, the report
// written, moved when ticked ; no games list (made again after a move : the moved zips are still in the last one)
func mameOnlyRun(roots []string) {
	for _, root := range roots {
		logf("\n%s\n", root)
		s := &scanner{start: time.Now()}
		doom := &scanner{start: time.Now()}
		var quake []string
		for _, r := range []string{"ROMS", "ROMS_1", "ROMS_2", "ROMS_3", "ROMS_4"} {
			abs := findDir(root, r)
			if abs == "" {
				continue
			}
			ents, err := os.ReadDir(abs)
			if err != nil {
				continue
			}
			for _, e := range ents {
				if e.IsDir() && isDoomSys(e.Name()) {
					doom.walkROMs(filepath.Join(abs, e.Name()), r+"/"+e.Name(), 1)
				}
				if e.IsDir() && isQuakeSys(e.Name()) {
					quake = append(quake, filepath.Join(abs, e.Name()))
				}
				if e.IsDir() && isArcadeSys(e.Name()) {
					if guiMode {
						setProgress("Listing the arcade zips in "+r+"/"+e.Name(), 0, 0)
					}
					s.walkROMs(filepath.Join(abs, e.Name()), r+"/"+e.Name(), 1)
				}
			}
		}
		if len(s.games) == 0 {
			logln("  no MAME / arcade folder in ROMS")
		} else {
			s.mameCheck(root)
		}
		if !stopping() {
			doom.doomCheck(root)
		}
		if !stopping() {
			quakeCheckDrive(root, quake)
		}
	}
	if moveMame {
		logln("\nMake the games list again for these drives (Create the games list, 'Read only changed game paths' ticked : quick) : the moved zips are still in their last list.")
	}
}
