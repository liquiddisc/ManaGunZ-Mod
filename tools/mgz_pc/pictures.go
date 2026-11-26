package main

// XMB pictures : the big picture next to a ROM on the PS3's XMB (PIC0), made here instead of on the PS3 (~2.5 s each
// there). ManaGunZ Mod's folders job writes the ones still missing in setting/pic0_wanted.txt ("<name>\t<cover on the
// PS3>") ; each is made as ManaGunZ makes it (pic0_from_file : 1000 x 560, transparent, the cover fitted in 540 high,
// 500 wide at most, 20 from the right, in the middle) and put in /dev_hdd0/tmp/mgz_pic0, where the XMB entries copy it from.

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

const pic0Dir = "/dev_hdd0/tmp/mgz_pic0"

func pic0Make(cover image.Image) ([]byte, error) {
	const W, H = 1000, 560
	b := cover.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return nil, fmt.Errorf("empty picture")
	}
	h := H - 20
	w := b.Dx() * h / b.Dy()
	if w > W/2 {
		w = W / 2
		h = b.Dy() * w / b.Dx()
	}
	if w < 1 || h < 1 {
		return nil, fmt.Errorf("too small")
	}
	sm := resize(cover, w, h)
	out := image.NewNRGBA(image.Rect(0, 0, W, H)) // (transparent)
	x0, y0 := W-w-20, (H-h)/2
	draw.Draw(out, image.Rect(x0, y0, x0+w, y0+h), sm, sm.Bounds().Min, draw.Src)
	// (opaque, as ManaGunZ's : its alpha byte set to 0xFF)
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			out.Pix[y*out.Stride+x*4+3] = 0xFF
		}
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// the cover from the PS3 : the path given, else the other picture kinds next to the ROM (.png .PNG .jpg .JPG)
func pic0Cover(f *ftpConn, src string) (image.Image, error) {
	cands := []string{src}
	if !strings.Contains(src, "/USRDIR/covers/") {
		base := strings.TrimSuffix(src, path.Ext(src))
		for _, e := range []string{".png", ".PNG", ".jpg", ".JPG"} {
			if base+e != src {
				cands = append(cands, base+e)
			}
		}
	}
	var last error
	for _, c := range cands {
		data, err := f.retr(c)
		if err != nil || len(data) == 0 {
			last = fmt.Errorf("not there : %s", c)
			continue
		}
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			last = err
			continue
		}
		return img, nil
	}
	return nil, last
}

// picturesRun : the missing XMB pictures made and sent to the PS3 ; ip "" : looked for on the network
func picturesRun(ip string, jobs int) error {
	p := findManaGunZ(ip)
	if p == nil {
		logln("\nNo PS3 with ManaGunZ Mod answered. Check that it's on and connected, with webMAN running\n" +
			"(or ManaGunZ Mod open), or type its IP address.")
		return fmt.Errorf("no PS3")
	}
	home := "/dev_hdd0/game/" + p.mgz + "/USRDIR"
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		logln("Can't connect :", err)
		return err
	}
	setProgress("Reading the list of the missing XMB pictures", 0, 0)
	data, err := f.retr(home + "/setting/pic0_wanted.txt")
	if err != nil || len(data) == 0 {
		f.close()
		logln("\nNo list of missing XMB pictures on the PS3 yet (or none missing).\n" +
			"On the PS3 : ManaGunZ Mod > make the webMAN XMB folders once (it writes the list), then start this again.")
		return fmt.Errorf("no list")
	}
	f.cmd("MKD " + pic0Dir)
	have := f.names(pic0Dir)
	f.close()
	type want struct{ name, src string }
	var todo []want
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		fl := strings.SplitN(line, "\t", 2)
		if len(fl) != 2 || fl[0] == "" || fl[1] == "" || have[fl[0]] {
			continue
		}
		todo = append(todo, want{fl[0], fl[1]})
	}
	logf("  XMB pictures to make : %d (%d made before)\n", len(todo), len(have))
	if len(todo) == 0 {
		logln("Nothing to do : every ROM with a cover has its XMB picture.")
		return nil
	}
	if jobs < 1 {
		jobs = 4
	}
	var mu sync.Mutex
	done, made, failed := 0, 0, 0
	t0 := time.Now()
	ch := make(chan want)
	var wg sync.WaitGroup
	for k := 0; k < jobs; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := ftpDial(p.addr, 10*time.Second)
			if err != nil {
				for range ch {
					mu.Lock()
					done++
					failed++
					mu.Unlock()
				}
				return
			}
			defer c.close()
			for w := range ch {
				ok := false
				if img, err := pic0Cover(c, w.src); err == nil {
					if pb, err := pic0Make(img); err == nil && c.stor(pic0Dir+"/"+w.name, pb) == nil {
						ok = true
					}
				}
				mu.Lock()
				done++
				if ok {
					made++
				} else {
					failed++
				}
				if done%25 == 0 || done == len(todo) {
					setProgress("Making the XMB pictures and sending them to the PS3", done, len(todo))
				}
				if done%200 == 0 {
					logf("  %d / %d (%d made, %d without a cover found)\n", done, len(todo), made, failed)
				}
				mu.Unlock()
			}
		}()
	}
	for _, w := range todo {
		ch <- w
	}
	close(ch)
	wg.Wait()
	logf("\nDone in %s : %d XMB pictures made and sent to the PS3, %d without a cover found.\n"+
		"They show on the XMB right away (no need to make the folders again).\n", time.Since(t0).Round(time.Second), made, failed)
	return nil
}

// "mgz_pc pictures [-ps3 IP] [-j N]"
func picturesMain(args []string) {
	fs := flag.NewFlagSet("pictures", flag.ExitOnError)
	ip := fs.String("ps3", "", "the PS3's IP address (else it's looked for on the network)")
	j := fs.Int("j", 4, "pictures at the same time")
	fs.Parse(args)
	if picturesRun(*ip, *j) != nil {
		os.Exit(1)
	}
}
