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

// ManaGunZ's covers / icons folder : its files and the ones in its sub-folders (covers/c<hex>/ : ManaGunZ Mod moves its
// covers there, cov_path ; the PC's pkg puts them in the main folder, the PS3 moves them in at its next start)
func (f *ftpConn) coverNames(path string) map[string]bool {
	out := f.names(path)
	for _, sub := range f.dirs(path) {
		if len(sub) < 2 || len(sub) > 5 || sub[0] != 'c' {
			continue
		}
		hex := true
		for _, c := range sub[1:] {
			if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'F') {
				hex = false
			}
		}
		if !hex {
			continue
		}
		for n := range f.names(path + "/" + sub) {
			out[n] = true
		}
	}
	return out
}

// a folder's sub-folders' names on the PS3
func (f *ftpConn) dirs(path string) []string {
	var out []string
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
		if len(p) < 9 || !strings.HasPrefix(p[0], "d") {
			continue
		}
		out = append(out, strings.Join(p[8:], " "))
	}
	return out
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
