// The window : started with nothing (a double-click), the program shows a page in the web
// browser (served by itself, on this PC only : 127.0.0.1). Nothing to install, the same on
// Windows, Linux and macOS. Its jobs : checks of the games on the drives (MAME ROMs that won't run, fragmented
// games) and a covers pkg from ManaGunZ Mod's covers list (a list file saved by the PS3).
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---------------------------------------------------------------- what the program says

var guiMode bool

var logMu sync.Mutex
var logLines []string // the window's log (the last ones)
var logPart string    // a line not ended yet

func logWrite(s string) {
	os.Stdout.WriteString(s)
	if !guiMode {
		return
	}
	logMu.Lock()
	defer logMu.Unlock()
	s = logPart + s
	parts := strings.Split(s, "\n")
	logPart = parts[len(parts)-1]
	logLines = append(logLines, parts[:len(parts)-1]...)
	if len(logLines) > 600 {
		logLines = logLines[len(logLines)-600:]
	}
}

func logf(format string, a ...interface{}) { logWrite(fmt.Sprintf(format, a...)) }
func logln(a ...interface{})               { logWrite(fmt.Sprintln(a...)) }
func logp(a ...interface{})                { logWrite(fmt.Sprint(a...)) }

var prog struct {
	sync.Mutex
	stage       string
	done, total int
}

func setProgress(stage string, done, total int) {
	prog.Lock()
	prog.stage, prog.done, prog.total = stage, done, total
	prog.Unlock()
}

// ---------------------------------------------------------------- the covers lists found

type listFile struct {
	Path    string `json:"path"`
	Date    string `json:"date"`
	Games   int    `json:"games"`
	Missing int    `json:"missing"`
	Root    bool   `json:"root"` // at the root of a drive connected to this PC
	mod     time.Time
}

// ManaGunZ_covers_list.txt next to the program, on the desktop, in Downloads, at the root of
// the USB drives
func findLists() []listFile {
	var dirs []string
	exe, _ := os.Executable()
	dirs = append(dirs, filepath.Dir(exe))
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, home, filepath.Join(home, "Desktop"), filepath.Join(home, "Downloads"))
	}
	switch runtime.GOOS {
	case "windows":
		for c := 'C'; c <= 'Z'; c++ {
			dirs = append(dirs, string(c)+`:\`)
		}
	case "darwin":
		if m, _ := filepath.Glob("/Volumes/*"); m != nil {
			dirs = append(dirs, m...)
		}
	default:
		for _, g := range []string{"/media/*", "/media/*/*", "/run/media/*/*", "/mnt/*"} {
			if m, _ := filepath.Glob(g); m != nil {
				dirs = append(dirs, m...)
			}
		}
	}
	seen := map[string]bool{}
	var found []listFile
	for _, d := range dirs {
		p := filepath.Join(d, "ManaGunZ_covers_list.txt")
		ap, _ := filepath.Abs(p)
		if seen[ap] {
			continue
		}
		seen[ap] = true
		st, err := os.Stat(p)
		if err != nil || st.IsDir() {
			continue
		}
		games, err := readList(p)
		if err != nil {
			continue
		}
		lf := listFile{Path: ap, Games: len(games), mod: st.ModTime(), Date: st.ModTime().Format("2006-01-02 15:04"), Root: driveRootList(ap)}
		for _, g := range games {
			if usableID(g.id) && (g.has2D != "yes" || (g.system == "PS3" && g.has3D != "yes")) {
				lf.Missing++
			}
		}
		found = append(found, lf)
	}
	sort.Slice(found, func(a, b int) bool { return found[a].mod.After(found[b].mod) })
	return found
}

// a list at the root of a drive (not next to the program, the desktop, Downloads)
func driveRootList(p string) bool {
	dir := filepath.Dir(p)
	if runtime.GOOS == "windows" {
		return len(dir) <= 3 && strings.HasSuffix(dir, `:\`)
	}
	for _, d := range pcDrives() {
		if d.Path == dir {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- the page and its requests

var job struct {
	sync.Mutex
	kind    string // "frag" / "fraglist" / "mame" (the drives' checks) or "pkg" (finished first)
	running bool
	done    bool
	failed  bool
	pkg     string
}

func exeDir() string {
	exe, _ := os.Executable()
	d := filepath.Dir(exe)
	test := filepath.Join(d, ".w")
	if os.WriteFile(test, nil, 0644) == nil {
		os.Remove(test)
		return d
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return "."
}

// where the covers pkg goes : the FAT32 drives connected (their root : the PS3's Package Manager > Install Package
// Files lists the pkgs there)
func destChoices() []map[string]string {
	var out []map[string]string
	// (user : the desktop first, then the FAT32 drives)
	if home, err := os.UserHomeDir(); err == nil {
		desk := filepath.Join(home, "Desktop")
		if st, err := os.Stat(desk); err == nil && st.IsDir() {
			out = append(out, map[string]string{"path": desk, "what": "the desktop"})
		}
	}
	for _, d := range pcDrives() {
		if driveFS(d.Path) != "FAT32" {
			continue
		}
		w := "FAT32 drive"
		if d.Label != "" {
			w = "FAT32 drive " + d.Label
		}
		out = append(out, map[string]string{"path": d.Path, "what": w + ", " + d.Size + " : its root"})
	}
	if len(out) == 1 { // (no desktop folder : next to the program)
		if exe, err := os.Executable(); err == nil {
			out = append([]map[string]string{{"path": filepath.Dir(exe), "what": "this PC, next to the program"}}, out...)
		}
	}
	return out
}

// Browse : the system's folder picker (Windows : PowerShell ; Linux : kdialog or zenity) ; "" none picked,
// nil error when no picker could be started
func pickFolder(title string) (string, error) {
	if title == "" {
		title = "Pick a folder"
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("powershell", "-NoProfile", "-STA", "-Command",
			"Add-Type -AssemblyName System.Windows.Forms;$d=New-Object System.Windows.Forms.FolderBrowserDialog;"+
				"$d.Description='"+strings.ReplaceAll(title, "'", "")+"';if($d.ShowDialog() -eq 'OK'){$d.SelectedPath}")
	case "darwin":
		cmd = exec.Command("osascript", "-e", `POSIX path of (choose folder with prompt "`+strings.ReplaceAll(title, `"`, "")+`")`)
	default:
		home, _ := os.UserHomeDir()
		if p, err := exec.LookPath("kdialog"); err == nil {
			cmd = exec.Command(p, "--getexistingdirectory", home, "--title", title)
		} else if p, err := exec.LookPath("zenity"); err == nil {
			cmd = exec.Command(p, "--file-selection", "--directory", "--title="+title)
		} else {
			return "", fmt.Errorf("no folder picker (install kdialog or zenity)")
		}
	}
	b, err := cmd.Output()
	if _, ok := err.(*exec.ExitError); ok {
		return "", nil // (cancelled)
	}
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

func startJob(run func() error) bool {
	job.Lock()
	defer job.Unlock()
	if job.running {
		return false
	}
	job.running, job.done, job.failed, job.pkg = true, false, false, ""
	atomic.StoreInt32(&stopReq, 0)
	logMu.Lock()
	logLines, logPart = nil, ""
	logMu.Unlock()
	setProgress("Starting", 0, 0)
	go func() {
		err := run()
		job.Lock()
		job.running, job.done, job.failed = false, true, err != nil
		job.Unlock()
		setProgress("Finished", 0, 0)
	}()
	return true
}

func openPath(p string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("cmd", "/c", "start", "", p).Start()
	case "darwin":
		exec.Command("open", p).Start()
	default:
		exec.Command("xdg-open", p).Start()
	}
}

func runGUI() {
	guiMode = true
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("Can't start the window :", err)
		pause()
		return
	}
	url := "http://" + ln.Addr().String() + "/"
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, pageHTML)
	})
	mux.HandleFunc("/drives", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(pcDrives())
	})
	mux.HandleFunc("/lists", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(findLists())
	})
	mux.HandleFunc("/dests", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(destChoices())
	})
	mux.HandleFunc("/pickdir", func(w http.ResponseWriter, r *http.Request) {
		p, err := pickFolder(r.URL.Query().Get("title"))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		io.WriteString(w, p)
	})
	// a folder picked with Browse : its covers list, if it has one
	mux.HandleFunc("/listat", func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(r.URL.Query().Get("dir"), "ManaGunZ_covers_list.txt")
		st, err := os.Stat(p)
		if err != nil {
			http.Error(w, "No ManaGunZ_covers_list.txt in that folder.", 404)
			return
		}
		games, err := readList(p)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		lf := listFile{Path: p, Games: len(games), Date: st.ModTime().Format("2006-01-02 15:04"), Root: true}
		for _, g := range games {
			if usableID(g.id) && (g.has2D != "yes" || (g.system == "PS3" && g.has3D != "yes")) {
				lf.Missing++
			}
		}
		json.NewEncoder(w).Encode(lf)
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		logMu.Lock()
		lines := append([]string(nil), logLines...)
		if logPart != "" {
			lines = append(lines, logPart)
		}
		logMu.Unlock()
		prog.Lock()
		st := map[string]interface{}{"stage": prog.stage, "done": prog.done, "total": prog.total}
		prog.Unlock()
		job.Lock()
		st["running"], st["finished"], st["failed"], st["pkg"], st["kind"] = job.running, job.done, job.failed, job.pkg, job.kind
		job.Unlock()
		st["log"] = lines
		json.NewEncoder(w).Encode(st)
	})
	mux.HandleFunc("/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "POST", 405)
			return
		}
		r.ParseMultipartForm(64 << 20)
		opt := options{jobs: 8, no2d: r.FormValue("2d") != "1", no3d: r.FormValue("3d") != "1", all: r.FormValue("all") == "1",
			clean: r.FormValue("clean") == "1", icons: r.FormValue("icons") == "1",
		}
		mode := r.FormValue("mode")
		if mode == "pkg" && opt.no2d && opt.no3d {
			http.Error(w, "Pick 2D or 3D covers.", 400)
			return
		}
		var run func() error
		switch mode {
		case "mame", "frag", "fraglist":
			var roots []string
			for _, d := range r.Form["drive"] {
				if d = strings.TrimSpace(d); d != "" {
					roots = append(roots, d)
				}
			}
			if len(roots) == 0 {
				http.Error(w, "Tick the drives first.", 400)
				return
			}
			mmove := r.FormValue("mamemove") == "1"
			run = func() error {
				coversDir = ""
				moveMame = mmove
				if mode == "mame" {
					mameOnlyRun(roots)
					return nil
				}
				if n := fragRun(roots, mode == "frag"); n > 0 {
					return fmt.Errorf("%d not fixed", n)
				}
				return nil
			}
		case "pkg":
			dest := strings.TrimSpace(r.FormValue("dest"))
			if dest == "" {
				http.Error(w, "Pick where to put the pkg first.", 400)
				return
			}
			if st, err := os.Stat(dest); err != nil || !st.IsDir() {
				http.Error(w, "The destination folder isn't there : "+dest, 400)
				return
			}
			out := filepath.Join(dest, coversPkgName)
			workList := filepath.Join(strings.TrimSuffix(out, filepath.Ext(out)), "ManaGunZ_covers_list.txt")
			src := r.FormValue("src")
			list := ""
			if src == "drives" { // the lists ManaGunZ Mod saved at the roots of the drives ticked (several : put together)
				var picked []string
				for _, p := range r.Form["dlist"] {
					if p = strings.TrimSpace(p); p != "" {
						picked = append(picked, p)
					}
				}
				if len(picked) == 0 {
					http.Error(w, "Tick a drive's covers list first (none at the root of the drives connected to this PC. On the PS3 : ManaGunZ Mod > Settings > Games/Covers scan & PC tool > Scan/Download covers > Covers download list for PC tool ; or Browse to it).", 400)
					return
				}
				if len(picked) == 1 {
					list = picked[0]
				} else {
					os.MkdirAll(filepath.Dir(workList), 0755)
					if err := mergeLists(picked, workList); err != nil {
						http.Error(w, "Can't put the lists together : "+err.Error(), 500)
						return
					}
					list = workList
				}
			}
			if src == "file" {
				list = r.FormValue("list")
				// a list picked on the page : saved in the work folder
				if f, _, err := r.FormFile("file"); err == nil {
					data, _ := io.ReadAll(f)
					f.Close()
					os.MkdirAll(filepath.Dir(workList), 0755)
					list = workList
					if err := os.WriteFile(list, data, 0644); err != nil {
						http.Error(w, "Can't save the list : "+err.Error(), 500)
						return
					}
				}
				if list == "" {
					http.Error(w, "Pick ManaGunZ Mod's covers list first.", 400)
					return
				}
			}
			run = func() error {
				logln("\nMaking", out)
				err := pkgRun(list, out, opt)
				if err == nil {
					job.Lock()
					job.pkg = out
					job.Unlock()
				}
				return err
			}
		default:
			http.Error(w, "?", 400)
			return
		}
		job.Lock()
		job.kind = mode
		job.Unlock()
		if !startJob(run) {
			http.Error(w, "Already working : wait for the end.", 409)
			return
		}
		io.WriteString(w, "ok")
	})
	mux.HandleFunc("/open", func(w http.ResponseWriter, r *http.Request) {
		job.Lock()
		p := job.pkg
		job.Unlock()
		if p != "" {
			openPath(filepath.Dir(p))
		} else {
			openPath(exeDir())
		}
		io.WriteString(w, "ok")
	})
	// the page says it's there every 3 s ; closed (no word for 12 s, or 4 s after it said goodbye) and not working :
	// the program ends (it stayed running after the browser tab was closed)
	var pingMu sync.Mutex
	var lastPing time.Time
	grace := 12 * time.Second
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		pingMu.Lock()
		lastPing, grace = time.Now(), 12*time.Second
		pingMu.Unlock()
		io.WriteString(w, "ok")
	})
	mux.HandleFunc("/bye", func(w http.ResponseWriter, r *http.Request) {
		// the tab closed with "Leave" while the games list was being made : it stops, what's read is kept (its cache)
		if r.URL.Query().Get("stop") == "1" {
			job.Lock()
			if job.running && (job.kind == "frag" || job.kind == "fraglist") { // (fragmented games : the copy being made deleted, its original kept)
				atomic.StoreInt32(&stopReq, 1)
			}
			job.Unlock()
		}
		pingMu.Lock()
		grace = 4 * time.Second // (a reload pings again before that)
		lastPing = time.Now()
		pingMu.Unlock()
		io.WriteString(w, "ok")
	})
	go func() {
		for range time.Tick(2 * time.Second) {
			pingMu.Lock()
			gone := !lastPing.IsZero() && time.Since(lastPing) > grace
			pingMu.Unlock()
			job.Lock()
			busy := job.running
			job.Unlock()
			if gone && !busy {
				fmt.Println("The window was closed : ManaGunZ PC tool ends.")
				os.Exit(0)
			}
		}
	}()
	// Quit : as closing the tab with Leave : the games list stops (what's read is kept), a covers pkg is finished first
	mux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
		job.Lock()
		if job.running && (job.kind == "frag" || job.kind == "fraglist") { // (fragmented games : the copy being made deleted, its original kept)
			atomic.StoreInt32(&stopReq, 1)
		}
		job.Unlock()
		go func() {
			time.Sleep(300 * time.Millisecond)
			for {
				job.Lock()
				busy := job.running
				job.Unlock()
				if !busy {
					os.Exit(0)
				}
				time.Sleep(200 * time.Millisecond)
			}
		}()
	})

	fmt.Println("ManaGunZ PC tool : the window is in your web browser.")
	fmt.Println("If it didn't open, go to", url)
	fmt.Println("(Close this window, or press Quit on the page, to stop.)")
	if os.Getenv("MGZ_NOBROWSER") == "" {
		openPath(url)
	}
	http.Serve(ln, mux)
}

const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ManaGunZ PC Tool</title>
<style>
:root{--bg:#f4f5f7;--card:#fff;--text:#1d1f23;--muted:#5d636e;--line:#d9dce1;--accent:#2f6fdb;--accent-text:#fff;--ok:#1e8a4c;--bad:#c23b32;--bar:#e6e8ec}
@media (prefers-color-scheme:dark){:root{--bg:#16181c;--card:#202329;--text:#e9ebef;--muted:#a1a7b2;--line:#353a42;--accent:#5b8ff0;--accent-text:#0d1117;--ok:#4cc27e;--bad:#ef6b62;--bar:#2c3038}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--text);font:15px/1.45 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
main{max-width:860px;margin:0 auto;padding:24px 16px 40px}
h1{font-size:22px;margin:0 0 4px}
.sub{color:var(--muted);margin:0 0 20px}
.tabs{display:flex;gap:4px;margin-bottom:-1px;flex-wrap:wrap;position:relative;z-index:1}
.tab{border:1px solid var(--line);border-bottom:none;background:var(--bar);color:var(--muted);padding:14px 26px;border-radius:12px 12px 0 0;cursor:pointer;font:600 17px system-ui,sans-serif}
.tab.on{background:var(--card);color:var(--text);border-color:var(--line);box-shadow:inset 0 3px 0 var(--accent)}
.tabs + .card{border-top-left-radius:0}
.okmark{color:var(--ok);font-weight:600;margin-left:6px}
.badmark{color:var(--bad);font-weight:600;margin-left:6px}
.card{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:18px;margin-bottom:16px}
.card h2{font-size:16px;margin:0 0 6px}
.card p{margin:0 0 12px;color:var(--muted)}
label{display:block;margin:10px 0 4px;font-weight:600}
select,input[type=text]{width:100%;padding:9px;border:1px solid var(--line);border-radius:8px;background:var(--bg);color:var(--text);font:inherit}
.row{display:flex;gap:18px;flex-wrap:wrap;margin:12px 0}
.row label{display:flex;gap:6px;align-items:center;font-weight:400;margin:0}
button.go{background:var(--accent);color:var(--accent-text);border:0;padding:11px 20px;border-radius:8px;font:600 15px system-ui,sans-serif;cursor:pointer}
button.go:disabled{opacity:.5;cursor:default}
button.small{background:none;border:1px solid var(--line);color:var(--text);padding:7px 12px;border-radius:8px;cursor:pointer;font:inherit}
.bar{height:12px;background:var(--bar);border-radius:6px;overflow:hidden;margin:10px 0 6px}
.bar div{height:100%;width:0;background:var(--accent);transition:width .4s}
#stage{color:var(--muted);font-size:14px}
pre{background:var(--bg);border:1px solid var(--line);border-radius:8px;padding:10px;height:260px;overflow:auto;font:12px/1.4 ui-monospace,Consolas,monospace;white-space:pre-wrap;margin:10px 0 0}
.result{padding:12px;border-radius:8px;margin-top:12px;display:none}
.result.ok{display:block;border:1px solid var(--ok);color:var(--ok)}
.result.bad{display:block;border:1px solid var(--bad);color:var(--bad)}
.hidden{display:none}
footer{display:flex;justify-content:flex-end}
.modal{position:fixed;inset:0;background:rgba(0,0,0,.55);display:flex;align-items:center;justify-content:center;z-index:99}
.modal .box{background:#fff;color:#111;border-radius:10px;padding:24px 28px;max-width:560px;box-shadow:0 8px 30px rgba(0,0,0,.4);text-align:center;font-size:16px}
.modal .box h2{margin:0 0 12px}
.modal .box .where{font-family:monospace;word-break:break-all;background:#f1f1f1;padding:8px;border-radius:6px;margin:10px 0}
.modal .box button{margin:14px 6px 0;padding:8px 26px;font-size:16px}
</style></head><body><main>
<h1>ManaGunZ PC Tool</h1>
<p class="sub">Handles ManaGunZ Mod's heavy lifting on your PC.</p>

<div class="tabs">
 <button class="tab on" data-t="pkg">Download covers</button>
 <button class="tab" data-t="tools">MAME / Doom / Quake &amp; fragmented games</button>
</div>

<div class="card hidden" id="t-tools">
 <h2>MAME / Doom / Quake &amp; fragmented games</h2>
 <p>Select the drives to scan, then choose a tool below.</p>
 <h3 style="margin:18px 0 4px">Drives</h3>
 <div id="drives">Looking for the drives ...</div>
 <button class="small" id="gbrowse" type="button">Browse...</button>
 <div style="margin-top:22px;padding-top:14px;border-top:1px solid rgba(128,128,128,.35)">
  <h3 style="margin:0 0 6px">MAME, Doom and Quake ROMs</h3>
  <div class="row sub">Scans MAME .zip files on selected drives against ManaGunZ Mod's arcade cores, then logs duplicates and incompatible ROMs to ROMS/MAME_check.txt. Doom files are checked against PrBoom, the core that runs them, and logged to ROMS/Doom_check.txt. Quake games are checked against TyrQuake: see ROMS/Quake_check.txt (none is moved).</div>
  <div class="row"><label><input type="checkbox" id="mamemove"> Move incompatible and duplicate ROMs to MAME_not_working and Doom_not_working at the drive's root</label></div>
  <div class="row"><button class="small" id="mameonly">Check MAME, Doom and Quake ROMs</button></div>
 </div>
 <div style="margin-top:22px;padding-top:14px;border-top:1px solid rgba(128,128,128,.35)">
  <h3 style="margin:0 0 6px">Fragmented games</h3>
  <div class="row sub">Heavily fragmented games (especially on NTFS drives) can stutter or fail to mount on PS3. This scans PS3ISO, PS2ISO, PSXISO, and PSPISO folders and rewrites any game split into more than 100 fragments, starting with the worst ones.</div>
  <div class="row sub"><b>This can take hours.</b> Every copy is verified against the original before replacing it, and clicking Stop safely leaves the original file untouched. Afterward, run ManaGunZ Mod &gt; Settings &gt; Drives &amp; HDD Cache &gt; Rebuild NTFS / exFAT maps after defrag on your PS3 (takes seconds).</div>
  <div class="row"><button class="small" id="fragfix">Fix fragmented games</button> <button class="small" id="fraglist">Scan only</button></div>
 </div>
</div>

<div class="card" id="t-pkg">
 <h2>Download covers</h2>
 <p><b>Each run only gets the covers still missing :</b> the covers found by an earlier run (already in a pkg you made) are remembered and never downloaded again, so just run it again to try for the rest.</p>
 <p><b>1. Load your covers list.</b> Make one on your PS3 : ManaGunZ Mod &gt; Settings &gt; Games/Covers scan &amp; PC tool &gt; Scan/Download covers &gt; Covers download list for PC tool (Games missing a cover, or All games). The list, ManaGunZ_covers_list.txt, is saved at the root of your USB drives : plug the drive into this PC and tick it below, or pick the file yourself.</p>
 <p><b>2. Make the MGZModCovers.pkg:</b> Choose your list and save destination below.</p>
 <p><b>3. Install it on the PS3:</b> Package Manager &gt; Install Package Files. The covers go in ManaGunZ Mod's folder.</p>
 <p><b>4. Apply:</b> Launch ManaGunZ Mod once. Covers appear immediately, and XMB folder icons update automatically. (No XMB folders yet? Go to Settings &gt; XMB &amp; webMAN &gt; Build XMB games-list entries/shortcuts).</p>
 <h3 style="margin:18px 0 4px">Covers list</h3>
 <div class="row" style="margin-top:4px">
  <label><input type="radio" name="src" value="drives" checked> Auto-detect from connected USB drives (uses the newest list found at a drive's root)</label>
   <label><input type="radio" name="src" value="file"> Choose a file manually</label>
 </div>
 <div id="src-drives">
  <div id="dlists">Looking for the lists ...</div>
  <button class="small" id="dbrowse" type="button">Browse...</button>
 </div>
 <div id="src-file" class="hidden">
  <label for="file">Covers list file (ManaGunZ_covers_list.txt)</label>
  <input type="file" id="file" accept=".txt"> <span id="fileok"></span>
 </div>
 <h3 style="margin:18px 0 4px">Save MGZModCovers.pkg to</h3>
 <div style="display:flex;gap:8px"><select id="dest"><option value="">Looking for FAT32 drives ...</option></select><button class="small" id="browse" type="button">Browse...</button></div>
 <p style="margin:6px 0 0;font-size:14px">Connected FAT32 USB drives appear automatically so the .pkg saves directly to the drive's root for Package Manager. If you browse to another folder, copy the .pkg to the root of a FAT32 drive afterward.</p>
 <div class="row">
  <label><input type="checkbox" id="c2" checked> 2D covers (front box art)</label>
  <label><input type="checkbox" id="c3" checked> 3D covers (PS3 boxes)</label>
  <label><input type="checkbox" id="call"> Re-download existing covers</label>
  <label><input type="checkbox" id="clean" checked> Delete downloaded images after creating the .pkg</label>
  <label><input type="checkbox" id="icons" checked> Pre-build XMB folder icons (creates icons on PC so your PS3 doesn't have to)</label>
 </div>
</div>

<div class="card">
 <button class="go" id="go">Download them and make the .pkg</button>
 <div class="bar"><div id="fill"></div></div>
 <div id="stage">Ready.</div>
 <div id="closenote" class="sub" style="display:none"></div>
 <div class="result" id="result"></div>
 <pre id="log"></pre>
</div>
<footer><button class="small" id="quit">Quit</button></footer>
</main>
<script>
let mode='pkg', polling=null;
const $=id=>document.getElementById(id);
document.querySelectorAll('.tab').forEach(b=>b.onclick=()=>{
 document.querySelectorAll('.tab').forEach(x=>x.classList.toggle('on',x===b));
 mode=b.dataset.t; ['tools','pkg'].forEach(t=>$('t-'+t).classList.toggle('hidden',mode!==t));
 $('go').style.display = mode==='pkg' ? '' : 'none';
});
const src=()=>document.querySelector('input[name=src]:checked').value;
document.querySelectorAll('input[name=src]').forEach(r=>r.onchange=()=>{
 $('src-file').classList.toggle('hidden',src()!=='file'); $('src-drives').classList.toggle('hidden',src()!=='drives');
});
const esc=t=>String(t).replace(/&/g,'&amp;').replace(/</g,'&lt;');
function addList(l,on){ const e=$('dlists'); if(e.dataset.empty){e.innerHTML='';delete e.dataset.empty;}
 if([...document.querySelectorAll('.dl')].some(c=>c.value===l.path)) return;
 const lb=document.createElement('label'); lb.style.fontWeight='400';
 const c=document.createElement('input'); c.type='checkbox'; c.className='dl'; c.value=l.path; c.checked=on;
 lb.appendChild(c); lb.appendChild(document.createTextNode(' '+l.path+'  ('+l.date+' \u2022 '+Number(l.games).toLocaleString('en-US')+' games \u2022 '+Number(l.missing).toLocaleString('en-US')+' missing covers)'));
 const ok=document.createElement('span'); ok.className='okmark'; ok.textContent=' \u2714 Valid list'; ok.style.display=(c.checked&&l.games>0)?'inline':'none';
 c.onchange=()=>{ ok.style.display=(c.checked&&l.games>0)?'inline':'none'; }; lb.appendChild(ok); e.appendChild(lb); }
$('file').onchange=async()=>{ const f=$('file').files[0], m=$('fileok'); m.textContent=''; if(!f) return;
 const head=(await f.slice(0,200).text()).split('\n')[0];
 if(head.startsWith('title\tsystem\tid')){ m.className='okmark'; m.textContent=' \u2714 Valid list'; }
 else { m.className='badmark'; m.textContent=' \u2716 not a ManaGunZ covers list'; } };
fetch('/lists').then(r=>r.json()).then(ls=>{ const e=$('dlists'); e.innerHTML='';
 const roots=(ls||[]).filter(l=>l.root);
 if(!roots.length){ e.dataset.empty='1'; e.textContent='No covers list at the root of the drives connected to this PC. Connect the drive ManaGunZ Mod saved it on, or Browse to it.'; return; }
 roots.forEach((l,i)=>addList(l,i===0)); });
async function browse(title){ const r=await fetch('/pickdir?title='+encodeURIComponent(title)); const p=(await r.text()).trim();
 if(!r.ok){ show('bad','No folder picker : '+esc(p)); return ''; } return p; }
$('dbrowse').onclick=async()=>{ const d=await browse('A drive or folder with ManaGunZ_covers_list.txt'); if(!d) return;
 const r=await fetch('/listat?dir='+encodeURIComponent(d)); if(!r.ok){ show('bad',esc(await r.text())); return; } addList(await r.json(),true); };
$('gbrowse').onclick=async()=>{ const d=await browse('A drive (or folder) to check'); if(!d) return;
 if([...document.querySelectorAll('.drv')].some(c=>c.value===d)) return;
 const lb=document.createElement('label'); lb.style.fontWeight='400'; const c=document.createElement('input'); c.type='checkbox'; c.className='drv'; c.value=d; c.checked=true;
 lb.appendChild(c); lb.appendChild(document.createTextNode(' '+d+'  (picked)')); $('drives').appendChild(lb); };
$('browse').onclick=async()=>{
 const r=await fetch('/pickdir'); const p=(await r.text()).trim();
 if(!r.ok){show('bad','No folder picker : '+p.replace(/</g,'&lt;'));return;}
 if(!p) return;
 const o=document.createElement('option'); o.value=p; o.textContent=p+'  (picked)'; $('dest').appendChild(o); $('dest').value=p; destHand=true;
};
// (looked at again every 4 s : a FAT32 drive plugged in later shows in the list ; the desktop stays chosen unless one was chosen by hand)
let destHand=false, destKey='';
$('dest').addEventListener('change',()=>{destHand=true;});
function loadDests(){
 fetch('/dests').then(r=>r.json()).then(ds=>{
  ds=ds||[];
  const key=ds.map(d=>d.path).join('|'); if(key===destKey) return; destKey=key;
  const s=$('dest'), was=s.value;
  const picked=[...s.options].filter(o=>o.textContent.endsWith('(picked)'));
  s.innerHTML='';
  ds.forEach(d=>{const o=document.createElement('option');o.value=d.path;o.textContent=d.path+(d.what?'  ('+d.what+')':'');s.appendChild(o);});
  picked.forEach(o=>s.appendChild(o));
  if(destHand && [...s.options].some(o=>o.value===was)) s.value=was; else s.selectedIndex=0;
 }).catch(()=>{});
}
loadDests(); setInterval(loadDests,4000);
fetch('/drives').then(r=>r.json()).then(ds=>{
 const e=$('drives'); e.innerHTML='';
 if(!ds||!ds.length){e.textContent='No drives found.';return;}
 ds.forEach(d=>{const l=document.createElement('label');l.style.fontWeight='400';
  const c=document.createElement('input');c.type='checkbox';c.className='drv';c.value=d.path;c.checked=d.games&&(d.own||!ds.some(x=>x.own&&x.games));
  l.appendChild(c);l.appendChild(document.createTextNode(' '+d.path+(d.label?' \u2014 '+d.label:'')+' ('+d.size+')'+(d.games?'':' (no game folders found)')+(d.own?' (this program is on it)':'')));
  e.appendChild(l);});
});
$('go').onclick=()=>start(mode);
$('mameonly').onclick=()=>start('mame');
$('fragfix').onclick=()=>start('frag');
$('fraglist').onclick=()=>start('fraglist');
async function start(mode){
 const fd=new FormData(); fd.append('mode',mode);
 fd.append('2d',$('c2').checked?'1':'0'); fd.append('3d',$('c3').checked?'1':'0'); fd.append('all',$('call').checked?'1':'0');
 
 if(mode==='mame'||mode==='frag'||mode==='fraglist'){ document.querySelectorAll('.drv:checked').forEach(c=>fd.append('drive',c.value)); fd.append('mamemove',$('mamemove').checked?'1':'0'); }
 else { fd.append('src',src()); fd.append('clean',$('clean').checked?'1':'0'); fd.append('icons',$('icons').checked?'1':'0'); 
  fd.append('dest',$('dest').value);
  if(src()==='drives') document.querySelectorAll('.dl:checked').forEach(c=>fd.append('dlist',c.value));
  if(src()==='file'){ if($('file').files.length) fd.append('file',$('file').files[0]); } }
 const r=await fetch('/start',{method:'POST',body:fd});
 if(!r.ok){show('bad',await r.text());return;}
 $('result').className='result'; $('go').disabled=true; if(!polling) polling=setInterval(poll,700); poll();
}
// the time left, from the speed over the last minute (a new step starts its own count)
let etaS=[], etaStage='';
function etaText(s){
 const now=Date.now();
 const st=(s.stage||'').split(' : ')[0]; // (the step, not the game shown after it)
 if(st!==etaStage || !etaS.length || s.done<etaS[etaS.length-1].d){ etaS=[]; etaStage=st; }
 if(!etaS.length || now-etaS[etaS.length-1].t>=2000) etaS.push({t:now,d:s.done});
 // (user 12-09 : far off) the whole step's average speed (the order is shuffled : steady), the last minute's only a part of it
 const f=etaS[0];
 const r0=etaS.filter(e=>now-e.t<=60000)[0]||f;
 const dtA=(now-f.t)/1000, ddA=s.done-f.d, dtR=(now-r0.t)/1000, ddR=s.done-r0.d;
 if(etaS.length<4 || dtA<15 || ddA<=0 || s.done>=s.total) return '';
 const rate=(dtR>=20 && ddR>0) ? 0.7*ddA/dtA+0.3*ddR/dtR : ddA/dtA;
 const left=(s.total-s.done)/rate;
 if(left<60) return '  -  under a minute left';
 const m=Math.round(left/60);
 return m>=90 ? '  -  about '+Math.floor(m/60)+' h '+String(m%60).padStart(2,'0')+' min left' : '  -  about '+m+' min left';
}
// (user 12-11) the run finished : the window greyed out, a box saying where the pkg is, OK closes it
function doneBox(pkg){
 if(document.getElementById('donebox')) return;
 const onPs3=false, path=pkg;
 const dsk=/[\\/]Desktop[\\/][^\\/]*$/i.test(path);
 const usb=!dsk && /^(\/run\/media\/|\/media\/|[D-Zd-z]:)/.test(path);
 const m=document.createElement('div'); m.className='modal'; m.id='donebox';
 m.innerHTML='<div class="box"><h2>Task complete</h2>'+(onPs3?'The covers pkg is on the PS3 :':'The covers pkg is '+(dsk?'on your Desktop :':usb?'on your USB drive :':'in this folder :'))
  +'<div class="where">'+esc(path)+'</div>'+(onPs3?'On the PS3 : Package Manager &gt; Install Package Files.':usb?'Plug the drive into the PS3, then : Package Manager &gt; Install Package Files.':'Copy it to a FAT32 USB drive\'s root, then on the PS3 : Package Manager &gt; Install Package Files.')
  +'<div style="color:#c00;font-weight:bold;margin-top:12px">Run "Build XMB games-list entries/shortcuts" in ManaGunZ Mod\'s Settings to list them in the XMB.</div>'+(onPs3?'':'<button onclick="fetch(\'/open\')">Open the folder</button>')+'<button id="donok">OK</button></div>';
 document.body.appendChild(m); document.getElementById('donok').onclick=()=>m.remove();
}
function show(k,t){const e=$('result');e.className='result '+k;e.innerHTML=t;}
async function poll(){
 const s=await (await fetch('/status')).json();
 const pct=s.total? Math.round(100*s.done/s.total):(s.finished?100:0);
 $('fill').style.width=pct+'%';
 $('stage').textContent=s.total? s.stage+' : '+s.done+' / '+s.total+' ('+pct+'%)'+etaText(s) : s.stage||'';
 const lg=$('log'), atEnd=lg.scrollTop+lg.clientHeight>=lg.scrollHeight-20;
 lg.textContent=(s.log||[]).join('\n'); if(atEnd) lg.scrollTop=lg.scrollHeight;
 running=!!s.running;
 const cn=$('closenote');
 if(s.running){ cn.style.display='block'; cn.textContent =
   (s.kind==='frag'||s.kind==='fraglist') ? 'Closing this tab stops safely: games already fixed stay fixed, and the game being copied keeps its original (the unfinished copy is deleted).'
   : s.kind==='mame' ? 'Closing this tab: the program finishes checking the MAME, Doom and Quake ROMs first, then closes.'
   : 'Closing this tab: the program finishes making the covers pkg first (so you don\'t get a broken one), then closes.'; }
 else cn.style.display='none';
 if(s.finished && !s.running){
  clearInterval(polling); polling=null; $('go').disabled=false;
  if(false) {}
  else if(s.pkg) show('ok','Done : <b>'+s.pkg.replace(/&/g,'&amp;').replace(/</g,'&lt;')+'</b><br>On the PS3 (the pkg at a FAT32 USB drive\'s root) : Package Manager &gt; Install Package Files. <button class="small" onclick="fetch(\'/open\')">Open the folder</button><br><br><b>Then :</b> start ManaGunZ Mod once (a message says what it did). In ManaGunZ Mod the covers show straight away. On the XMB : if the ManaGunZ Mod XMB games-list are already made, it puts the new icons on them by itself : quit ManaGunZ Mod to see them. Never made, or games added since : Settings &gt; XMB &amp; webMAN &gt; Build XMB games-list entries/shortcuts, then quit ManaGunZ Mod.');
  if(s.pkg) doneBox(s.pkg);
  else if(s.failed) show('bad','Not done : see the messages below.');
  else show('ok','Finished : see the messages below.');
 }
}
fetch('/ping'); setInterval(()=>fetch('/ping').catch(()=>{}),3000);
let running=false;
// still working : the browser asks Leave / Stay (a page can't put its own words there : the line under the bar says what happens)
addEventListener('beforeunload',e=>{ if(running){ e.preventDefault(); e.returnValue=''; } });
addEventListener('pagehide',()=>navigator.sendBeacon(running?'/bye?stop=1':'/bye'));
$('quit').onclick=()=>{
 if(running && !confirm($('closenote').textContent.replace('Closing this tab','Quitting')+'\n\nQuit now ?')) return;
 const was=running; running=false;
 fetch('/quit');
 document.body.innerHTML='<main><h1>ManaGunZ PC Tool</h1><p class="sub">'+(was?'Stopping, then closed. ':'Closed. ')+'You can close this tab.</p></main>';
};
</script></body></html>`
