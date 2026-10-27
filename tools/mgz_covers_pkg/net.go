// Network mode : the PS3 is found on the home network (webMAN's or ManaGunZ's FTP server), the
// covers list is read from ManaGunZ's folder and the covers are put straight into it. Nothing
// to copy by hand, no pkg to install.
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------------------------------------------------------------- a small FTP client

type ftpConn struct {
	c    net.Conn
	r    *bufio.Reader
	host string
}

func ftpDial(addr string, timeout time.Duration) (*ftpConn, error) {
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, err
	}
	host, _, _ := net.SplitHostPort(addr)
	f := &ftpConn{c: c, r: bufio.NewReader(c), host: host}
	c.SetDeadline(time.Now().Add(5 * time.Second))
	code, _, err := f.reply()
	if err != nil || code != 220 {
		c.Close()
		return nil, fmt.Errorf("not an FTP server")
	}
	if code, _, err = f.cmd("USER anonymous"); err == nil && code == 331 {
		code, _, err = f.cmd("PASS anonymous")
	}
	if err != nil || code != 230 {
		c.Close()
		return nil, fmt.Errorf("FTP login refused")
	}
	f.cmd("TYPE I")
	c.SetDeadline(time.Time{})
	return f, nil
}

// one reply : "123 text", or "123-..." lines up to "123 ..."
func (f *ftpConn) reply() (int, string, error) {
	line, err := f.r.ReadString('\n')
	if err != nil {
		return 0, "", err
	}
	line = strings.TrimRight(line, "\r\n")
	if len(line) < 3 {
		return 0, line, fmt.Errorf("bad FTP reply")
	}
	code, err := strconv.Atoi(line[:3])
	if err != nil {
		return 0, line, err
	}
	if len(line) > 3 && line[3] == '-' {
		end := line[:3] + " "
		for {
			l, err := f.r.ReadString('\n')
			if err != nil {
				return code, line, err
			}
			if strings.HasPrefix(l, end) {
				break
			}
		}
	}
	return code, line, nil
}

func (f *ftpConn) cmd(s string) (int, string, error) {
	f.c.SetDeadline(time.Now().Add(30 * time.Second))
	defer f.c.SetDeadline(time.Time{})
	if _, err := f.c.Write([]byte(s + "\r\n")); err != nil {
		return 0, "", err
	}
	return f.reply()
}

// a data connection (PASV) : to the PS3's own address, whatever the reply says
func (f *ftpConn) pasv() (net.Conn, error) {
	code, line, err := f.cmd("PASV")
	if err != nil || code != 227 {
		return nil, fmt.Errorf("PASV refused : %s", line)
	}
	a, b := strings.Index(line, "("), strings.Index(line, ")")
	if a < 0 || b < a {
		return nil, fmt.Errorf("PASV : %s", line)
	}
	p := strings.Split(line[a+1:b], ",")
	if len(p) != 6 {
		return nil, fmt.Errorf("PASV : %s", line)
	}
	hi, _ := strconv.Atoi(strings.TrimSpace(p[4]))
	lo, _ := strconv.Atoi(strings.TrimSpace(p[5]))
	return net.DialTimeout("tcp", net.JoinHostPort(f.host, strconv.Itoa(hi*256+lo)), 10*time.Second)
}

func (f *ftpConn) retr(path string) ([]byte, error) {
	d, err := f.pasv()
	if err != nil {
		return nil, err
	}
	defer d.Close()
	code, line, err := f.cmd("RETR " + path)
	if err != nil || (code != 150 && code != 125) {
		return nil, fmt.Errorf("%s", line)
	}
	d.SetDeadline(time.Now().Add(5 * time.Minute))
	data, err := io.ReadAll(d)
	d.Close()
	if code, line, _ = f.reply(); code != 226 && code != 250 {
		return nil, fmt.Errorf("%s", line)
	}
	return data, err
}

func (f *ftpConn) stor(path string, data []byte) error {
	d, err := f.pasv()
	if err != nil {
		return err
	}
	code, line, err := f.cmd("STOR " + path)
	if err != nil || (code != 150 && code != 125) {
		d.Close()
		return fmt.Errorf("%s", line)
	}
	d.SetDeadline(time.Now().Add(5 * time.Minute))
	_, err = d.Write(data)
	d.Close()
	if code, line, _ = f.reply(); code != 226 && code != 250 {
		return fmt.Errorf("%s", line)
	}
	return err
}

func (f *ftpConn) nlst(path string) []string {
	d, err := f.pasv()
	if err != nil {
		return nil
	}
	defer d.Close()
	code, _, err := f.cmd("NLST " + path)
	if err != nil || (code != 150 && code != 125) {
		return nil
	}
	d.SetDeadline(time.Now().Add(30 * time.Second))
	data, _ := io.ReadAll(d)
	d.Close()
	f.reply()
	var names []string
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			names = append(names, filepath.Base(strings.TrimRight(l, "/")))
		}
	}
	return names
}

// the files of a folder (LIST : NLST's 30 s ended halfway through ManaGunZ's covers folder, 22146 of 24505
// names), without their extension, upper case
func (f *ftpConn) listIDs(path string) map[string]bool {
	d, err := f.pasv()
	if err != nil {
		return nil
	}
	defer d.Close()
	code, _, err := f.cmd("LIST " + path)
	if err != nil || (code != 150 && code != 125) {
		return nil
	}
	d.SetDeadline(time.Now().Add(10 * time.Minute))
	data, err := io.ReadAll(d)
	d.Close()
	if c, _, _ := f.reply(); err != nil || (c != 226 && c != 250) {
		return nil
	}
	ids := map[string]bool{}
	for _, l := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		p := strings.Fields(l)
		if len(p) < 9 || strings.HasPrefix(p[0], "d") {
			continue
		}
		name := strings.Join(p[8:], " ")
		if i := strings.LastIndex(name, "."); i > 0 {
			name = name[:i]
		}
		ids[strings.ToUpper(name)] = true
	}
	return ids
}

func (f *ftpConn) exists(path string) bool {
	code, _, err := f.cmd("SIZE " + path)
	return err == nil && code == 213
}

func (f *ftpConn) close() {
	f.cmd("QUIT")
	f.c.Close()
}

// ---------------------------------------------------------------- finding the PS3

// the home network's addresses (this PC's private IPv4 networks, as /24)
func localNets() []net.IP {
	var bases []net.IP
	seen := map[string]bool{}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := n.IP.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			base := net.IPv4(ip[0], ip[1], ip[2], 0).To4()
			if !seen[base.String()] {
				seen[base.String()] = true
				bases = append(bases, base)
			}
		}
	}
	return bases
}

type ps3 struct {
	addr string // ip:port
	mgz  string // ManaGunZ's folder (its ID), "" when there's none
}

// a PS3 : its FTP server shows /dev_hdd0/game ; ManaGunZ's folder there
func checkPS3(addr string) *ps3 {
	f, err := ftpDial(addr, 3*time.Second)
	if err != nil {
		return nil
	}
	defer f.close()
	games := f.nlst("/dev_hdd0/game")
	if len(games) == 0 {
		return nil
	}
	p := &ps3{addr: addr}
	sort.Slice(games, func(a, b int) bool { return games[a] == "MANAGUNZ0" && games[b] != "MANAGUNZ0" })
	for _, g := range games {
		if len(g) != 9 {
			continue
		}
		if f.exists("/dev_hdd0/game/" + g + "/USRDIR/ManaGunZ.self") {
			p.mgz = g
			break
		}
	}
	return p
}

func findPS3s() []*ps3 {
	var all []*ps3
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 128)
	for _, base := range localNets() {
		logf("Looking for the PS3 on %d.%d.%d.x ...\n", base[0], base[1], base[2])
		for h := 1; h < 255; h++ {
			ip := net.IPv4(base[0], base[1], base[2], byte(h)).String()
			for _, port := range []string{"21", "2121"} {
				addr := net.JoinHostPort(ip, port)
				wg.Add(1)
				go func() {
					defer wg.Done()
					sem <- struct{}{}
					c, err := net.DialTimeout("tcp", addr, 700*time.Millisecond)
					<-sem
					if err != nil {
						return
					}
					c.Close()
					if p := checkPS3(addr); p != nil {
						mu.Lock()
						all = append(all, p)
						mu.Unlock()
					}
				}()
			}
		}
	}
	wg.Wait()
	// one per PS3 : the server where ManaGunZ's folder was found, port 21 first
	sort.Slice(all, func(a, b int) bool { return all[a].addr < all[b].addr })
	best := map[string]*ps3{}
	var order []string
	for _, p := range all {
		host, _, _ := net.SplitHostPort(p.addr)
		q, ok := best[host]
		if !ok {
			order = append(order, host)
			best[host] = p
		} else if q.mgz == "" && p.mgz != "" {
			best[host] = p
		}
	}
	var found []*ps3
	for _, h := range order {
		found = append(found, best[h])
	}
	return found
}

// ---------------------------------------------------------------- the network run

func ask(q string) string {
	logp(q)
	s, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(s)
}

// returns false when no PS3 was found (the caller may try the USB list instead)
func networkRun(ps3Addr string, opt options) bool {
	var p *ps3
	if ps3Addr != "" {
		for _, port := range []string{"21", "2121"} {
			addr := ps3Addr
			if !strings.Contains(addr, ":") {
				addr = net.JoinHostPort(ps3Addr, port)
			}
			if p = checkPS3(addr); p != nil && p.mgz != "" {
				break
			}
			if strings.Contains(ps3Addr, ":") {
				break
			}
		}
		if p == nil {
			logln("No PS3 answered at", ps3Addr, "(is it on, with webMAN, or ManaGunZ open ?)")
			return false
		}
	} else {
		list := findPS3s()
		var withMGZ []*ps3
		for _, q := range list {
			if q.mgz != "" {
				withMGZ = append(withMGZ, q)
			}
		}
		switch {
		case len(withMGZ) == 1:
			p = withMGZ[0]
		case len(withMGZ) > 1 && guiMode:
			p = withMGZ[0]
			logln("\nSeveral PS3s with ManaGunZ : using", p.addr, "(type another one's address in the box to use it)")
		case len(withMGZ) > 1:
			logln("\nSeveral PS3s with ManaGunZ :")
			for i, q := range withMGZ {
				logf("  %d : %s\n", i+1, q.addr)
			}
			n, _ := strconv.Atoi(ask("Which one (number) ? "))
			if n < 1 || n > len(withMGZ) {
				return true
			}
			p = withMGZ[n-1]
		case len(list) > 0:
			p = list[0]
		default:
			if guiMode {
				logln("\nNo PS3 found on the network.\n" +
					"Check that the PS3 is on and connected, with webMAN running (or ManaGunZ open),\n" +
					"or type its IP address in the box (ManaGunZ shows it : FTP ftp://<IP>).")
				return true
			}
			logln("\nNo PS3 found on the network.\n" +
				"Check that the PS3 is on and connected, with webMAN running (or ManaGunZ open),\n" +
				"or type its IP address (ManaGunZ shows it : FTP ftp://<IP>), e.g. 192.168.1.20 :")
			ip := ask("IP (Enter to stop) : ")
			if ip == "" {
				return false
			}
			return networkRun(ip, opt)
		}
	}
	if p.mgz == "" {
		logln("PS3 found at", p.addr, "but not ManaGunZ (no /dev_hdd0/game/*/USRDIR/ManaGunZ.self).")
		return true
	}
	logf("\nPS3 found : %s, ManaGunZ in /dev_hdd0/game/%s\n", p.addr, p.mgz)

	// the list : a connection of its own (the PS3's FTP server closed one left idle during the
	// downloads, and every cover then failed : "PASV refused")
	home := "/dev_hdd0/game/" + p.mgz + "/USRDIR"
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		logln("Can't connect :", err)
		return true
	}
	data, err := f.retr(home + "/setting/covers_list.txt")
	if err != nil || len(data) == 0 {
		f.close()
		logln("\nManaGunZ hasn't made its covers list yet.\n" +
			"Open ManaGunZ once and let it check the covers (it says \"Covers checked\"),\n" +
			"or run Settings > Download covers, then start this again.")
		return true
	}
	games := parseList(data)
	logf("%d games in ManaGunZ's list\n", len(games))
	// what's really in ManaGunZ's covers folders (the list's yes / no can be old : 309 of its 347 PS3 games
	// said "no" with their cover there) : a cover already there isn't downloaded again
	logln("Reading which covers are already on the PS3 ...")
	have2D := f.listIDs(home + "/covers")
	have3D := f.listIDs(home + "/covers/3D")
	f.close()
	if have2D != nil {
		fixed := 0
		for i := range games {
			id := strings.ToUpper(games[i].id)
			if have2D[id] && games[i].has2D != "yes" {
				games[i].has2D = "yes"
				fixed++
			}
			if have3D != nil && have3D[id] {
				games[i].has3D = "yes"
			}
		}
		logf("%d covers on the PS3 ; %d the list said were missing\n\n", len(have2D), fixed)
	} else {
		logf("(couldn't read the PS3's covers folder : the list's yes / no used)\n\n")
	}
	if opt.check {
		n2, n3 := 0, 0
		for _, g := range games {
			if usableID(g.id) && g.has2D != "yes" {
				n2++
			}
			if usableID(g.id) && g.system == "PS3" && g.has3D != "yes" {
				n3++
			}
		}
		logf("Missing (or not checked yet) : %d 2D, %d 3D. (-check : nothing downloaded or sent)\n", n2, n3)
		return true
	}

	// the covers are kept on the PC (ManaGunZ_covers next to the program) : a run stopped halfway
	// doesn't download them again
	coversDir := coversCache()
	logln("Covers kept in", coversDir)
	r := downloadCovers(games, coversDir, opt)
	r.print()
	if len(r.files) == 0 {
		logln("\nNo new covers to put on the PS3.")
		return true
	}

	// to the PS3 : covers/<ID>.JPG, covers/3D/<ID>.jpg ; a new connection, again when it drops
	logln("\nPutting the covers on the PS3 ...")
	f = nil
	connect := func() bool {
		if f != nil {
			f.c.Close()
		}
		for try := 0; try < 3; try++ {
			if c, err := ftpDial(p.addr, 10*time.Second); err == nil {
				f = c
				return true
			}
			time.Sleep(2 * time.Second)
		}
		f = nil
		return false
	}
	if !connect() {
		logln("Can't connect to the PS3 any more : is it still on, with webMAN or ManaGunZ ?")
		return true
	}
	f.cmd("MKD " + home + "/covers")
	f.cmd("MKD " + home + "/covers/3D")

	sent, failed := 0, 0
	var ids []string
	tell := func() { // ManaGunZ looks at these games again next time it starts
		if len(ids) == 0 || f == nil {
			return
		}
		var buf bytes.Buffer
		if old, err := f.retr(home + "/setting/covers_added.txt"); err == nil {
			buf.Write(old)
		}
		buf.WriteString(strings.Join(ids, "\n") + "\n")
		if err := f.stor(home+"/setting/covers_added.txt", buf.Bytes()); err != nil {
			logln("  (couldn't tell ManaGunZ :", err, ")")
			return
		}
		ids = ids[:0]
	}
	total := len(r.files)
	for _, rel := range r.files {
		b, err := os.ReadFile(filepath.Join(coversDir, filepath.FromSlash(rel)))
		if err == nil {
			err = f.stor(home+"/covers/"+rel, b)
			if err != nil { // the connection dropped : again, once
				if !connect() {
					logln("\nLost the connection to the PS3.")
					break
				}
				err = f.stor(home+"/covers/"+rel, b)
			}
		}
		if err != nil {
			failed++
			logf("  not sent : %s (%v)\n", rel, err)
			continue
		}
		sent++
		setProgress("Sending to the PS3", sent, total)
		ids = append(ids, strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel)))
		if sent%50 == 0 || sent == total {
			logf("  %d/%d\n", sent, total)
		}
		if len(ids) >= 500 { // told now and then : a run stopped halfway isn't lost
			tell()
		}
	}
	tell()
	if f != nil {
		f.close()
	}
	if failed > 0 {
		logf("\n%d covers put on the PS3, %d not sent (run it again : the ones already sent are kept).\n", sent, failed)
	} else {
		logf("\n%d covers put on the PS3.\n", sent)
	}
	if sent > 0 {
		logln("They show the next time ManaGunZ starts (if it's open now : quit it and start it again).")
	}
	return true
}

// ManaGunZ_covers/covers next to the program, else in the user's cache folder
func coversCache() string {
	exe, _ := os.Executable()
	dirs := []string{filepath.Join(filepath.Dir(exe), "ManaGunZ_covers", "covers")}
	if c, err := os.UserCacheDir(); err == nil {
		dirs = append(dirs, filepath.Join(c, "ManaGunZ_covers", "covers"))
	}
	for _, d := range dirs {
		if os.MkdirAll(filepath.Join(d, "3D"), 0755) == nil {
			test := filepath.Join(d, ".w")
			if os.WriteFile(test, nil, 0644) == nil {
				os.Remove(test)
				return d
			}
		}
	}
	return dirs[0]
}
