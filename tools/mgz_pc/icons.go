// The webMAN XMB folders' icons (ManaGunZ's xmb_game_icon) : a PS2 / PSP / PS3 game's 2D cover at its box's shape in a
// transparent 260x300 PNG, covers/xmbfit/<ID>.PNG. Made on the PS3 they took most of the "webMAN XMB folders" time
// (a cover read, resized and saved as a PNG each) : made here and put in the covers pkg, the PS3 finds them made.
package main

import (
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func iconSystem(system string) bool { return system == "PS2" || system == "PSP" || system == "PS3" }

// make_icon_fit_sz(img, dst, 260, 300, PS3 ? 237 : 0, PS3 ? 300 : 0) : the cover fitted in 260x300 at its own shape,
// centred, opaque, the rest transparent ; a PS3 cover (stored 260x300) narrowed to a Blu-ray case's 237x300
func makeXMBIcon(cover, out string, ps3 bool) error {
	f, err := os.Open(cover)
	if err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	const W, H = 260, 300
	b := src.Bounds()
	w, h := W, b.Dy()*W/b.Dx()
	if h > H {
		h = H
		w = b.Dx() * H / b.Dy()
	}
	if ps3 {
		w, h = 237, 300
	}
	small := resize(src, w, h)
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	draw.Draw(dst, image.Rect((W-w)/2, (H-h)/2, (W-w)/2+w, (H-h)/2+h), small, image.Point{}, draw.Src)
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
		if makeXMBIcon(cover, out, g.system == "PS3") == nil {
			n++
			if n%200 == 0 {
				setProgress("Making the XMB icons", n, 0)
			}
		}
	}
	return n
}

// the covers already on the PS3 without an icon (its covers/xmbfit) : read over FTP, their icons made in coversDir/xmbfit
// (the covers themselves aren't put in the pkg : they're on the PS3)
func iconsFromPS3(ps3Addr string, games []game, coversDir, work string) int {
	p := findManaGunZ(ps3Addr)
	if p == nil {
		logln("  No PS3 answered on the network : the icons of the covers already on the PS3 not made.")
		return 0
	}
	home := "/dev_hdd0/game/" + p.mgz + "/USRDIR/covers"
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		logln("  Can't connect :", err)
		return 0
	}
	defer func() {
		if f != nil {
			f.close()
		}
	}()
	logln("  Reading the PS3's covers and icons folders ...")
	have := map[string]bool{}
	for n := range f.coverNames(home) {
		have[strings.ToUpper(n)] = true
	}
	icons := map[string]bool{}
	for n := range f.coverNames(home + "/xmbfit") {
		icons[strings.ToUpper(n)] = true
	}
	var todo []game
	seen := map[string]bool{}
	for _, g := range games {
		id := strings.ToUpper(g.id)
		if !iconSystem(g.system) || !usableID(g.id) || seen[id] {
			continue
		}
		seen[id] = true
		if !have[id+".JPG"] || icons[id+".PNG"] {
			continue
		}
		if _, err := os.Stat(filepath.Join(coversDir, "xmbfit", covSub(id), id+".PNG")); err == nil {
			continue
		}
		todo = append(todo, g)
	}
	logf("  %d covers on the PS3 without an icon : read and made into icons here\n", len(todo))
	made := 0
	os.MkdirAll(work, 0755)
	for i, g := range todo {
		id := strings.ToUpper(g.id)
		data, err := f.retr(home + "/" + covSub(id) + "/" + id + ".JPG") // (its sub-folder, else the main folder)
		if err != nil || len(data) == 0 {
			if d2, e2 := f.retr(home + "/" + id + ".JPG"); e2 == nil && len(d2) > 0 {
				data, err = d2, nil
			}
		}
		if err != nil { // (the connection dropped : again, once)
			f.close()
			if f, err = ftpDial(p.addr, 10*time.Second); err != nil {
				f = nil
				logln("  Lost the connection to the PS3 :", made, "icons made")
				break
			}
			if data, err = f.retr(home + "/" + id + ".JPG"); err != nil {
				continue
			}
		}
		tmp := filepath.Join(work, id+".JPG")
		if os.WriteFile(tmp, data, 0644) != nil {
			continue
		}
		if makeXMBIcon(tmp, filepath.Join(coversDir, "xmbfit", covSub(id), id+".PNG"), g.system == "PS3") == nil {
			made++
		}
		os.Remove(tmp)
		setProgress("XMB icons of the covers on the PS3", i+1, len(todo))
		if (i+1)%500 == 0 {
			logf("  %d / %d\n", i+1, len(todo))
		}
	}
	os.RemoveAll(work)
	return made
}

var _ = jpeg.Decode // (the covers are JPEGs : their decoder registered)
