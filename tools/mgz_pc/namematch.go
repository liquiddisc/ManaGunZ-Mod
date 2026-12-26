package main

// (user 12-11 : most retro covers missing) many ROMs carry GoodTools names, "Mountain Bike Rally (U) [!]", while
// libretro's pictures use No-Intro's, "Mountain Bike Rally (USA)" : with no checksum to go by (the ROM's drive not on the
// PC), its title matched to libretro's game list by its words only (the tags in () and [] left out), the region kept

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

var (
	nmMu   sync.Mutex
	nmMaps = map[string]map[string][]string{} // repo -> bare title -> libretro's names
)

// "The Legend of Zelda - A Link to the Past (U) [!]" -> "legendofzeldaalinktothepast" ("the" left out anywhere,
// "Zelda, The" too ; roman numerals left as they are)
func bareTitle(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch r {
		case '(', '[':
			depth++
			continue
		case ')', ']':
			if depth > 0 {
				depth--
			}
			continue
		}
		if depth > 0 {
			continue
		}
		if r == '&' {
			b.WriteString(" and ")
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(' ')
		}
	}
	var out strings.Builder
	for _, w := range strings.Fields(b.String()) {
		if w == "the" {
			continue
		}
		out.WriteString(w)
	}
	return out.String()
}

// the region a name's tags give : "usa", "europe", "japan", "" ; GoodTools' (U) (E) (J) (UE) (JU) (W) too
func nameRegion(s string) string {
	l := strings.ToLower(s)
	tags := []string{}
	for {
		i := strings.IndexAny(l, "([")
		if i < 0 {
			break
		}
		j := strings.IndexAny(l[i:], ")]")
		if j < 0 {
			break
		}
		tags = append(tags, l[i+1:i+j])
		l = l[i+j+1:]
	}
	for _, t := range tags {
		switch t {
		case "u", "ue", "ju", "jue", "usa", "w", "world", "4":
			return "usa"
		case "e", "europe", "eu", "uk", "g", "f", "s", "i", "5":
			return "europe"
		case "j", "japan", "1":
			return "japan"
		}
		if strings.Contains(t, "usa") {
			return "usa"
		}
		if strings.Contains(t, "europe") {
			return "europe"
		}
		if strings.Contains(t, "japan") {
			return "japan"
		}
	}
	return ""
}

// libretro's name for a title by its words ("" : none) : the same region first, then USA, World, Europe, Japan ;
// releases before demos / betas / prototypes
func nameMatch(title, repo string) string {
	nmMu.Lock()
	m, ok := nmMaps[repo]
	if !ok {
		m = map[string][]string{}
		for _, n := range rdbFor(repo) {
			k := bareTitle(n)
			if k != "" {
				m[k] = append(m[k], n)
			}
		}
		for k := range m {
			sort.Strings(m[k])
		}
		nmMaps[repo] = m
	}
	nmMu.Unlock()
	cands := m[bareTitle(title)]
	if len(cands) == 0 {
		return ""
	}
	want := nameRegion(title)
	score := func(n string) int {
		l := strings.ToLower(n)
		s := 0
		if want != "" && nameRegion(n) == want {
			s += 100
		}
		switch nameRegion(n) {
		case "usa":
			s += 30
		case "europe":
			s += 20
		case "japan":
			s += 10
		}
		for _, bad := range []string{"(beta", "(proto", "(demo", "(sample", "(pirate", "(unl", "(hack", "(aftermarket"} {
			if strings.Contains(l, bad) {
				s -= 50
			}
		}
		if strings.Contains(l, "(rev") {
			s -= 1
		}
		return s
	}
	best := cands[0]
	for _, n := range cands[1:] {
		if score(n) > score(best) {
			best = n
		}
	}
	return best
}

// ---- Vectrex, Channel F, ZX81... : their files' names are far from libretro's, matched to the pictures really there
// (same rules as ManaGunZ's thumb_bare / thumb_find_loose)

// (GitHub's list : libretro's own site was found empty on 2026-12-24)
func thumbsURL(repo, kind string) string {
	return "https://raw.githubusercontent.com/libretro-thumbnails/" + repo + "/master/" + kind + "/"
}

type thumbList struct {
	once  sync.Once
	names []string
}

var (
	tlMu    sync.Mutex
	tlLists = map[string]*thumbList{}
	tlHref  = regexp.MustCompile(`"path": *("(?:[^"\\]|\\.)*\.png")`)
)

func thumbNames(repo, kind string) []string {
	tlMu.Lock()
	l := tlLists[repo+"/"+kind]
	if l == nil {
		l = &thumbList{}
		tlLists[repo+"/"+kind] = l
	}
	tlMu.Unlock()
	l.once.Do(func() {
		c := http.Client{Timeout: 60 * time.Second}
		for try := 0; try < 2 && l.names == nil; try++ {
			r, err := c.Get("https://api.github.com/repos/libretro-thumbnails/" + repo + "/git/trees/master:" + kind)
			if err != nil {
				continue
			}
			b, err := io.ReadAll(io.LimitReader(r.Body, 64<<20))
			r.Body.Close()
			if err != nil || r.StatusCode != 200 {
				continue
			}
			for _, m := range tlHref.FindAllStringSubmatch(string(b), -1) {
				if n, err := strconv.Unquote(m[1]); err == nil {
					l.names = append(l.names, strings.TrimSuffix(n, ".png"))
				}
			}
		}
	})
	return l.names
}

// letters and digits up to the first bracket, without "the" and "and" ; the part before the first " - " too
func looseKey(s string) (full, sub string) {
	if p := "fairchild channel f "; len(s) > len(p) && strings.EqualFold(s[:len(p)], p) {
		s = s[len(p):]
	}
	if i := strings.IndexAny(s, "(["); i > 0 {
		s = s[:i]
	}
	key := func(s string) string {
		var o strings.Builder
		for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }) {
			if w != "the" && w != "and" {
				o.WriteString(w)
			}
		}
		return o.String()
	}
	full = key(s)
	if i := strings.Index(s, " - "); i > 0 {
		sub = key(s[:i])
	}
	return
}

func listMatch(name, title, repo, kind string) string {
	a, _ := looseKey(name)
	if len(a) < 3 {
		return ""
	}
	boston := strings.Contains(strings.ToLower(title), "boston")
	if a == "cleansweep" && boston {
		a = "mrbostoncleansweep"
	}
	if a == "narrowescape" {
		a = "3dnarrowescape"
	}
	want := nameRegion(title)
	best, bs := "", 0
	for _, n := range thumbNames(repo, kind) {
		full, sub := looseKey(n)
		sc := 0
		if full == a {
			sc = 1000
		} else if sub != a {
			continue
		}
		if want != "" && nameRegion(n) == want {
			sc += 100
		}
		if strings.Contains(n, "USA") || strings.Contains(n, "World") {
			sc += 10
		}
		for _, bad := range []string{"(Proto", "(Beta", "(Demo", "(Sample", "(Alt", "Homebrew", "(HB"} {
			if strings.Contains(n, bad) {
				sc -= 50
			}
		}
		if boston != strings.Contains(n, "Boston") {
			sc -= 200
		}
		if best == "" || sc > bs {
			best, bs = n, sc
		}
	}
	return best
}

// ---- the covers found by earlier runs (user 12-11) : <cache>/found_covers.txt, one "<kind>:<ID>" a line

func foundKey(kind int, id string) string { return fmt.Sprintf("%d:%s", kind, strings.ToUpper(id)) }

func foundPath() string { return filepath.Join(crcCacheDir(), "found_covers.txt") }

func foundLoad() map[string]bool {
	m := map[string]bool{}
	if b, err := os.ReadFile(foundPath()); err == nil {
		for _, l := range strings.Split(string(b), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				m[l] = true
			}
		}
	}
	return m
}

// (only once a pkg was made with them : a run stopped half-way remembers nothing)
func foundSave(keys []string) {
	if len(keys) == 0 {
		return
	}
	os.MkdirAll(crcCacheDir(), 0755)
	f, err := os.OpenFile(foundPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(strings.Join(keys, "\n") + "\n")
	logf("%d covers remembered as found (%s) : the next run only tries the ones still missing\n", len(keys), foundPath())
}

// ---------------------------------------------------------------- MAME : a zip's short name -> its game's full name
// (user 12-11 : 3200 MAME covers missing) a MAME ROM ManaGunZ Mod knows only by its zip's name ("sasukea") : libretro's
// pictures are named after the game ("Sasuke vs. Commander"). libretro's MAME list gives the zip -> name ; a clone it
// hasn't got : its parent's (the MAME cores' lists, mame/*.idx : romof)

var (
	romNameMu   sync.Mutex
	romNameMaps = map[string]map[string]string{}
)

// zip name (no ".zip", lower case) -> libretro's game name, from the repo's database
func rdbRomNames(repo string) map[string]string {
	romNameMu.Lock()
	defer romNameMu.Unlock()
	if m, ok := romNameMaps[repo]; ok {
		return m
	}
	rdbFor(repo) // (downloads it when needed)
	m := map[string]string{}
	b, _ := os.ReadFile(filepath.Join(crcCacheDir(), strings.ReplaceAll(repo, "_", " ")+".rdb"))
	if len(b) > 16 && strings.HasPrefix(string(b[:7]), "RARCHDB") {
		end := len(b)
		if mo := int(beU64(b[8:16])); mo > 16 && mo < len(b) {
			end = mo
		}
		r := &mpReader{b: b[:end], pos: 16}
		for r.pos < len(r.b) && !r.bad {
			c := r.byte1()
			var n int
			switch {
			case c >= 0x80 && c <= 0x8f:
				n = int(c & 0x0f)
			case c == 0xde:
				n = int(r.uintN(2))
			case c == 0xdf:
				n = int(r.uintN(4))
			default:
				n = -1
			}
			if n < 0 {
				break
			}
			var name, rom string
			for i := 0; i < n && !r.bad; i++ {
				_, k, _ := r.value()
				_, v, _ := r.value()
				switch string(k) {
				case "name":
					name = string(v)
				case "rom_name":
					rom = strings.ToLower(strings.TrimSuffix(string(v), ".zip"))
				}
			}
			if name != "" && rom != "" {
				if _, dup := m[rom]; !dup {
					m[rom] = name
				}
			}
		}
	}
	romNameMaps[repo] = m
	return m
}

func beU64(b []byte) uint64 {
	var v uint64
	for _, x := range b[:8] {
		v = v<<8 | uint64(x)
	}
	return v
}

// a title that is only a zip's short name ("sasukea", "mspacmanblt3")
func isShortName(t string) bool {
	if t == "" || len(t) > 20 {
		return false
	}
	for _, r := range t {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

// the arcade game's full names to try for a short name : its own, then its parents'
func arcadeNames(short string) []string {
	var out []string
	seen := map[string]bool{}
	mameLoad()
	cur := short
	for depth := 0; depth < 4 && cur != "" && !seen[cur]; depth++ {
		seen[cur] = true
		for _, repo := range []string{"MAME", "FBNeo_-_Arcade_Games"} {
			if n := rdbRomNames(repo)[cur]; n != "" {
				out = append(out, n)
			}
		}
		next := ""
		for _, m := range mameIdx {
			if s := m[cur]; s != nil && s.romof != "" && s.romof != cur {
				next = s.romof
				break
			}
		}
		cur = next
	}
	return out
}

// ---------------------------------------------------------------- Amiga : TOSEC / WHDLoad names
// "Secret of Monkey Island, The v1.2 (1991)(Lucasfilm)[save disk]" -> "Secret of Monkey Island, The" ;
// "Terminator2TheArcadeGame_Disk1of2" -> "Terminator 2 The Arcade Game" ; "SummerGamesII" -> "Summer Games II"
var (
	amigaDiskRe = regexp.MustCompile(`(?i)[ _-]*\bdisk[ _-]*\d+([ _-]*of[ _-]*\d+)?|(?i)[ _-]*disk\d+(of\d+)?$|(?i)_?disk[ _]?\d+(of\d+)?`)
	amigaVerRe  = regexp.MustCompile(`(?i)(^|[ _])(v|r|rev)[ ]?\d+(\.\d+)*[a-z]?\b`)
	amigaCamel1 = regexp.MustCompile(`([a-z])([A-Z])`)
	amigaCamel2 = regexp.MustCompile(`([A-Za-z])(\d)`)
	amigaCamel3 = regexp.MustCompile(`(\d)([A-Za-z])`)
)

func amigaClean(t string) string {
	if i := strings.IndexAny(t, "(["); i > 0 {
		t = t[:i]
	}
	t = amigaDiskRe.ReplaceAllString(t, " ")
	t = amigaVerRe.ReplaceAllString(t, " ")
	t = strings.ReplaceAll(t, "_", " ")
	t = amigaCamel1.ReplaceAllString(t, "$1 $2")
	t = amigaCamel2.ReplaceAllString(t, "$1 $2")
	t = amigaCamel3.ReplaceAllString(t, "$1 $2")
	return strings.Join(strings.Fields(t), " ")
}
