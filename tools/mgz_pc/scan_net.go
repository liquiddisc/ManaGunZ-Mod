package main

import (
	"io"
	"net"
	"strings"
	"time"
)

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
