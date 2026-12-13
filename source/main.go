package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed ui.html
var page string
var bin string
var hide = func(c *exec.Cmd) {}

type Info struct {
	Track, Title, Artist, Album, Channel, Thumbnail string
	Artists                                         []string
}

func (i Info) tags() Info {
	if len(i.Artists) > 0 {
		i.Artist = strings.Join(i.Artists, ", ")
	}
	if i.Track == "" {
		i.Track = i.Title
		s := regexp.MustCompile(" +[-–—|] +").Split(i.Track, 2)
		if len(s) == 2 && (i.Artist == "" || strings.EqualFold(i.Artist, s[0])) {
			i.Artist = s[0]
			i.Track = s[1]
		}
		i.Track = regexp.MustCompile(`(?i)\s*[(\[](official (music )?(video|audio)|lyrics?|קליפ רשמי)[)\]]\s*$`).ReplaceAllString(i.Track, "")
	}
	if i.Artist == "" {
		i.Artist = strings.TrimSuffix(i.Channel, " - Topic")
	}
	return i
}
func filename(s string) string {
	s = regexp.MustCompile(`[<>:"/\\|?*[:cntrl:]]`).ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) > 95 {
		s = string([]rune(s)[:95])
	}
	s = strings.Trim(s, " .")
	if s == "" {
		return "Song"
	}
	if regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`).MatchString(s) {
		s = "_" + s
	}
	return s
}
func convert(ctx context.Context, dir, title, artist, album string, clip []string) error {
	a := []string{"-i", "media.mp3", "-i", "media.jpg"}
	a = append(a, clip...)
	a = append(a, "-map", "0:a:0", "-map", "1:v:0", "-map_metadata", "-1", "-c", "copy", "-id3v2_version", "3", "-metadata", "title="+title, "-metadata", "artist="+artist, "-metadata", "album="+album, "-metadata:s:v", "title=Album cover", "-metadata:s:v", "comment=Cover (front)", "-disposition:v", "attached_pic", "final.mp3")
	c := exec.CommandContext(ctx, filepath.Join(bin, "ffmpeg"), a...)
	hide(c)
	c.Dir = dir
	return c.Run()
}

var valid = regexp.MustCompile(`(?i)^https?://(?:(?:www|music|m)\.)?(?:youtube\.com|youtu\.be)/[^\s]+$`)

func handle(w http.ResponseWriter, r *http.Request) {
	v := r.FormValue
	url := v("url")
	fail := func(msg string) { http.Error(w, msg, 400) }
	if !valid.MatchString(url) {
		fail("יש להזין קישור תקין ליוטיוב")
		return
	}
	if v("op") == "playlist" {
		playlist(w, r, url)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Hour)
	defer cancel()
	dir, e := os.MkdirTemp("", "nigun")
	if e != nil {
		fail("אין גישה לתיקייה זמנית")
		return
	}
	defer os.RemoveAll(dir)
	run := func(args ...string) ([]byte, error) {
		a := []string{"--ignore-config", "--no-playlist", "--no-progress", "--no-simulate", "--ffmpeg-location", bin, "--js-runtimes", "deno:" + filepath.Join(bin, "deno.exe")}
		a = append(a, args...)
		a = append(a, "--", url)
		c := exec.CommandContext(ctx, filepath.Join(bin, "yt-dlp"), a...)
		hide(c)
		c.Dir = dir
		return c.Output()
	}
	bad := "לא הצלחנו לקבל את הסרטון. יש לבדוק שהקישור ציבורי ושהחיבור ליוטיוב זמין."
	if v("op") == "info" {
		b, e := run("-J", "--simulate")
		var i Info
		if e != nil || json.Unmarshal(b, &i) != nil {
			fail(bad)
			return
		}
		json.NewEncoder(w).Encode(i.tags())
		return
	}
	f := v("fmt")
	limit := ""
	if regexp.MustCompile("^(360|480|720|1080)$").MatchString(f) {
		limit = "[height<=" + f + "]"
	}
	if v("op") == "direct" {
		sel := "b[ext=mp4]" + limit + "/b" + limit
		if f == "mp3" {
			sel = "ba/b"
		}
		b, e := run("-g", "--simulate", "-f", sel)
		if e != nil || !strings.HasPrefix(string(b), "https://") {
			fail(bad)
			return
		}
		w.Write(b)
		return
	}
	title := strings.TrimSpace(v("title"))
	if title == "" {
		fail("יש למלא את שם השיר")
		return
	}
	clip := []string{}
	if v("end") != "" {
		x, e := strconv.Atoi(v("start"))
		y, h := strconv.Atoi(v("end"))
		if e != nil || h != nil || x < 0 || y <= x {
			fail("טווח הזמן אינו תקין")
			return
		}
		clip = []string{"-ss", v("start"), "-t", strconv.Itoa(y - x)}
	}
	ext := ".mp4"
	path := "media.mp4"
	a := []string{"-o", "media.%(ext)s"}
	if f == "mp3" {
		ext = ".mp3"
		path = "final.mp3"
		a = append(a, "-f", "ba/b", "-x", "--audio-format", "mp3", "--audio-quality", "192K", "--write-thumbnail", "--convert-thumbnails", "jpg")
	} else {
		a = append(a, "-f", "bv[ext=mp4]"+limit+"+ba[ext=m4a]/b[ext=mp4]"+limit, "--merge-output-format", "mp4")
	}
	if _, e = run(a...); e != nil {
		fail(bad + " אפשר גם לנסות איכות אחרת.")
		return
	}
	if f == "mp3" {
		if convert(ctx, dir, title, v("artist"), v("album"), clip) != nil {
			fail("הטמעת העטיפה או התגיות נכשלה. יש לבדוק שתמונת הסרטון זמינה.")
			return
		}
	} else if len(clip) > 0 {
		path = "final.mp4"
		a = append([]string{"-i", "media.mp4"}, clip...)
		c := exec.CommandContext(ctx, filepath.Join(bin, "ffmpeg"), append(a, "-c:v", "libx264", "-preset", "veryfast", "-c:a", "aac", path)...)
		hide(c)
		c.Dir = dir
		if c.Run() != nil {
			fail("חיתוך הסרטון נכשל")
			return
		}
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename(title) + ext}))
	http.ServeFile(w, r, filepath.Join(dir, path))
}
func main() {
	p, _ := os.Executable()
	bin = filepath.Join(filepath.Dir(p), "bin")
	if prepare(bin) != nil {
		exec.Command("notepad.exe", filepath.Join(filepath.Dir(p), "README.txt")).Start()
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return
	}
	b := make([]byte, 24)
	rand.Read(b)
	root := fmt.Sprintf("/%x/", b)
	origin := "http://" + l.Addr().String()
	var last atomic.Int64
	last.Store(time.Now().Unix())
	var active atomic.Int64
	go func() {
		for {
			time.Sleep(time.Minute)
			if active.Load() == 0 && time.Now().Unix()-last.Load() > 180 {
				os.Exit(0)
			}
		}
	}()
	if runtime.GOOS == "windows" {
		exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", origin+root).Start()
	} else {
		fmt.Println(origin + root)
	}
	http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() || r.URL.Path != root {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		last.Store(time.Now().Unix())
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, page)
			return
		}
		if r.Header.Get("Origin") != origin {
			http.Error(w, "", 403)
			return
		}
		if r.Method == "POST" {
			active.Add(1)
			defer active.Add(-1)
			handle(w, r)
		}
	}))
}
