package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The Doom files (ROMS/DOOM, ROMS/PRBOOM) against PrBoom, the core ManaGunZ Mod starts them with. A game WAD (IWAD) of Doom
// runs, Heretic's and Hexen's too ; Strife doesn't. A mod (PWAD) needs the game it was made for next to it, in the same folder
// (ManaGunZ Mod copies it for the core). (12-25, tried with the core : maps in Hexen's format and UDMF ones (doom, dsda, zdoom)
// play ; other namespaces and mods with ZDoom's own code don't, or only in part)

func isDoomSys(sys string) bool {
	return strings.EqualFold(sys, "DOOM") || strings.EqualFold(sys, "PRBOOM")
}

const (
	doomRuns = iota
	doomNo
	doomNeeds
	doomUnread
	doomMaybe  // made for ZDoom / GZDoom : its maps load, its own scripts may not work
	doomHelper // prboom.wad, .deh ... : not a game
)

// the names ManaGunZ Mod looks for next to a mod (rom_launch's list) : 1 Doom's maps (E1M1), 2 Doom II's (MAP01), 3 Heretic's
var doomGames = map[string]int{
	"doom.wad": 1, "doomu.wad": 1, "doom1.wad": 1, "freedoom.wad": 2, "freedoom1.wad": 1,
	"doom2.wad": 2, "doom2f.wad": 2, "plutonia.wad": 2, "tnt.wad": 2, "freedoom2.wad": 2,
	"heretic.wad": 3, "heretic1.wad": 3, "blasphem.wad": 3,
}

func isExMy(n string) bool {
	return len(n) == 4 && n[0] == 'E' && n[1] >= '1' && n[1] <= '9' && n[2] == 'M' && n[3] >= '1' && n[3] <= '9'
}

func isMapNN(n string) bool {
	return len(n) == 5 && strings.HasPrefix(n, "MAP") && n[3] >= '0' && n[3] <= '9' && n[4] >= '0' && n[4] <= '9'
}

// a UDMF map's namespace (its first line) : the core takes these
func udmfRuns(r io.ReaderAt, at int64) (string, bool) {
	b := make([]byte, 4096)
	n, _ := r.ReadAt(b, at)
	s := strings.ToLower(string(b[:n]))
	i := strings.Index(s, "namespace")
	if i < 0 {
		return "none", false
	}
	p := strings.SplitN(s[i:], "\"", 3)
	if len(p) < 3 {
		return "none", false
	}
	switch p[1] {
	case "doom", "dsda", "zdoom", "heretic", "hexen":
		return p[1], true
	}
	return p[1], false
}

// a WAD's kind, the names of its lumps in order, where they are
func wadLumps(r io.ReaderAt, size int64) (kind string, lumps []string, pos []int64, ok bool) {
	h := make([]byte, 12)
	if _, err := r.ReadAt(h, 0); err != nil {
		return "", nil, nil, false
	}
	kind = string(h[:4])
	if kind != "IWAD" && kind != "PWAD" {
		return "", nil, nil, false
	}
	n := int64(binary.LittleEndian.Uint32(h[4:]))
	at := int64(binary.LittleEndian.Uint32(h[8:]))
	if n > 1<<20 || at < 12 && n > 0 || at+n*16 > size {
		return kind, nil, nil, false // (cut short)
	}
	d := make([]byte, n*16)
	if n > 0 {
		if m, err := r.ReadAt(d, at); err != nil && !(err == io.EOF && m == len(d)) {
			return kind, nil, nil, false
		}
	}
	for i := int64(0); i < n; i++ {
		nm := d[i*16+8 : i*16+16]
		if z := bytes.IndexByte(nm, 0); z >= 0 {
			nm = nm[:z]
		}
		lumps = append(lumps, strings.ToUpper(string(nm)))
		pos = append(pos, int64(binary.LittleEndian.Uint32(d[i*16:])))
	}
	return kind, lumps, pos, true
}

// near : the game WADs in the same folder (their kinds, doomGames)
func wadCheck(r io.ReaderAt, size int64, near map[int]bool) (int, string) {
	kind, lumps, pos, ok := wadLumps(r, size)
	if kind == "" {
		return doomNo, "not a WAD file"
	}
	if !ok {
		return doomNo, "damaged (cut short)"
	}
	has := map[string]bool{}
	e, m, hexen, mus := false, false, false, false
	udmf, badns := 0, ""
	for i, l := range lumps {
		has[l] = true
		if strings.HasPrefix(l, "MUS_E") {
			mus = true
		}
		isMap := false
		if i+1 < len(lumps) && (lumps[i+1] == "THINGS" || lumps[i+1] == "TEXTMAP") {
			isMap = true
		}
		if isMap {
			if isExMy(l) {
				e = true
			}
			if isMapNN(l) {
				m = true
			}
			if lumps[i+1] == "TEXTMAP" {
				ns, ok := udmfRuns(r, pos[i+1])
				if !ok {
					badns = ns
				}
				if ns != "doom" && ns != "dsda" { // (these two play in full)
					udmf++
				}
			}
			// (a map's own lumps come right after its name, 11 at most ; BEHAVIOR : Hexen's format)
			for k := i + 1; k < len(lumps) && k <= i+11; k++ {
				if lumps[k] == "BEHAVIOR" {
					hexen = true
				}
				if k+1 < len(lumps) && lumps[k+1] == "THINGS" {
					break
				}
			}
		}
	}
	if kind == "IWAD" {
		switch {
		case has["ENDSTRF"] || has["RGELOGO"]:
			return doomNo, "Strife : another engine, the core runs Doom, Heretic and Hexen"
		case has["M_HTIC"]:
			return doomRuns, "" // (Heretic, or Hexen with its MAPINFO)
		case hexen && !has["MAPINFO"]:
			return doomMaybe, "Hexen format maps, but not Hexen itself"
		case !e && !m:
			return doomNo, "a game WAD with no Doom map in it"
		}
		return doomRuns, ""
	}
	if badns != "" {
		return doomNo, "UDMF maps of a kind the core doesn't read (" + badns + ")"
	}
	heretic := e && (mus || has["M_HTIC"]) // (as the core tells them)
	switch {
	case heretic && !near[3]:
		return doomNeeds, "a mod for Heretic : needs heretic.wad in the same folder"
	case heretic:
		return doomRuns, ""
	case e && !m && !near[1]:
		return doomNeeds, "a mod for Doom : needs doom.wad in the same folder"
	case m && !e && !near[2]:
		return doomNeeds, "a mod for Doom II : needs doom2.wad in the same folder"
	case !near[1] && !near[2]:
		return doomNeeds, "a mod : needs doom.wad or doom2.wad in the same folder"
	case has["ZSCRIPT"] || has["DECORATE"]:
		return doomMaybe, "made for ZDoom / GZDoom : its maps load, its own monsters and weapons may not work"
	case udmf > 0 || hexen:
		return doomMaybe, "made for ZDoom (or for Hexen) : its maps load, some scripts may not work"
	}
	return doomRuns, ""
}

func doomFileCheck(abs string, near map[int]bool) (int, string) {
	base := strings.ToLower(filepath.Base(abs))
	ext := filepath.Ext(base)
	switch ext {
	case ".wad":
		if base == "prboom.wad" {
			return doomHelper, ""
		}
		f, err := os.Open(abs)
		if err != nil {
			return doomUnread, "couldn't be read"
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			return doomUnread, "couldn't be read"
		}
		return wadCheck(f, st.Size(), near)
	case ".pk3", ".pk7", ".ipk3":
		return doomNo, "made for ZDoom / GZDoom : ManaGunZ Mod doesn't list " + ext + " files"
	case ".zip":
		z, err := zip.OpenReader(abs)
		if err != nil {
			return doomUnread, "couldn't be read"
		}
		defer z.Close()
		in := map[int]bool{1: near[1], 2: near[2], 3: near[3]}
		best, why := doomNo, "no WAD in this zip"
		for _, e := range z.File {
			if k := doomGames[strings.ToLower(filepath.Base(e.Name))]; k != 0 {
				in[k] = true
			}
		}
		found := false
		for _, e := range z.File {
			n := strings.ToLower(filepath.Base(e.Name))
			if filepath.Ext(n) != ".wad" || n == "prboom.wad" || e.UncompressedSize64 > 512<<20 {
				continue
			}
			rc, err := e.Open()
			if err != nil {
				return doomUnread, "couldn't be read"
			}
			d, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return doomUnread, "damaged zip"
			}
			c, w := wadCheck(bytes.NewReader(d), int64(len(d)), in)
			if !found || c == doomRuns || (c == doomMaybe && best != doomRuns) || (c == doomNeeds && best == doomNo) {
				best, why = c, w
			}
			found = true
			if best == doomRuns {
				break
			}
		}
		return best, why
	}
	return doomHelper, "" // (.deh, .bex, .txt ... : left alone)
}

// a drive's Doom files checked ; the report at ROMS/Doom_check.txt ; the ones that can't run moved when the box is ticked (moveMame)
func (s *scanner) doomCheck(root string) {
	if len(s.games) == 0 {
		logln("  no DOOM / PRBOOM folder in ROMS")
		return
	}
	near := map[string]map[int]bool{}
	for _, g := range s.games {
		d, b := filepath.Split(filepath.FromSlash(g.rel))
		if k := doomGames[strings.ToLower(b)]; k != 0 {
			if near[d] == nil {
				near[d] = map[int]bool{}
			}
			near[d][k] = true
		}
	}
	var bad, needs, maybe, unread, move []string
	run := 0
	last := time.Now()
	for i, g := range s.games {
		if stopping() {
			return
		}
		if guiMode && time.Since(last) > time.Second {
			last = time.Now()
			setProgress("Checking the Doom files", i, len(s.games))
		}
		d, _ := filepath.Split(filepath.FromSlash(g.rel))
		c, why := doomFileCheck(filepath.Join(root, filepath.FromSlash(g.rel)), near[d])
		line := g.rel + "   (" + why + ")"
		switch c {
		case doomRuns:
			run++
		case doomNo:
			bad = append(bad, line)
			move = append(move, g.rel)
		case doomNeeds:
			needs = append(needs, line)
		case doomMaybe:
			maybe = append(maybe, line)
		case doomUnread:
			unread = append(unread, line)
		}
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "Doom check : %d files (%s)\r\nChecked against PrBoom, the core ManaGunZ Mod starts them with.\r\n\r\n", run+len(bad)+len(needs)+len(maybe)+len(unread), time.Now().Format("2006-01-02 15:04"))
	fmt.Fprintf(&out, "Will run : %d\r\nWon't run : %d\r\nMay run only in part : %d\r\nNeed their game in the same folder : %d\r\nCouldn't be read : %d\r\n\r\n", run, len(bad), len(maybe), len(needs), len(unread))
	section := func(t string, l []string) {
		sort.Strings(l)
		fmt.Fprintf(&out, "%s : %d\r\n", t, len(l))
		for _, x := range l {
			fmt.Fprintf(&out, "   %s\r\n", x)
		}
		out.WriteString("\r\n")
	}
	section("WON'T RUN", bad)
	section("MAY RUN ONLY IN PART", maybe)
	section("NEED THEIR GAME IN THE SAME FOLDER", needs)
	section("COULDN'T BE READ", unread)
	rp := filepath.Join(root, "ROMS", "Doom_check.txt")
	if d := findDir(root, "ROMS"); d != "" {
		rp = filepath.Join(d, "Doom_check.txt")
	}
	if err := os.WriteFile(rp, out.Bytes(), 0644); err == nil {
		logf("  Doom check : %d will run, %d won't, %d may run only in part, %d need their game in the same folder : %s\n", run, len(bad), len(maybe), len(needs), rp)
	} else {
		logf("  Doom check : %d will run, %d won't, %d may run only in part, %d need their game in the same folder (the report couldn't be written)\n", run, len(bad), len(maybe), len(needs))
	}
	if !moveMame || len(move) == 0 {
		return
	}
	moved, failed := 0, 0
	for _, rel := range move {
		dst := filepath.Join(root, "Doom_not_working", filepath.FromSlash(strings.TrimPrefix(rel, strings.SplitN(rel, "/", 2)[0]+"/")))
		os.MkdirAll(filepath.Dir(dst), 0755)
		if _, err := os.Stat(dst); err == nil { // (one of that name there already : never written over)
			failed++
			continue
		}
		if os.Rename(filepath.Join(root, filepath.FromSlash(rel)), dst) == nil {
			moved++
		} else {
			failed++
		}
	}
	logf("  moved to Doom_not_working (at the drive's root) : %d", moved)
	if failed > 0 {
		logf(", %d couldn't be moved", failed)
	}
	logln("")
}
