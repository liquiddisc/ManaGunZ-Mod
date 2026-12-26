package main

import (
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

// The Quake games (ROMS/QUAKE/<game>/pak0.pak) against TyrQuake, the core ManaGunZ Mod starts them with : its map formats, its
// progs.dat (version 6, Quake's own fields) and the id1 folder a mod needs next to it. Nothing is moved : the report only.

func isQuakeSys(sys string) bool {
	return strings.EqualFold(sys, "QUAKE") || strings.EqualFold(sys, "TYRQUAKE")
}

const quakeBuiltins = 81 // (TyrQuake's pr_builtin[] : a call to a higher number stops the game)

type quakeFile struct {
	f    string // the pak or the loose file
	at   int64
	size int64
}

// a pak's files ; its later files win, as in the game
func pakFiles(p string, into map[string]quakeFile) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	h := make([]byte, 12)
	if _, err := io.ReadFull(f, h); err != nil || string(h[:4]) != "PACK" {
		return fmt.Errorf("%s isn't a Quake pak file", filepath.Base(p))
	}
	at, n := int64(binary.LittleEndian.Uint32(h[4:])), int64(binary.LittleEndian.Uint32(h[8:]))
	if n%64 != 0 || at+n > st.Size() {
		return fmt.Errorf("%s is damaged (cut short)", filepath.Base(p))
	}
	d := make([]byte, n)
	if _, err := f.ReadAt(d, at); err != nil && err != io.EOF {
		return err
	}
	for i := int64(0); i < n; i += 64 {
		nm := d[i : i+56]
		if z := bytes.IndexByte(nm, 0); z >= 0 {
			nm = nm[:z]
		}
		q := quakeFile{p, int64(binary.LittleEndian.Uint32(d[i+56:])), int64(binary.LittleEndian.Uint32(d[i+60:]))}
		if q.at+q.size > st.Size() {
			return fmt.Errorf("%s is damaged (cut short)", filepath.Base(p))
		}
		into[strings.ToLower(string(nm))] = q
	}
	return nil
}

func (q quakeFile) read(max int64) []byte {
	f, err := os.Open(q.f)
	if err != nil {
		return nil
	}
	defer f.Close()
	if max > q.size {
		max = q.size
	}
	b := make([]byte, max)
	n, _ := f.ReadAt(b, q.at)
	return b[:n]
}

const (
	quakeRuns = iota
	quakeNo
	quakeNeeds
	quakeMaybe
)

func dirFile(dir, name string) string {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// one game's folder
func quakeCheck(dir string) (int, string) {
	files := map[string]quakeFile{}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return quakeNo, "couldn't be read"
	}
	for _, e := range ents {
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".pk3":
			return quakeNo, "Quake III or a newer engine's files (.pk3) : only the first Quake runs"
		case ".pkz":
			return quakeNo, "Quake II files (.pkz) : only the first Quake runs"
		}
	}
	filepath.Walk(dir, func(p string, st os.FileInfo, err error) error {
		if err == nil && !st.IsDir() {
			if r, e := filepath.Rel(dir, p); e == nil {
				files[strings.ToLower(filepath.ToSlash(r))] = quakeFile{p, 0, st.Size()}
			}
		}
		return nil
	})
	pak0 := dirFile(dir, "pak0.pak")
	for i := 0; ; i++ {
		p := dirFile(dir, fmt.Sprintf("pak%d.pak", i))
		if p == "" {
			break
		}
		if err := pakFiles(p, files); err != nil {
			return quakeNo, err.Error()
		}
	}
	_, q2 := files["pics/colormap.pcx"]
	_, h2 := files["strings.txt"]
	_, h2b := files["gfx/menu/title0.lmp"]
	if q2 {
		return quakeNo, "Quake II : only the first Quake runs"
	}
	if h2 && h2b {
		return quakeNo, "Hexen II : another engine, only the first Quake runs"
	}
	maybe := ""
	if q, ok := files["progs.dat"]; ok {
		b := q.read(64 << 20)
		if len(b) < 60 {
			return quakeNo, "its progs.dat is damaged"
		}
		u := func(o int) int64 { return int64(binary.LittleEndian.Uint32(b[o:])) }
		if u(0) != 6 {
			return quakeNo, fmt.Sprintf("made for a newer Quake engine (progs.dat version %d)", u(0))
		}
		if u(4) != 5927 {
			return quakeNo, "made for another engine (its progs.dat isn't the first Quake's : Hexen II, QuakeWorld ...)"
		}
		at, n := u(32), u(36) // (the functions : 36 bytes each, a negative first statement : a call into the engine)
		if at+n*36 > int64(len(b)) {
			return quakeNo, "its progs.dat is damaged"
		}
		for i := int64(0); i < n; i++ {
			if c := int32(binary.LittleEndian.Uint32(b[at+i*36:])); c <= -quakeBuiltins {
				maybe = "uses functions of newer Quake engines : may stop while playing"
			}
		}
	}
	bad, good := 0, 0
	ver := ""
	for n, q := range files {
		if !strings.HasPrefix(n, "maps/") || !strings.HasSuffix(n, ".bsp") {
			continue
		}
		switch h := string(q.read(4)); h {
		case "\x1d\x00\x00\x00", "2PSB", "BSP2":
			good++
		default:
			bad++
			ver = map[string]string{"\x1e\x00\x00\x00": "Half-Life", "IBSP": "Quake II / III"}[h]
		}
	}
	if bad > 0 && good == 0 {
		if ver == "" {
			ver = "another engine"
		}
		return quakeNo, "its maps are made for " + ver
	}
	if bad > 0 {
		maybe = fmt.Sprintf("%d of its %d maps are in a format the core can't read", bad, bad+good)
	}
	if !strings.EqualFold(filepath.Base(dir), "id1") {
		id1 := dirFile(filepath.Dir(dir), "id1")
		_, own := files["gfx.wad"]
		if (id1 == "" || dirFile(id1, "pak0.pak") == "") && !own {
			return quakeNeeds, "a mod : needs Quake's own id1 folder (with pak0.pak) next to it"
		}
	}
	if pak0 == "" {
		return quakeNeeds, "no pak0.pak in its folder : ManaGunZ Mod doesn't list it"
	}
	if maybe != "" {
		return quakeMaybe, maybe
	}
	return quakeRuns, ""
}

// the folders that hold a game : a pak, a progs.dat or a maps folder in it
func quakeFolders(dir string, depth int, out *[]string) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	game := false
	for _, e := range ents {
		n := strings.ToLower(e.Name())
		switch filepath.Ext(n) {
		case ".pak", ".pk3", ".pkz":
			game = true
		}
		if n == "progs.dat" || (e.IsDir() && n == "maps") {
			game = true
		}
	}
	if game {
		*out = append(*out, dir)
		return
	}
	for _, e := range ents {
		if e.IsDir() && depth > 0 {
			quakeFolders(filepath.Join(dir, e.Name()), depth-1, out)
		}
	}
}

// a drive's Quake games checked ; the report at ROMS/Quake_check.txt
func quakeCheckDrive(root string, dirs []string) {
	var games []string
	for _, d := range dirs {
		quakeFolders(d, 3, &games)
	}
	if len(games) == 0 {
		logln("  no QUAKE folder with games in ROMS")
		return
	}
	names := []string{"WILL RUN", "WON'T RUN", "NEED SOMETHING", "MAY NOT RUN PROPERLY"}
	l := make([][]string, 4)
	for i, g := range games {
		if stopping() {
			return
		}
		if guiMode {
			setProgress("Checking the Quake games", i, len(games))
		}
		c, why := quakeCheck(g)
		r, err := filepath.Rel(root, g)
		if err != nil {
			r = g
		}
		r = filepath.ToSlash(r)
		if why != "" {
			r += "   (" + why + ")"
		}
		l[c] = append(l[c], r)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "Quake check : %d games (%s)\r\nChecked against TyrQuake, the core ManaGunZ Mod starts them with. Nothing was moved.\r\n\r\n", len(games), time.Now().Format("2006-01-02 15:04"))
	for _, k := range []int{quakeNo, quakeNeeds, quakeMaybe, quakeRuns} {
		sort.Strings(l[k])
		fmt.Fprintf(&out, "%s : %d\r\n", names[k], len(l[k]))
		for _, x := range l[k] {
			fmt.Fprintf(&out, "   %s\r\n", x)
		}
		out.WriteString("\r\n")
	}
	rp := filepath.Join(root, "ROMS", "Quake_check.txt")
	if d := findDir(root, "ROMS"); d != "" {
		rp = filepath.Join(d, "Quake_check.txt")
	}
	where := " : " + rp
	if os.WriteFile(rp, out.Bytes(), 0644) != nil {
		where = " (the report couldn't be written)"
	}
	logf("  Quake check : %d will run, %d won't, %d need something, %d may not run properly%s\n", len(l[quakeRuns]), len(l[quakeNo]), len(l[quakeNeeds]), len(l[quakeMaybe]), where)
}
