// The webMAN XMB folders' icons (ManaGunZ's xmb_game_icon) : a PS1 / PS2 / PSP / PS3 game's 2D cover at its box's shape in a
// transparent PNG, covers/xmbfit/<ID>.PNG. Made on the PS3 they took most of the "webMAN XMB folders" time
// (a cover read, resized and saved as a PNG each) : made here and put in the covers pkg, the PS3 finds them made.
package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

func iconSystem(system string) bool {
	return system == "PS1" || system == "PS2" || system == "PSP" || system == "PS3"
}

// as make_icon_fit_sz / make_icon_sq on the PS3 : a PSP cover fitted in a transparent 260x300 at its own shape ; PS1 / PS2 / PS3 on a
// transparent 300x300 (the XMB draws these pictures in a square), PS1 with the left strip of a CD case, which its covers don't have
func makeXMBIcon(cover, out string, system string) error {
	f, err := os.Open(cover)
	if err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	W, H, mw, mh := 300, 300, 296, 292
	if system == "PSP" {
		W, H, mw, mh = 260, 300, 260, 300
	}
	b := src.Bounds()
	w, h := mw, b.Dy()*mw/b.Dx()
	if h > mh {
		h = mh
		w = b.Dx() * mh / b.Dy()
	}
	if system == "PS1" {
		w, h = 258, 258
	}
	x, y := (W-w)/2, (H-h)/2
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	if system == "PS1" {
		x = 40
		for j := 0; j < h; j++ {
			for i := 2; i < 40; i++ {
				c := uint8(0x3A - 0x26*j/h)
				if i >= 38 {
					c = 0x6A
				}
				dst.SetRGBA(i, y+j, color.RGBA{c, c, c, 255})
			}
		}
	}
	draw.Draw(dst, image.Rect(x, y, x+w, y+h), resize(src, w, h), image.Point{}, draw.Src)
	if err := os.MkdirAll(filepath.Dir(out), 0755); err != nil {
		return err
	}
	o, err := os.Create(out)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression} // (the PC is quick : a smaller pkg)
	err = enc.Encode(o, dst)
	if cerr := o.Close(); err == nil {
		err = cerr
	}
	return err
}

// the icons of the covers in coversDir (this pkg's), the PS2 / PSP / PS3 games of the list ; an icon there already
// (an earlier run) and not older than its cover : kept
func makeIcons(games []game, coversDir string) int {
	n := 0
	seen := map[string]bool{}
	for _, g := range games {
		id := strings.ToUpper(g.id)
		if !iconSystem(g.system) || !usableID(g.id) || seen[id] {
			continue
		}
		seen[id] = true
		cover := filepath.Join(coversDir, covSub(id), id+".JPG")
		cst, err := os.Stat(cover)
		if err != nil {
			continue
		}
		out := filepath.Join(coversDir, "xmbfit", covSub(id), id+".PNG")
		if ost, err := os.Stat(out); err == nil && !ost.ModTime().Before(cst.ModTime()) {
			continue
		}
		if makeXMBIcon(cover, out, g.system) == nil {
			n++
			if n%200 == 0 {
				setProgress("Making the XMB icons", n, 0)
			}
		}
	}
	return n
}

var _ = jpeg.Decode // (the covers are JPEGs : their decoder registered)

// (user 12-09 : no FTP needed) ManaGunZ Mod's webMAN folders job lists the PS1 / PS2 / PS3 / PSP games left without their
// XMB icon (ManaGunZ_xmb_icons_list.txt, exported with the covers list, next to it) : their covers downloaded here and made
// into icons for the pkg (the covers themselves aren't put in it : the PS3 has them). -1 : no such list.
func iconsFromList(listPath string, coversDir, work string, jobs int) int {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(listPath), "ManaGunZ_xmb_icons_list.txt"))
	if err != nil {
		return -1
	}
	var todo []game
	seen := map[string]bool{}
	for _, g := range parseList(data) {
		id := strings.ToUpper(g.id)
		if !iconSystem(g.system) || !usableID(g.id) || seen[id] {
			continue
		}
		seen[id] = true
		if _, err := os.Stat(filepath.Join(coversDir, "xmbfit", covSub(id), id+".PNG")); err == nil {
			continue // (made from a cover downloaded in this run)
		}
		todo = append(todo, g)
	}
	logf("  %d games without their XMB icon on the PS3 (ManaGunZ_xmb_icons_list.txt) : their covers downloaded, icons made here\n", len(todo))
	return iconsForGames(todo, coversDir, work, jobs)
}

// (12-11 user : no FTP) no icons list (the XMB folders never built on the PS3) : every PS1 / PS2 / PS3 / PSP game whose cover
// ManaGunZ Mod has gets its XMB icon made here, from its cover downloaded (the PS3 doesn't make them when the folders are built)
func iconsForCovered(games []game, coversDir, work string, jobs int) int {
	var todo []game
	seen := map[string]bool{}
	for _, g := range games {
		id := strings.ToUpper(g.id)
		if g.has2D != "yes" || !iconSystem(g.system) || !usableID(g.id) || seen[id] {
			continue
		}
		seen[id] = true
		if _, err := os.Stat(filepath.Join(coversDir, "xmbfit", covSub(id), id+".PNG")); err == nil {
			continue
		}
		todo = append(todo, g)
	}
	logf("  No list of the games without an XMB icon (the XMB folders not built yet) : %d games with a cover get theirs made here\n", len(todo))
	return iconsForGames(todo, coversDir, work, jobs)
}

func iconsForGames(todo []game, coversDir, work string, jobs int) int {
	if len(todo) == 0 {
		return 0
	}
	os.MkdirAll(work, 0755)
	if jobs < 1 {
		jobs = 4
	}
	var mu sync.Mutex
	made, done := 0, 0
	ch := make(chan game)
	var wg sync.WaitGroup
	for w := 0; w < jobs; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for g := range ch {
				id := strings.ToUpper(g.id)
				ok := false
				// a cover this run downloaded : used ; else looked for on the covers sites
				cover := filepath.Join(coversDir, covSub(id), id+".JPG")
				if _, err := os.Stat(cover); err != nil {
					cover = ""
					if img, _ := find2D(g); img != nil {
						sz := size2D[g.system]
						tmp := filepath.Join(work, id+".JPG")
						if saveJPEG(resize(img, sz[0], sz[1]), tmp) == nil {
							cover = tmp
						}
					}
				}
				if cover != "" && makeXMBIcon(cover, filepath.Join(coversDir, "xmbfit", covSub(id), id+".PNG"), g.system) == nil {
					ok = true
				}
				if cover != "" && strings.HasPrefix(cover, work) {
					os.Remove(cover)
				}
				mu.Lock()
				done++
				if ok {
					made++
				}
				setProgress("Making the XMB icons the PS3 hasn't got", done, len(todo))
				mu.Unlock()
			}
		}()
	}
	for _, g := range todo {
		ch <- g
	}
	close(ch)
	wg.Wait()
	os.RemoveAll(work)
	return made
}

// ManaGunZ Mod's sub-folder for a 2D cover or an XMB icon : "c" + the low 2 hex digits of the ID's FNV-1a (upper case),
// as cov_bucket on the PS3 (256 folders) ; covers/c3F/<ID>.JPG, covers/xmbfit/c3F/<ID>.PNG
func covSub(id string) string {
	h := uint32(2166136261)
	for _, c := range []byte(strings.ToUpper(id)) {
		h ^= uint32(c)
		h *= 16777619
	}
	const hx = "0123456789ABCDEF"
	return "c" + string([]byte{hx[(h>>4)&15], hx[h&15]})
}
