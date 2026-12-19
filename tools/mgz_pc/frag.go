package main

// Fragmented games (user 12-05 : in the PC tool, as automatic as it can be) : each disc image in the drives' game folders
// has its pieces counted on the drive ; the ones in over fragMin pieces are copied, the most split first, to a new file
// on the same drive (its whole size reserved first : the drive gives it its biggest free runs), read back and compared
// with the original, its pieces counted : fewer -> it takes the original's place ; else the copy is deleted. Never two
// copies of a game at the end. A game tried before and not made better (a full drive) isn't copied again
// (ManaGunZ_pc_fragmented_tried.txt at the drive's root ; delete it to try them all again).

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var fragMin = 100

var fragDirs = map[string][]string{
	"PS3ISO": {".iso"},
	"PS2ISO": {".iso", ".bin"},
	"PSXISO": {".bin", ".iso", ".img", ".mdf"},
	"PSPISO": {".iso"},
}

type fragGame struct {
	path   string
	rel    string
	size   int64
	pieces int
}

const fragTriedName = "ManaGunZ_pc_fragmented_tried.txt"

func fragTried(root string) map[string]int64 {
	m := map[string]int64{}
	f, err := os.Open(filepath.Join(root, fragTriedName))
	if err != nil {
		return m
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		p := strings.Split(sc.Text(), "\t")
		if len(p) == 2 {
			if n, err := strconv.ParseInt(p[1], 10, 64); err == nil {
				m[p[0]] = n
			}
		}
	}
	return m
}

func fragTriedAdd(root, rel string, size int64) {
	f, err := os.OpenFile(filepath.Join(root, fragTriedName), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	fmt.Fprintf(f, "%s\t%d\n", rel, size)
	f.Close()
}

// every disc image of the game folders (their sub-folders too : letter groups), with its pieces
func fragScan(root string) (games []fragGame, unknown int) {
	var all []fragGame
	for dir, exts := range fragDirs {
		base := filepath.Join(root, dir)
		filepath.Walk(base, func(p string, fi os.FileInfo, err error) error {
			if err != nil || fi.IsDir() || fi.Size() < 1<<20 {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			for _, e := range exts {
				if ext == e {
					rel, _ := filepath.Rel(root, p)
					all = append(all, fragGame{path: p, rel: filepath.ToSlash(rel), size: fi.Size()})
					break
				}
			}
			return nil
		})
	}
	for i := range all {
		if atomic.LoadInt32(&stopReq) != 0 {
			break
		}
		setProgress("Counting the pieces of each game ("+root+")", i, len(all))
		n, err := filePieces(all[i].path)
		if err != nil {
			unknown++
			continue
		}
		all[i].pieces = n
		games = append(games, all[i])
	}
	return
}

// the copy, read back, compared ; its pieces ; it takes the original's place when better
func fragFix(root string, g fragGame) (string, error) {
	free, _ := diskFree(filepath.Dir(g.path))
	if free > 0 && free < uint64(g.size)+(1<<30) {
		return "skipped : not enough free space for a copy (needs the game's size + 1 GB)", nil
	}
	tmp := g.path + ".fixing"
	os.Remove(tmp)
	src, err := os.Open(g.path)
	if err != nil {
		return "", err
	}
	defer src.Close()
	dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return "", err
	}
	fail := func(e error) (string, error) { dst.Close(); os.Remove(tmp); return "", e }
	preallocate(dst, g.size)
	h1 := sha1.New()
	buf := make([]byte, 8<<20)
	var done int64
	t0 := time.Now()
	for {
		if atomic.LoadInt32(&stopReq) != 0 {
			return fail(fmt.Errorf("stopped"))
		}
		n, er := src.Read(buf)
		if n > 0 {
			h1.Write(buf[:n])
			if _, ew := dst.Write(buf[:n]); ew != nil {
				return fail(ew)
			}
			done += int64(n)
			if done%(128<<20) < int64(n) {
				dst.Sync()
				mbs := float64(done) / (1 << 20) / time.Since(t0).Seconds()
				setProgress(fmt.Sprintf("Copying %s (%.0f MB/s)", filepath.Base(g.path), mbs), int(done>>20), int(g.size>>20))
			}
		}
		if er == io.EOF {
			break
		}
		if er != nil {
			return fail(er)
		}
	}
	if done != g.size {
		return fail(fmt.Errorf("copied %d of %d bytes", done, g.size))
	}
	dst.Sync()
	if _, err := dst.Seek(0, 0); err != nil {
		return fail(err)
	}
	h2 := sha1.New()
	var chk int64
	t1 := time.Now()
	for {
		if atomic.LoadInt32(&stopReq) != 0 {
			return fail(fmt.Errorf("stopped"))
		}
		n, er := dst.Read(buf)
		h2.Write(buf[:n])
		chk += int64(n)
		if chk%(128<<20) < int64(n) { // (the copy read back : its own bar, else the bar sat at 100 % for minutes)
			mbs := float64(chk) / (1 << 20) / time.Since(t1).Seconds()
			setProgress(fmt.Sprintf("Checking the copy of %s against the original (%.0f MB/s)", filepath.Base(g.path), mbs), int(chk>>20), int(g.size>>20))
		}
		if er == io.EOF {
			break
		}
		if er != nil {
			return fail(er)
		}
	}
	dst.Close()
	if !bytes.Equal(h1.Sum(nil), h2.Sum(nil)) {
		os.Remove(tmp)
		return "", fmt.Errorf("the copy read back differs from the original : kept the original")
	}
	setProgress("Counting the copy's pieces : "+filepath.Base(g.path), int(g.size>>20), int(g.size>>20))
	np, err := filePieces(tmp)
	if err != nil || np >= g.pieces {
		os.Remove(tmp)
		fragTriedAdd(root, g.rel, g.size)
		return fmt.Sprintf("kept as it was : the copy wasn't better (%d pieces ; more free space gives fewer)", np), nil
	}
	old := g.path + ".old"
	if err := os.Rename(g.path, old); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, g.path); err != nil {
		os.Rename(old, g.path)
		os.Remove(tmp)
		return "", err
	}
	os.Remove(old)
	return fmt.Sprintf("fixed : %d -> %d pieces", g.pieces, np), nil
}

// the selected drives : counted, then the ones over fragMin fixed (fix false : only listed)
func fragRun(roots []string, fix bool) int {
	failed := 0
	for _, root := range roots {
		// a copy left by a stop or a crash : the original is still there
		for dir := range fragDirs {
			filepath.Walk(filepath.Join(root, dir), func(p string, fi os.FileInfo, err error) error {
				if err == nil && !fi.IsDir() && strings.HasSuffix(p, ".fixing") {
					os.Remove(p)
				}
				return nil
			})
		}
		logf("%s : counting the pieces of each game ...\n", root)
		games, unknown := fragScan(root)
		if len(games) == 0 && unknown > 0 {
			logf("  this drive can't tell its files' pieces (%d games) : nothing to do here\n", unknown)
			continue
		}
		tried := fragTried(root)
		var list []fragGame
		skippedTried := 0
		for _, g := range games {
			if g.pieces > fragMin {
				if s, ok := tried[g.rel]; ok && s == g.size {
					skippedTried++
					continue
				}
				list = append(list, g)
			}
		}
		sort.Slice(list, func(i, j int) bool { return list[i].pieces > list[j].pieces })
		var total int64
		for _, g := range list {
			total += g.size
		}
		logf("  %d games checked : %d in over %d pieces (%.0f GB)", len(games), len(list), fragMin, float64(total)/(1<<30))
		if skippedTried > 0 {
			logf(" ; %d tried before and not made better (delete %s to try them again)", skippedTried, fragTriedName)
		}
		logln()
		if len(list) == 0 || !fix {
			for _, g := range list {
				logf("    %5d pieces  %s\n", g.pieces, g.rel)
			}
			continue
		}
		for i, g := range list {
			if atomic.LoadInt32(&stopReq) != 0 {
				logln("Stopped : the games done so far are kept, the one being copied is left as it was.")
				return failed
			}
			logf("  [%d/%d] %s (%d pieces, %.1f GB) : ", i+1, len(list), g.rel, g.pieces, float64(g.size)/(1<<30))
			msg, err := fragFix(root, g)
			if err != nil {
				failed++
				logf("not fixed : %v\n", err)
				continue
			}
			logln(msg)
		}
	}
	logln("Done. Back on the PS3 (NTFS / exFAT drives) : ManaGunZ Mod > Settings > Drives & HDD Cache > Rebuild NTFS / exFAT maps after defrag : the fixed games' maps made again in seconds (nothing copied), else their XMB mounts fail.")
	return failed
}
