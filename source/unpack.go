package main

import (
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func unpack(dir, name, hash string) error {
	path := filepath.Join(dir, name)
	if s, e := os.Stat(path); e == nil && s.Size() > 0 {
		return nil
	}
	f, e := os.Open(path + ".gz")
	if e != nil {
		return e
	}
	defer f.Close()
	r, e := gzip.NewReader(f)
	if e != nil {
		return e
	}
	defer r.Close()
	out, e := os.CreateTemp(dir, "unpack-*")
	if e != nil {
		return e
	}
	defer os.Remove(out.Name())
	h := sha256.New()
	_, e = io.Copy(io.MultiWriter(out, h), io.LimitReader(r, 125000000))
	closeErr := out.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != hash {
		return fmt.Errorf("invalid %s", name)
	}
	return os.Rename(out.Name(), path)
}
func prepare(dir string) error {
	if e := unpack(dir, "ffmpeg.exe", "ed8f66cb877087a96f5bbb40a2944f0e764f2ad8870d5cb647360d912e62bc07"); e != nil {
		return e
	}
	if e := unpack(dir, "ffprobe.exe", "df0199f606faa88e9ad192732a7c3987acfb647663534c297772e17730611a08"); e != nil {
		return e
	}
	if e := unpack(dir, "deno.exe", "0c4af03c7512cd49fb3133539a75d4df13359ea4dc60fbf0029c8303ec061b88"); e != nil {
		return e
	}
	return nil
}
