// The window : started with nothing (a double-click), the program shows a page in the web
// browser (served by itself, on this PC only : 127.0.0.1). Nothing to install, the same on
// Windows, Linux and macOS. Its two jobs : the games list for ManaGunZ Mod (left once on each drive),
// and a covers pkg from ManaGunZ Mod's covers list (read from the PS3 over the network, or a list file).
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
		lf := listFile{Path: ap, Games: len(games), mod: st.ModTime(), Date: st.ModTime().Format("2006-01-02 15:04")}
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

// ---------------------------------------------------------------- the page and its requests

var job struct {
	sync.Mutex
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

// where the covers pkg goes by default : Downloads, else next to the program
func defaultDest() string {
	if home, err := os.UserHomeDir(); err == nil {
		if st, err := os.Stat(filepath.Join(home, "Downloads")); err == nil && st.IsDir() {
			return filepath.Join(home, "Downloads")
		}
	}
	return exeDir()
}

// the destinations offered : Downloads, the desktop, next to the program, each drive (a FAT32 USB drive's root
// is where the PS3's Package Manager looks)
func destChoices() []map[string]string {
	var out []map[string]string
	seen := map[string]bool{}
	add := func(p, what string) {
		if p == "" || seen[p] {
			return
		}
		if st, err := os.Stat(p); err != nil || !st.IsDir() {
			return
		}
		seen[p] = true
		out = append(out, map[string]string{"path": p, "what": what})
	}
	add(defaultDest(), "")
	if home, err := os.UserHomeDir(); err == nil {
		add(filepath.Join(home, "Desktop"), "")
	}
	add(exeDir(), "next to this program")
	for _, d := range pcDrives() {
		w := "drive"
		if d.Label != "" {
			w = "drive " + d.Label
		}
		add(d.Path, w+" ("+d.Size+")")
	}
	return out
}

func startJob(run func() error) bool {
	job.Lock()
	defer job.Unlock()
	if job.running {
		return false
	}
	job.running, job.done, job.failed, job.pkg = true, false, false, ""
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
		st["running"], st["finished"], st["failed"], st["pkg"] = job.running, job.done, job.failed, job.pkg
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
			clean: r.FormValue("clean") == "1"}
		mode := r.FormValue("mode")
		if mode == "pkg" && opt.no2d && opt.no3d {
			http.Error(w, "Pick 2D or 3D covers (or both).", 400)
			return
		}
		var run func() error
		switch mode {
		case "scan":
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
			run = func() error {
				coversDir = ""
				if n := scanRun(roots); n > 0 {
					return fmt.Errorf("%d failed", n)
				}
				return nil
			}
		case "pkg":
			dest := strings.TrimSpace(r.FormValue("dest"))
			if dest == "" {
				dest = defaultDest()
			}
			if st, err := os.Stat(dest); err != nil || !st.IsDir() {
				http.Error(w, "The destination folder isn't there : "+dest, 400)
				return
			}
			out := filepath.Join(dest, coversPkgName)
			workList := filepath.Join(strings.TrimSuffix(out, filepath.Ext(out)), "ManaGunZ_covers_list.txt")
			src := r.FormValue("src")
			list := ""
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
			ip := strings.TrimSpace(r.FormValue("ip"))
			run = func() error {
				if src != "file" {
					logln("Reading ManaGunZ Mod's covers list from the PS3 (FTP) ...")
					if !fetchCoversList(ip, workList) {
						return fmt.Errorf("no list")
					}
					list = workList
				}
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
	mux.HandleFunc("/quit", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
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
<title>ManaGunZ PC tool</title>
<style>
:root{--bg:#f4f5f7;--card:#fff;--text:#1d1f23;--muted:#5d636e;--line:#d9dce1;--accent:#2f6fdb;--accent-text:#fff;--ok:#1e8a4c;--bad:#c23b32;--bar:#e6e8ec}
@media (prefers-color-scheme:dark){:root{--bg:#16181c;--card:#202329;--text:#e9ebef;--muted:#a1a7b2;--line:#353a42;--accent:#5b8ff0;--accent-text:#0d1117;--ok:#4cc27e;--bad:#ef6b62;--bar:#2c3038}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--text);font:15px/1.45 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
main{max-width:860px;margin:0 auto;padding:24px 16px 40px}
h1{font-size:22px;margin:0 0 4px}
.sub{color:var(--muted);margin:0 0 20px}
.tabs{display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap}
.tab{border:1px solid var(--line);background:var(--card);color:var(--text);padding:9px 14px;border-radius:8px;cursor:pointer;font:inherit}
.tab.on{border-color:var(--accent);box-shadow:inset 0 0 0 1px var(--accent);font-weight:600}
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
</style></head><body><main>
<h1>ManaGunZ PC tool</h1>
<p class="sub">Does ManaGunZ Mod's slow work on the PC.</p>

<div class="tabs">
 <button class="tab on" data-t="scan">Create games list for ManaGunZ</button>
 <button class="tab" data-t="pkg">Make a covers .pkg</button>
</div>

<div class="card" id="t-scan">
 <h2>Create games list for ManaGunZ</h2>
 <p>Makes a list of the games on the selected drives that ManaGunZ Mod will use when it starts : connect the drives to the PS3 and launch ManaGunZ Mod, it applies the list (no slow scan of those games), keeps it in its own folder and deletes the list file from the drive.</p>
 <label>Drives</label>
 <div id="drives">Looking for the drives ...</div>
</div>

<div class="card hidden" id="t-pkg">
 <h2>Make a covers .pkg</h2>
 <p>Makes a covers pkg using the ManaGunZ Mod covers list created from the PS3. Getting the list over FTP from here is faster than scanning on the PS3, but you can make it on the PS3 like so : ManaGunZ Mod &gt; Settings &gt; Download covers, then answer "Save a list of the missing covers for a PC ?" (the list is saved at the root of your USB drives). This tool then downloads the missing covers and puts MGZModCovers.pkg in the destination you choose. Install the pkg on the PS3 (Package Manager &gt; Install Package Files) : it puts the covers in ManaGunZ Mod's folder on the PS3, so they appear.</p>
 <label>The covers list</label>
 <div class="row" style="margin-top:4px">
  <label><input type="radio" name="src" value="ftp" checked> From the PS3 over the network (FTP : the PS3 on, with webMAN or ManaGunZ Mod)</label>
  <label><input type="radio" name="src" value="file"> A covers list file saved on the PS3</label>
 </div>
 <div id="src-ftp">
  <label for="ip">PS3 address (optional)</label>
  <input type="text" id="ip" placeholder="found by itself, or e.g. 192.168.1.20">
 </div>
 <div id="src-file" class="hidden">
  <label for="list">Covers list</label>
  <select id="list"><option value="">Looking for it ...</option></select>
  <label for="file">... or pick the file</label>
  <input type="file" id="file" accept=".txt">
 </div>
 <label for="dest">Destination of MGZModCovers.pkg</label>
 <select id="dest"><option value="">Downloads</option></select>
 <label for="destx">... or type a folder</label>
 <input type="text" id="destx" placeholder="e.g. /run/media/you/USB or E:\">
 <div class="row">
  <label><input type="checkbox" id="c2" checked> 2D covers (fronts)</label>
  <label><input type="checkbox" id="c3" checked> 3D covers (PS3 boxes)</label>
  <label><input type="checkbox" id="call"> Also games that already have one</label>
  <label><input type="checkbox" id="clean" checked> Delete the downloaded pictures once the pkg is made</label>
 </div>
</div>

<div class="card">
 <button class="go" id="go">Create the games list</button>
 <div class="bar"><div id="fill"></div></div>
 <div id="stage">Ready.</div>
 <div class="result" id="result"></div>
 <pre id="log"></pre>
</div>
<footer><button class="small" id="quit">Quit</button></footer>
</main>
<script>
let mode='scan', polling=null;
const $=id=>document.getElementById(id);
document.querySelectorAll('.tab').forEach(b=>b.onclick=()=>{
 document.querySelectorAll('.tab').forEach(x=>x.classList.toggle('on',x===b));
 mode=b.dataset.t; ['scan','pkg'].forEach(t=>$('t-'+t).classList.toggle('hidden',mode!==t));
 $('go').textContent = mode==='scan' ? 'Create the games list' : 'Make the covers .pkg';
});
const src=()=>document.querySelector('input[name=src]:checked').value;
document.querySelectorAll('input[name=src]').forEach(r=>r.onchange=()=>{
 $('src-ftp').classList.toggle('hidden',src()!=='ftp'); $('src-file').classList.toggle('hidden',src()!=='file');
});
fetch('/dests').then(r=>r.json()).then(ds=>{
 const s=$('dest'); s.innerHTML='';
 (ds||[]).forEach(d=>{const o=document.createElement('option');o.value=d.path;o.textContent=d.path+(d.what?'  ('+d.what+')':'');s.appendChild(o);});
});
fetch('/drives').then(r=>r.json()).then(ds=>{
 const e=$('drives'); e.innerHTML='';
 if(!ds||!ds.length){e.textContent='No drives found.';return;}
 ds.forEach(d=>{const l=document.createElement('label');l.style.fontWeight='400';
  const c=document.createElement('input');c.type='checkbox';c.className='drv';c.value=d.path;c.checked=d.games&&(d.own||!ds.some(x=>x.own&&x.games));
  l.appendChild(c);l.appendChild(document.createTextNode(' '+d.path+'  '+(d.label||'')+'  ('+d.size+')'+(d.games?'  : game folders':'  : no game folders')+(d.own?'  : this program is on it':'')));
  e.appendChild(l);});
});
fetch('/lists').then(r=>r.json()).then(ls=>{
 const s=$('list'); s.innerHTML='';
 if(!ls||!ls.length){s.innerHTML='<option value="">Not found : pick the file below</option>';return;}
 ls.forEach(l=>{const o=document.createElement('option');o.value=l.path;
  o.textContent=l.path+'  ('+l.date+', '+l.games+' games, '+l.missing+' missing a cover)';s.appendChild(o);});
});
$('go').onclick=async()=>{
 const fd=new FormData(); fd.append('mode',mode);
 fd.append('2d',$('c2').checked?'1':'0'); fd.append('3d',$('c3').checked?'1':'0'); fd.append('all',$('call').checked?'1':'0');
 if(mode==='scan'){ document.querySelectorAll('.drv:checked').forEach(c=>fd.append('drive',c.value)); }
 else { fd.append('src',src()); fd.append('ip',$('ip').value); fd.append('clean',$('clean').checked?'1':'0');
  fd.append('dest',$('destx').value.trim()||$('dest').value);
  if(src()==='file'){ if($('file').files.length) fd.append('file',$('file').files[0]); else fd.append('list',$('list').value); } }
 const r=await fetch('/start',{method:'POST',body:fd});
 if(!r.ok){show('bad',await r.text());return;}
 $('result').className='result'; $('go').disabled=true; if(!polling) polling=setInterval(poll,700); poll();
};
function show(k,t){const e=$('result');e.className='result '+k;e.innerHTML=t;}
async function poll(){
 const s=await (await fetch('/status')).json();
 const pct=s.total? Math.round(100*s.done/s.total):(s.finished?100:0);
 $('fill').style.width=pct+'%';
 $('stage').textContent=s.total? s.stage+' : '+s.done+' / '+s.total+' ('+pct+'%)' : s.stage||'';
 const lg=$('log'), atEnd=lg.scrollTop+lg.clientHeight>=lg.scrollHeight-20;
 lg.textContent=(s.log||[]).join('\n'); if(atEnd) lg.scrollTop=lg.scrollHeight;
 if(s.finished && !s.running){
  clearInterval(polling); polling=null; $('go').disabled=false;
  if(s.pkg) show('ok','Done : <b>'+s.pkg.replace(/&/g,'&amp;').replace(/</g,'&lt;')+'</b><br>Copy it to a USB drive, then on the PS3 : Package Manager &gt; Install Package Files. <button class="small" onclick="fetch(\'/open\')">Open the folder</button>');
  else if(s.failed) show('bad','Not done : see the messages below.');
  else show('ok','Finished : see the messages below.');
 }
}
$('quit').onclick=()=>{fetch('/quit');document.body.innerHTML='<main><h1>ManaGunZ PC tool</h1><p class="sub">Closed. You can close this tab.</p></main>';};
</script></body></html>`
