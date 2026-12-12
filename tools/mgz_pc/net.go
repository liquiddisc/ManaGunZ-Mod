// The network : the PS3 found on the home network (webMAN's or ManaGunZ's FTP server), ManaGunZ Mod's
// covers list read from its folder (faster than the PS3 checking the covers itself).
package main

import (
	"bufio"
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

// a file sent from the disk (a pkg can be hundreds of MB) ; done(sent) now and then
func (f *ftpConn) storFile(path, src string, done func(int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	d, err := f.pasv()
	if err != nil {
		return err
	}
	code, line, err := f.cmd("STOR " + path)
	if err != nil || (code != 150 && code != 125) {
		d.Close()
		return fmt.Errorf("%s", line)
	}
	buf := make([]byte, 1<<20)
	var sent int64
	for {
		n, rerr := in.Read(buf)
		if n > 0 {
			d.SetDeadline(time.Now().Add(2 * time.Minute))
			if _, werr := d.Write(buf[:n]); werr != nil {
				d.Close()
				return werr
			}
			sent += int64(n)
			done(sent)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			d.Close()
			return rerr
		}
	}
	d.Close()
	if code, line, _ = f.reply(); code != 226 && code != 250 {
		return fmt.Errorf("%s", line)
	}
	return nil
}

// the PS3's packages folder : Package Manager > Install Package Files lists the pkgs there (CFW)
const ps3Packages = "/dev_hdd0/packages"

// a pkg sent to the PS3's packages folder over FTP (the PS3 found as for the covers list), its size checked
func sendPkgToPS3(ps3Addr, pkg string) bool {
	p := findManaGunZ(ps3Addr)
	if p == nil {
		logln("\nNo PS3 answered on the network (on, with webMAN or ManaGunZ Mod ?) : the pkg is kept at", pkg)
		return false
	}
	st, err := os.Stat(pkg)
	if err != nil {
		return false
	}
	f, err := ftpDial(p.addr, 20*time.Second) // (the PS3's FTP can be slow to answer while its HDD is busy)
	if err != nil {
		logln("Can't connect :", err)
		return false
	}
	defer f.close()
	f.cmd("TYPE I")
	f.cmd("MKD " + ps3Packages)
	dst := ps3Packages + "/" + filepath.Base(pkg)
	logf("\nSending %s to the PS3 (%s) ...\n", filepath.Base(pkg), dst)
	total := st.Size()
	if err := f.storFile(dst, pkg, func(n int64) {
		setProgress("Sending the pkg to the PS3", int(n>>20), int(total>>20))
	}); err != nil {
		logln("Not sent :", err, "(the pkg is kept at", pkg+")")
		return false
	}
	if code, line, _ := f.cmd("SIZE " + dst); code == 213 {
		if got, _ := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "213")), 10, 64); got != total {
			logf("The PS3 has %d bytes of %d : not complete (the pkg is kept at %s)\n", got, total, pkg)
			return false
		}
	}
	logf("Sent : %s on the PS3 (%.1f MB).\n", dst, float64(total)/1048576)
	return true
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
	// ManaGunZ Mod's own folder first (MANAGUNZM ; an older Mod in MANAGUNZ0, the original ManaGunZ's folder, after it)
	rank := func(g string) int {
		switch g {
		case "MANAGUNZM":
			return 0
		case "MANAGUNZ0":
			return 1
		}
		return 2
	}
	sort.SliceStable(games, func(a, b int) bool { return rank(games[a]) < rank(games[b]) })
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

// ManaGunZ Mod's covers list read from the PS3 (webMAN's or ManaGunZ's FTP server ; addr "" : looked for
// on the network), each game's has_2D / has_3D set from what's really in its covers folders ; saved to
// listPath. false : no PS3 or no list (said why).
func fetchCoversList(ps3Addr, listPath string) bool {
	p := findManaGunZ(ps3Addr)
	if p == nil {
		logln("\nNo PS3 with ManaGunZ Mod answered. Check that it's on and connected, with webMAN running\n" +
			"(or ManaGunZ Mod open), or type its IP address (ManaGunZ Mod shows it : FTP ftp://<IP>).\n" +
			"Or use a covers list file saved on the PS3 instead.")
		return false
	}
	home := "/dev_hdd0/game/" + p.mgz + "/USRDIR"
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		logln("Can't connect :", err)
		return false
	}
	defer f.close()
	setProgress("Reading the covers list on the PS3", 0, 0)
	data, err := f.retr(home + "/setting/covers_list.txt")
	if err != nil || len(data) == 0 {
		logln("\nManaGunZ Mod hasn't made its covers list yet.\n" +
			"Open ManaGunZ Mod once and let it check the covers (it says \"Covers checked\"),\n" +
			"or run Settings > Download covers, then start this again.")
		return false
	}
	logf("  ManaGunZ Mod's covers list : %d games\n", len(parseList(data)))
	// (12-11) the games left without their XMB icon (ManaGunZ_xmb_icons_list.txt, made when the XMB folders are built) : next
	// to the list, the icons made here from covers downloaded (none read over FTP) ; none on the PS3 : an old one taken away
	iconsList := filepath.Join(filepath.Dir(listPath), "ManaGunZ_xmb_icons_list.txt")
	if il, ierr := f.retr(home + "/setting/ManaGunZ_xmb_icons_list.txt"); ierr == nil && len(il) > 0 {
		os.MkdirAll(filepath.Dir(listPath), 0755)
		os.WriteFile(iconsList, il, 0644)
	} else {
		os.Remove(iconsList)
	}
	// what's really in the covers folders (the list's yes / no can be old) : a cover there isn't downloaded again
	setProgress("Reading which covers are on the PS3", 0, 0)
	logln("  Reading which covers are already on the PS3 ...")
	have := map[string]bool{}
	for _, d := range []struct{ dir, key string }{{home + "/covers", "2:"}, {home + "/covers/3D", "3:"}} {
		n := f.names(d.dir)
		if d.key == "2:" {
			n = f.coverNames(d.dir) // (and its sub-folders)
		}
		for name := range n {
			have[d.key+strings.ToUpper(strings.TrimSuffix(name, filepath.Ext(name)))] = true
		}
		logf("  %s : %d covers\n", d.dir, len(n))
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n")
	for i, line := range lines {
		fl := strings.Split(line, "\t")
		if i == 0 || len(fl) < 5 || fl[2] == "" {
			continue
		}
		id := strings.ToUpper(fl[2])
		if have["2:"+id] {
			fl[3] = "yes"
		}
		if have["3:"+id] {
			fl[4] = "yes"
		}
		lines[i] = strings.Join(fl, "\t")
	}
	os.MkdirAll(filepath.Dir(listPath), 0755)
	if err := os.WriteFile(listPath, []byte(strings.Join(lines, "\n")), 0644); err != nil {
		logln("Can't save the list :", err)
		return false
	}
	return true
}
