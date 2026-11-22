package main

// The ROMs' titles for ManaGunZ Mod's XMB ROM disc : a small PARAM.SFO per ROM (its title : the file's name without
// its extension), on the drive in MGZ_ROM_SFO/<2 hex>/<8 hex>.SFO (the 8 hex : FNV-1a of the ROM's path in the drive,
// ManaGunZ's rom_sfo_name : the same). The ROM's XMB item points the disc's PARAM.SFO at it : the disc shows the game's
// title. Written once (the ones there are kept), 4 at a time.

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const romSFODir = "MGZ_ROM_SFO"

func romSFOName(rel string) string {
	h := uint32(2166136261)
	for i := 0; i < len(rel); i++ {
		h ^= uint32(rel[i])
		h *= 16777619
	}
	return fmt.Sprintf("%02X/%08X.SFO", h>>24, h)
}

// a disc's PARAM.SFO : ManaGunZ's (its loader starts ManaGunZ), the title given
func makeSFO(title string) []byte {
	if len(title) > 127 {
		title = title[:127]
		for len(title) > 0 && title[len(title)-1]&0xC0 == 0x80 { // (not in the middle of a character)
			title = title[:len(title)-1]
		}
		if len(title) > 0 && title[len(title)-1]&0x80 != 0 {
			title = title[:len(title)-1]
		}
	}
	type ent struct {
		key  string
		fmt  uint16
		data []byte
		max  uint32
	}
	str := func(s string, max uint32) []byte { b := append([]byte(s), 0); return b }
	i32 := func(v uint32) []byte { b := make([]byte, 4); binary.LittleEndian.PutUint32(b, v); return b }
	es := []ent{
		{"APP_VER", 0x0204, str("01.00", 8), 8},
		{"ATTRIBUTE", 0x0404, i32(0x85), 4},
		{"BOOTABLE", 0x0404, i32(1), 4},
		{"CATEGORY", 0x0204, str("DG", 4), 4},
		{"PARENTAL_LEVEL", 0x0404, i32(0), 4},
		{"PS3_SYSTEM_VER", 0x0204, str("01.8000", 8), 8},
		{"RESOLUTION", 0x0404, i32(63), 4},
		{"SOUND_FORMAT", 0x0404, i32(279), 4},
		{"TITLE", 0x0204, str(title, 128), 128},
		{"TITLE_ID", 0x0204, str("MANAGUNZ0", 16), 16},
		{"VERSION", 0x0204, str("01.00", 8), 8},
	}
	sort.Slice(es, func(i, j int) bool { return es[i].key < es[j].key })
	var keys bytes.Buffer
	koff := make([]int, len(es))
	for i, e := range es {
		koff[i] = keys.Len()
		keys.WriteString(e.key)
		keys.WriteByte(0)
	}
	for keys.Len()%4 != 0 {
		keys.WriteByte(0)
	}
	keyStart := 20 + 16*len(es)
	dataStart := keyStart + keys.Len()
	var hdr, data bytes.Buffer
	hdr.Write([]byte{0, 'P', 'S', 'F'})
	binary.Write(&hdr, binary.LittleEndian, uint32(0x0101))
	binary.Write(&hdr, binary.LittleEndian, uint32(keyStart))
	binary.Write(&hdr, binary.LittleEndian, uint32(dataStart))
	binary.Write(&hdr, binary.LittleEndian, uint32(len(es)))
	for i, e := range es {
		binary.Write(&hdr, binary.LittleEndian, uint16(koff[i]))
		binary.Write(&hdr, binary.LittleEndian, e.fmt)
		binary.Write(&hdr, binary.LittleEndian, uint32(len(e.data)))
		binary.Write(&hdr, binary.LittleEndian, e.max)
		binary.Write(&hdr, binary.LittleEndian, uint32(data.Len()))
		d := make([]byte, e.max)
		copy(d, e.data)
		data.Write(d)
	}
	hdr.Write(keys.Bytes())
	hdr.Write(data.Bytes())
	return hdr.Bytes()
}

// the ROMs' title files missing on the drive written
func (s *scanner) romTitleFiles(root string) {
	type job struct{ path, title string }
	var todo []job
	made := map[string]bool{}
	for _, g := range s.games {
		if stopping() {
			return
		}
		if g.kind != "ROM" || g.id == "" {
			continue
		}
		p := filepath.Join(root, romSFODir, filepath.FromSlash(romSFOName(g.rel)))
		if _, err := os.Stat(p); err == nil {
			continue
		}
		name := g.rel[strings.LastIndex(g.rel, "/")+1:]
		if e := strings.LastIndex(name, "."); e > 0 {
			name = name[:e]
		}
		d := filepath.Dir(p)
		if !made[d] {
			os.MkdirAll(d, 0755)
			made[d] = true
		}
		todo = append(todo, job{p, name})
	}
	n := len(todo)
	if n == 0 {
		return
	}
	jobs := make(chan job)
	var done, failed int64
	var wg sync.WaitGroup
	for w := 0; w < romReaders; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if !stopping() && os.WriteFile(j.path, makeSFO(j.title), 0644) != nil {
					atomic.AddInt64(&failed, 1)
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
					setProgress(fmt.Sprintf("Writing the ROMs' titles (the XMB's ROM disc) : %d / %d", d, n), d, n)
				} else {
					fmt.Printf("\r  %d / %d ROM titles written", d, n)
				}
			}
		}
	}()
	for _, j := range todo {
		if stopping() {
			break
		}
		jobs <- j
	}
	close(jobs)
	wg.Wait()
	close(stop)
	logf("  %d ROM titles written in %s (for the XMB's ROM disc)%s\n", n, romSFODir, map[bool]string{true: fmt.Sprintf(", %d failed", failed), false: ""}[failed > 0])
}
