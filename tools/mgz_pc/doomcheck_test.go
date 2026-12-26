package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"testing"
)

func mkwad(kind string, l ...string) *bytes.Reader {
	var b bytes.Buffer
	b.WriteString(kind)
	binary.Write(&b, binary.LittleEndian, uint32(len(l)))
	binary.Write(&b, binary.LittleEndian, uint32(12))
	for _, n := range l {
		e := make([]byte, 16)
		copy(e[8:], n)
		b.Write(e)
	}
	return bytes.NewReader(b.Bytes())
}

// the maps the core was tried with (made from Freedoom's), when they're there
func TestUDMF(t *testing.T) {
	d := os.Getenv("MGZ_WADS")
	if d == "" {
		t.Skip()
	}
	for f, want := range map[string]int{"plain": doomRuns, "ZGL3": doomRuns, "HEXENFMT": doomMaybe, "UDMF_doom": doomRuns,
		"UDMF_zdoom": doomMaybe, "UDMF_eternity": doomNo, "freedoom2": doomRuns} {
		if c, w := doomFileCheck(d+"/"+f+".wad", map[int]bool{2: true}); c != want {
			t.Errorf("%s : %d (%s), want %d", f, c, w, want)
		}
	}
}

func TestWad(t *testing.T) {
	d1, d2, no := map[int]bool{1: true}, map[int]bool{2: true}, map[int]bool(nil)
	for _, c := range []struct {
		n    string
		r    *bytes.Reader
		near map[int]bool
		want int
	}{
		{"doom", mkwad("IWAD", "PLAYPAL", "E1M1", "THINGS", "LINEDEFS"), no, doomRuns},
		{"doom2", mkwad("IWAD", "MAP01", "THINGS"), no, doomRuns},
		{"heretic", mkwad("IWAD", "E1M1", "THINGS", "M_HTIC"), no, doomRuns},
		{"hexen", mkwad("IWAD", "MAPINFO", "M_HTIC", "MAP01", "THINGS", "LINEDEFS", "BLOCKMAP", "BEHAVIOR"), no, doomRuns},
		{"heretic mod alone", mkwad("PWAD", "E1M1", "THINGS", "MUS_E1M1"), d1, doomNeeds},
		{"heretic mod", mkwad("PWAD", "E1M1", "THINGS", "MUS_E1M1"), map[int]bool{3: true}, doomRuns},
		{"zdoom's hexen maps", mkwad("PWAD", "MAP01", "THINGS", "BLOCKMAP", "BEHAVIOR"), d2, doomMaybe},
		{"decorate", mkwad("PWAD", "MAP01", "THINGS", "DECORATE"), d2, doomMaybe},
		{"strife", mkwad("IWAD", "MAP01", "THINGS", "ENDSTRF"), no, doomNo},
		{"mod2 alone", mkwad("PWAD", "MAP01", "THINGS"), no, doomNeeds},
		{"mod2 with doom2", mkwad("PWAD", "MAP01", "THINGS"), d2, doomRuns},
		{"mod2 with doom", mkwad("PWAD", "MAP01", "THINGS"), d1, doomNeeds},
		{"mod1 with doom", mkwad("PWAD", "E2M3", "THINGS"), d1, doomRuns},
		{"udmf", mkwad("PWAD", "MAP01", "TEXTMAP", "ENDMAP"), d2, doomNo},
		{"sounds", mkwad("PWAD", "DSPISTOL"), d2, doomRuns},
		{"junk", bytes.NewReader([]byte("hello world, not a wad")), no, doomNo},
	} {
		if got, why := wadCheck(c.r, c.r.Size(), c.near); got != c.want {
			t.Errorf("%s : %d (%s), want %d", c.n, got, why, c.want)
		}
	}
	r := mkwad("PWAD", "MAP01", "THINGS")
	if got, _ := wadCheck(r, r.Size()-4, d2); got != doomNo {
		t.Error("cut short")
	}
}
