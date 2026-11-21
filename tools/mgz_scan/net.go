// The network way : the PS3 found on the home network (webMAN's or ManaGunZ's FTP server), the scan list put
// straight into ManaGunZ's folder (USRDIR/setting/pc_scan). From mgz_covers_pkg's net.go.
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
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

func logf(format string, a ...interface{}) { fmt.Printf(format, a...) }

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
		fmt.Println("\nLooking for the PS3 on the network (webMAN's or ManaGunZ's FTP server) ...")
		for _, q := range findPS3s() {
			if q.mgz != "" {
				p = q
				break
			}
		}
	}
	if p == nil || p.mgz == "" {
		fmt.Println("  No PS3 with ManaGunZ found on the network (off, or no FTP server) : the pkg instead.")
		return false
	}
	fmt.Printf("  The PS3 : %s (ManaGunZ : %s)\n", p.addr, p.mgz)
	f, err := ftpDial(p.addr, 5*time.Second)
	if err != nil {
		fmt.Printf("  Couldn't connect : %v\n", err)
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
