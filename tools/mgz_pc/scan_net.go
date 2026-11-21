package main

import (
	"io"
	"net"
	"strings"
	"time"
)

func (f *ftpConn) mkd(path string) { f.cmd("MKD " + path) }

// the PS3 with ManaGunZ (addr "" : looked for on the network), nil none
func findManaGunZ(addr string) *ps3 {
	var p *ps3
	if addr != "" {
		if !strings.Contains(addr, ":") {
			for _, port := range []string{"21", "2121"} {
				if p = checkPS3(net.JoinHostPort(addr, port)); p != nil && p.mgz != "" {
					break
				}
			}
		} else {
			p = checkPS3(addr)
		}
	} else {
		logln("\nLooking for the PS3 on the network (webMAN's or ManaGunZ's FTP server) ...")
		for _, q := range findPS3s() {
			if q.mgz != "" {
				p = q
				break
			}
		}
	}
	if p == nil || p.mgz == "" {
		logln("  No PS3 with ManaGunZ found on the network (off, or no FTP server) : the list is left on the drive instead,")
		logln("  and the covers are checked on the PS3 (its covers folders can't be seen from here).")
		return nil
	}
	logf("  The PS3 : %s (ManaGunZ : %s)\n", p.addr, p.mgz)
	return p
}

// a folder's file names on the PS3 (LIST : NLST's 30 s weren't enough for ManaGunZ's covers folder)
func (f *ftpConn) names(path string) map[string]bool {
	out := map[string]bool{}
	d, err := f.pasv()
	if err != nil {
		return out
	}
	defer d.Close()
	code, _, err := f.cmd("LIST " + path)
	if err != nil || (code != 150 && code != 125) {
		return out
	}
	d.SetDeadline(time.Now().Add(10 * time.Minute))
	data, _ := io.ReadAll(d)
	d.Close()
	f.reply()
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		p := strings.Fields(l)
		if len(p) < 9 || strings.HasPrefix(p[0], "d") {
			continue
		}
		out[strings.Join(p[8:], " ")] = true
	}
	return out
}

// the covers on the PS3's internal drive (the folders ManaGunZ looks in : Have_GAMEPIC), by their full path
func hddCovers(p *ps3) map[string]bool {
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		return nil
	}
	defer f.close()
	all := map[string]bool{}
	for _, dir := range []string{"/dev_hdd0/game/" + p.mgz + "/USRDIR/covers", "/dev_hdd0/game/" + p.mgz + "/USRDIR/covers/3D",
		"/dev_hdd0/tmp/covers", "/dev_hdd0/game/BLES80608/USRDIR/covers", "/dev_hdd0/game/BLES80608/USRDIR/covers_retro/psx"} {
		n := f.names(dir)
		for k := range n {
			all[dir+"/"+k] = true
		}
		logf("  covers on the PS3 : %s : %d files\n", dir, len(n))
	}
	return all
}

// the lists into ManaGunZ's folder on the PS3 ; put sends one ; YES when the PS3 got them all
func sendLists(p *ps3, each func(put func(name string, data []byte) error) int) bool {
	if p == nil {
		return false
	}
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		logf("  Couldn't connect : %v\n", err)
		return false
	}
	defer f.close()
	dir := "/dev_hdd0/game/" + p.mgz + "/USRDIR/setting/pc_scan"
	f.mkd(dir)
	n := 0
	total := each(func(name string, data []byte) error {
		n++
		return f.stor(dir+"/"+name, data)
	})
	return total == n && n > 0
}
