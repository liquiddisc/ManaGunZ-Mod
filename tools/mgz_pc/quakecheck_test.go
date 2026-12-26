package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func mkpak(files map[string][]byte) []byte {
	var d, dir bytes.Buffer
	for n, b := range files {
		e := make([]byte, 56)
		copy(e, n)
		dir.Write(e)
		binary.Write(&dir, binary.LittleEndian, uint32(12+d.Len()))
		binary.Write(&dir, binary.LittleEndian, uint32(len(b)))
		d.Write(b)
	}
	var o bytes.Buffer
	o.WriteString("PACK")
	binary.Write(&o, binary.LittleEndian, uint32(12+d.Len()))
	binary.Write(&o, binary.LittleEndian, uint32(dir.Len()))
	o.Write(d.Bytes())
	o.Write(dir.Bytes())
	return o.Bytes()
}

func mkprogs(version, crc uint32, first int32) []byte {
	h := make([]uint32, 15)
	h[0], h[1], h[8], h[9] = version, crc, 60, 1
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, h)
	binary.Write(&b, binary.LittleEndian, first)
	b.Write(make([]byte, 32))
	return b.Bytes()
}

func TestQuake(t *testing.T) {
	r := t.TempDir()
	q1 := []byte{29, 0, 0, 0, 0}
	put := func(d, f string, b []byte) {
		os.MkdirAll(filepath.Join(r, d), 0755)
		os.WriteFile(filepath.Join(r, d, f), b, 0644)
	}
	good := mkpak(map[string][]byte{"progs.dat": mkprogs(6, 5927, -80), "maps/a.bsp": q1, "gfx.wad": {1}})
	put("a/id1", "pak0.pak", good)
	put("a/mod", "pak0.pak", mkpak(map[string][]byte{"maps/a.bsp": []byte("BSP2x")}))
	put("a/new", "PAK0.PAK", mkpak(map[string][]byte{"progs.dat": mkprogs(6, 5927, -300)}))
	put("a/v7", "pak0.pak", mkpak(map[string][]byte{"progs.dat": mkprogs(7, 5927, 1)}))
	put("a/qw", "pak0.pak", mkpak(map[string][]byte{"progs.dat": mkprogs(6, 54730, 1)}))
	put("a/hl", "pak0.pak", mkpak(map[string][]byte{"maps/a.bsp": {30, 0, 0, 0}}))
	put("a/q2", "pak0.pak", mkpak(map[string][]byte{"pics/colormap.pcx": {1}}))
	put("a/cut", "pak0.pak", good[:len(good)-9])
	put("a/loose", "progs.dat", mkprogs(6, 5927, 1))
	put("b/mod", "pak0.pak", mkpak(map[string][]byte{"maps/a.bsp": q1}))
	for d, want := range map[string]int{"a/id1": quakeRuns, "a/mod": quakeRuns, "a/new": quakeMaybe, "a/v7": quakeNo, "a/qw": quakeNo,
		"a/hl": quakeNo, "a/q2": quakeNo, "a/cut": quakeNo, "a/loose": quakeNeeds, "b/mod": quakeNeeds} {
		if c, w := quakeCheck(filepath.Join(r, d)); c != want {
			t.Errorf("%s : %d (%s), not %d", d, c, w, want)
		}
	}
	var g []string
	quakeFolders(r, 3, &g)
	if len(g) != 10 {
		t.Errorf("%d folders", len(g))
	}
}
