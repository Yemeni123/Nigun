package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var listID = regexp.MustCompile("^[A-Za-z0-9_-]+$")
var videoID = regexp.MustCompile("^[A-Za-z0-9_-]{11}$")

func playlist(w http.ResponseWriter, r *http.Request, raw string) {
	u, e := url.Parse(raw)
	if e != nil || !listID.MatchString(u.Query().Get("list")) {
		http.Error(w, "יש להדביק קישור לפלייליסט שכולל ‎list=", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(bin, "yt-dlp"), "--ignore-config", "--flat-playlist", "--yes-playlist", "--ignore-errors", "-J", "--simulate", "--", "https://www.youtube.com/playlist?list="+u.Query().Get("list"))
	hide(cmd)
	var list struct {
		Title   string
		Entries []struct{ ID, Title string }
	}
	b, _ := cmd.Output()
	if json.Unmarshal(b, &list) != nil || len(list.Entries) == 0 {
		http.Error(w, "לא נמצאו פריטים. יש לבדוק שהפלייליסט ציבורי ושהחיבור זמין.", 400)
		return
	}
	home, e := os.UserHomeDir()
	base := filepath.Join(home, "Downloads", "Nigun")
	if e != nil || os.MkdirAll(base, 0700) != nil {
		http.Error(w, "אין גישה לתיקיית ההורדות", 500)
		return
	}
	name := []rune(filename(list.Title))
	if len(name) > 45 {
		name = name[:45]
	}
	folder, e := os.MkdirTemp(base, string(name)+" - ")
	if e != nil {
		http.Error(w, "יצירת תיקייה נכשלה", 500)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	send := func(n, ok int, text string, done bool) {
		json.NewEncoder(w).Encode(map[string]any{"index": n, "total": len(list.Entries), "saved": ok, "text": text, "folder": folder, "done": done})
		w.(http.Flusher).Flush()
	}
	count := 0
	failed := []string{}
	for j, item := range list.Entries {
		if r.Context().Err() != nil {
			return
		}
		send(j+1, count, item.Title, false)
		if videoID.MatchString(item.ID) && downloadItem(r.Context(), folder, j+1, item.ID, item.Title, r.FormValue("fmt")) {
			count++
		} else {
			failed = append(failed, fmt.Sprintf("%03d %s", j+1, item.Title))
		}
	}
	send(len(list.Entries), count, strings.Join(failed, "\n"), true)
}
func downloadItem(parent context.Context, folder string, index int, id, label, f string) bool {
	ctx, cancel := context.WithTimeout(parent, 2*time.Hour)
	defer cancel()
	dir, e := os.MkdirTemp(folder, ".temp-")
	if e != nil {
		return false
	}
	defer os.RemoveAll(dir)
	args := []string{"--ignore-config", "--no-playlist", "--no-progress", "--no-simulate", "--ffmpeg-location", bin, "--js-runtimes", "deno:" + filepath.Join(bin, "deno.exe"), "--write-info-json", "-o", "media.%(ext)s"}
	ext := ".mp4"
	src := "media.mp4"
	if f == "mp3" {
		ext = ".mp3"
		src = "final.mp3"
		args = append(args, "-f", "ba/b", "-x", "--audio-format", "mp3", "--audio-quality", "192K", "--write-thumbnail", "--convert-thumbnails", "jpg")
	} else {
		limit := ""
		switch f {
		case "360", "480", "720", "1080":
			limit = "[height<=" + f + "]"
		}
		args = append(args, "-f", "bv[ext=mp4]"+limit+"+ba[ext=m4a]/b[ext=mp4]"+limit, "--merge-output-format", "mp4")
	}
	c := exec.CommandContext(ctx, filepath.Join(bin, "yt-dlp"), append(args, "--", "https://www.youtube.com/watch?v="+id)...)
	hide(c)
	c.Dir = dir
	if c.Run() != nil {
		return false
	}
	var i Info
	b, _ := os.ReadFile(filepath.Join(dir, "media.info.json"))
	json.Unmarshal(b, &i)
	if i.Title == "" {
		i.Title = label
	}
	i = i.tags()
	if f == "mp3" && convert(ctx, dir, i.Track, i.Artist, i.Album, nil) != nil {
		return false
	}
	title := []rune(filename(i.Track))
	if len(title) > 65 {
		title = title[:65]
	}
	return os.Rename(filepath.Join(dir, src), filepath.Join(folder, fmt.Sprintf("%03d - %s%s", index, string(title), ext))) == nil
}
