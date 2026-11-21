package main

import (
	"net"
	"strings"
	"time"
)

func (f *ftpConn) mkd(path string) { f.cmd("MKD " + path) }

// the lists into ManaGunZ's folder on the PS3 (addr "" : looked for) ; put sends one ; YES when the PS3 got them all
func sendLists(addr string, each func(put func(name string, data []byte) error) int) bool {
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
		logln("  No PS3 with ManaGunZ found on the network (off, or no FTP server) : the list is left on the drive instead.")
		return false
	}
	logf("  The PS3 : %s (ManaGunZ : %s)\n", p.addr, p.mgz)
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
